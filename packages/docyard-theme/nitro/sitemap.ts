type Env = Record<string, string | undefined>;

export interface SitemapOptions {
  enabled: boolean;
  zeroRuntime: boolean;
  // The module types this field as `true | AppSourceContext[]`, and the
  // typecheck covers nuxt.config.ts, so a plain string[] does not compile.
  excludeAppSources: (
    | "nuxt:pages"
    | "nuxt:route-rules"
    | "@nuxt/content@v3:urls"
  )[];
  exclude: string[];
  discoverImages: false;
  discoverVideos: false;
  xsl: false;
  credits: false;
}

// The mode and target are read the way nuxt.config.ts reads them: an unknown
// mode is static and an unknown target is node.
function renderMode(env: Env): "static" | "hybrid" | "ssr" {
  const mode = env.DOCYARD_RENDER_MODE;
  return mode === "hybrid" || mode === "ssr" ? mode : "static";
}

function renderTarget(
  env: Env,
): "node" | "cloudflare-pages" | "cloudflare-workers" {
  const target = env.DOCYARD_RENDER_TARGET;
  return target === "cloudflare-pages" || target === "cloudflare-workers"
    ? target
    : "node";
}

// Whether the site renders pages on request (hybrid or ssr), so its sitemap
// lists the content and API pages as well as the prerendered routes.
export function servesOnRequest(env: Env): boolean {
  return renderMode(env) !== "static";
}

// Past site versions live under /<slug>; the current version's sitemap does
// not list them. Malformed input adds nothing.
function versionSlugs(raw: string | undefined): string[] {
  if (!raw) return [];
  let parsed: unknown;
  try {
    parsed = JSON.parse(raw);
  } catch {
    return [];
  }
  if (!Array.isArray(parsed)) return [];
  const slugs: string[] = [];
  for (const entry of parsed) {
    const slug = (entry as { slug?: unknown } | null)?.slug;
    if (typeof slug === "string" && slug.length > 0) slugs.push(slug);
  }
  return slugs;
}

export function sitemapOptions(env: Env): SitemapOptions {
  const mode = renderMode(env);
  const cloudflare = renderTarget(env) !== "node";
  return {
    enabled: env.DOCYARD_SITEMAP === "1" && env.DOCYARD_UNLISTED !== "1",
    // Static sites prerender the sitemap. A hybrid site on Cloudflare, and any
    // ssr site, builds it on request.
    zeroRuntime: !(mode === "ssr" || (mode === "hybrid" && cloudflare)),
    // Only the prerender source is used, so the sitemap lists the pages the build
    // actually renders.
    excludeAppSources: [
      "nuxt:pages",
      "nuxt:route-rules",
      "@nuxt/content@v3:urls",
    ],
    // The module keeps its own default `/_**`: Nuxt merges module options over
    // the defaults with defu, which concatenates arrays.
    exclude: versionSlugs(env.DOCYARD_VERSIONS).flatMap((slug) => [
      `/${slug}`,
      `/${slug}/**`,
    ]),
    discoverImages: false,
    discoverVideos: false,
    xsl: false,
    credits: false,
  };
}
