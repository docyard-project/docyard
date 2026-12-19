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
    # docyard.lock pins a Git API source at a commit, as it pins a registry
    # release; the sandbox fetches neither.
    remote-git-source = {
      root = bare;
      settings.api = [
        {
          language = "python";
          src = "git+https://example.invalid/lib@${lib.fixedWidthString 40 "2" ""}";
        }
      ];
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

  # The Git sources the member's lock pins, as builtins.fetchGit takes them.
  lock-fetch-args = let
    project = import ./project.nix {
      inherit lib pkgs;
      cfg = {
        root = ./fixture-member;
        settings = null;
        sources = {};
      };
      toml = pkgs.formats.toml {};
    };
    want = {
      family = {
        url = "https://example.invalid/fixture-root";
        rev = "1111111111111111111111111111111111111111";
        ref = "refs/heads/main";
        shallow = true;
      };
    };
  in
    lib.throwIf (project.fetchArgs != want)
    "docyard: fetchArgs of nix/fixture-member is ${builtins.toJSON project.fetchArgs}, not ${builtins.toJSON want}"
    (pkgs.runCommand "docyard-lock-fetch-args" {} "touch $out");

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

  site-refusals =
    lib.throwIf (accepted != [])
    "docyard: the module accepted configurations it must refuse: ${toString accepted}"
    (pkgs.runCommand "docyard-refusals" {} "touch $out");
}
