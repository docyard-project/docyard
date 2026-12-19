import type { DocyardFile, DocyardKind } from "../types/docyard-api";
import { displayPath } from "./apiId";
import { apiLinkHref, type ApiMount } from "./apiRoute";
import { isListed } from "./apiNav";

/** One searchable API symbol. */
export interface ApiSearchEntry {
  /** API name (the URL segment after /api/). */
  api: string;
  apiTitle: string;
  name: string;
  /** Path in the language's own notation, root first ("a::b" for Rust). */
  qualified: string;
  kind: DocyardKind;
  /** The summary as plain text. */
  summary: string;
  /** The page of the symbol. */
  href: string;
}

/** Inline Markdown reduced to the text a reader sees. */
export function plainText(markdown: string | undefined): string {
  if (!markdown) return "";
  return markdown
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/(\*\*|__|\*|_|`)/g, "")
    .replace(/\\([\\`*_{}[\]()#+\-.!<>|])/g, "$1")
    .replace(/\s+/g, " ")
    .trim();
}

/**
 * The search entries of a file whose pages live at `mount`: every listed item
 * except the root.
 */
export function buildApiSearchEntries(
  file: DocyardFile,
  mount: ApiMount,
): ApiSearchEntry[] {
  const apiTitle = file.title || file.name;
  const out: ApiSearchEntry[] = [];
  for (const item of file.items) {
    if (item.id === file.root || !isListed(item)) continue;
    out.push({
      api: file.name,
      apiTitle,
      name: item.name,
      qualified: displayPath(file.language, item.path),
      kind: item.kind,
      summary: plainText(item.summary),
      href: apiLinkHref(mount, item.id),
    });
  }
  return out;
}

/** Order in which kinds win a tie: the things people look up first. */
const KIND_RANK: Partial<Record<DocyardKind, number>> = {
  class: 0,
  struct: 0,
  enum: 0,
  interface: 0,
  trait: 0,
  component: 0,
  function: 1,
  macro: 1,
  operation: 1,
  typealias: 2,
  schema: 2,
  module: 3,
  namespace: 3,
  method: 4,
  constructor: 4,
  property: 5,
  constant: 5,
  variable: 5,
};

function scoreEntry(entry: ApiSearchEntry, needle: string): number {
  const name = entry.name.toLowerCase();
  const qualified = entry.qualified.toLowerCase();
  if (name === needle) return 0;
  if (name.startsWith(needle)) return 1;
  if (name.includes(needle)) return 2;
  if (qualified.includes(needle)) return 3;
  if (entry.summary.toLowerCase().includes(needle)) return 4;
  return -1;
}

/**
 * Entries matching `term`, best first: an exact name, a name prefix, a name
 * containing the term, the qualified path, then the summary. Ties go to types
 * and functions, then to the shorter path.
 */
export function searchApiEntries(
  entries: readonly ApiSearchEntry[],
  term: string,
  limit = 20,
): ApiSearchEntry[] {
  const needle = term.trim().toLowerCase();
  if (!needle) return [];
  const scored: { entry: ApiSearchEntry; score: number }[] = [];
  for (const entry of entries) {
    const score = scoreEntry(entry, needle);
    if (score >= 0) scored.push({ entry, score });
  }
  scored.sort(
    (a, b) =>
      a.score - b.score ||
      (KIND_RANK[a.entry.kind] ?? 6) - (KIND_RANK[b.entry.kind] ?? 6) ||
      a.entry.qualified.length - b.entry.qualified.length,
  );
  return scored.slice(0, limit).map((s) => s.entry);
}

/** The label under which a palette lists an entry's kind and summary. */
export function entryDescription(entry: ApiSearchEntry): string {
  return entry.summary ? `${entry.kind}: ${entry.summary}` : entry.kind;
}
