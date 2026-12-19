import { demoVersions } from "./content.config";

// Always-on multi-version demo (see content.config.ts for the version list).
// versions.ts (packages/docyard-theme/modules/versions.ts) reads this env var
// into appConfig.docyard.versions, which drives AppVersionPicker/AppArchivedBanner.
process.env.DOCYARD_VERSIONS = JSON.stringify(
  demoVersions.map(({ slug, tag }) => ({ slug, tag })),
);

// Code token colors come from CSS variables instead of a fixed palette, so
// each design preset in the picker can recolor code at runtime.
process.env.DOCYARD_SYNTAX = "variables";

export default defineNuxtConfig({
  extends: ["@docyard/theme"],
  runtimeConfig: {
    public: { siteUrl: "http://localhost:3000" },
  },
});
