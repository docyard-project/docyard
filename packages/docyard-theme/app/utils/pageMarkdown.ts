// What a page announces about its Markdown, and the actions it offers.
// usePageMarkdown and DocsPageActions use these.
import { markdownAddress, siteAddress } from "../../nitro/markdown/address";
import { markdownPages } from "../../nitro/markdown/route";
import { pageFlag, type MarkdownSettings } from "../../nitro/markdown/settings";
import type { ApiCatalog } from "./apiRoute";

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
// requests `address`. Nuxt escapes the path with encodeURIComponent, and
// Nitro decodes it with decodeURIComponent and then with decodeURI, so a
// "%25" survives and a comma does not split the header. A "%24" goes as
// "$", as apiPageRoutes sends it, since the prerenderer ignores "%24"
// (PRERENDER_UNSAFE).
export function announcedAddress(address: string): string {
  return address.replace(/%24/g, "$");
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
