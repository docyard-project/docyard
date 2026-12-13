import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";

// The site name truncates with an ellipsis, which needs `overflow: hidden`
// on the text. With a line box as tall as the font size, that clips the
// descenders of g, p, and y.
describe("site name", () => {
  it("leaves its line box tall enough for descenders", () => {
    const source = readFileSync(
      join(__dirname, "../app/components/AppLogo.vue"),
      "utf8",
    );
    const rule = /\.dy-logo-text\s*\{([^}]*)\}/.exec(source)?.[1] ?? "";
    expect(rule).toContain("overflow: hidden");
    const lineHeight = Number(/line-height:\s*([\d.]+)\s*;/.exec(rule)?.[1]);
    expect(lineHeight).toBeGreaterThanOrEqual(1.25);
  });
});
