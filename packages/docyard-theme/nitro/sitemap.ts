import { linkTarget } from "./linkTarget";

type Env = Record<string, string | undefined>;

export interface SitemapOptions {
  enabled: boolean;
  sitemapName: string;
  zeroRuntime: boolean;
  // The module types this field as `true | AppSourceContext[]`, and the
  // typecheck covers nuxt.config.ts, so a plain string[] does not compile.
  excludeAppSources: (
    | "nuxt:pages"
    | "nuxt:route-rules"
    | "@nuxt/content@v3:urls"
  )[];
  exclude: (string | RegExp)[];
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
    // A family root's sitemap.xml is the family's index, so its own pages
    // have a file next to it, which the index names.
    sitemapName:
      familySitemaps(env).length > 0 ? "sitemap_pages.xml" : "sitemap.xml",
    // Static and hybrid sites prerender the sitemap. An ssr site, and a
    // hybrid one on Cloudflare with D1, which renders content pages on
    // request, builds it on request. Without D1 a hybrid site on Cloudflare
    // prerenders every content page (see resolveContentPrerender) and cannot
    // query content on request.
    zeroRuntime: !(
      mode === "ssr" ||
      (mode === "hybrid" && cloudflare && env.DOCYARD_CONTENT_RUNTIME === "d1")
    ),
    // Only the prerender source is used, so the sitemap lists the pages the build
    // actually renders.
    excludeAppSources: [
      "nuxt:pages",
      "nuxt:route-rules",
      "@nuxt/content@v3:urls",
    ],
    // The module keeps its own default `/_**`: Nuxt merges module options over
    // the defaults with defu, which concatenates arrays. The last rule keeps
    // the Markdown version of a page (`<page>.md`) out of the sitemap. The
    // prerender source already drops `.md` routes; the rule keeps the
    // exclusion independent of which sources are enabled.
    exclude: [
      ...versionSlugs(env.DOCYARD_VERSIONS).flatMap((slug) => [
        `/${slug}`,
        `/${slug}/**`,
      ]),
      /\.md$/,
    ],
    discoverImages: false,
    discoverVideos: false,
    xsl: false,
    credits: false,
  };
}

// The robots.txt of a site at the root of its host: everything allowed, the
// sitemap named, which on a family root is the family's index.
export function robotsTxt(origin: string): string {
  const sitemap = new URL("/sitemap.xml", origin).href;
  return `User-agent: *\nAllow: /\n\nSitemap: ${sitemap}\n`;
}

const XML_ESCAPES: Record<string, string> = {
  "&": "&amp;",
  "<": "&lt;",
  ">": "&gt;",
  '"': "&quot;",
  "'": "&apos;",
};

// The sitemap index of a family root: the sitemaps of the root and of its
// members, which the root's command lists in DOCYARD_SITEMAP_INDEX as the
// root's docyard.toml writes them. A <loc> holds an RFC 3986 address, so a
// space or a character beyond ASCII is percent-encoded first, as in the
// links of llms.txt; the XML escape comes after.
export function sitemapIndexXml(sitemaps: readonly string[]): string {
  const entries = sitemaps.map(
    (sitemap) =>
      `  <sitemap><loc>${linkTarget(sitemap).replace(/[&<>"']/g, (c) => XML_ESCAPES[c] ?? c)}</loc></sitemap>\n`,
  );
  return (
    '<?xml version="1.0" encoding="UTF-8"?>\n' +
    '<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n' +
    entries.join("") +
    "</sitemapindex>\n"
  );
}

