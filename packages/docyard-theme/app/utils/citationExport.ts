import type { BibEntry } from "../composables/useBibliography";

const BIBTEX_FIELD_ORDER: (keyof BibEntry)[] = [
  "author",
  "title",
  "journal",
  "booktitle",
  "publisher",
  "year",
  "volume",
  "number",
  "pages",
  "doi",
  "url",
  "institution",
  "edition",
  "note",
];

/** Serialize a BibEntry back to a BibTeX record (reverse of the parser in useBibliography.ts). */
export function toBibtex(entry: BibEntry): string {
  const fields = BIBTEX_FIELD_ORDER.filter((f) => entry[f] != null).map(
    (f) => `  ${f} = "${entry[f]}"`,
  );
  return `@${entry.type}{${entry.key},\n${fields.join(",\n")}\n}`;
}

function risAuthors(author: string | undefined): string[] {
  if (!author) return [];
  return author
    .split(/\s+and\s+/i)
    .map((s) => s.trim())
    .filter(Boolean);
}

const RIS_TYPE: Record<string, string> = {
  article: "JOUR",
  inproceedings: "CONF",
  incollection: "CHAP",
  book: "BOOK",
  phdthesis: "THES",
  mastersthesis: "THES",
  techreport: "RPRT",
  misc: "GEN",
};

/** Serialize a BibEntry to the RIS reference-manager format. */
export function toRis(entry: BibEntry): string {
  const lines: string[] = [];
  lines.push(`TY  - ${RIS_TYPE[entry.type] ?? "GEN"}`);
  for (const author of risAuthors(entry.author)) lines.push(`AU  - ${author}`);
  if (entry.title) lines.push(`TI  - ${entry.title}`);
  if (entry.journal) lines.push(`JO  - ${entry.journal}`);
  if (entry.booktitle) lines.push(`T2  - ${entry.booktitle}`);
  if (entry.publisher) lines.push(`PB  - ${entry.publisher}`);
  if (entry.year) lines.push(`PY  - ${entry.year}`);
  if (entry.volume) lines.push(`VL  - ${entry.volume}`);
  if (entry.number) lines.push(`IS  - ${entry.number}`);
  if (entry.pages) {
    const [start, end] = entry.pages.split(/[–-]/);
    if (start) lines.push(`SP  - ${start.trim()}`);
    if (end) lines.push(`EP  - ${end.trim()}`);
  }
  if (entry.doi) lines.push(`DO  - ${entry.doi}`);
  if (entry.url) lines.push(`UR  - ${entry.url}`);
  lines.push("ER  - ");
  return lines.join("\n");
}
