import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { parse } from "yaml";
import {
  UI_TOKENS,
  generateCss,
  parseFrontmatter,
  uiTokenVars,
  validateTokens,
} from "../../modules/runtime/utils/design-tokens";

describe("ui tokens", () => {
  it("writes a plain value as the Nuxt UI variable of the same name", () => {
    expect(uiTokenVars({ radius: "0.25rem", container: "80rem" })).toEqual({
      "--ui-radius": "0.25rem",
      "--ui-container": "80rem",
    });
  });

  it("writes a light and dark pair as one value that follows the color mode", () => {
    expect(uiTokenVars({ bg: { light: "#fff", dark: "#111" } })).toEqual({
      "--ui-bg": "light-dark(#fff, #111)",
    });
  });

  it("emits them in the generated :root block", () => {
    const css = generateCss({
      ui: { "text-muted": { light: "#555", dark: "#aaa" }, radius: "2px" },
    });
    expect(css).toContain("--ui-text-muted: light-dark(#555, #aaa);");
    expect(css).toContain("--ui-radius: 2px;");
  });

  it("refuses the border token, whose radius is now ui.radius", () => {
    expect(() =>
      validateTokens({ border: { radius: { default: "1rem" } } }),
    ).toThrow(/ui\.radius/);
  });

  it("refuses a name that is not a Nuxt UI variable", () => {
    expect(() => validateTokens({ ui: { background: "#fff" } })).toThrow(
      /ui\.background.*not a Nuxt UI theme variable/,
    );
  });

  it("refuses a pair without both modes, and a pair on a size", () => {
    expect(() => validateTokens({ ui: { bg: { light: "#fff" } } })).toThrow(
      /ui\.bg.*light.*dark/,
    );
    expect(() =>
      validateTokens({ ui: { radius: { light: "1px", dark: "2px" } } }),
    ).toThrow(/ui\.radius.*one value/);
  });

  it("refuses text that could end the declaration", () => {
    expect(() =>
      validateTokens({ ui: { bg: "red; } body { display:none" } }),
    ).toThrow(/ui\.bg/);
  });

  // The base preset states every Nuxt UI theme variable, so a preset or a
  // site sees the whole set in one place and changes only what differs.
  it("is set in full by the base preset", () => {
    const base = parseFrontmatter(
      readFileSync(join(__dirname, "../../designs/base/DESIGN.md"), "utf8"),
      parse,
    );
    validateTokens(base);
    expect(Object.keys(base.ui as object).sort()).toEqual(
      Object.keys(UI_TOKENS).sort(),
    );
  });
});
