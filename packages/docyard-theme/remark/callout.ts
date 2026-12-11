import { splitFences } from "./fences";

const CALLOUT_TYPES = ["note", "tip", "warning", "important", "caution"];
const OPEN_RE = /^:{3,}\s*\{(.*)\}\s*$/;
const CLOSE_RE = /^:{3,}\s*$/;
// Pandoc attribute values may be double-quoted, single-quoted, or bare.
const TITLE_RE = /\btitle=(?:"([^"]*)"|'([^']*)'|([^\s}]+))/;
const COLLAPSE_RE = /\bcollapse=(?:"([^"]*)"|'([^']*)'|([^\s}]+))/;

/** Pull `type` (from `.callout-<type>`) plus optional title/collapse out of a Pandoc attribute string. */
function parseCalloutAttrs(attrs: string): string | null {
  const type = CALLOUT_TYPES.find((t) =>
    new RegExp(`\\.callout-${t}(?![\\w-])`).test(attrs),
  );
  if (!type) return null;
  let out = `type="${type}"`;
  const title = TITLE_RE.exec(attrs);
  if (title) {
    const value = title[1] ?? title[2] ?? title[3] ?? "";
    out += ` title="${value.replace(/"/g, "&quot;")}"`;
  }
  const collapse = COLLAPSE_RE.exec(attrs);
  if (collapse) {
    const value = collapse[1] ?? collapse[2] ?? collapse[3] ?? "";
    out += ` collapse="${value.replace(/"/g, "&quot;")}"`;
  }
  return out;
}

/**
 * Rewrite Quarto callout fenced divs (`::: {.callout-note}` ... `:::`) into MDC
 * block-component syntax (`::docyard-callout{type="note"}` ... `::`). Fenced
 * code blocks pass through verbatim, and because a callout may *contain* a
 * code block, the open/close pairing state persists across code segments.
 * Nested callouts are not supported in v1.
 */
export function transformCallouts(markdown: string): string {
  const stack: boolean[] = []; // true = a converted callout awaiting its close
  return splitFences(markdown)
    .map((seg) => (seg.code ? seg.text : transformLines(seg.text, stack)))
    .join("\n");
}

function transformLines(text: string, stack: boolean[]): string {
  const out = text.split("\n").map((line) => {
    const open = OPEN_RE.exec(line);
    if (open) {
      const attrs = parseCalloutAttrs(open[1] ?? "");
      if (attrs) {
        stack.push(true);
        return `::docyard-callout{${attrs}}`;
      }
      stack.push(false);
      return line;
    }
    if (CLOSE_RE.test(line) && stack.length > 0) {
      return stack.pop() ? "::" : line;
    }
    return line;
  });
  return out.join("\n");
}
