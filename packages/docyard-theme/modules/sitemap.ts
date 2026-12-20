import { existsSync, mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import {
  addServerPlugin,
  addServerTemplate,
  createResolver,
  defineNuxtModule,
} from "@nuxt/kit";
import {
  familySitemaps,
  pageRoutes,
  robotsTxt,
  servesOnRequest,
  sitemapIndexXml,
  sitemapOptions,
} from "../nitro/sitemap";

// What the theme adds to the sitemap of @nuxtjs/sitemap: the trailing slash
// of directory index addresses, the pages a site that renders on request
// serves, a robots.txt that names the sitemap, and on a family root the
// sitemap index of the family.
export default defineNuxtModule({
  meta: { name: "docyard-sitemap" },
  setup(_options, nuxt) {
    if (!sitemapOptions(process.env).enabled) return;
    const { resolve } = createResolver(import.meta.url);

    addServerPlugin(resolve("./runtime/server/sitemap-slashes"));

    // A site that renders on request serves more than it prerenders: every
    // content and API page, which the sitemap lists as well.
    if (servesOnRequest(process.env)) {
      addServerPlugin(resolve("./runtime/server/sitemap-pages"));
      // The app's page routes that a static build prerenders, such as the
      // blog and papers listings of a site without posts or papers.
      let routes: string[] = [];
      nuxt.hook("pages:resolved", (pages) => {
        routes = pageRoutes(pages);
      });
      addServerTemplate({
        filename: "#docyard/sitemap-app-routes.mjs",
        getContents: () => `export default ${JSON.stringify(routes)};\n`,
      });
    }

    // The index of a family root is a file of the site, written at any base
    // path like its sitemap.xml.
    const sitemaps = familySitemaps(process.env);
    // A crawler reads robots.txt only at the root of a host, so a site below
    // a path gets none. A project's own public/robots.txt, copied before this
    // hook runs, stays as it is. A family root's names the index.
    const origin = process.env.NUXT_PUBLIC_SITE_URL;
    const robots = nuxt.options.app.baseURL === "/" && origin ? origin : "";
    if (sitemaps.length === 0 && !robots) return;
    nuxt.hook("nitro:build:public-assets", (nitro) => {
      const publicDir = nitro.options.output.publicDir;
      mkdirSync(publicDir, { recursive: true });
      if (sitemaps.length > 0) {
        writeFileSync(
          join(publicDir, "sitemap_index.xml"),
          sitemapIndexXml(sitemaps),
        );
      }
      const file = join(publicDir, "robots.txt");
      if (robots && !existsSync(file)) {
        writeFileSync(
          file,
          robotsTxt(
            robots,
            sitemaps.length > 0 ? "/sitemap_index.xml" : undefined,
          ),
        );
      }
    });
  },
});
