import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const source = readFileSync(join(__dirname, "../app/pages/index.vue"), "utf8");

describe("landing page", () => {
  // With hero.variant: none the hero, and with it the page's h1, is gone;
  // the title stays in the outline for screen readers and search engines.
  it("keeps the title as a hidden h1 when the hero is off", () => {
    expect(source).toMatch(
      /<h1 v-if="hero\.variant === 'none'" class="sr-only">\s*\{\{ title \}\}\s*<\/h1>/,
    );
  });

  // A landing page whose body has no headings has no "On this page" rail,
  // so its body is centered instead of leaving an empty column on the right.
  it("reserves the rail only for a body with headings", () => {
    expect(source).toContain('<template v-if="showRail && hasToc" #right>');
    expect(source).not.toContain("dy-toc--empty");
  });
});
