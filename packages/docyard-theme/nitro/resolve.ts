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

/**
 * The route rules of the site: the base rules of the render mode (hybrid
 * force-prerenders everything the crawler reaches) and the project's own
 * (`render.route_rules`). A pattern in both gets the options of both, the
 * project's value winning on a shared option, so a rule for "/**" that sets
 * headers keeps the base rule's prerendering.
 */
export function resolveRouteRules(
  mode: RenderMode,
  extra: Record<string, Record<string, unknown>> = {},
): Record<string, Record<string, unknown>> {
  const base: Record<string, Record<string, unknown>> = mode === "hybrid"
    ? { "/**": { prerender: true } }
    : {};
  const rules = { ...base };
  for (const [pattern, rule] of Object.entries(extra)) {
    rules[pattern] = { ...base[pattern], ...rule };
  }
  return rules;
}

export interface ResolvedOgImage {
  /** Whether pages name a social image at all. */
  enabled: boolean;
  /** Render images only while prerendering, and ship no renderer. */
  zeroRuntime: boolean;
  /** The Satori and resvg builds the server renders with. */
  compatibility: {
    runtime: { satori: "node" | "wasm"; resvg: "node" | "wasm" };
  };
  /** Where the server keeps the images it rendered. */
  runtimeCacheStorage?: { driver: "lru-cache"; maxSize: number };
}

// The images a server renders stay in memory, the least recently used
// dropped first once they take this many bytes (about 600 cards). The
// module's default storage drops an expired image only when it is asked for
// again, so it grows with every page requested.
const IMAGE_CACHE = { driver: "lru-cache", maxSize: 16 * 1024 * 1024 } as const;

/**
 * How nuxt-og-image renders the social image a page names. `ogImages` is
 * render.og_images, which asks a Cloudflare server to render images.
 */
export function resolveOgImage(
  mode: RenderMode,
  target: RenderTarget,
  ogImages: boolean,
): ResolvedOgImage {
  const native = { satori: "node", resvg: "node" } as const;
  if (mode === "static") {
    // Every page is prerendered, and its image with it.
    return {
      enabled: true,
      zeroRuntime: true,
      compatibility: { runtime: native },
    };
  }
  if (target === "node") {
    // The server renders the image of a page it renders on request, on the
    // first request for it, and caches it; a page prerendered with its image
    // and served from its file keeps that image.
    return {
      enabled: true,
      zeroRuntime: false,
      compatibility: { runtime: native },
      runtimeCacheStorage: IMAGE_CACHE,
    };
  }
  if (!ogImages) {
    // Rendering an image takes more CPU time than the Workers Free plan
    // allows a request, so pages name none unless the project asks.
    return {
      enabled: false,
      zeroRuntime: true,
      compatibility: { runtime: native },
    };
  }
  // Cloudflare loads no native add-on, so it renders with the WebAssembly
  // builds.
  return {
    enabled: true,
    zeroRuntime: false,
    compatibility: { runtime: { satori: "wasm", resvg: "wasm" } },
    runtimeCacheStorage: IMAGE_CACHE,
  };
}

export interface ResolvedPageAliases {
  /** Also register each address in the escaped forms a request carries. */
  encoded: boolean;
  /** Register every file and page below the base path as well. */
  withBase: boolean;
}

/**
 * Whether the server registers each prerendered page in Nitro's public asset
 * manifest at its address (see pageAliases), so the page is answered from its
 * file. The prerenderer writes `<path>.html`, while Nitro looks a request up
 * only at `<path>` and `<path>/index.html` (its static handler on Node), or
 * at the request's path itself (the Cloudflare Pages function, which hands
 * such a request to the static assets).
 */
export function resolvePageAliases(
  mode: RenderMode,
  target: RenderTarget,
): ResolvedPageAliases | null {
  // A static build has no server.
  if (mode === "static") return null;
  // Nitro's static handler decodes the request's path, which h3 gives it
  // without the base path, before it looks it up.
  if (target === "node") return { encoded: false, withBase: false };
  // Pages sends a request to the function unless _routes.json excludes its
  // path, and that list holds at most 100 entries, so most pages of a larger
  // site reach the function, which looks up the path as the request spells
  // it, base path included (the files sit below it, while the manifest
  // leaves it out).
  if (target === "cloudflare-pages") return { encoded: true, withBase: true };
  // Workers answer a request from the static assets before the server runs,
  // so a request that reaches the server has no file.
  return null;
}

/**
 * Whether the build prerenders every content page, linked or not, by handing
 * the prerenderer each path of the content collection (see
 * modules/prerender-content.ts). `contentRuntime` is render.content_runtime.
 * The crawler reaches only the pages something links to, and a page outside
 * the navigation may have no link at all.
 */
export function resolveContentPrerender(
  mode: RenderMode,
  target: RenderTarget,
  contentRuntime: string,
): boolean {
  // A static build has no server, so the site holds only the pages it
  // prerendered.
  if (mode === "static") return true;
  // On Cloudflare a server queries content only from D1: @nuxt/content
  // switches its database to D1 there, and Workers run no native SQLite. A
  // hybrid site without D1 therefore serves exactly the content pages it
  // prerendered, so it prerenders all of them. A Node server reads the
  // database it ships and renders the others on request, and ssr on
  // Cloudflare requires D1.
  return mode === "hybrid" && target !== "node" && contentRuntime !== "d1";
}
