import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

const themeRoot = resolve(import.meta.dirname, "..");
const pkg = JSON.parse(
  readFileSync(resolve(themeRoot, "package.json"), "utf8"),
) as { files: string[]; main: string };
const config = readFileSync(resolve(themeRoot, "nuxt.config.ts"), "utf8");

/**
 * The theme is a Nuxt layer consumed through its `nuxt.config.ts`, so every
 * theme-relative path that config touches must survive `npm pack`. The `files`
 * allowlist once omitted `nitro/` while the config imported `./nitro/resolve`,
 * which made the published tarball fail to load on install — a break nothing in
 * CI could see, because CI only ever consumed the theme from the workspace.
 */
describe("published package contents", () => {
  const referenced = [
    ...config.matchAll(/(?:from |resolve\()"(\.\/[^"]+)"/g),
  ].map((m) => m[1]!);

  it("references theme-relative paths", () => {
    expect(referenced.length).toBeGreaterThan(0);
  });

  it.each([...new Set(referenced)])("ships %s", (ref) => {
    const top = ref.replace(/^\.\//, "").split("/")[0]!;
    expect(pkg.files).toContain(top);
  });

  // modules/design-md.ts resolves `extends: <preset>` and preset names
  // against ../designs, so non-Nix consumers need the presets in the tarball
  // (the per-preset README and screenshots stay in the repository).
  it("ships the built-in presets", () => {
    expect(pkg.files).toContain("designs/*/DESIGN.md");
    expect(pkg.files).toContain("designs/*/extra.css");
  });

  it("ships the layer entrypoint declared in `main`", () => {
    expect(pkg.files).toContain(pkg.main.replace(/^\.\//, ""));
  });
});
