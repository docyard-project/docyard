import { addServerPlugin, createResolver, defineNuxtModule } from "@nuxt/kit";
import {
  CONTENT_UNREADABLE,
  contentUnreadable,
  type PrerenderedRoute,
} from "../nitro/prerenderHint";

// Prerenders every content page, linked or not (see
// runtime/server/prerender-content.ts). nuxt.config.ts passes the result of
// resolveContentPrerender.
export default defineNuxtModule<{ enabled: boolean }>({
  meta: { name: "docyard-prerender-content" },
  defaults: { enabled: false },
  setup(options, nuxt) {
    // The development server prerenders nothing.
    if (!options.enabled || nuxt.options.dev) return;
    const { resolve } = createResolver(import.meta.url);
    addServerPlugin(resolve("./runtime/server/prerender-content"));
    // The prerenderer goes on past a failed page (failOnError is off), so a
    // failed content query is turned into a failed build here.
    nuxt.hook("nitro:init", (nitro) => {
      nitro.hooks.hook(
        "prerender:done",
        ({ failedRoutes }: { failedRoutes: PrerenderedRoute[] }) => {
          if (contentUnreadable(failedRoutes)) {
            throw new Error(
              `[docyard] ${CONTENT_UNREADABLE}, so the pages nothing links to were not prerendered; the error is logged above.`,
            );
          }
        },
      );
    });
  },
});
