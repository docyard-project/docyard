# The flake-parts module. A project is described by its docyard.toml, or by
# `docyard.settings`, from which that file is written: one or the other, so
# there is a single source of truth and the site builds the same without Nix.
{
  inputs,
  withSystem,
}: {
  flake-parts-lib,
  lib,
  ...
}: {
  options.perSystem = flake-parts-lib.mkPerSystemOption ({
    config,
    pkgs,
    system,
    ...
  }: let
    cfg = config.docyard;
    toml = pkgs.formats.toml {};
    project = import ./project.nix {inherit lib pkgs cfg toml;};
    site = import ./site.nix {
      inherit lib pkgs cfg project;
      bun2nix = inputs.bun2nix.packages.${system}.default;
    };
  in {
    options.docyard = {
      enable = lib.mkEnableOption "a Docyard documentation site";

      root = lib.mkOption {
        type = lib.types.path;
        example = lib.literalExpression "./.";
        description = "The project directory: where docyard.toml lives and its paths start.";
      };

      settings = lib.mkOption {
        type = lib.types.nullOr toml.type;
        default = null;
        example = lib.literalExpression ''{site.title = "My Project";}'';
        description = ''
          The contents of docyard.toml, written by Nix. Use this or a
          docyard.toml file in `root`, not both. Every key is passed through;
          `docyard schema` lists them.
        '';
      };

      sources = lib.mkOption {
        type = lib.types.attrsOf lib.types.path;
        default = {};
        example = lib.literalExpression "{family = inputs.docs-root;}";
        description = ''
          Directories that replace the sources docyard.lock pins, by name
          (family, design), as `--source` does; for trying a member against
          a working copy of its root. Each is a path, such as ./root, or a
          flake input; a string is refused, since Nix does not copy it into
          the store. Only `packages.docs` reads it: the docs-dev, docs-check,
          and docs-deploy apps run in the checkout with the locked sources,
          and take `--source` on their command line instead.
        '';
      };

      package = lib.mkOption {
        type = lib.types.package;
        default = withSystem system ({config, ...}: config.packages.docyard);
        defaultText = lib.literalExpression "docyard.packages.\${system}.docyard";
        description = "The docyard command line.";
      };

      bun = lib.mkPackageOption pkgs "bun" {};
      nodejs = lib.mkPackageOption pkgs "nodejs_24" {};
      python = lib.mkPackageOption pkgs "python3" {};

      extraInputs = lib.mkOption {
        type = lib.types.listOf lib.types.package;
        default = [];
        description = ''
          Extra tools for building and serving, such as a nightly Rust
          toolchain with vendored crates for a Rust API.
        '';
      };
    };

    config = lib.mkIf cfg.enable {
      packages.docs = site.package;

      apps = {
        docs-dev = site.app "dev";
        docs-check = site.app "check";
        docs-deploy = site.app "deploy";
      };

      # `docyard` works in this shell, with settings or with a file.
      devShells.docyard = pkgs.mkShell {
        packages = site.tools;
        shellHook = project.environment;
      };
    };
  });
}
