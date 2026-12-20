# Evaluates the module the way a project imports it: the example site builds
# in the sandbox, and each configuration the module refuses is refused.
{
  inputs,
  pkgs,
  system,
  module,
}: let
  inherit (pkgs) lib;

  consumer = options:
    inputs.flake-parts.lib.mkFlake {inherit inputs;} {
      systems = [system];
      imports = [module];
      perSystem = {
        docyard = {enable = true;} // options;
      };
    };
  docs = options: (consumer options).packages.${system}.docs;

  example = ../templates/nix;
  # A project without a configuration file, for the settings form.
  # It keeps its docyard.lock.
  bare = builtins.path {
    path = ../templates/nix;
    name = "docyard-bare";
    filter = path: _: baseNameOf path != "docyard.toml";
  };
  # The example without its docyard.lock.
  unlocked = builtins.path {
    path = ../templates/nix;
    name = "docyard-unlocked";
    filter = path: _: baseNameOf path != "docyard.lock";
  };
  # A fixture's docyard.lock alone, for the settings form.
  lockOf = fixture:
    builtins.path {
      path = fixture;
      name = "docyard-lock-only";
      filter = path: _: baseNameOf path == "docyard.lock";
    };

  # What nix/project.nix makes of a configuration, outside the module.
  projectOf = cfg:
    import ./project.nix {
      inherit lib pkgs;
      cfg =
        {
          sources = {};
          settings = null;
        }
        // cfg;
      toml = pkgs.formats.toml {};
    };

  refused = {
    both-file-and-settings = {
      root = example;
      settings.site.title = "x";
    };
    neither = {root = bare;};
    no-lock = {root = unlocked;};
    # A lock that names another release than the package the module builds with.
    lock-other-version = {
      root = ./fixture-locks/other-version;
      settings.site.title = "x";
    };
    # A package the lock cannot be checked against.
    package-without-version = {
      root = example;
      package = pkgs.writeShellScriptBin "docyard" "";
    };
    versions = {
      root = bare;
      settings.versions = {};
    };
    hooks = {
      root = bare;
      settings.hooks.before_build = "make";
    };
    own-nuxt-project = {
      root = bare;
      settings.site.nuxt_project = "web";
    };
    built-python-package = {
      root = bare;
      settings.python.packages = [
        {
          name = "a";
          src = ".";
        }
      ];
    };
    rust-without-toolchain = {
      root = bare;
      settings.api = [
        {
          language = "rust";
          src = ".";
        }
      ];
    };
    remote-source = {
      root = bare;
      settings.api = [
        {
          language = "python";
          src = "pypi:requests@2.32.3";
        }
      ];
    };
    # docyard.lock pins this Git API source at a commit, as it pins a
    # registry release; the sandbox fetches neither.
    remote-git-source = {
      root = ./fixture-locks/pinned-git-api;
      settings.api = [
        {
          language = "python";
          name = "lib";
          src = "git+https://example.invalid/lib@${lib.fixedWidthString 40 "2" ""}";
        }
      ];
    };
    # A directory given as a string has no store path, so the sandbox would
    # not see it.
    source-as-string = {
      root = ./fixture-member;
      sources.family = toString ./fixture-root;
    };
    # A replacement for a source the lock does not pin.
    source-not-in-lock = {
      root = example;
      sources.design = ./fixture-root;
    };
    versioned-api = {
      root = bare;
      settings.api = [
        {
          language = "python";
          src = ".";
          versions = ["v*.*.+"];
        }
      ];
    };
  };
  accepted =
    lib.attrNames
    (lib.filterAttrs (_: options: (builtins.tryEval (docs options).drvPath).success) refused);
