import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const source = readFileSync(join(__dirname, "../app/pages/index.vue"), "utf8");

describe("landing page", () => {
  // With hero.variant: none the page shows its title the way a docs page
  // does, as a page header with the h1, without the hero's box.
  it("shows the title in a page header when the hero is off", () => {
    expect(source).toContain(
      '<DocsPageHeader v-if="hero.variant === \'none\'" :title="title" />',
    );
    expect(source).not.toContain("sr-only");
  });

  // A landing page whose body has no headings has no "On this page" rail,
  // so its body is centered instead of leaving an empty column on the right.
  it("reserves the rail only for a body with headings", () => {
    expect(source).toContain('<template v-if="showRail && hasToc" #right>');
    expect(source).not.toContain("dy-toc--empty");
  });
});
