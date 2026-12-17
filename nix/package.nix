# The docyard command line, built from source. The theme, the site template,
# and the design specimens are packed into the binary by `go generate` before
# the build.
{
  lib,
  buildGoModule,
  rev,
}: let
  # The release the source is, which `docyard --version` reports and the
  # workflows `docyard init` writes pin.
  release = (lib.importJSON ../packages/docyard-npm/package.json).version;
in
  buildGoModule {
    pname = "docyard";
    version = "${release}-${rev}";
    # Only what the command is built from, so that editing documentation does
    # not rebuild it.
    src = lib.fileset.toSource {
      root = ../.;
      fileset = lib.fileset.unions [
        ../packages/docyard
        ../packages/docyard-theme
        ../packages/docyard-npm/package.json
        ../templates/site
        ../templates/specimen
        # The sample specimen without the package its API file comes from.
        ../templates/sample/docyard.toml
        ../templates/sample/content
        ../templates/sample/api
        # The demo pages the design specimens show.
        ../demo/content
        ../demo/public/image.svg
        ../demo/public/references.bib
      ];
    };
    modRoot = "packages/docyard";
    subPackages = ["cmd/docyard"];
    vendorHash = "sha256-sMpJAnT/onLCmXIHsW+istfFaVTuvKJVmj2IUYMDtGI=";

    preBuild = ''
      go generate ./internal/site
    '';
    # The module download needs no generated files.
    overrideModAttrs = _: {preBuild = null;};

    ldflags = ["-s" "-w" "-X github.com/docyard-project/docyard/packages/docyard/internal/version.Version=${release}"];
    env.CGO_ENABLED = "0";
    # The tests run in CI's Go job, with the language toolchains they need.
    doCheck = false;

    meta = {
      description = "Documentation sites and API references";
      homepage = "https://docyard-project.github.io";
      license = lib.licenses.asl20;
      mainProgram = "docyard";
    };
  }
