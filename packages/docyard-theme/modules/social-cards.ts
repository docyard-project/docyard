import { existsSync } from "node:fs";
import { join } from "node:path";
import { addServerPlugin, createResolver, defineNuxtModule } from "@nuxt/kit";
import {
  missingCards,
  missingCardsMessage,
  raiseCardTimeoutWhilePrerendering,
  socialImageUrls,
  withoutBase,
} from "../nitro/socialCards";

/** What the theme reads of a route Nitro's prerenderer generated. */
interface PrerenderRoute {
  route: string;
  fileName?: string;
  contents?: string;
  error?: { statusCode?: number; message?: string };
  skip?: boolean;
}

// Makes sure no prerendered page names a social card (its `og:image`) that
// the build did not write. The prerenderer renders cards one at a time (see
// runtime/server/social-cards.ts) and gives each 15 minutes rather than
// nuxt-og-image's 15 seconds (see PRERENDER_CARD_TIMEOUT), and a build in
// which a card still fails stops with an error that names each page and why
// its card is missing, rather than publishing pages whose shared links show
// no card.
export default defineNuxtModule({
  meta: { name: "docyard-social-cards" },
  setup(_options, nuxt) {
    // The development server prerenders nothing.
    if (nuxt.options.dev) return;
    const { resolve } = createResolver(import.meta.url);
    addServerPlugin(resolve("./runtime/server/social-cards"));

    // nitro:init and the prerender hooks are Nitro hooks Nuxt forwards; their
    // types are omitted from NuxtHooks.
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    (nuxt.hook as (...args: any[]) => any)("nitro:init", (nitro: any) => {
      raiseCardTimeoutWhilePrerendering(nitro.hooks);
      const pages = new Map<string, string[]>();
      const causes = new Map<string, string>();
      nitro.hooks.hook("prerender:route", (route: PrerenderRoute) => {
        const file = route.fileName;
        if (!file) return;
        if (route.error || route.skip) {
          causes.set(
            withoutBase(route.route, nitro.options.baseURL),
            route.error
              ? route.error.message || `status ${route.error.statusCode}`
              : "the prerenderer skipped it",
          );
          return;
        }
        if (!file.endsWith(".html")) return;
        const images = socialImageUrls(route.contents ?? "");
        // A page the prerenderer reaches both with and without the base
        // path is one page.
        if (images.length) {
          pages.set(withoutBase(route.route, nitro.options.baseURL), images);
        }
      });
      nitro.hooks.hook("prerender:done", () => {
        const publicDir: string = nitro.options.output.publicDir;
        const missing = missingCards(
          pages,
          // The command sets NUXT_PUBLIC_SITE_URL to the origin of a site
          // that has site.url; a page names an image on another host by an
          // address with another origin.
          {
            origin: process.env.NUXT_PUBLIC_SITE_URL || undefined,
            baseURL: nitro.options.baseURL,
          },
          (file) => existsSync(join(publicDir, file)),
          causes,
        );
        if (missing.length) throw new Error(missingCardsMessage(missing));
      });
    });
  },
});
