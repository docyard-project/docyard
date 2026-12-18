import { addServerHandler, createResolver, defineNuxtModule } from "@nuxt/kit";
import { markdownSettings } from "../nitro/markdown/settings";

// Serves each page as Markdown at its address plus ".md" (see
// runtime/server/markdown/middleware.ts). The middleware runs in every
// render mode: during prerendering it writes the Markdown files a static
// host serves, and a server answers the pages it did not prerender.
export default defineNuxtModule({
  meta: { name: "docyard-markdown" },
  setup(_options, nuxt) {
    const { resolve } = createResolver(import.meta.url);
    // The settings come from the environment `docyard` sets; runtime code
    // reads them from the public runtime config.
    nuxt.options.runtimeConfig.public.docyardMarkdown = markdownSettings(
      process.env,
    );
    addServerHandler({
      middleware: true,
      handler: resolve("./runtime/server/markdown/middleware"),
    });
  },
});