// The sitemaps a family root's index names. The command sets the variable on
// a root with a sitemap and an address; without it, or when it is not a list
// of addresses, there is no index.
export function familySitemaps(env: Env): string[] {
  const raw = env.DOCYARD_SITEMAP_INDEX;
  if (!raw) return [];
  let parsed: unknown;
  try {
    parsed = JSON.parse(raw);
  } catch {
    return [];
  }
  if (
    !Array.isArray(parsed) ||
    !parsed.every((item) => typeof item === "string" && item !== "")
  ) {
    return [];
  }
  return parsed as string[];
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
// base itself. Only a page whose own path ends in "/", an API version's index
// or an API item named index (such as /api/shop/v1.0/), could equal the base
// too, and only on a site whose base path is that address; it would be listed
// as the home page.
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

// The characters of a page's name that encodePath keeps and
// encodeURIComponent escapes, and an XML character reference, whose ";" is
// no part of a name.
const KEPT_BY_ENCODE_PATH = /(&(?:[a-z]+|#\d+|#x[\da-f]+);)|[$,:;=@|]/gi;

// Cloudflare's static assets answer a request for a file at any spelling
// but the one encodeURIComponent gives each decoded segment of its path with
// a redirect to that spelling, which GitHub Pages, Cloudflare Pages, and Node
// serve as well. The sitemap module writes an address as encodePath does,
// which differs from that in keeping "$ , : ; = @ |" as characters. This
// escapes those in the path of each <loc>, so the sitemap names every page
// at the address its links use (see addressSegment).
export function withAssetSpelling(xml: string): string {
  return xml.replace(
    /<loc>((?:[a-z][a-z0-9+.-]*:\/\/[^/<]*)?)([^<]*)<\/loc>/gi,
    (_, origin: string, path: string) =>
      `<loc>${origin}${path.replace(KEPT_BY_ENCODE_PATH, (match, entity?: string) => entity ?? encodeURIComponent(match))}</loc>`,
  );
}

function escapeRegExp(text: string): string {
  return text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

export interface PageEntry {
  loc: string;
  // Already percent-encoded; the sitemap module must not encode it again.
  _encoded?: true;
}

// A route of the app's router, as Nuxt resolves its pages.
export interface PageRoute {
  path: string;
  children?: readonly PageRoute[];
}

// A route whose only part is an optional parameter or a catch-all, which
// stands for the path of its parent.
const OPTIONAL_PARAM = /^\/?:.*(?:\?|\(\.\*\)\*)$/;

// The page routes a crawling build (static, or hybrid with its prerender
// route rule) prerenders whether or not anything links to them: Nuxt's
// prerender plugin hands the prerenderer every route without a parameter,
// and the parent path of an optional or catch-all route without children.
// Those include the blog and papers listings of a site without posts or
// papers, which pageEntries leaves out. This follows that plugin's own walk over the routes.
export function pageRoutes(
  pages: readonly PageRoute[],
  parent = "/",
  found: Set<string> = new Set(),
): string[] {
  for (const page of pages) {
    if (OPTIONAL_PARAM.test(page.path) && !page.children?.length) {
      found.add(parent);
    }
    if (page.path.includes(":")) continue;
    const path = joinPath(parent, page.path);
    found.add(path);
    if (page.children) pageRoutes(page.children, path, found);
  }
  return [...found];
}

function joinPath(parent: string, path: string): string {
  if (!path) return parent;
  const joined = `${parent.replace(/\/+$/, "")}/${path.replace(/^\/+/, "")}`;
  return joined === "" ? "/" : joined;
}

// The escapes of a page's address that the sitemap module spells as
// characters when it lists a prerendered page. The page's route spells some
// escapes as characters (see prerenderRoute), Nitro decodes the route with
// decodeURI before prerendering it, and the module lists it at encodePath of
// that route, which keeps "$ , : ; = @ |" as themselves where the address
// (see addressSegment) escapes them. Writing these as characters gives the
// entry for a prerendered page the same address as the module's own, and
// the module merges the two; withAssetSpelling escapes them again. Other
// escapes come out of a prerendered route as they went in ("&" and "+" as
// "%26" and "%2B"), or belong to pages no route can reach ("%2E", "%7E").
const DECODED_WHEN_PRERENDERED = /%(?:24|2C|3A|3B|3D|40|7C)/gi;

// A content page as the on-request sitemap reads it: its path and the front
// matter the content collection keeps outside its schema.
export interface ContentPage {
  path: string;
  meta?: { unlisted?: unknown } | null;
}

// The app routes whose page renders the content page at its address and
// applies that page's robots tag (with unlistedHead): the home page,
// app/pages/index.vue. Every other app route, such as the blog and papers
// listings, is a page of its own without that tag.
export const CONTENT_ROBOTS_ROUTES: ReadonlySet<string> = new Set(["/"]);

// The app routes that list the content pages below them. One without entries
// carries a robots noindex tag (emptyListingHead).
export const LISTING_ROUTES: ReadonlySet<string> = new Set([
  "/blog",
  "/papers",
]);

// The pages a site that renders on request serves beyond its prerendered
// routes: each content page but those with `unlisted: true` in their front
// matter, which carry a robots noindex tag, each API page, and each of
// `appRoutes` (see pageRoutes), which a static build of the same project
// prerenders and lists. An app route at the address of an unlisted content
// page is left out only if it takes that page's robots tag
// (CONTENT_ROBOTS_ROUTES). A listing (LISTING_ROUTES) is left out only when it
// has no entries; it is listed even when a content page at its address, or each
// of its entries, is unlisted.
export function pageEntries(
  contentPages: readonly ContentPage[],
  apiPages: readonly string[],
  appRoutes: readonly string[],
): PageEntry[] {
  const unlisted = new Set<string>();
  const content = new Set<string>();
  for (const page of contentPages) {
    (page.meta?.unlisted === true ? unlisted : content).add(page.path);
  }
  for (const route of appRoutes) {
    if (
      LISTING_ROUTES.has(route) &&
      !contentPages.some((page) => page.path.startsWith(`${route}/`))
    ) {
      continue;
    }
    if (!(unlisted.has(route) && CONTENT_ROBOTS_ROUTES.has(route))) {
      content.add(route);
    }
  }
  // An API path keeps the escapes of its item's id ("%26" belongs to the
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
