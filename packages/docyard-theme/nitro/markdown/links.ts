// The addresses links get in a page's Markdown, and the citations of a page.
import {
  bibliographyBlockPaths,
  DEFAULT_BIBLIOGRAPHY_PATH,
} from "../../app/utils/csl";
import type { MinimarkChild } from "../../app/utils/leadParagraph";
import { markdownAddress, siteAddress } from "./address";
import type { MarkdownLink } from "./route";

export interface LinkOptions {
  // The runtime app.baseURL.
  base: string;
  // MarkdownSettings.origin.
  origin: string;
  // The page whose Markdown a link to a path leads to, or null when the
  // link keeps its own address (MarkdownPages.markdownLink).
  markdownLink: (pagePath: string) => MarkdownLink | null;
  // Whether a path is a page the site knows (in the page index or an API
  // catalog), so a dotted last segment (`/releases/v1.2`) does not make it a
  // file.
  isPage: (pagePath: string) => boolean;
}

// A scheme ("https:", "mailto:") or a link to another host ("//host").
const OTHER_SITE = /^(?:[a-z][a-z\d+.-]*:|\/\/)/i;
// A last path segment with an extension (a trailing slash makes a page).
const FILE_NAME = /[^/]\.[^/.]+$/;

// A link of a site page: "#x", relative links, and links with a scheme or
// "//" stay as they are; a path whose last segment has an extension is a
// file and gets siteAddress, query and fragment kept; any other path, and a
// dotted one that isPage knows, is a page and gets the .md address of the
// page markdownLink names, its own address when it names none, the query
// dropped and the fragment kept. The .md address of an API page drops the
// fragment of a card ("#m-…", see cardAnchor), an id of the HTML page that
// its Markdown does not have.
export function linkRewriter(options: LinkOptions): (href: string) => string {
  const { base, origin, markdownLink, isPage } = options;
  return (href) => {
    if (!href.startsWith("/") || OTHER_SITE.test(href)) return href;
    const end = href.search(/[?#]/);
    const path = end === -1 ? href : href.slice(0, end);
    const hash = href.indexOf("#");
    const fragment = hash === -1 ? "" : href.slice(hash);
    const pagePath = path.replace(/(.)\/+$/, "$1");
    if (FILE_NAME.test(path) && !isPage(pagePath)) {
      return siteAddress(href, base, origin);
    }
    const target = markdownLink(pagePath);
    if (!target) return siteAddress(path, base, origin) + fragment;
    const kept = target.api && fragment.startsWith("#m-") ? "" : fragment;
    return siteAddress(markdownAddress(target.path), base, origin) + kept;
  };
}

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
  return [
    ...new Set([
      ...(citedKeys(value).length > 0 ? [DEFAULT_BIBLIOGRAPHY_PATH] : []),
      ...bibliographyBlockPaths(value),
    ]),
  ];
}
