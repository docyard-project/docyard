import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const read = (path: string) =>
  readFileSync(join(__dirname, "../app", path), "utf8");

// A citation links to `#ref-<key>` only when that anchor exists: the page
// lists its entries in a bibliography block, or the site has a references
// page. The pages that render a content body tell its citations whether the
// body has such a block, before the body renders.
describe("citation links", () => {
  for (const page of ["pages/index.vue", "pages/[...slug].vue"]) {
    it(`${page} tells its citations about its bibliography`, () => {
      expect(read(page)).toContain(
        "providePageBibliography(() => page.value?.body?.value);",
      );
    });
  }

  it("pages/api/[...slug].vue tells its citations about its bibliography", () => {
    expect(read("pages/api/[...slug].vue")).toContain(
      "providePageBibliography(() => contentPage.value?.body?.value);",
    );
  });

  it("renders a citation without a target as a plain label", () => {
    const cite = read("components/DocyardCite.global.vue");
    expect(cite).toMatch(/<NuxtLink\s+v-if="href\(key\)"/);
    expect(cite).toMatch(/<span v-else class="cite-label">/);
    expect(cite).toContain("listsEntries.value");
  });
});
