import type { BibEntry } from "./bibtex";
import type { MinimarkChild } from "./leadParagraph";

export type CslStyle = "apa" | "chicago" | "ieee" | "vancouver" | "mla";

// The file citations read their entries from, and the default path of the
// bibliography blocks.
export const DEFAULT_BIBLIOGRAPHY_PATH = "/references.bib";

// Whether a style labels a bibliography entry and a citation with its number
// ("[1]") rather than its key.
export function isNumberedCslStyle(
  style: CslStyle | null | undefined,
): boolean {
  return style === "ieee" || style === "vancouver";
}

interface Author {
  last: string;
  first: string;
}

function parseAuthors(raw: string): Author[] {
  return raw
    .split(/\s+and\s+/i)
    .map((s) => s.trim())
    .filter(Boolean)
    .map((s) => {
      const comma = s.indexOf(",");
      if (comma !== -1) {
        return {
          last: s.slice(0, comma).trim(),
          first: s.slice(comma + 1).trim(),
        };
      }
      const parts = s.split(/\s+/);
      const last = parts.pop() ?? "";
      return { last, first: parts.join(" ") };
    });
}

function initials(first: string): string {
  return first
    .split(/\s+/)
    .filter(Boolean)
    .map((p) => p[0]!.toUpperCase() + ".")
    .join(" ");
}

// ── APA ─────────────────────────────────────────────────────────────────────

function apaAuthors(authors: Author[]): string {
  const fmt = (a: Author) =>
    a.first ? `${a.last}, ${initials(a.first)}` : a.last;
  if (authors.length === 1) return fmt(authors[0]!);
  if (authors.length === 2) return `${fmt(authors[0]!)} & ${fmt(authors[1]!)}`;
  if (authors.length <= 20) {
    const rest = authors.slice(0, -1).map(fmt).join(", ");
    return `${rest}, & ${fmt(authors[authors.length - 1]!)}`;
  }
  return (
    authors.slice(0, 19).map(fmt).join(", ") +
    ", ... " +
    fmt(authors[authors.length - 1]!)
  );
}

function apaInlineAuthors(authors: Author[]): string {
  if (!authors.length) return "";
  if (authors.length === 1) return authors[0]!.last;
  if (authors.length === 2) return `${authors[0]!.last} & ${authors[1]!.last}`;
  return `${authors[0]!.last} et al.`;
}

export function apaEntry(e: BibEntry): string {
  const authors = e.author ? parseAuthors(e.author) : [];
  const who = authors.length ? apaAuthors(authors) : "[Author unknown]";
  const year = e.year ? ` (${e.year}).` : "";
  const title = e.title ? ` ${e.title}.` : "";
  let venue = "";
  if (e.journal) {
    venue = ` *${e.journal}*`;
    if (e.volume) venue += `, *${e.volume}*`;
    if (e.number) venue += `(${e.number})`;
    if (e.pages) venue += `, ${e.pages}`;
    venue += ".";
  } else if (e.booktitle) {
    venue = ` In *${e.booktitle}*`;
    if (e.pages) venue += ` (pp. ${e.pages})`;
    venue += ".";
  } else if (e.publisher) {
    venue = ` ${e.publisher}.`;
  } else if (e.institution) {
    venue = ` ${e.institution}.`;
  }
  const doi = e.doi ? ` https://doi.org/${e.doi}` : e.url ? ` ${e.url}` : "";
  return `${who}${year}${title}${venue}${doi}`.trim();
}

export function apaInline(e: BibEntry): string {
  const authors = e.author ? parseAuthors(e.author) : [];
  const who = authors.length ? apaInlineAuthors(authors) : "?";
  const year = e.year ?? "n.d.";
  return `(${who}, ${year})`;
}

// ── Chicago author-date ──────────────────────────────────────────────────────

