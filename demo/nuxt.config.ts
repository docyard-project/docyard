import { writeFileSync } from "node:fs";
import { join } from "node:path";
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

// The copy of the demo on GitHub Pages stays out of search results, so that
// searches find the documentation site instead. Its workflow sets
// DEMO_UNLISTED=1; every other build, the tested one included, is unchanged.
const unlisted = process.env.DEMO_UNLISTED === "1";

export default defineNuxtConfig({
  extends: ["@docyard/theme"],
  runtimeConfig: {
    public: { siteUrl: "http://localhost:3000" },
  },

  // The theme registers nuxt-llms unconditionally and always builds
  // /llms-full.txt, which exists only when the full file is configured. The
  // links in these files use the site's address (the deployed one in CI).
  llms: {
    domain: process.env.NUXT_PUBLIC_SITE_URL ?? "http://localhost:3000",
    title: "Docyard Demo",
    description:
      "Development site for the Docyard framework, exercising every authoring feature end to end.",
    full: {
      title: "Docyard Demo, full text",
      description: "The text of every page of the Docyard demo site.",
    },
  },

  ...(unlisted && {
    // Every page asks search engines not to index it or follow its links.
    app: {
      head: { meta: [{ name: "robots", content: "noindex, nofollow" }] },
    },
    // The theme adds the llms files to the routes to prerender; skipping
    // them leaves them out of the output.
    nitro: {
      prerender: { ignore: ["/llms.txt", "/llms-full.txt"] },
    },
    hooks: {
      // Crawlers read robots.txt only at the root of a host. Under GitHub
      // Pages that is the documentation site, whose own robots.txt excludes
      // the demo; this one covers a copy served at the root of a host.
      "nitro:build:public-assets"(nitro) {
        writeFileSync(
          join(nitro.options.output.publicDir, "robots.txt"),
          "User-agent: *\nDisallow: /\n",
        );
      },
    },
  }),
});