in {
  site-example = docs {root = example;};

  # Extraction and a design file, which the template has neither of.
  site-api = pkgs.runCommand "docyard-site-api" {site = docs {root = ./fixture;};} ''
    grep -q '"add"' "$site/docyard/lib.docs.json"
    test -f "$site/docyard/pets.docs.json"
    test -f "$site/docyard/pets.openapi.yaml"
    grep -q docyard-fixture-marker "$site"/_docyard/*.css
    touch $out
  '';

  # The Git sources each lock pins, as builtins.fetchGit takes them: from
  # the ref the lock resolved, or from every ref for a lock that names a
  # commit alone.
  lock-fetch-args = let
    want = {
      fixture-member = {
        family = {
          url = "https://example.invalid/fixture-root";
          rev = lib.fixedWidthString 40 "1" "";
          ref = "refs/heads/main";
          shallow = true;
        };
      };
      fixture-design = {
        design = {
          url = "https://example.invalid/brand";
          rev = lib.fixedWidthString 40 "3" "";
          allRefs = true;
          shallow = true;
        };
      };
    };
    got = {
      fixture-member = (projectOf {root = ./fixture-member;}).fetchArgs;
      fixture-design = (projectOf {root = ./fixture-design;}).fetchArgs;
    };
  in
    lib.throwIf (got != want)
    "docyard: fetchArgs of the fixtures are ${builtins.toJSON got}, not ${builtins.toJSON want}"
    (pkgs.runCommand "docyard-lock-fetch-args" {} "touch $out");

  # A lock whose entry names another source than the configuration does is
  # not fetched, so a source that is gone cannot stop the evaluation; the
  # command reports the entry as out of date instead. So is an entry whose
  # url, edited by hand, is not the repository its src names.
  lock-stale = let
    member = {
      title = "Moved root";
      url = "https://example.org/member";
    };
    stale = {
      family = {
        role = "family";
        reason = "src changed";
        project = projectOf {
          root = lockOf ./fixture-member;
          settings = {
            site = member;
            family.root = "git+https://example.invalid/moved-root";
          };
        };
      };
      design = {
        role = "design";
        reason = "src changed";
        project = projectOf {
          root = lockOf ./fixture-design;
          settings.site = {
            title = "Moved design";
            design = "git+https://example.invalid/moved-brand#brand/DESIGN.md";
          };
        };
      };
      family-url = {
        role = "family";
        reason = ''url changed from "https://example.invalid/elsewhere" to "https://example.invalid/fixture-root"'';
        project = projectOf {
          root = lockOf ./fixture-locks/other-url;
          settings = {
            site = member;
            family.root = "git+https://example.invalid/fixture-root";
          };
        };
      };
    };
    fetched = lib.filterAttrs (_: case: case.project.sourceFlags != "") stale;
  in
    lib.throwIf (fetched != {})
    "docyard: a stale lock entry is fetched for ${toString (lib.attrNames fetched)}"
    (pkgs.runCommand "docyard-lock-stale" {nativeBuildInputs = [inputs.self.packages.${system}.docyard];} ''
      export HOME=$TMPDIR
      ${lib.concatStrings (lib.mapAttrsToList (name: case: ''
          if docyard site export "$TMPDIR/${name}" --config ${case.project.configFile} --lock ${case.project.lockStore} \
            ${case.project.sourceFlags} --root ${case.project.siteSource} 2> "$TMPDIR/${name}.err"; then
            echo "site export accepted a stale ${name} entry"
            exit 1
          fi
          cat "$TMPDIR/${name}.err"
          grep -qF 'docyard.lock: ${case.role} is out of date (${case.reason}' "$TMPDIR/${name}.err"
        '')
        stale)}
      touch $out
    '');

  # A site whose design is a file in a Git repository, built from its lock,
  # with the repository passed as docyard.sources: the design's extra.css
  # reaches the site.
  site-git-design =
    pkgs.runCommand "docyard-site-git-design" {
      site = docs {
        root = ./fixture-design;
        sources.design = ./fixture-root;
      };
    } ''
      grep -q docyard-fixture-root-marker "$site"/_docyard/*.css
      touch $out
    '';

  # A member built from its lock, with its root passed as docyard.sources
  # instead of fetched: the root's bar, design, and favicon reach the site.
  site-member =
    pkgs.runCommand "docyard-site-member" {
      site = docs {
        root = ./fixture-member;
        sources.family = ./fixture-root;
      };
    } ''
      grep -q 'FIXTURE-BAR' "$site/index.html"
      grep -q docyard-fixture-root-marker "$site"/_docyard/*.css
      cmp "$site/favicon.svg" ${./fixture-root/public/favicon.svg}
      touch $out
    '';

  site-settings = docs {
    root = bare;
    settings.site.title = "From Nix settings";
  };

  # Each refused configuration is refused, and a refusal of the lock's
  # Docyard version tells a member to move the version in its root.
  site-refusals = let
    siteFix = (projectOf {root = ./fixture;}).versionFix "with that release";
    memberFix = (projectOf {root = ./fixture-member;}).versionFix "with that release";
  in
    lib.throwIf (accepted != [])
    "docyard: the module accepted configurations it must refuse: ${toString accepted}"
    (lib.throwIf (siteFix != "run docyard update docyard with that release")
      "docyard: the version refusal of a site says: ${siteFix}"
      (lib.throwIf (memberFix != "run docyard update docyard with that release in the family root, push it, and run docyard update family")
        "docyard: the version refusal of a member says: ${memberFix}"
        (pkgs.runCommand "docyard-refusals" {} "touch $out")));
}
