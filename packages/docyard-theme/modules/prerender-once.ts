import { defineNuxtModule } from "@nuxt/kit";
import { repeatedRoutes } from "../nitro/baseRoutes";

// Below a base path, keeps the prerenderer from rendering each page a second
// time for the links that lead to it (see nitro/baseRoutes.ts).
export default defineNuxtModule({
  meta: { name: "docyard-prerender-once" },
  setup(_options, nuxt) {
    // The development server prerenders nothing.
    if (nuxt.options.dev) return;
    nuxt.hook("nitro:init", (nitro) => {
      // The prerenderer adds the links it finds to this same set.
      let routes: ReadonlySet<string> = new Set();
      nitro.hooks.hook("prerender:routes", (set: Set<string>) => {
        routes = set;
      });
      nitro.options.prerender.ignore.push(
        repeatedRoutes(nitro.options.baseURL, () => routes),
      );
    });
  },
});
