// The site's llms.txt (a list of its pages and APIs) and llms-full.txt (the
// Markdown of the listed pages, one after another), and which pages and APIs
// they list. The build modules read this file too.
import type { ApiManifest } from "../../app/utils/apiFile";
import { apiIndexHref } from "../../app/utils/apiRoute";
import { flatFrontmatter, pageFlag, type MarkdownSettings } from "./settings";

export interface LlmsEntry {
  title: string;
  href: string;
  description?: string;
}

// One line of text: runs of white space, line breaks included, as one space.
function line(text: string): string {
  return text.replace(/\s+/g, " ").trim();
}

// Text inside a link's brackets.
function linkText(text: string): string {
  return line(text).replace(/[\\[\]]/g, "\\$&");
}

function entryLine(entry: LlmsEntry): string {
  const description = line(entry.description ?? "");
  return `- [${linkText(entry.title)}](${entry.href})${description ? `: ${description}` : ""}`;
}

// llms.txt: the site's title, its description when set, the pages, the APIs
// when there are any, and the link to llms-full.txt. A page whose address is
// also an API's (the hand-written page above an API's index) is listed once,
// under the API.
export function llmsTxt(input: {
  title: string;
  description: string;
  // The content pages of the current site version in the LLM files.
  pages: readonly LlmsEntry[];
  // One per API index, the latest version of a versioned API.
  apis: readonly LlmsEntry[];
  fullHref: string;
}): string {
  const apiHrefs = new Set(input.apis.map((api) => api.href));
  const pages = input.pages.filter((page) => !apiHrefs.has(page.href));
  const description = line(input.description);
  const blocks = [`# ${line(input.title)}`];
  if (description) blocks.push(`> ${description}`);
  const section = (heading: string, entries: readonly LlmsEntry[]) => {
    if (entries.length === 0) return;
    blocks.push(`## ${heading}`, entries.map(entryLine).join("\n"));
  };
  section("Documentation", pages);
  section("API reference", input.apis);
  section("Full text", [{ title: "llms-full.txt", href: input.fullHref }]);
  return `${blocks.join("\n\n")}\n`;
}

// llms-full.txt: the documents one after another, each ending in one
// newline, with a blank line between them.
export function llmsFullTxt(documents: readonly string[]): string {
  return documents.map((doc) => `${doc.replace(/\n*$/, "")}\n`).join("\n");
}

// A content page as the LLM files read it: a stored page, or a row of the
// build's page list. `stem` is the file path the navigation is ordered by.
export interface LlmsPage {
  path: string;
  stem?: unknown;
}

// Whether a path belongs to a past site version: its first segment is the
// slug of one.
function inPastVersion(path: string, versionSlugs: readonly string[]): boolean {
  return versionSlugs.includes(path.split("/")[1] ?? "");
}

// The content pages in the LLM files, in navigation order (by stem, as Nuxt
// Content orders its navigation), then by path: the pages of the current
// site version whose front matter and the site's settings put them in the
// LLM files (pageFlag), whatever the Markdown setting says.
export function llmsPages<T extends LlmsPage>(
  settings: MarkdownSettings,
  pages: readonly T[],
  versionSlugs: readonly string[],
): T[] {
  const key = (page: T) => String(page.stem ?? "");
  return pages
    .filter(
      (page) =>
        !inPastVersion(page.path, versionSlugs) &&
        pageFlag(
          settings,
          flatFrontmatter(page as unknown as Record<string, unknown>),
          "llms",
        ),
    )
    .sort((a, b) =>
      key(a) === key(b) ? compare(a.path, b.path) : compare(key(a), key(b)),
    );
}

function compare(a: string, b: string): number {
  return a < b ? -1 : a > b ? 1 : 0;
}

// The API indexes llms.txt lists: one per API of the current site version,
// the latest version of a versioned API, when the site's llms setting is on
// and the build is no preview. A page's front matter has no say.
export function llmsApis(
  settings: MarkdownSettings,
  manifest: ApiManifest,
): { title: string; path: string }[] {
  if (!settings.llms || settings.preview) return [];
  return manifest.apis.map((api) => ({
    title: api.title,
    path: apiIndexHref({
      name: api.name,
      version: api.versions?.latest ?? null,
      site: null,
    }),
  }));
}

// The llms.txt entry of a content page. `link` is the Markdown link rewriter,
// which gives the page's .md address when it has Markdown and its own
// address otherwise; the path is escaped first, so that a space or a
// character beyond ASCII does not end the link.
export function llmsPageEntry(
  page: {
    path: string;
    title?: string;
    description?: string;
    seo?: { description?: string };
  },
  link: (href: string) => string,
): LlmsEntry {
  const description = page.seo?.description || page.description;
  return {
    title: page.title || page.path,
    href: link(encodeURI(page.path)),
    ...(description ? { description } : {}),
  };
}