function chicagoInlineAuthors(authors: Author[]): string {
  if (!authors.length) return "";
  if (authors.length === 1) return authors[0]!.last;
  if (authors.length === 2)
    return `${authors[0]!.last} and ${authors[1]!.last}`;
  return `${authors[0]!.last} et al.`;
}

function chicagoBibAuthors(authors: Author[]): string {
  if (!authors.length) return "";
  const fmt1 = (a: Author) => (a.first ? `${a.last}, ${a.first}` : a.last);
  const fmtN = (a: Author) => (a.first ? `${a.first} ${a.last}` : a.last);
  if (authors.length === 1) return fmt1(authors[0]!);
  return [fmt1(authors[0]!), ...authors.slice(1).map(fmtN)].join(", and ");
}

export function chicagoEntry(e: BibEntry): string {
  const authors = e.author ? parseAuthors(e.author) : [];
  const who = authors.length ? chicagoBibAuthors(authors) + "." : "";
  const year = e.year ? ` ${e.year}.` : "";
  const title = e.title ? ` "${e.title}."` : "";
  let venue = "";
  if (e.journal) {
    venue = ` *${e.journal}*`;
    if (e.volume) venue += ` ${e.volume}`;
    if (e.number) venue += `, no. ${e.number}`;
    if (e.pages) venue += `: ${e.pages}`;
    venue += ".";
  } else if (e.booktitle) {
    venue = ` In *${e.booktitle}*`;
    if (e.pages) venue += `, ${e.pages}`;
    venue += ".";
  } else if (e.publisher) {
    venue = ` ${e.publisher}.`;
  } else if (e.institution) {
    venue = ` ${e.institution}.`;
  }
  const doi = e.doi ? ` https://doi.org/${e.doi}.` : e.url ? ` ${e.url}.` : "";
  return `${who}${year}${title}${venue}${doi}`.trim();
}

export function chicagoInline(e: BibEntry): string {
  const authors = e.author ? parseAuthors(e.author) : [];
  const who = authors.length ? chicagoInlineAuthors(authors) : "?";
  const year = e.year ?? "n.d.";
  return `(${who} ${year})`;
}

// ── IEEE ─────────────────────────────────────────────────────────────────────

function ieeeAuthors(authors: Author[]): string {
  const fmt = (a: Author) =>
    a.first ? `${initials(a.first)} ${a.last}` : a.last;
  if (authors.length <= 3) return authors.map(fmt).join(" and ");
  return fmt(authors[0]!) + " et al.";
}

export function ieeeEntry(e: BibEntry): string {
  const authors = e.author ? parseAuthors(e.author) : [];
  const who = authors.length ? ieeeAuthors(authors) + "," : "";
  const title = e.title ? ` "${e.title},"` : "";
  let venue = "";
  if (e.journal) {
    venue = ` *${e.journal}*`;
    if (e.volume) venue += `, vol. ${e.volume}`;
    if (e.number) venue += `, no. ${e.number}`;
    if (e.pages) venue += `, pp. ${e.pages}`;
    if (e.year) venue += `, ${e.year}`;
    venue += ".";
  } else if (e.booktitle) {
    venue = ` in *${e.booktitle}*`;
    if (e.pages) venue += `, pp. ${e.pages}`;
    if (e.year) venue += `, ${e.year}`;
    venue += ".";
  } else if (e.publisher) {
    venue = ` ${e.publisher}`;
    if (e.year) venue += `, ${e.year}`;
    venue += ".";
  } else if (e.year) {
    venue = ` ${e.year}.`;
  }
  const doi = e.doi
    ? ` doi: ${e.doi}.`
    : e.url
      ? ` [Online]. Available: ${e.url}.`
      : "";
  return `${who}${title}${venue}${doi}`.trim();
}

// ── Vancouver ────────────────────────────────────────────────────────────────

