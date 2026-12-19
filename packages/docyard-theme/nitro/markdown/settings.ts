// The Markdown page, LLM file, and page action settings of a site.
// nuxt.config.ts reads this file, so it imports nothing.

type Env = Record<string, string | undefined>;

export interface MarkdownSettings {
  // Pages have a Markdown address (DOCYARD_MARKDOWN_PAGES is not "0").
  pages: boolean;
  // The site serves llms.txt and llms-full.txt (DOCYARD_LLMS is not "0").
  llms: boolean;
  // Pages show their page actions (DOCYARD_PAGE_ACTIONS is not "0").
  pageActions: boolean;
  // A `docyard design preview` build (DOCYARD_UNLISTED is "1"),
  // in which every page is unlisted.
  preview: boolean;
  // The site's URL without a trailing slash, "" when unset.
  origin: string;
  // The llms.txt of each member of the family a root's llms.txt links
  // (DOCYARD_FAMILY_LLMS); empty on any other site.
  familyLlms: FamilyLlmsLink[];
}

export interface FamilyLlmsLink {
  label: string;
  url: string;
}

export function markdownSettings(env: Env): MarkdownSettings {
  return {
    pages: env.DOCYARD_MARKDOWN_PAGES !== "0",
    llms: env.DOCYARD_LLMS !== "0",
    pageActions: env.DOCYARD_PAGE_ACTIONS !== "0",
    preview: env.DOCYARD_UNLISTED === "1",
    origin: (env.NUXT_PUBLIC_SITE_URL ?? "").replace(/\/+$/, ""),
    familyLlms: familyLlms(env.DOCYARD_FAMILY_LLMS),
  };
}

// The links DOCYARD_FAMILY_LLMS holds, a JSON list of {label, url}; none
// when it is unset or not such a list.
function familyLlms(value: string | undefined): FamilyLlmsLink[] {
  let parsed: unknown;
  try {
    parsed = JSON.parse(value ?? "[]");
  } catch {
    return [];
  }
  if (!Array.isArray(parsed)) return [];
  const links = parsed.filter(
    (item): item is FamilyLlmsLink =>
      typeof item?.label === "string" && typeof item?.url === "string",
  );
  return links.length === parsed.length
    ? links.map(({ label, url }) => ({ label, url }))
    : [];
}

// The front matter keys through which a page overrides the site's settings.
export type PageKey = "markdown" | "llms" | "page_actions";

const PAGE_KEYS: readonly PageKey[] = ["markdown", "llms", "page_actions"];

// Whether a page has Markdown, appears in the LLM files, or shows its page
// actions. A preview publishes no Markdown and no LLM files, and an unlisted
// page (`unlisted: true`, nothing else) has no Markdown. Otherwise a page's
// own boolean wins, an unlisted page is left out of the LLM files, and any
// other page follows the site. Page actions follow only the page and the
// site.
export function pageFlag(
  settings: MarkdownSettings,
  frontmatter: Record<string, unknown> | null | undefined,
  key: PageKey,
): boolean {
  const own = frontmatter?.[key];
  if (key === "page_actions")
    return typeof own === "boolean" ? own : settings.pageActions;
  if (settings.preview) return false;
  if (key === "markdown" && frontmatter?.unlisted === true) return false;
  if (typeof own === "boolean") return own;
  if (frontmatter?.unlisted === true) return false;
  return key === "markdown" ? settings.pages : settings.llms;
}

// The keys a page sets to something other than a boolean, `null` included,
// in the order markdown, llms, page_actions.
export function invalidPageKeys(
  frontmatter: Record<string, unknown>,
): PageKey[] {
  return PAGE_KEYS.filter(
    (key) => key in frontmatter && typeof frontmatter[key] !== "boolean",
  );
}

// Whether an unlisted page sets `markdown: true`, which the build rejects:
// an unlisted page has no Markdown, since search engines would find it.
export function unlistedWithMarkdown(
  frontmatter: Record<string, unknown>,
): boolean {
  return frontmatter.unlisted === true && frontmatter.markdown === true;
}

// A page's front matter as one record. @nuxt/content keeps the fields of its
// schema at the top level and moves any other front matter into `meta`, so
// `meta` is merged over the top level.
export function flatFrontmatter(
  page: Record<string, unknown> | null | undefined,
): Record<string, unknown> {
  if (!page) return {};
  const meta = page.meta;
  return meta && typeof meta === "object" && !Array.isArray(meta)
    ? { ...page, ...(meta as Record<string, unknown>) }
    : { ...page };
}
