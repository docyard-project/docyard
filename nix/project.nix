# What Nix needs to know about the project: where the configuration comes from
# and which files and tools its build reads. Validating it is the command
# line's job.
{
  lib,
  pkgs,
  cfg,
  toml,
}: let
  filenames = ["docyard.toml" ".docyard.toml"];
  present = lib.filter (name: builtins.pathExists (cfg.root + "/${name}")) filenames;

  settings =
    if cfg.settings != null
    then
      lib.throwIf (present != []) ''
        docyard: docyard.settings is set and ${builtins.head present} exists in docyard.root.
        Keep one of them: the settings are written out as that file.
      ''
      cfg.settings
    else if present == []
    then throw "docyard: no docyard.toml in docyard.root; add one or set docyard.settings"
    else
      lib.throwIf (lib.length present > 1) "docyard: docyard.root has both docyard.toml and .docyard.toml; keep one"
      (builtins.fromTOML (builtins.readFile (cfg.root + "/${builtins.head present}")));

  configFile =
    if cfg.settings != null
    then toml.generate "docyard.toml" settings
    else
      builtins.path {
        path = cfg.root + "/${builtins.head present}";
        name = "docyard.toml";
      };

  site = settings.site or {};
  apis = settings.api or [];
  usesLanguage = language: lib.any (api: (api.language or "") == language) apis;

  clean = path: lib.removeSuffix "/" (lib.removePrefix "./" path);
  design = site.design or "";
  # A design given as a file brings the extra.css beside it. A design in a
  # Git repository comes from its fetched source, not from the project.
  # Anything else is a preset inside the command line, or the project's own
  # DESIGN.md.
  designFiles =
    if lib.hasPrefix "git+" design
    then []
    else if lib.hasSuffix ".md" design
    then let
      dir = dirOf (clean design);
      beside = name:
        if dir == "."
        then name
        else "${dir}/${name}";
    in [(clean design) (beside "extra.css")]
    else ["DESIGN.md" "extra.css"];

  # Only what the site is built from, so unrelated edits do not rebuild it.
  siteInputs =
    map clean (lib.filter (path: path != "") [
      (site.content or "docs")
      (site.assets or "")
      (site.components or "")
    ])
    ++ map clean (site.css or [])
    ++ designFiles;

  rootString = toString cfg.root;
  siteSource = builtins.path {
    path = cfg.root;
    name = "docyard-site-source";
    filter = path: _: let
      relative = lib.removePrefix "${rootString}/" (toString path);
    in
      lib.any (
        input:
          relative
          == input
          || lib.hasPrefix "${input}/" relative
          || lib.hasPrefix "${relative}/" input
      )
      siteInputs;
  };

  # Extractors may follow imports and workspace members anywhere in the project.
  apiSource = builtins.path {
    path = cfg.root;
    name = "docyard-api-source";
  };

  apiTools =
    lib.optional (usesLanguage "python") (cfg.python.withPackages (ps: [ps.griffe]))
    # TypeScript 7 does not offer the compiler API the extractor reads.
    ++ lib.optional (usesLanguage "typescript") (pkgs.typescript_5 or pkgs.typescript);

  remotePrefixes = ["pypi:" "npm:" "crates:" "git+" "https://" "http://"];
  remoteApis =
    lib.filter (api: lib.any (prefix: lib.hasPrefix prefix (toString (api.src or ""))) remotePrefixes) apis;

  # The lock the project commits beside its configuration. A build in the
  # sandbox is locked, so it needs one that names the Docyard it builds with.
  lockPath = cfg.root + "/docyard.lock";
  lockFile =
    if builtins.pathExists lockPath
    then lockPath
    else throw "docyard: no docyard.lock in docyard.root; run docyard lock and commit it";
  lock = builtins.fromJSON (builtins.readFile lockFile);

  # The Git sources the lock pins (a family root, a Git design), as
  # builtins.fetchGit takes them: the locked commit, from the ref the lock
  # resolved, or from every ref when the lock names a commit alone. Fetched
  # API sources are refused below instead.
  fetchArgs = lib.mapAttrs (_: e:
    {
      url = e.url;
      rev = e.commit;
      shallow = true;
    }
    // (
      if (e.ref or "") != ""
      then {ref = e.ref;}
      else {allRefs = true;}
    ))
  (lib.filterAttrs (name: _: lib.elem name ["family" "design"]) (lock.sources or {}));
  unpinned = lib.attrNames (removeAttrs cfg.sources (lib.attrNames fetchArgs));
  # The source each entry pins as the configuration writes it. An entry
  # pinned for another source is out of date: it is not fetched, since its
  # old repository may be gone, and the command reports it.
  configured = {
    family = settings.family.root or "";
    design = design;
  };
  # Whether an entry's url is the repository its src names, as the command
  # reads src: git+<url>, then @<revision> and #<dir> when given, with no
  # "@" or "#" in the url's path. A url edited by hand is not fetched, and
  # the command reports the entry as out of date.
  urlOfSrc = e: let
    url = e.url or "";
    src = e.src or "";
    rest = lib.removePrefix "git+${url}" src;
  in
    url
    != ""
    && lib.hasPrefix "git+${url}" src
    && (rest == "" || lib.hasPrefix "@" rest || lib.hasPrefix "#" rest)
    && builtins.match "[^:/]+://[^/]*(/[^@#]*)?" url != null;
  current = name: let
    e = lock.sources.${name} or {};
  in
    (e.src or "") == configured.${name} && urlOfSrc e;
  # A directory from docyard.sources, as a store path the build can read.
  # A plain string has none, so the sandbox would not see the directory.
  sourceDir = name: dir: let
    path =
      if builtins.isPath dir
      then
        builtins.path {
          path = dir;
          name = "docyard-source-${name}";
        }
      else "${dir}";
  in
    if builtins.hasContext "${path}"
    then path
    else
      throw ''
        docyard: docyard.sources.${name} is the string "${path}", which is not copied into the store,
        so the build cannot read it. Give a path, such as ./root, or a flake input.
      '';
  # Each current locked source, fetched, or the directory docyard.sources
  # gives in its place.
  sources =
    lib.throwIf (unpinned != []) ''
      docyard: docyard.sources.${lib.head unpinned} replaces a source docyard.lock does not pin.
      docyard.lock pins ${
        if fetchArgs == {}
        then "no Git source"
        else lib.concatStringsSep " and " (lib.attrNames fetchArgs)
      }; run docyard lock if the project names that source.
    ''
    (lib.mapAttrs (name: args:
      if cfg.sources ? ${name}
      then sourceDir name cfg.sources.${name}
      else builtins.fetchGit args)
    (lib.filterAttrs (name: _: cfg.sources ? ${name} || current name) fetchArgs));
  lockStore = builtins.path {
    path = lockFile;
    name = "docyard.lock";
  };
  # How to move the Docyard version of the lock. A member's lock copies its
  # root's, so the version moves in the root first.
  member = (settings.family.root or "") != "";
  versionFix = release:
    if member
    then "run docyard update docyard ${release} in the family root, push it, and run docyard update family"
    else "run docyard update docyard ${release}";
  lockedDocyard =
    lock.docyard or (throw "docyard: docyard.lock names no Docyard version; ${versionFix "with a release"}");
  # nix/package.nix sets the version to "<release>-<revision>".
  packageVersion =
    cfg.package.version or (throw "docyard: docyard.package has no version, so docyard.lock cannot be checked against it; use the docyard package of the Docyard flake, or a package that sets version");
  packageRelease = lib.head (lib.splitString "-" packageVersion);

  # Settings a pure build cannot honor. Each is refused rather than dropped.
  hermetic =
    lib.throwIfNot (packageVersion == lockedDocyard || lib.hasPrefix "${lockedDocyard}-" packageVersion)
    "docyard: docyard.lock names Docyard ${lockedDocyard}, and docyard.package is ${packageRelease}; ${versionFix "with that release"}, or pin the docyard input to ${lockedDocyard}"
    (lib.throwIf (remoteApis != []) ''
        docyard: an API source that is fetched (${(lib.head remoteApis).src}) needs the network,
        which the build sandbox does not have. Pass the code as a flake input or a derivation
        instead, for example `src = "''${inputs.mylib}/src/mylib";`.
      ''
      (lib.throwIf (lib.any (api: api ? versions) apis) ''
          docyard: an API with `versions` reads git tags and branches, and a flake source has no
          repository. Build versioned APIs with `nix run .#docs-deploy`, which runs in your checkout.
        ''
        (lib.throwIf (settings ? versions) ''
            docyard: [versions] reads git tags, and a flake source has no repository.
            Build versioned sites with `nix run .#docs-deploy`, which runs in your checkout.
          ''
          (lib.throwIf ((settings.hooks.before_build or "") != "") ''
              docyard: hooks.before_build runs shell in your checkout, which a pure build cannot.
              Use `nix run .#docs-deploy`, or produce those files as a derivation.
            ''
            (lib.throwIf (lib.any (package: (package.src or "") != "") (settings.python.packages or [])) ''
                docyard: a Python package with `src` is built by uv, which downloads its build backend.
                Use `nix run .#docs-deploy`, or host it as `prebuilt` artifacts.
              ''
              (lib.throwIf (site ? nuxt_project) ''
                  docyard: site.nuxt_project has its own dependencies, which packages.docs cannot lock.
                  Use `nix run .#docs-deploy`, or package that application yourself.
                ''
                (lib.throwIf (usesLanguage "rust" && cfg.extraInputs == []) ''
                    docyard: a Rust API needs a nightly toolchain, and vendored crates for any
                    dependency, in docyard.extraInputs; the build sandbox has no network.
                  ''
                  true)))))));
in {
  inherit settings configFile siteSource apiSource apiTools lockFile lock lockStore hermetic fetchArgs sources versionFix;
  # For site export and build; extract all reads no source's tree.
  sourceFlags = lib.concatStringsSep " " (lib.mapAttrsToList (name: dir: "--source ${lib.escapeShellArg "${name}=${dir}"}") sources);
  hasApis = apis != [];
  output = site.output or "dist";

  # Points the command line at a generated file, and at the lock in the
  # checkout rather than beside that file; a project with its own file needs
  # nothing.
  environment = lib.optionalString (cfg.settings != null) ''
    export DOCYARD_CONFIG=${configFile}
    export DOCYARD_ROOT="''${DOCYARD_ROOT:-$PWD}"
    export DOCYARD_LOCK="''${DOCYARD_LOCK:-$PWD/docyard.lock}"
  '';
}
