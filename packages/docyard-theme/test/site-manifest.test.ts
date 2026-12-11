import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

const repoRoot = resolve(import.meta.dirname, "..", "..", "..");

interface Manifest {
  dependencies?: Record<string, string>;
  devDependencies?: Record<string, string>;
  peerDependencies?: Record<string, string>;
}

const read = (rel: string) =>
  JSON.parse(readFileSync(resolve(repoRoot, rel), "utf8")) as Manifest;

const theme = read("packages/docyard-theme/package.json");

// The managed application `docyard` writes. Its dependencies are what the theme
// resolves against in every project that does not bring its own application.
const SITE_MANIFESTS = ["templates/site/package.json"];

/**
 * The theme is copied into the application, with no node_modules of its own
 * (see ARCHITECTURE.md). Every bare specifier it resolves at site-build
 * time — its `dependencies`, plus the optional peers its modules require from
 * the consumer — must therefore be declared by the site app instead. A
 * missing one resolves only through accidental hoisting, and Bun's isolated
 * linker, which hoists nothing, fails on it with an opaque
 * "ResolveMessage {}".
 */
describe("site manifests satisfy the theme's runtime resolution", () => {
  const required = [
    ...Object.keys(theme.dependencies ?? {}),
    ...Object.keys(theme.peerDependencies ?? {}),
  ].sort();

  it("has runtime dependencies to check", () => {
    expect(required.length).toBeGreaterThan(0);
  });

  for (const manifest of SITE_MANIFESTS) {
    const declared = new Set(Object.keys(read(manifest).dependencies ?? {}));
    it(`${manifest} declares every theme runtime dependency`, () => {
      expect([...required].filter((d) => !declared.has(d))).toEqual([]);
    });
  }
});
