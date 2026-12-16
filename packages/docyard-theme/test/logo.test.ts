import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const source = readFileSync(
  join(__dirname, "../app/components/AppLogo.vue"),
  "utf8",
);

// A site shows its title alone unless it sets a logo; the theme draws no mark
// of its own beside the title.
describe("site logo", () => {
  it("draws no default mark", () => {
    expect(source).not.toContain("<svg");
  });

  it("shows the image only when the site sets one", () => {
    expect(source).toContain('v-if="hasImage"');
  });

  it("hides the title beside an image when header.logo.text is false", () => {
    expect(source).toContain("header?.logo?.text !== false");
    expect(source).toContain('v-if="showText"');
  });

  it("names the site by the image when the title is hidden", () => {
    expect(source).toContain(":alt=\"showText ? '' : logoName\"");
  });
});
