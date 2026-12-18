// The blog and papers listings as Markdown: every entry, in the order of the
// HTML pages. Tag and page queries of the blog page do not apply.
import type { Heading, PhrasingContent, Root } from "mdast";
import { newestFirst } from "../../app/utils/newestFirst";
import { mdastToMarkdown } from "./content";
import {
  blogCardLine,
  lineList,
  link,
  paragraph,
  text,
  type FlowContent,
  type LinkFn,
} from "./handlers";

export interface ListingEntry {
  path: string;
  title: string;
  description?: string;
  meta?: Record<string, unknown>;
}

interface PaperData {
  title?: string;
  authors?: { name: string }[];
  venue?: string;
  date?: string;
}

// "- [title](link): date. description" for each post, newest first.
export function blogListing(
  posts: readonly ListingEntry[],
  linkFn: LinkFn,
): string {
  const lines = newestFirst(posts, dateOf).map((post) =>
    blogCardLine(
      {
        path: post.path,
        title: post.title,
        date: dateOf(post),
        description: post.description,
      },
      linkFn,
    ),
  );
  return listing("Blog", lines, "No posts yet.");
}

// "- [title](link): authors. venue, date." for each paper, newest first.
export function papersListing(
  papers: readonly ListingEntry[],
  linkFn: LinkFn,
): string {
  const lines = newestFirst(papers, (entry) => paperOf(entry)?.date).map(
    (entry): PhrasingContent[] => {
      const paper = paperOf(entry);
      const line: PhrasingContent[] = [
        link(linkFn(entry.path), paper?.title ?? entry.title),
      ];
      const authors = (paper?.authors ?? []).map((a) => a.name).join(", ");
      const where = [paper?.venue, paper?.date].filter(Boolean).join(", ");
      const rest = [authors, where]
        .filter(Boolean)
        .map((part) => `${part}.`)
        .join(" ");
      if (rest) line.push(text(`: ${rest}`));
      return line;
    },
  );
  return listing("Papers", lines, "No papers yet.");
}

function dateOf(entry: ListingEntry): string | undefined {
  const date = entry.meta?.date;
  return typeof date === "string" ? date : undefined;
}

function paperOf(entry: ListingEntry): PaperData | undefined {
  const paper = entry.meta?.paper;
  return paper && typeof paper === "object" ? (paper as PaperData) : undefined;
}

function listing(
  title: string,
  lines: PhrasingContent[][],
  empty: string,
): string {
  const children: FlowContent[] = [
    { type: "heading", depth: 1, children: [text(title)] } as Heading,
    ...(lines.length > 0 ? lineList(lines) : [paragraph(empty)]),
  ];
  return mdastToMarkdown({ type: "root", children } as Root);
}
