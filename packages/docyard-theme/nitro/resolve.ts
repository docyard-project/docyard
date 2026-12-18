export type RenderMode = "static" | "hybrid" | "ssr";
export type RenderTarget = "node" | "cloudflare-pages" | "cloudflare-workers";

export interface ResolvedRender {
  /** Nitro preset (built-in names; never bare-imported). */
  preset: string;
  /** App-level ssr flag. Stays true in every mode (static = SSG = ssr at prerender). */
  ssr: boolean;
  /** Crawl every link during prerender (static + hybrid). */
  prerenderCrawl: boolean;
  /** Seed routes for the prerender crawler. Nuxt only adds "/" automatically
   *  for the "static" Nitro preset; hybrid mode must seed it explicitly so the
   *  crawler has an HTML entry point to reach all content pages. */
  prerenderRoutes: string[];
}

const PRESET_BY_TARGET: Record<RenderTarget, string> = {
  node: "node-server",
  "cloudflare-pages": "cloudflare-pages",
  "cloudflare-workers": "cloudflare-module",
};

export function resolveRender(
  mode: RenderMode,
  target: RenderTarget,
): ResolvedRender {
  if (mode === "static") {
    // Static = full prerender: Nitro's "static" preset crawls and freezes every route.
    // Nuxt seeds "/" automatically for the static preset, so no explicit routes needed.
    return {
      preset: "static",
      ssr: true,
      prerenderCrawl: true,
      prerenderRoutes: [],
    };
  }
  return {
    preset: PRESET_BY_TARGET[target],
    ssr: true,
    prerenderCrawl: mode === "hybrid",
    // Hybrid mode uses a non-static Nitro preset, so Nuxt does NOT seed "/" for
    // the crawler (it guards the push on `nitro.options.static`). Without a seed
    // the crawler only finds the txt/non-HTML routes emitted by nuxt-llms and
    // @nuxt/content, never visits any content pages, and pagefind has no HTML to
    // index. Seeding "/" here gives the crawler the same entry point it gets in
    // static mode, letting it reach all prerender-tagged pages via crawlLinks.
    prerenderRoutes: mode === "hybrid" ? ["/"] : [],
  };
}

/** Base route rules: hybrid force-prerenders everything the crawler reaches. */
export function resolveRouteRules(
  mode: RenderMode,
): Record<string, { prerender: true }> {
  return mode === "hybrid" ? { "/**": { prerender: true } } : {};
}

export interface ResolvedOgImage {
  /** Whether pages name a social image at all. */
  enabled: boolean;
  /** Render images only while prerendering, and ship no renderer. */
  zeroRuntime: boolean;
  compatibility: { runtime: { satori: "node"; resvg: "node" } };
}

/** How nuxt-og-image renders the social image a page names. */
export function resolveOgImage(
  mode: RenderMode,
  target: RenderTarget,
): ResolvedOgImage {
  // Satori and the native resvg binding, on the Node server and while
  // prerendering.
  const compatibility = {
    runtime: { satori: "node", resvg: "node" },
  } as const;
  if (mode === "static") {
    // Every page is prerendered, and its image with it.
    return { enabled: true, zeroRuntime: true, compatibility };
  }
  if (target === "node") {
    // The server renders the image of a page it renders on request, on the
    // first request for it, and caches it; a prerendered page keeps the image
    // rendered with it.
    return { enabled: true, zeroRuntime: false, compatibility };
  }
  // On Cloudflare, @nuxt/content compiles its D1 adapter into the bundle, so
  // content routes answer 500 while prerendering locally without a D1
  // binding.
  return { enabled: false, zeroRuntime: true, compatibility };
}
