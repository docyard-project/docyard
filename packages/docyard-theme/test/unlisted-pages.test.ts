import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";

// The pages that render a content file: the landing page and the catch-all
// page (docs, blog posts, papers, and every other page type). Each one puts
// the robots tag of `unlisted: true` in its head, read from the merged front
// matter. Generated pages (API reference, license, cookie policy) cannot be
// unlisted.
const PAGES = ["index.vue", "[...slug].vue"];

describe("an unlisted page", () => {
  for (const name of PAGES) {
    it(`carries a robots noindex tag in ${name}`, () => {
      const src = readFileSync(join(__dirname, "../app/pages", name), "utf8");
      expect(src).toMatch(
        /useHead\(\(\) => unlistedHead\(frontmatter\.value\)\)/,
      );
      expect(src).toMatch(/usePageFrontmatter<\{[\s\S]*?unlisted\?: unknown;/);
    });
  }
});
