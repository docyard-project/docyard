import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";

// On a page without a rail the page header is centered in the main area,
// over a body that sits in a centered column. A wide column (the OpenAPI
// page) is not centered, so its body starts at the left edge and a centered
// header would sit to the right of it.
describe("page header alignment", () => {
  it("centers the header only over a centered column", () => {
    const css = readFileSync(
      join(__dirname, "../app/assets/css/main.css"),
      "utf8",
    );
    const rule =
      /:where\(\s*\.dy-shell--rail \.dy-main:not\(([^)]*\))\)\s*\)\s*:where\(\s*\.dy-page-header\s*\)\s*\{[^}]*margin-inline:\s*auto/.exec(
        css,
      );
    expect(rule, "the rule that centers the header").not.toBeNull();
    expect(rule![1]).toContain(".dy-column--wide");
  });
});
