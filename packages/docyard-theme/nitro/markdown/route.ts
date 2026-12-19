// What a Markdown address serves, and which pages have Markdown.
// The middleware answers a request with it,
// and the link rewriter decides with it which links get a Markdown address.
import {
  apiNavLinks,
  latestSitePath,
  type ApiManifest,
} from "../../app/utils/apiFile";
import { buildApiNavNodes, mergeApiNav } from "../../app/utils/apiNav";
import {
  API_PREFIX,
  apiContentPath,
  apiRedirect,
  parseApiRoute,
  type ApiCatalog,
  type ApiRoute,
} from "../../app/utils/apiRoute";
import {
  currentSiteNavigation,
  firstNavigationPath,
} from "../../app/utils/siteNavigation";
import { markdownAddress, pagePathOf } from "./address";
import { pageFlag, type MarkdownSettings } from "./settings";

export type MarkdownTarget =
  | { kind: "content"; path: string }
  | { kind: "blog" }
  | { kind: "papers" }
  | { kind: "api"; route: ApiRoute };

// What a request path (base path already removed) asks for; null when it
// does not end in ".md". "/blog.md" and "/papers.md" are the listings; an
// API path, canonical or not, is an API page. The bare /api and a path below
// it that names none of the site's APIs are content pages, which the API
// page component shows as hand-written pages.
export function markdownTarget(
  path: string,
  catalog: ApiCatalog,
): MarkdownTarget | null {
  const pagePath = pagePathOf(path);
  if (pagePath === null) return null;
  if (pagePath === "/blog") return { kind: "blog" };
  if (pagePath === "/papers") return { kind: "papers" };
  const route = parseApiRoute(pagePath, catalog);
  if (route?.mount) return { kind: "api", route };
  return { kind: "content", path: pagePath };
}

// The API page whose Markdown address is the page path plus ".md", or null.
// That is the page whose canonical address the page path is, with or
// without its trailing slash: a version's index (`/api/w/2.0/`) and a page
// named index (`/api/pkg/index/`) are found either way. A versioned API's
// own path, a version the API does not have, and the dotted form of an item
// are not, since the API page redirects them (apiRedirect). As on the HTML
// page, only the structure decides, not how a reserved character is spelled.
export function apiMarkdownRoute(
  path: string,
  catalog: ApiCatalog,
): ApiRoute | null {
  const pagePath = withoutTrailingSlash(path);
  const route = parseApiRoute(pagePath, catalog);
  if (!route?.mount) return null;
  const asPage = route.path.endsWith("/") ? `${pagePath}/` : pagePath;
  if (apiRedirect(asPage, catalog)) return null;
  const page = asPage === pagePath ? route : parseApiRoute(asPage, catalog);
  return page?.mount ? page : null;
}

// Where the Markdown address of an API item without a page leads (see
// apiRedirect): the Markdown of the page its links lead to, which lists it.
// Null for any other path.
export function apiMarkdownRedirect(
  path: string,
  catalog: ApiCatalog,
): string | null {
  const redirect = apiRedirect(withoutTrailingSlash(path), catalog);
  return redirect?.hash ? markdownAddress(redirect.path) : null;
}

// A path without its trailing slashes ("/" stays as it is).
function withoutTrailingSlash(path: string): string {
  return path.replace(/(.)\/+$/, "$1");
}

// A content page as the Markdown middleware and the LLM files know it.
export interface PageIndexEntry {
  path: string;
  title: string;
  description?: string;
  // The file path the navigation is ordered by (see llmsPages).
  stem?: string;
  // The description for search engines, which llms.txt prefers.
  seo?: { description?: string };
  // flatFrontmatter of the stored page.
  frontmatter: Record<string, unknown>;
}

export type PageIndex = ReadonlyMap<string, PageIndexEntry>;

export interface MarkdownPages {
  // What the Markdown address of a page serves, or null when the page has no
  // Markdown. An API target carries the page's canonical route.
  markdownOf(pagePath: string): MarkdownTarget | null;
  // Whether the page at a path has a Markdown address.
  hasMarkdown(pagePath: string): boolean;
  // The page whose Markdown a link to a path leads to (LinkOptions).
  markdownLink(pagePath: string): MarkdownLink | null;
  // Whether a path is a page of the site (LinkOptions).
  isPage(pagePath: string): boolean;
  // The content page at a path, as stored or as a link escapes it.
  page(pagePath: string): PageIndexEntry | undefined;
  // Whether the blog and papers listings list a page.
  listings: { blog: boolean; papers: boolean };
}

