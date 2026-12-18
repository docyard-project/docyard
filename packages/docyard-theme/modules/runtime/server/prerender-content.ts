import { appendResponseHeader, getRequestHeader, type H3Event } from "h3";
import { queryCollection } from "@nuxt/content/nitro";
import { defineNitroPlugin } from "nitropack/runtime";
import { contentHint, type RenderResponse } from "../../../nitro/prerenderHint";

// Hands the prerenderer the path of every content page, so a page nothing
// links to (one outside the navigation, say) is prerendered as well. The
// prerenderer reads the content database the build ships, on every target.
// The paths go with the first page the prerenderer requests, in the header it
// reads more routes from (see contentHint).
export default defineNitroPlugin((nitroApp) => {
  if (!import.meta.prerender) return;
  const hook = contentHint<H3Event>({
    read: async (event) =>
      (await queryCollection(event, "content").select("path").all()).map(
        (page) => page.path,
      ),
    prerenderHeader: (event) => getRequestHeader(event, "x-nitro-prerender"),
    // Nuxt names the page's payload in the same header, so it is added to.
    send: (event, value) =>
      appendResponseHeader(event, "x-nitro-prerender", value),
  });
  nitroApp.hooks.hook(
    "render:response",
    (response: RenderResponse, { event }: { event: H3Event }) =>
      hook(response, { event }),
  );
});
