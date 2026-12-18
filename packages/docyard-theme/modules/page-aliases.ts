import {
  addServerPlugin,
  addServerTemplate,
  createResolver,
  defineNuxtModule,
} from "@nuxt/kit";
import type { ResolvedPageAliases } from "../nitro/resolve";

// Lets a server answer a request for a prerendered page from the page's file
// (see runtime/server/page-aliases.ts). nuxt.config.ts passes the options of
// resolvePageAliases, or false where the server needs none.
export default defineNuxtModule<{ aliases: ResolvedPageAliases | false }>({
  meta: { name: "docyard-page-aliases" },
  defaults: { aliases: false },
  setup(options, nuxt) {
    const aliases = options.aliases;
    // The development server prerenders nothing.
    if (!aliases || nuxt.options.dev) return;
    const { resolve } = createResolver(import.meta.url);
    addServerTemplate({
      filename: "#docyard/page-aliases.mjs",
      getContents: () => `export default ${JSON.stringify(aliases)};\n`,
    });
    addServerPlugin(resolve("./runtime/server/page-aliases"));
  },
});
