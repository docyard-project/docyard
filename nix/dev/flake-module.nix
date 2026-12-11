# The development environment and Docyard's own checks. Evaluated only for
# `checks`, `devShells`, and `formatter`, with the inputs of ./flake.nix.
{inputs, ...}: {
  imports = [
    inputs.git-hooks.flakeModule
    inputs.treefmt.flakeModule
  ];

  perSystem = {
    config,
    pkgs,
    system,
    ...
  }: {
    # The module, used the way a project uses it.
    checks = import ../checks.nix {
      inherit inputs pkgs system;
      module = inputs.self.flakeModules.default;
    };

    devShells = {
      default = let
        playwright-browsers =
          (builtins.fromJSON (builtins.readFile "${pkgs.playwright-driver}/browsers.json")).browsers;
        playwright-chromium-rev =
          (builtins.head (builtins.filter (x: x.name == "chromium") playwright-browsers)).revision;
        playwright-chromium-bin = "${pkgs.playwright-driver.browsers}/chromium-${playwright-chromium-rev}/chrome-linux64/chrome";
      in
        pkgs.mkShell {
          packages =
            [
              # Go toolchain
              pkgs.go
              pkgs.gotools
              pkgs.golangci-lint
              # Node toolchain
              pkgs.nodejs_24
              pkgs.bun
              # bun2nix is available via `bunx bun2nix` (npm devDep in package.json)
              # which runs automatically on `bun install` via the postinstall hook.
              # Python toolchain — griffe for Python API extraction
              (pkgs.python3.withPackages (ps: [ps.griffe]))
              # TypeScript compiler — for TypeScript API extraction
              pkgs.typescript
              # rustup, for the nightly toolchain the demo's Rust fixture pins
              pkgs.rustup
              # Nix LSP + formatter runner
              pkgs.nil
              config.treefmt.build.wrapper
              # prek available for direct invocation
              pkgs.prek
              # Chrome, for the demo's dependency-free hydration smoke test
              pkgs.playwright-driver.browsers
            ]
            ++ config.pre-commit.settings.enabledPackages;
          env = {
            CHROME_BIN = playwright-chromium-bin;
          };
          # The Go module embeds the theme and site template; generate
          # them once so `go vet`, `go test` and `go build` work.
          shellHook =
            config.pre-commit.installationScript
            + ''
              if [ -d packages/docyard ] && [ ! -f packages/docyard/internal/site/assets.tar.gz ]; then
                (cd packages/docyard && go generate ./internal/site)
              fi
            '';
        };
    };

    treefmt = {
      programs = {
        actionlint.enable = true;
        gofmt.enable = true;
        alejandra.enable = true;
        prettier.enable = true;
        shellcheck.enable = true;
      };
      settings.global.excludes = [
        "bun.lock"
        "**/bun.lock"
        "bun.nix"
        "**/bun.nix"
        "*.lock"
        # The demo's pages and API fixtures: MDC blocks and line numbers must
        # stay exactly as written.
        "demo/content/**"
        "demo/content-v1/**"
        "demo/fixtures/**"
        "*.markdoc.md"
        "*.quarto.md"
        "templates/*/docs/**"
        # Test inputs and golden files are compared byte for byte or by line
        # number, so the formatter must not rewrite them.
        "**/testdata/**"
      ];
    };
    pre-commit.settings = {
      package = pkgs.prek;
      hooks = {
        treefmt.enable = true;
        govet.enable = true;
        eslint = {
          enable = true;
          # `nuxi prepare` regenerates the tracked theme .nuxt/tsconfig.json;
          # restore it afterwards so the hook never reports the tree modified.
          entry = "bash -c '(cd packages/docyard-theme && bunx nuxi prepare --silent) && bun --filter=@docyard/theme run lint; s=$?; git checkout -- packages/docyard-theme/.nuxt/ 2>/dev/null || true; exit $s'";
          pass_filenames = false;
          files = "^packages/docyard-theme/.*\\.(vue|ts|js|mjs)$";
        };
      };
    };
  };
}
