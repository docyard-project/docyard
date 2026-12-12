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

// Alert types without a style of their own take the style of the nearest
// built-in type and keep their name as the title. The names cover the
// Obsidian callout types; any other name renders as a note.
const ALERT_STYLE: Record<string, string> = {
  abstract: "note",
  summary: "note",
  tldr: "note",
  info: "note",
  todo: "note",
  question: "note",
  help: "note",
  faq: "note",
  example: "note",
  quote: "note",
  cite: "note",
  hint: "tip",
  success: "tip",
  check: "tip",
  done: "tip",
  attention: "warning",
  danger: "caution",
  error: "caution",
  failure: "caution",
  fail: "caution",
  missing: "caution",
  bug: "caution",
};
const ALERT_RE = /^(\s*)>\s?\[!([A-Za-z][\w-]*)\]([+-]?)(?:[ \t]+(.*?))?\s*$/;
const QUOTE_RE = /^\s*>/;

function quoteAttr(value: string): string {
  return value.replace(/"/g, "&quot;");
}

/**
 * Rewrite alert blockquotes into MDC callouts. Both the GitHub form
 * (`> [!NOTE]` through `> [!CAUTION]`) and the Obsidian form, which adds a
 * title after the marker and `-` or `+` for a collapsed or expanded fold,
 * are read, in any letter case. The marker must open the blockquote, and
 * the callout ends where the blockquote ends. Fenced code outside the
 * blockquote passes through verbatim.
 */
export function transformAlerts(markdown: string): string {
  return splitFences(markdown)
    .map((seg) => (seg.code ? seg.text : alertLines(seg.text)))
    .join("\n");
}

function alertLines(text: string): string {
  const lines = text.split("\n");
  const out: string[] = [];
  let inQuote = false;
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]!;
    const alert = inQuote ? null : ALERT_RE.exec(line);
    if (!alert) {
      inQuote = QUOTE_RE.test(line) || (inQuote && line.trim() !== "");
      out.push(line);
      continue;
    }
    const indent = alert[1] ?? "";
    const name = (alert[2] ?? "").toLowerCase();
    const builtin = CALLOUT_TYPES.includes(name);
    const type = builtin ? name : (ALERT_STYLE[name] ?? "note");
    const title =
      alert[4] || (builtin ? "" : name.charAt(0).toUpperCase() + name.slice(1));
    let attrs = `type="${type}"`;
    if (title) attrs += ` title="${quoteAttr(title)}"`;
    if (alert[3]) attrs += ` collapse="${alert[3] === "-" ? "true" : "false"}"`;
    out.push(`${indent}::docyard-callout{${attrs}}`);
    // The body: quoted lines, plus lazy continuation lines of a paragraph.
    let prevBlank = false;
    while (i + 1 < lines.length) {
      const next = lines[i + 1]!;
      if (QUOTE_RE.test(next)) {
        const body = next.replace(/^\s*>\s?/, "");
        out.push(body === "" ? "" : indent + body);
        prevBlank = body.trim() === "";
      } else if (next.trim() !== "" && !prevBlank) {
        out.push(indent + next.trimStart());
      } else break;
      i++;
    }
    out.push(`${indent}::`);
  }
  return out.join("\n");
}
