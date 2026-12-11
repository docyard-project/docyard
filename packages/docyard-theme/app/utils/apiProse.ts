import { exampleFence } from "./apiExamples";

// Fields that hold Markdown in an API file. A "text" field is Markdown only
// inside an example; elsewhere it names a reference, base, or decorator.
const PROSE_KEYS = new Set([
  "summary",
  "description",
  "doc",
  "message",
  "markdown",
]);
// Subtrees without prose.
const SKIPPED_KEYS = new Set(["refs", "bases", "see", "decorators", "source"]);

function isExample(value: Record<string, unknown>): boolean {
  return typeof value.code === "string" && typeof value.language === "string";
}

function walk(value: unknown, out: Set<string>): void {
  if (Array.isArray(value)) {
    for (const entry of value) walk(entry, out);
    return;
  }
  if (value === null || typeof value !== "object") return;
  const record = value as Record<string, unknown>;
  if (isExample(record)) {
    out.add(
      exampleFence({
        code: record.code as string,
        language: record.language as string,
      }),
    );
    if (typeof record.text === "string") out.add(record.text);
    return;
  }
  for (const [key, child] of Object.entries(record)) {
    if (SKIPPED_KEYS.has(key)) continue;
    if (PROSE_KEYS.has(key) && typeof child === "string") out.add(child);
    else walk(child, out);
  }
}

/**
 * Every Markdown string in the given parts of an API view (items, member
 * lists, and anything nested in them), plus a fenced block for each example's
 * code, so a page parses all of its prose in one pass. Empty strings are left
 * out.
 */
export function collectProse(...parts: unknown[]): string[] {
  const out = new Set<string>();
  for (const part of parts) walk(part, out);
  out.delete("");
  return [...out];
}
