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
    // A `docyard design preview` build (DOCYARD_UNLISTED) has no sitemap.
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

// The robots.txt of a site at the root of its host: everything allowed, the
// sitemap named.
export function robotsTxt(origin: string): string {
  const sitemap = new URL("/sitemap.xml", origin).href;
  return `User-agent: *\nAllow: /\n\nSitemap: ${sitemap}\n`;
}

// The sitemap module writes every address without a trailing slash, while a
// static build serves a directory index (the home page below a path, an API
// version's index) at the address with one. This gives those addresses their
// slash back: the home page (the base path) and each path in `directories`,
// which are relative to the base path and end in "/".
export function withDirectorySlashes(
  xml: string,
  baseURL: string,
  directories: readonly string[],
): string {
  const base = baseURL.replace(/\/+$/, "");
  const addresses = [
    base,
    ...directories.map((dir) => `${base}/${dir.replace(/^\/+/, "")}`),
  ]
    .map((path) => path.replace(/\/+$/, ""))
    // At the root the home page is the origin itself, which needs no change.
    .filter((path) => path !== "")
    // The module percent-encodes a non-ASCII character of a <loc>.
    .map((path) => path.replace(/[^\p{ASCII}]+/gu, encodeURIComponent));
  let out = xml;
  for (const address of addresses) {
    const pattern = new RegExp(
      `<loc>(https?://[^/<]+)${escapeRegExp(address)}</loc>`,
      "g",
    );
    out = out.replace(pattern, (_, origin: string) => {
      return `<loc>${origin}${address}/</loc>`;
    });
  }
  return out;
}

// Nitro's crawler prerenders the home page below a path twice: at "/" and
// at the base-prefixed link the pages carry ("/docs/"). The sitemap module
// takes each prerendered route as an entry, drops its trailing slash, and
// then strips the base only when the path starts with the base and its
// slash, so "/docs/" came out as https://example.org/docs/docs. This lists
// that entry at "/", which the module merges with the home page's own. Every
// other base-prefixed route keeps the base's slash, so the module strips the
// base itself; a page's own path never ends in "/", so one that equals the
// base without its slash stays a page of its own.
export function withBaseFreeHome(
  urls: readonly unknown[],
  baseURL: string,
): unknown[] {
  if (baseURL === "/") return [...urls];
  return urls.map((entry) => {
    if (entry === baseURL) return "/";
    const loc = (entry as { loc?: unknown } | null)?.loc;
    return loc === baseURL ? { ...(entry as object), loc: "/" } : entry;
  });
}

function escapeRegExp(text: string): string {
  return text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

export interface PageEntry {
  loc: string;
  // Already percent-encoded; the sitemap module must not encode it again.
  _encoded?: true;
}

// The listing pages that have no content file of their own: each is listed
// when some content page lies below it.
const LISTINGS = ["/blog", "/papers"];

// The escapes of an id that the sitemap module spells as characters when it
// lists a prerendered page. Nitro decodes a route with decodeURI before
// prerendering it, and the module lists it at encodePath of that route.
// Applied to the escape of each ASCII character an id escapes, that turns
// exactly these into their characters: ! ' ( ) * | here, and "~" (%7E), "."
// (%2E), and the reserved characters that decodeURI keeps escaped (: ; = ?
// @ & + , #), which then gain a second escape. Those others are in
// PRERENDER_UNSAFE, so their pages are never prerendered and keep their
// escapes. Writing these six as characters gives the entry for a prerendered
// page the same address as the module's own, and the module merges the two;
// the page reads them as the same name.
const DECODED_WHEN_PRERENDERED = /%(?:21|27|28|29|2A|7C)/gi;

// A content page as the on-request sitemap reads it: its path and the front
// matter the content collection keeps outside its schema.
export interface ContentPage {
  path: string;
  meta?: { unlisted?: unknown } | null;
}

// The pages a site that renders on request serves beyond its prerendered
// routes: each content page but those with `unlisted: true` in their front
// matter, which carry a robots noindex tag, the blog and papers listings when
// they have entries, and each API page. A listing is a page of its own without
// that tag, so it is listed even when its entries are unlisted.
export function pageEntries(
  contentPages: readonly ContentPage[],
  apiPages: readonly string[],
): PageEntry[] {
  const content = new Set(
    contentPages
      .filter((page) => page.meta?.unlisted !== true)
      .map((page) => page.path),
  );
  for (const listing of LISTINGS) {
    if (contentPages.some(({ path }) => path.startsWith(`${listing}/`))) {
      content.add(listing);
    }
  }
  // An API path keeps the escapes of its item's id ("%3A" belongs to the
  // name), so it is marked as encoded once its non-ASCII characters are.
  const api = apiPages.map(
    (path): PageEntry => ({
      loc: path
        .replace(DECODED_WHEN_PRERENDERED, (escape) =>
          String.fromCharCode(parseInt(escape.slice(1), 16)),
        )
        .replace(/[^\p{ASCII}]+/gu, encodeURIComponent),
      _encoded: true,
    }),
  );
  return [...[...content].map((loc) => ({ loc })), ...api];
}