// The page whose Markdown a link leads to, and whether it is an API page,
// whose cards are places of its HTML page only.
export interface MarkdownLink {
  path: string;
  api: boolean;
}

function decoded(path: string): string | null {
  try {
    return decodeURIComponent(path);
  } catch {
    return null;
  }
}

// Which pages have Markdown:
// a content page by its own front matter and the site's setting,
// a listing when it lists a page (it has nothing to say otherwise),
// and an API page at its Markdown address,
// which the hand-written page at that address can turn off with
// `markdown: false` (the API page ignores its `unlisted`).
export function markdownPages(
  settings: MarkdownSettings,
  catalog: ApiCatalog,
  index: PageIndex,
): MarkdownPages {
  const page = (path: string) => {
    const found = index.get(path);
    if (found) return found;
    const plain = decoded(path);
    return plain === null || plain === path ? undefined : index.get(plain);
  };
  const lists = (prefix: string) =>
    [...index.keys()].some((path) => path.startsWith(prefix));
  const listings = { blog: lists("/blog/"), papers: lists("/papers/") };

  const markdownOf = (path: string): MarkdownTarget | null => {
    const pagePath = withoutTrailingSlash(path);
    const target = markdownTarget(markdownAddress(pagePath), catalog);
    if (!target) return null;
    switch (target.kind) {
      case "content": {
        const entry = page(target.path);
        return entry && pageFlag(settings, entry.frontmatter, "markdown")
          ? target
          : null;
      }
      case "blog":
      case "papers":
        return listings[target.kind] &&
          pageFlag(settings, undefined, "markdown")
          ? target
          : null;
      case "api": {
        const route = apiMarkdownRoute(pagePath, catalog);
        if (!route) return null;
        // The hand-written page at the address: above an index, or in place
        // of a page whose API file cannot be read (see showsContentPage).
        const own = page(apiContentPath(route.path))?.frontmatter.markdown;
        const frontmatter = own === undefined ? undefined : { markdown: own };
        return pageFlag(settings, frontmatter, "markdown")
          ? { kind: "api", route }
          : null;
      }
    }
  };

  // The page itself when it has Markdown. An API path that the API page
  // redirects to another page, such as a versioned API's own path to its
  // latest version's index, leads to that page's Markdown when it has some;
  // an item without a page is left to its own link (apiSlugLinkHref).
  const markdownLink = (path: string): MarkdownLink | null => {
    const pagePath = withoutTrailingSlash(path);
    const own = markdownOf(pagePath);
    if (own) return { path: pagePath, api: own.kind === "api" };
    const redirect = apiRedirect(pagePath, catalog);
    if (!redirect || redirect.hash) return null;
    const target = withoutTrailingSlash(redirect.path);
    return markdownOf(target)?.kind === "api"
      ? { path: target, api: true }
      : null;
  };

  return {
    markdownOf,
    hasMarkdown: (pagePath) => markdownOf(pagePath) !== null,
    markdownLink,
    isPage: (pagePath) =>
      page(pagePath) !== undefined || !!parseApiRoute(pagePath, catalog)?.mount,
    page,
    listings,
  };
}

// The archived line of a page in a past site version (a first path segment
// that is a version slug), as AppArchivedBanner shows it; null otherwise.
export function archivedPage(
  path: string,
  versionSlugs: readonly string[],
  manifest: ApiManifest,
): { slug: string; latestPath: string } | null {
  const slug = path.split("/")[1] ?? "";
  if (!slug || !versionSlugs.includes(slug)) return null;
  return { slug, latestPath: latestSitePath(path, slug, manifest) };
}

interface NavigationEntry {
  path?: string;
  page?: unknown;
  children?: NavigationEntry[];
}

// The landing page's "Get started" page: the first entry of the current site
// version's navigation, with the APIs merged in as useSiteNavigation merges
// them (below a hand-written /api page, or after the other entries).
export function landingFirstPath(
  navigation: readonly NavigationEntry[],
  manifest: ApiManifest,
  versionSlugs: readonly string[],
): string | null {
  const apis = buildApiNavNodes(apiNavLinks(manifest, null), null, null);
  return firstNavigationPath(
    currentSiteNavigation(
      mergeApiNav([...navigation], apis, API_PREFIX),
      versionSlugs,
    ),
  );
}
