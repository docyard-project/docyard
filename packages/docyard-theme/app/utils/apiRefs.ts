import type { DocyardRef } from "../types/docyard-api";

/** A piece of a type or signature string, linked when it resolves. */
export interface TextPart {
  text: string;
  /** Item id the text names. */
  id?: string;
  /** External documentation URL the text names. */
  url?: string;
}

const IDENT = /[\p{L}\p{N}_$]/u;

/**
 * Split a signature or type string into parts, linking every occurrence of an
 * item ref's text at identifier boundaries, longest text first (so
 * "ops::Area" wins over "Area"). Text that resolves to nothing stays plain.
 */
export function linkifyTypeText(
  text: string,
  refs: readonly DocyardRef[] | undefined,
): TextPart[] {
  const candidates = [...(refs ?? [])]
    .filter((r) => r.text !== "" && (r.id || r.url))
    .sort((a, b) => b.text.length - a.text.length);
  if (candidates.length === 0) return text === "" ? [] : [{ text }];

  const parts: TextPart[] = [];
  let plain = "";
  const flush = () => {
    if (plain !== "") parts.push({ text: plain });
    plain = "";
  };
  let i = 0;
  while (i < text.length) {
    const before = i === 0 ? "" : (text[i - 1] ?? "");
    const hit =
      before !== "" && IDENT.test(before)
        ? undefined
        : candidates.find((r) => {
            if (!text.startsWith(r.text, i)) return false;
            const after = text[i + r.text.length] ?? "";
            return after === "" || !IDENT.test(after);
          });
    if (hit) {
      flush();
      parts.push({ text: hit.text, id: hit.id, url: hit.url });
      i += hit.text.length;
    } else {
      plain += text[i];
      i += 1;
    }
  }
  flush();
  return parts;
}

/**
 * The links of an item's `see` list that a section's Markdown does not already
 * link (to the documented item or to the same URL), so a "See also" section
 * that lists its targets with notes is not followed by the same list again.
 */
export function unlinkedSee(
  links: readonly DocyardRef[],
  markdown: string,
): DocyardRef[] {
  return links.filter((link) => {
    if (link.id) return !markdown.includes(`(docyard:${link.id})`);
    if (link.url) return !markdown.includes(`(${link.url})`);
    return true;
  });
}