function vancouverAuthors(authors: Author[]): string {
  const fmt = (a: Author) =>
    a.first ? `${a.last} ${initials(a.first).replace(/\.\s*/g, "")}` : a.last;
  if (authors.length <= 6) return authors.map(fmt).join(", ");
  return authors.slice(0, 6).map(fmt).join(", ") + ", et al";
}

export function vancouverEntry(e: BibEntry): string {
  const authors = e.author ? parseAuthors(e.author) : [];
  const who = authors.length ? vancouverAuthors(authors) + "." : "";
  const title = e.title ? ` ${e.title}.` : "";
  let venue = "";
  if (e.journal) {
    venue = ` ${e.journal}.`;
    if (e.year) venue += ` ${e.year}`;
    if (e.volume) venue += `;${e.volume}`;
    if (e.number) venue += `(${e.number})`;
    if (e.pages) venue += `:${e.pages}`;
    venue += ".";
  } else if (e.booktitle) {
    venue = ` In: ${e.booktitle}.`;
    if (e.publisher) venue += ` ${e.publisher};`;
    if (e.year) venue += ` ${e.year}`;
    if (e.pages) venue += `. p. ${e.pages}`;
    venue += ".";
  } else if (e.publisher) {
    venue = ` ${e.publisher};`;
    if (e.year) venue += ` ${e.year}`;
    venue += ".";
  } else if (e.year) {
    venue = ` ${e.year}.`;
  }
  const doi = e.doi
    ? ` doi:${e.doi}.`
    : e.url
      ? ` Available from: ${e.url}.`
      : "";
  return `${who}${title}${venue}${doi}`.trim();
}

// ── MLA ──────────────────────────────────────────────────────────────────────

function mlaAuthors(authors: Author[]): string {
  const fmt1 = (a: Author) => (a.first ? `${a.last}, ${a.first}` : a.last);
  const fmtN = (a: Author) => (a.first ? `${a.first} ${a.last}` : a.last);
  if (authors.length === 1) return fmt1(authors[0]!);
  if (authors.length === 2)
    return `${fmt1(authors[0]!)}, and ${fmtN(authors[1]!)}`;
  if (authors.length === 3)
    return `${fmt1(authors[0]!)}, ${fmtN(authors[1]!)}, and ${fmtN(authors[2]!)}`;
  return `${fmt1(authors[0]!)}, et al`;
}

function mlaInlineAuthors(authors: Author[]): string {
  if (!authors.length) return "";
  if (authors.length <= 2) return authors.map((a) => a.last).join(" and ");
  return authors[0]!.last + " et al.";
}

export function mlaEntry(e: BibEntry): string {
  const authors = e.author ? parseAuthors(e.author) : [];
  const who = authors.length ? mlaAuthors(authors) + "." : "";
  const title = e.title ? ` "${e.title}."` : "";
  let venue = "";
  if (e.journal) {
    venue = ` *${e.journal}*`;
    if (e.volume) venue += `, vol. ${e.volume}`;
    if (e.number) venue += `, no. ${e.number}`;
    if (e.year) venue += `, ${e.year}`;
    if (e.pages) venue += `, pp. ${e.pages}`;
    venue += ".";
  } else if (e.booktitle) {
    venue = ` *${e.booktitle}*`;
    if (e.pages) venue += `, pp. ${e.pages}`;
    if (e.year) venue += `, ${e.year}`;
    venue += ".";
  } else if (e.publisher) {
    venue = ` ${e.publisher}`;
    if (e.year) venue += `, ${e.year}`;
    venue += ".";
  } else if (e.year) {
    venue = ` ${e.year}.`;
  }
  const doi = e.doi ? ` https://doi.org/${e.doi}.` : e.url ? ` ${e.url}.` : "";
  return `${who}${title}${venue}${doi}`.trim();
}

export function mlaInline(e: BibEntry): string {
  const authors = e.author ? parseAuthors(e.author) : [];
  const who = authors.length ? mlaInlineAuthors(authors) : "?";
  return `(${who})`;
}

// ── Public API ───────────────────────────────────────────────────────────────

