export type PageType =
  | "homepage"
  | "docs"
  | "about"
  | "contact"
  | "legal"
  | "blog-post"
  | "paper";

const PAGE_TYPES: readonly PageType[] = [
  "homepage",
  "docs",
  "about",
  "contact",
  "legal",
  "blog-post",
  "paper",
];

function isPageType(value: string): value is PageType {
  return (PAGE_TYPES as readonly string[]).includes(value);
}

/**
 * Decide which template a page renders with. Precedence: explicit
 * frontmatter `type:` (any path) > an app.config.ts `docyard.pages` path
 * map > path convention > the existing default ("docs", or "homepage" for
 * "/"). Convention matching only fires on the exact paths /about and
 * /contact, and the /legal/, /blog/, /papers/ prefixes — it won't misfire
 * on paths outside those directories, but a docs page an author places
 * *inside* one of those directories for unrelated reasons is still
 * reassigned; override with frontmatter `type:` or `docyard.pages` if
 * that's not wanted.
 */
export function resolvePageType(
  path: string,
  frontmatterType?: string,
  pageMap?: Record<string, PageType>,
): PageType {
  if (frontmatterType) {
    if (isPageType(frontmatterType)) return frontmatterType;
    console.warn(
      `[resolvePageType] "${path}" has an unrecognized frontmatter type "${frontmatterType}" — falling back to config/convention resolution.`,
    );
  }
  if (pageMap?.[path]) return pageMap[path]!;
  if (path === "/") return "homepage";
  if (path === "/about") return "about";
  if (path === "/contact") return "contact";
  if (path.startsWith("/legal/")) return "legal";
  if (path.startsWith("/blog/")) return "blog-post";
  if (path.startsWith("/papers/")) return "paper";
  return "docs";
}
