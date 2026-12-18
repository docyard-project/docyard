import type { H3Event } from "h3";
import { queryCollection } from "@nuxt/content/nitro";
import { defineNitroPlugin } from "nitropack/runtime";
import apiPages from "#docyard/sitemap-api-pages.mjs";
import { pageEntries } from "../../../nitro/sitemap";

// Adds the pages a site that renders on request serves to its sitemap: the
// content pages, the blog and papers listings, and the API pages. Past site
// versions are left out by the sitemap's own exclude list.
export default defineNitroPlugin((nitroApp) => {
  // The sitemap module declares its hooks only while it is enabled, so the
  // hook name is cast.
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  (nitroApp.hooks.hook as (...args: any[]) => any)(
    "sitemap:input",
    async (ctx: { event?: H3Event; urls: unknown[] }) => {
      if (!ctx.event) return;
      let paths: string[] = [];
      try {
        const docs = await queryCollection(ctx.event, "content")
          .select("path")
          .all();
        paths = docs.map((doc) => doc.path);
      } catch (err) {
        console.error(
          "[docyard/sitemap] the content pages could not be read:",
          err,
        );
      }
      // A loop rather than a spread: a large site has more pages than a call
      // takes arguments.
      for (const entry of pageEntries(paths, apiPages)) ctx.urls.push(entry);
    },
  );
});