/**
 * Format a bibliography entry as a string for the given CSL style.
 * The number of a numbered style is the bibliography's label, not part of
 * the entry.
 */
export function formatBibEntry(
  e: BibEntry,
  style: CslStyle | null | undefined,
): string {
  switch (style) {
    case "apa":
      return apaEntry(e);
    case "chicago":
      return chicagoEntry(e);
    case "ieee":
      return ieeeEntry(e);
    case "vancouver":
      return vancouverEntry(e);
    case "mla":
      return mlaEntry(e);
    default:
      return defaultEntry(e);
  }
}

/**
 * Format the inline citation label for the given CSL style.
 * Returns e.g. "(Smith, 2023)" for APA or "[3]" for IEEE.
 */
export function formatInlineCite(
  e: BibEntry,
  style: CslStyle | null | undefined,
  num: number,
): string {
  switch (style) {
    case "apa":
      return apaInline(e);
    case "chicago":
      return chicagoInline(e);
    case "ieee":
      return `[${num}]`;
    case "vancouver":
      return `[${num}]`;
    case "mla":
      return mlaInline(e);
    default:
      return `[${e.key}]`;
  }
}

// ── Default style ────────────────────────────────────────────────────────────

function defaultEntry(e: BibEntry): string {
  let s = "";
  if (e.author) s += `${e.author}. `;
  if (e.title) s += `"${e.title}." `;
  if (e.journal) {
    s += `*${e.journal}*`;
    if (e.volume) s += `, vol. ${e.volume}`;
    if (e.number) s += `(${e.number})`;
    if (e.pages) s += `, pp. ${e.pages}`;
    s += ". ";
  } else if (e.booktitle) {
    s += `In *${e.booktitle}*`;
    if (e.pages) s += `, pp. ${e.pages}`;
    s += ". ";
  } else if (e.publisher) {
    s += `${e.publisher}. `;
  }
  if (e.year) s += `${e.year}. `;
  if (e.doi) s += `doi:${e.doi}. `;
  return s.trim();
}

/**
 * The href a `@key` citation links to, or null when nothing on the site
 * lists the entry.
 *
 * `base` is `docyard.bibliographyPath` from app config: a dedicated references
 * page for sites whose citations are spread across many pages. Empty (the
 * default) links to a same-page anchor, which exists only when a
 * `::bibliography` or `::full-bibliography` block of the citing page lists the
 * entry (`listed`, from listedCitationKeys); otherwise the citation is a plain
 * label.
 */
export function citationHref(
  base: string,
  key: string,
  listed: boolean,
): string | null {
  const anchor = `#ref-${key}`;
  if (base) return `${base.replace(/\/+$/, "")}${anchor}`;
  return listed ? anchor : null;
}

// The keys a page's bibliography blocks can list: every entry of the files
// they read (bibliographyBlockPaths), skipping files that did not load. A
// block renders an anchor only for a key its file holds.
export function listedCitationKeys(
  files: Iterable<readonly BibEntry[] | null | undefined>,
): Set<string> {
  const keys = new Set<string>();
  for (const entries of files) {
    for (const entry of entries ?? []) keys.add(entry.key);
  }
  return keys;
}

// The file of each bibliography and full bibliography block in a body, in
// tree order, each once.
export function bibliographyBlockPaths(
  value: readonly MinimarkChild[],
): string[] {
  const paths: string[] = [];
  const visit = (node: MinimarkChild) => {
    if (typeof node === "string" || !Array.isArray(node)) return;
    const [tag, props, ...children] = node;
    if (tag === "bibliography" || tag === "full-bibliography") {
      const path =
        typeof props?.path === "string"
          ? props.path
          : DEFAULT_BIBLIOGRAPHY_PATH;
      if (!paths.includes(path)) paths.push(path);
    }
    children.forEach(visit);
  };
  value.forEach(visit);
  return paths;
}
