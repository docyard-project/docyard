import { existsSync, mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import {
  addServerPlugin,
  addServerTemplate,
  createResolver,
  defineNuxtModule,
} from "@nuxt/kit";
import {
  pageRoutes,
  robotsTxt,
  servesOnRequest,
  sitemapOptions,
} from "../nitro/sitemap";

// What the theme adds to the sitemap of @nuxtjs/sitemap: the trailing slash
// of directory index addresses, the pages a site that renders on request
// serves, and a robots.txt that names the sitemap.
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

    // A crawler reads robots.txt only at the root of a host, so a site below
    // a path gets none. A project's own public/robots.txt, copied before this
    // hook runs, stays as it is.
    const origin = process.env.NUXT_PUBLIC_SITE_URL;
    if (nuxt.options.app.baseURL === "/" && origin) {
      nuxt.hook("nitro:build:public-assets", (nitro) => {
        const publicDir = nitro.options.output.publicDir;
        const file = join(publicDir, "robots.txt");
        if (existsSync(file)) return;
        mkdirSync(publicDir, { recursive: true });
        writeFileSync(file, robotsTxt(origin));
      });
    }
  },
});
