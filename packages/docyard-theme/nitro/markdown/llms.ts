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

// The LLM files a site writes: both when a content page is listed, only
// llms.txt when only APIs are (llms-full.txt holds content pages alone), and
// neither when nothing is.
export function llmsFiles(listsPage: boolean, listsApi: boolean): string[] {
  if (listsPage) return ["llms.txt", "llms-full.txt"];
  return listsApi ? ["llms.txt"] : [];
}

// An address without its trailing slash, as a page and an API's index
// differ when the index has no Markdown address.
function withoutSlash(href: string): string {
  return href.replace(/(.)\/+$/, "$1");
}

// An address as the target of a Markdown link: every character that a URL
// is not written with (KEEP) is percent-encoded, among them the space, the
// parentheses and angle brackets that would end the link early, the
// backslash and the backtick, and anything beyond ASCII. A "%" stays as
// written, so an escape that is already there is not encoded twice.
// The brackets stay for the address of a host written as an IPv6 address.
const KEEP = /[A-Za-z0-9\-._~:/?#@!$&*+,;=%'[\]]/;

export function linkTarget(address: string): string {
  let out = "";
  for (const char of address) {
    out += KEEP.test(char) ? char : encodeChar(char);
  }
  return out;
}

// One character as UTF-8 escapes; a lone surrogate, which has no UTF-8
// form, as the replacement character.
function encodeChar(char: string): string {
  try {
    return encodeURIComponent(char).replace(/[()]/g, (c) =>
      c === "(" ? "%28" : "%29",
    );
  } catch {
    return "%EF%BF%BD";
  }
}

// llms.txt: the site's title, its description when set, the pages, the APIs
// when there are any, when a page is listed, the link to llms-full.txt, and
// on a family root, the llms.txt of its members.
// A page whose address is also an API's (the hand-written page above an
// API's index) is listed once, under the API.
export function llmsTxt(input: {
  title: string;
  description: string;
  // The content pages of the current site version in the LLM files.
  pages: readonly LlmsEntry[];
  // One per API index, the latest version of a versioned API.
  apis: readonly LlmsEntry[];
  fullHref: string;
  // The members' llms.txt, on a family root.
  family?: readonly LlmsEntry[];
}): string {
  const apiHrefs = new Set(input.apis.map((api) => withoutSlash(api.href)));
  const pages = input.pages.filter(
    (page) => !apiHrefs.has(withoutSlash(page.href)),
  );
  const description = line(input.description);
  const blocks = [`# ${line(input.title)}`];
  if (description) blocks.push(`> ${description}`);
  const section = (heading: string, entries: readonly LlmsEntry[]) => {
    if (entries.length === 0) return;
    blocks.push(`## ${heading}`, entries.map(entryLine).join("\n"));
  };
  section("Documentation", pages);
  section("API reference", input.apis);
  if (input.pages.length > 0) {
    section("Full text", [{ title: "llms-full.txt", href: input.fullHref }]);
  }
  section(
    "Family sites",
    (input.family ?? []).map((site) => ({
      ...site,
      href: linkTarget(site.href),
    })),
  );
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

// The key that orders pages as Nuxt Content's navigation does: its stem, in
// which every section's pages follow one another, with a final `index`
// segment (`guide/index`, `2.guide/1.index`) dropped, so that a section's
// index page comes before the section's other pages and the root's first.
function navigationKey(stem: unknown): string {
  return String(stem ?? "").replace(/(^|\/)(?:\d+\.)?index$/, "$1");
}

// The content pages in the LLM files, in navigation order (navigationKey),
// then by path: the pages of the current site version whose front matter and
// the site's settings put them in the LLM files (pageFlag), whatever the
// Markdown setting says.
export function llmsPages<T extends LlmsPage>(
  settings: MarkdownSettings,
  pages: readonly T[],
  versionSlugs: readonly string[],
): T[] {
  const key = (page: T) => navigationKey(page.stem);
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
