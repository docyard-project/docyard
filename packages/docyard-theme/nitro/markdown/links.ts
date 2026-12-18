// The addresses links get in a page's Markdown, and the citations of a page.
import type { MinimarkChild } from "../../app/utils/leadParagraph";
import { markdownAddress, siteAddress } from "./address";

export interface LinkOptions {
  // The runtime app.baseURL.
  base: string;
  // MarkdownSettings.origin.
  origin: string;
  // Whether the page at a path has a Markdown address.
  hasMarkdown: (pagePath: string) => boolean;
  // Whether a path is a page the site knows (in the page index or an API
  // catalog), so a dotted last segment (`/releases/v1.2`) does not make it a
  // file. Without it, every path with an extension is a file.
  isPage?: (pagePath: string) => boolean;
}

// A scheme ("https:", "mailto:") or a link to another host ("//host").
const OTHER_SITE = /^(?:[a-z][a-z\d+.-]*:|\/\/)/i;
// A last path segment with an extension.
const FILE_NAME = /[^/]\.[^/.]+$/;

// A link of a site page: "#x", relative links, and links with a scheme or
// "//" stay as they are; a path whose last segment has an extension is a
// file and gets siteAddress, query and fragment kept; any other path, and a
// dotted one that isPage knows, is a page and gets its .md address when
// hasMarkdown is true, its own address otherwise, the query dropped and the
// fragment kept.
export function linkRewriter(options: LinkOptions): (href: string) => string {
  const { base, origin, hasMarkdown, isPage = () => false } = options;
  return (href) => {
    if (!href.startsWith("/") || OTHER_SITE.test(href)) return href;
    const end = href.search(/[?#]/);
    const path = end === -1 ? href : href.slice(0, end);
    const hash = href.indexOf("#");
    const fragment = hash === -1 ? "" : href.slice(hash);
    const pagePath = path.replace(/(.)\/+$/, "$1");
    if (FILE_NAME.test(pagePath) && !isPage(pagePath)) {
      return siteAddress(href, base, origin);
    }
    const address = hasMarkdown(pagePath) ? markdownAddress(pagePath) : path;
    return siteAddress(address, base, origin) + fragment;
  };
}

// The file a citation reads its entry from, and a bibliography's default.
export const DEFAULT_BIBLIOGRAPHY = "/references.bib";

// The keys of every docyard-cite node in tree order, each once, as the HTML
// numbers them in render order.
export function citedKeys(value: readonly MinimarkChild[]): string[] {
  const keys: string[] = [];
  const visit = (node: MinimarkChild) => {
    if (typeof node === "string" || !Array.isArray(node)) return;
    const [tag, props, ...children] = node;
    if (tag === "docyard-cite" && typeof props?.bib === "string") {
      for (const key of props.bib.split(/[\s,]+/)) {
        if (key && !keys.includes(key)) keys.push(key);
      }
    }
    children.forEach(visit);
  };
  value.forEach(visit);
  return keys;
}

// The bibliography files a body reads: the default one when it cites
// anything, and the path of each bibliography and full bibliography.
export function bibliographyPaths(value: readonly MinimarkChild[]): string[] {
  const paths = new Set<string>();
  const visit = (node: MinimarkChild) => {
    if (typeof node === "string" || !Array.isArray(node)) return;
    const [tag, props, ...children] = node;
    if (tag === "docyard-cite") paths.add(DEFAULT_BIBLIOGRAPHY);
    if (tag === "bibliography" || tag === "full-bibliography") {
      paths.add(
        typeof props?.path === "string" ? props.path : DEFAULT_BIBLIOGRAPHY,
      );
    }
    children.forEach(visit);
  };
  value.forEach(visit);
  return [...paths];
}
