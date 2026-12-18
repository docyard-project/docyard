import type { H3Event } from "h3";
import { queryCollection } from "@nuxt/content/nitro";
import { defineNitroPlugin } from "nitropack/runtime";
import apiPages from "#docyard/sitemap-api-pages.mjs";
import appRoutes from "#docyard/sitemap-app-routes.mjs";
import { pageEntries, type ContentPage } from "../../../nitro/sitemap";

// Adds the pages a site that renders on request serves to its sitemap: the
// content pages but the unlisted ones, the API pages, and the app's page
// routes that a static build prerenders (the blog and papers listings). Past site versions are left out by the sitemap's own exclude
// list.
export default defineNitroPlugin((nitroApp) => {
  // The sitemap module declares its hooks only while it is enabled, so the
  // hook name is cast.
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  (nitroApp.hooks.hook as (...args: any[]) => any)(
    "sitemap:input",
    async (ctx: { event?: H3Event; urls: unknown[] }) => {
      if (!ctx.event) return;
      let docs: ContentPage[];
      try {
        // Front matter outside the collection's schema, `unlisted` among it,
        // is kept in meta.
        docs = await queryCollection(ctx.event, "content")
          .select("path", "meta")
          .all();
      } catch (err) {
        // The request fails, and the sitemap module caches only a sitemap it
        // built, so the next request tries again rather than one without
        // the content pages being kept for the cache's lifetime.
        console.error(
          "[docyard/sitemap] the content pages could not be read:",
          err,
        );
        throw err;
      }
      // A loop rather than a spread: a large site has more pages than a call
      // takes arguments.
      for (const entry of pageEntries(docs, apiPages, appRoutes)) {
        ctx.urls.push(entry);
      }
    },
  );
});
