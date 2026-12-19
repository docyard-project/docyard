import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

// What the page announces and which actions it offers are tested on
// app/utils/pageMarkdown.ts; this checks only that every page type uses them.
const pagesDir = join(
  dirname(fileURLToPath(import.meta.url)),
  "..",
  "app",
  "pages",
);
const read = (path: string) => readFileSync(join(pagesDir, path), "utf8");
const count = (text: string, needle: string) => text.split(needle).length - 1;

describe("page actions", () => {
  it("shows the row on every page type", () => {
    // One row per branch of a page: the docs branch and the five page type
    // templates; the landing's paper, column, and full-width layouts; both
    // layouts of the API page (an OpenAPI index passes it to DocsOpenApi).
    const rows: Record<string, number> = {
      "[...slug].vue": 6,
      "index.vue": 3,
      "blog/index.vue": 1,
      "papers/index.vue": 1,
      "api/[...slug].vue": 2,
    };
    for (const [file, n] of Object.entries(rows)) {
      const text = read(file);
      expect(count(text, "usePageMarkdown("), file).toBe(1);
      expect(count(text, "<DocsPageActions"), file).toBe(n);
    }
  });
});
