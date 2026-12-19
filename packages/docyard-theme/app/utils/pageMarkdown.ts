// What a page announces about its Markdown, and the actions it offers.
// usePageMarkdown and DocsPageActions use these.
import { markdownAddress, siteAddress } from "../../nitro/markdown/address";
import { markdownPages } from "../../nitro/markdown/route";
import {
  flatFrontmatter,
  pageFlag,
  type MarkdownSettings,
} from "../../nitro/markdown/settings";
import { prerenderRoute, type ApiCatalog } from "./apiRoute";

// A content page the answer depends on, with its flatFrontmatter.
export interface KnownPage {
  path: string;
  frontmatter: Record<string, unknown>;
}

// The Markdown address of the page at `path` (no base path), or null when
// the page has none or `path` is null. The answer is the middleware's own
// (markdownPages), given the content pages it depends on: a content page
// itself, the hand-written page at an API page's address, or the pages a
// listing lists. So a page announces a Markdown address exactly when the
// server answers it.
export function pageMarkdownAddress(
  settings: MarkdownSettings,
  catalog: ApiCatalog,
  path: string | null,
  pages: readonly KnownPage[],
): string | null {
  if (path === null) return null;
  const index = new Map(
    pages.map((page) => [page.path, { title: "", ...page }]),
  );
  return markdownPages(settings, catalog, index).hasMarkdown(path)
    ? markdownAddress(path)
    : null;
}

// The links to a page's Markdown: the alternate link names the site's URL
// when it has one, while the page actions stay on the site being viewed
// (a local preview of a site with a URL included).
export function pageMarkdownLinks(
  address: string | null,
  base: string,
  origin: string,
): { markdownHref: string | null; alternateHref: string | null } {
  if (address === null) return { markdownHref: null, alternateHref: null };
  return {
    markdownHref: siteAddress(address, base, ""),
    alternateHref: siteAddress(address, base, origin),
  };
}

// The path a page passes to prerenderRoutes so that the prerenderer
// requests `address`, or null when no path can reach it. Nuxt escapes the
// path with encodeURIComponent, and Nitro decodes it with decodeURIComponent
// and then with decodeURI, so a "%25" survives and a comma does not split
// the header. Escapes such as "%24" and "%3A" go as "$" and ":", as
// apiPageRoutes sends them (see prerenderRoute), since the crawler
// ignores their escapes (PRERENDER_UNSAFE).
export function announcedAddress(address: string): string | null {
  return prerenderRoute(address);
}

// Whether a page shows its page actions: its own `page_actions`, else the
// site's setting.
export function showsPageActions(
  settings: MarkdownSettings,
  frontmatter: Record<string, unknown> | null | undefined,
): boolean {
  return pageFlag(settings, frontmatter, "page_actions");
}

export interface PageAction {
  kind: "copy-page" | "view-markdown" | "copy-link";
  label: string;
  icon: string;
}

// The actions of a page: copying and viewing its Markdown when it has a
// Markdown address, and copying its link always.
export function pageActions(markdownHref: string | null): PageAction[] {
  const link: PageAction = {
    kind: "copy-link",
    label: "Copy link",
    icon: "i-lucide-link",
  };
  if (markdownHref === null) return [link];
  return [
    { kind: "copy-page", label: "Copy page", icon: "i-lucide-copy" },
    {
      kind: "view-markdown",
      label: "View as Markdown",
      icon: "i-lucide-file-text",
    },
    link,
  ];
}

// The address "Copy link" copies: the page's address without its fragment.
export function pageLinkAddress(href: string): string {
  const hash = href.indexOf("#");
  return hash === -1 ? href : href.slice(0, hash);
}

// A stored content page, as a query returns it.
type StoredPage = { path: string } & Record<string, unknown>;

// What the API page passes to usePageMarkdown. A page of an API (`mounted`)
// announces at its canonical address (`pageKey`); the hand-written page at
// that address, shown or not, can turn its Markdown off, and the shown one
// also decides the page actions. A hand-written page below /api that names
// no API is a content page at its own path. A page that shows nothing (no
// generated part, no hand-written page) announces nothing.
export function apiPageMarkdown(page: {
  pageKey: string;
  mounted: boolean;
  generated: boolean;
  contentPage: StoredPage | null | undefined;
  hiddenPage: StoredPage | null | undefined;
}): {
  path: string | null;
  frontmatter: Record<string, unknown> | undefined;
  pages: KnownPage[];
} {
  const { contentPage } = page;
  const own = contentPage ?? page.hiddenPage;
  let path: string | null = null;
  if (page.generated || contentPage)
    path = page.mounted ? page.pageKey : (contentPage?.path ?? null);
  return {
    path,
    frontmatter: contentPage ? flatFrontmatter(contentPage) : undefined,
    pages: own ? [{ path: own.path, frontmatter: flatFrontmatter(own) }] : [],
  };
}

// The stored paths a content page at `path` can have: the path as written
// and, when it holds escapes, as decoded. The Markdown server looks a page
// up in the same two ways (markdownPages).
export function contentPathsOf(path: string): string[] {
  let plain: string;
  try {
    plain = decodeURIComponent(path);
  } catch {
    return [path];
  }
  return plain === path ? [path] : [path, plain];
}

// The page among `rows` (stored pages at contentPathsOf(path)) that the
// Markdown server finds at `path`: the one stored as written first.
export function storedPageAt<T extends { path: string }>(
  path: string,
  rows: readonly T[],
): T | null {
  for (const candidate of contentPathsOf(path)) {
    const row = rows.find((r) => r.path === candidate);
    if (row) return row;
  }
  return null;
}
