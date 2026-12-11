import { mapProse } from "./fences";

const TABLE_LINE = /\|/;
const CAPTION_RE = /^:\s+(.+?)\s*\{#(tbl-[A-Za-z0-9][\w-]*)\}\s*$/;

/**
 * Wrap Quarto labeled tables — a Markdown table followed by a caption line
 * `: Caption {#tbl-id}` — into an MDC `::docyard-table{id caption}` block (the
 * Markdown table renders inside the component's slot). Quarto's caption syntax
 * is otherwise not parsed, and the `{#tbl-id}` label would be lost. Tables
 * without such a caption are left untouched.
 */
export function transformTables(markdown: string): string {
  // Skip fenced code blocks so documented table syntax stays verbatim.
  return mapProse(markdown, transformTablesProse);
}

function transformTablesProse(markdown: string): string {
  const lines = markdown.split("\n");
  const out: string[] = [];
  let i = 0;
  while (i < lines.length) {
    const line = lines[i] ?? "";
    const isTableLine = TABLE_LINE.test(line) && line.trim() !== "";
    if (!isTableLine) {
      out.push(line);
      i++;
      continue;
    }
    const table: string[] = [];
    let cur = lines[i] ?? "";
    while (i < lines.length && TABLE_LINE.test(cur) && cur.trim() !== "") {
      table.push(cur);
      i++;
      cur = lines[i] ?? "";
    }
    let j = i;
    while (j < lines.length && (lines[j] ?? "").trim() === "") j++;
    const cap = j < lines.length ? CAPTION_RE.exec(lines[j] ?? "") : null;
    if (cap) {
      const caption = (cap[1] ?? "").replace(/"/g, "&quot;");
      out.push(`::docyard-table{id="${cap[2]}" caption="${caption}"}`, "");
      out.push(...table);
      out.push("", "::");
      i = j + 1;
    } else {
      out.push(...table);
    }
  }
  return out.join("\n");
}
