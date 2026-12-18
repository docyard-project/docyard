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
// That is the page whose canonical address the page path is, its trailing
// slash aside: a version's index (`/api/w/2.0/`) and a page named index
// (`/api/pkg/index/`) are found without their slash, while a versioned API's
// own path, a version the API does not have, and the dotted form of an
// item, which the API page redirects (apiRedirect), are not. As on the HTML page, only the structure decides, not how a
// reserved character is spelled.
export function apiMarkdownRoute(
  pagePath: string,
  catalog: ApiCatalog,
): ApiRoute | null {
  const route = parseApiRoute(pagePath, catalog);
  if (!route?.mount) return null;
  const asPage = route.path.endsWith("/") ? `${pagePath}/` : pagePath;
  if (apiRedirect(asPage, catalog)) return null;
  const page = asPage === pagePath ? route : parseApiRoute(asPage, catalog);
  return page?.mount ? page : null;
}

// A content page as the Markdown middleware and the LLM files know it.
export interface PageIndexEntry {
  path: string;
  title: string;
  description?: string;
  // flatFrontmatter of the stored page.
  frontmatter: Record<string, unknown>;
}

export type PageIndex = ReadonlyMap<string, PageIndexEntry>;

export interface MarkdownPages {
  // What the Markdown address of a page serves, or null when the page has no
  // Markdown. An API target carries the page's canonical route.
  markdownOf(pagePath: string): MarkdownTarget | null;
  // Whether the page at a path has a Markdown address (LinkOptions).
  hasMarkdown(pagePath: string): boolean;
  // Whether a path is a page of the site (LinkOptions).
  isPage(pagePath: string): boolean;
  // The content page at a path, as stored or as a link escapes it.
  page(pagePath: string): PageIndexEntry | undefined;
  // Whether the blog and papers listings list a page.
  listings: { blog: boolean; papers: boolean };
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
// which a hand-written page shown above an API's index can turn off with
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

  const markdownOf = (pagePath: string): MarkdownTarget | null => {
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
        const own =
          route.slug.length === 0
            ? page(apiContentPath(route.path))?.frontmatter.markdown
            : undefined;
        const frontmatter = own === undefined ? undefined : { markdown: own };
        return pageFlag(settings, frontmatter, "markdown")
          ? { kind: "api", route }
          : null;
      }
    }
  };

  return {
    markdownOf,
    hasMarkdown: (pagePath) => markdownOf(pagePath) !== null,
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
