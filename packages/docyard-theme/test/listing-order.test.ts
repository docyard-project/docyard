import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const read = (path: string) =>
  readFileSync(join(__dirname, "..", path), "utf8");

// The blog page, the papers page, the RSS feed, and their Markdown listings
// order entries with one helper, so they cannot disagree.
describe("listing order", () => {
  for (const file of [
    "app/pages/blog/index.vue",
    "app/pages/papers/index.vue",
    "server/routes/blog/rss.xml.get.ts",
  ]) {
    it(`${file} orders entries with newestFirst`, () => {
      const src = read(file);
      expect(src).toContain("newestFirst(");
      expect(src).not.toContain("localeCompare");
    });
  }
});

// The landing page's "Get started" link and its Markdown take the same entry.
describe("landing navigation", () => {
  it("index.vue picks the first page with firstNavigationPath", () => {
    expect(read("app/pages/index.vue")).toContain(
      "firstNavigationPath(navigation?.value ?? [])",
    );
  });

  it("useSiteNavigation filters with currentSiteNavigation", () => {
    const src = read("app/composables/useSiteNavigation.ts");
    expect(src).toContain("currentSiteNavigation(");
  });
});
