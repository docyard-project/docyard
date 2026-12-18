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

  site-settings = docs {
    root = bare;
    settings.site.title = "From Nix settings";
  };

  site-refusals =
    lib.throwIf (accepted != [])
    "docyard: the module accepted configurations it must refuse: ${toString accepted}"
    (pkgs.runCommand "docyard-refusals" {} "touch $out");
}
