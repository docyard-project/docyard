// A stored page body as GitHub-flavored Markdown with math:
// the minimark tree becomes hast, hast becomes mdast through one handler per
// component, and mdast becomes text.
import { toMdast } from "hast-util-to-mdast";
import type { Root } from "mdast";
import { gfmToMarkdown } from "mdast-util-gfm";
import { mathToMarkdown } from "mdast-util-math";
import { toMarkdown } from "mdast-util-to-markdown";
import type { BibEntry } from "../../app/utils/bibtex";
import type { CrossrefEntry } from "../../app/utils/crossrefIndex";
import {
  bibliographyBlockPaths,
  listedCitationKeys,
  type CslStyle,
} from "../../app/utils/csl";
import type { MinimarkChild } from "../../app/utils/leadParagraph";
import { markdownHandlers, prepareHast } from "./handlers";
import { citedKeys } from "./links";
import { minimarkToHast } from "./tree";

// A site of the family the page belongs to, as appConfig.docyard.family.sites
// holds it.
export interface FamilySite {
  label: string;
  // The site's address, as the root's docyard.toml writes it.
  to: string;
  description?: string;
  icon?: string;
}

export interface ConvertContext {
  // The page's own path, for anchors and per-page numbers.
  path: string;
  crossrefs: ReadonlyMap<string, CrossrefEntry>;
  // The entries of each bibliography file the body reads, by public path
  // (bibliographyPaths in links.ts lists them); a file missing here failed
  // to load. Citations read DEFAULT_BIBLIOGRAPHY_PATH.
  bibliographies: ReadonlyMap<string, readonly BibEntry[]>;
  // appConfig.docyard.csl
  csl: CslStyle | null;
  // appConfig.docyard.bibliographyPath
  bibliographyPath: string;
  // The address a site link or file gets in Markdown.
  link: (href: string) => string;
  // appConfig.docyard.family.sites, for docyard-family-sites; empty on a
  // site without a family.
  familySites: readonly FamilySite[];
}

// The mdast of a body, for callers that put more nodes around it.
export function bodyToMdast(
  value: readonly MinimarkChild[],
  ctx: ConvertContext,
): Root {
  const tree = minimarkToHast(value);
  // Citations are numbered by first citation in the page, as the HTML
  // numbers them in render order, and link on the page only to the entries
  // its bibliography blocks list.
  const handlers = markdownHandlers(
    ctx,
    citedKeys(value),
    listedCitationKeys(
      bibliographyBlockPaths(value).map((path) => ctx.bibliographies.get(path)),
    ),
  );
  prepareHast(tree, handlers);
  return toMdast(tree, { handlers }) as Root;
}

export function mdastToMarkdown(tree: Root): string {
  return toMarkdown(tree, {
    extensions: [gfmToMarkdown(), mathToMarkdown()],
    bullet: "-",
    fence: "`",
    fences: true,
    rule: "-",
    emphasis: "*",
    strong: "*",
  });
}

export function bodyToMarkdown(
  value: readonly MinimarkChild[],
  ctx: ConvertContext,
): string {
  return mdastToMarkdown(bodyToMdast(value, ctx));
}
