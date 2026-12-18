import { appendResponseHeader } from "h3";
import { queryCollection } from "@nuxt/content/nitro";
import { defineNitroPlugin } from "nitropack/runtime";
import {
  carriesLinks,
  prerenderHint,
  type RenderResponse,
} from "../../../nitro/prerenderHint";

// Hands the prerenderer the path of every content page, so a page nothing
// links to (one outside the navigation, say) is prerendered as well. The
// prerenderer reads the content database the build ships, on every target.
// The paths go with the first page the prerenderer renders, in the header it
// reads more routes from (see prerenderHint).
export default defineNitroPlugin((nitroApp) => {
  if (!import.meta.prerender) return;
  let named = false;
  nitroApp.hooks.hook(
    "render:response",
    async (response: RenderResponse, { event }) => {
      if (named || !carriesLinks(response)) return;
      named = true;
      let pages: { path: string }[];
      try {
        pages = await queryCollection(event, "content").select("path").all();
      } catch (err) {
        console.error(
          "[docyard] the content pages could not be read, so only those the crawler reaches are prerendered:",
          err,
        );
        return;
      }
      const header = prerenderHint(pages.map((page) => page.path));
      // Nuxt names the page's payload in the same header, so it is added to.
      if (header) appendResponseHeader(event, "x-nitro-prerender", header);
    },
  );
});
