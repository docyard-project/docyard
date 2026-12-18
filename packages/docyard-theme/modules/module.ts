import { join } from "node:path";
import {
  addPrerenderRoutes,
  addServerTemplate,
  addTemplate,
  createResolver,
  defineNuxtModule,
  extendPages,
} from "@nuxt/kit";
import { planApis, siteApiPages } from "../app/utils/apiFile";
import { readApiDir } from "./lib/apiDir";

export default defineNuxtModule({
  meta: {
    name: "docyard-api",
  },
  setup(_options, nuxt) {
    const { resolve } = createResolver(import.meta.url);

    // `docyard dev` and `docyard build` write the extracted APIs to
    // public/docyard/ before Nuxt runs (see readApiDir for the layouts).
    // Nitro serves them from there at /docyard/…, so no extra publicAssets
    // entry is needed.
    const read = readApiDir(join(nuxt.options.rootDir, "public/docyard"));
    const plan = planApis(read.files, read.versionLists);
    for (const warning of [...read.warnings, ...plan.warnings]) {
      console.warn(`[docyard/api] ${warning}`);
    }

    // Every page of every API, every version, and every past site version is
    // registered as a prerender route (the index and one route per item), so
    // nothing is reachable only by typing its URL. Under ssr the pages render
    // on demand from the public files, so prerendering is skipped. Static and
    // hybrid keep it prerendered.
    if (plan.routes.length && process.env.DOCYARD_RENDER_MODE !== "ssr") {
      addPrerenderRoutes(plan.routes);
    }

    // A versioned API's own path (`/api/<name>` and `/api/<name>/`) leads to
    // its latest version through the API page's middleware, in every render
    // mode; a static build prerenders it as a page that redirects, the base
    // path included. A Nitro route rule would not do: Nuxt's client-side
    // route-rule middleware reuses a rule's target as a router path, and the
    // router puts the base path before it a second time.

    // The API pages of past site versions use the same page component. One
    // route per API of each site version keeps hand-written pages in that
    // site version's `api` folder with the content pages.
    const sitePages = siteApiPages(plan.manifest.sites);
    if (sitePages.length) {
      const file = resolve("../app/pages/api/[...slug].vue");
      extendPages((pages) => {
        for (const page of sitePages) pages.push({ ...page, file });
      });
    }

    // What the theme knows of the APIs without reading their files: the
    // current site's APIs with their titles and versions, and each past
    // site version's APIs (see ApiManifest).
    addTemplate({
      filename: "docyard-api-manifest.mjs",
      getContents: () =>
        `export const manifest = ${JSON.stringify(plan.manifest)};\n`,
    });

    // The same manifest for server code, such as the Markdown middleware
    // (see modules/markdown.ts).
    addServerTemplate({
      filename: "#docyard/api-manifest.mjs",
      getContents: () => `export default ${JSON.stringify(plan.manifest)};\n`,
    });

    // The index addresses of the API versions, which the sitemap gives their
    // slash back (see modules/sitemap.ts).
    addServerTemplate({
      filename: "#docyard/sitemap-directories.mjs",
      getContents: () =>
        `export default ${JSON.stringify(plan.directories)};\n`,
    });

    // Every page of the current site's APIs, which the sitemap of a site that
    // renders on request lists (see modules/sitemap.ts).
    addServerTemplate({
      filename: "#docyard/sitemap-api-pages.mjs",
      getContents: () => `export default ${JSON.stringify(plan.pages)};\n`,
    });
  },
});
