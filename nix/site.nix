# The site as a derivation, built offline in the command line's three steps:
# export the application, install its locked dependencies, build. Extraction
# is its own derivation, so editing prose does not run the extractors again.
{
  lib,
  pkgs,
  cfg,
  project,
  bun2nix,
}: let
  flags = "--config ${project.configFile} --lock ${project.lockStore}";
  # The locked Git sources, which extract all refuses since it reads no tree.
  treeFlags = "${flags} ${project.sourceFlags}";

  apiFiles = pkgs.stdenv.mkDerivation {
    name = "docyard-api";
    src = project.apiSource;
    nativeBuildInputs = [cfg.package cfg.nodejs] ++ project.apiTools ++ cfg.extraInputs;
    dontConfigure = true;
    buildPhase = ''
      export HOME=$TMPDIR
      docyard extract all ${flags} --root "$PWD" --out "$out"
    '';
    installPhase = ''
      # No files means every extractor silently produced nothing.
      ls "$out"/*.docs.json > /dev/null
    '';
  };

  application = pkgs.runCommand "docyard-application" {nativeBuildInputs = [cfg.package];} ''
    docyard site export "$out" ${treeFlags} --root ${project.siteSource}
  '';

  package = assert project.hermetic;
    pkgs.stdenv.mkDerivation {
      name = "docs";
      src = application;
      nativeBuildInputs = [cfg.package cfg.bun cfg.nodejs bun2nix.hook] ++ cfg.extraInputs;
      bunDeps = bun2nix.fetchBunDeps {bunNix = ../templates/site/bun.nix;};
      # Bun runs the application's prepare script while installing.
      preConfigure = ''
        export HOME=$TMPDIR
        export DOCYARD_THEME_PATH="$PWD/theme"
      '';
      env.CI = "1";
      buildPhase = ''
        runHook preBuild
        cp -r ${project.siteSource} "$TMPDIR/project"
        chmod -R u+w "$TMPDIR/project"
        docyard build ${treeFlags} --root "$TMPDIR/project" --workspace "$PWD" \
          --no-install --no-hooks ${lib.optionalString project.hasApis "--api-dir ${apiFiles}"}
        runHook postBuild
      '';
      installPhase = ''
        runHook preInstall
        cp -r "$TMPDIR/project/${project.output}" "$out"
        runHook postInstall
      '';
    };

  tools =
    [cfg.package cfg.bun cfg.nodejs pkgs.git]
    ++ project.apiTools
    ++ cfg.extraInputs;

  # The commands that work in your checkout, with the network.
  app = command: {
    type = "app";
    program = lib.getExe (pkgs.writeShellApplication {
      name = "docs-${command}";
      runtimeInputs = tools;
      text = ''
        ${project.environment}
        exec docyard ${command} "$@"
      '';
    });
  };
in {
  inherit package tools app;
}
