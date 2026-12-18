import { addServerPlugin, createResolver, defineNuxtModule } from "@nuxt/kit";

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
  },
});
