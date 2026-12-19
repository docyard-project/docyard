import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { createRequire } from "node:module";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

// The command computes the address of every content file to check the route
// rules of a static build (internal/config/pages.go in the Go command). The
// file names and addresses it is tested with are kept in one fixture, which
// this test checks against the path generation of @nuxt/content itself: the
// code is read from the installed module, so a release that changes how a
// file name becomes an address fails here, and the fixture and the command
// follow.

const here = dirname(fileURLToPath(import.meta.url));
const fixture = JSON.parse(
  readFileSync(
    join(here, "../../docyard/internal/config/testdata/content-addresses.json"),
    "utf8",
  ),
) as { exact: [string, string][] };

const require = createRequire(import.meta.url);
// The module's CommonJS entry sits beside its source; its own dependencies are
// the ones its path generation runs with.
const contentDist = dirname(require.resolve("@nuxt/content"));
const contentRequire = createRequire(join(contentDist, "module.cjs"));
const slugify = contentRequire("slugify") as (
  text: string,
  options: { lower: boolean },
) => string;
const { withLeadingSlash, withoutTrailingSlash } = contentRequire("ufo") as {
  withLeadingSlash: (path: string) => string;
  withoutTrailingSlash: (path: string) => string;
};

// The text of one declaration of the module, from its first line to the line
// that ends it.
function declaration(source: string, start: string, end: string): string {
  const from = source.indexOf(start);
  if (from < 0) throw new Error(`@nuxt/content no longer has "${start}"`);
  const to = source.indexOf(end, from);
  if (to < 0) throw new Error(`no end of "${start}" in @nuxt/content`);
  return source.slice(from, to + end.length);
}

function contentPathGeneration() {
  const source = readFileSync(join(contentDist, "module.mjs"), "utf8");
  const code = [
    declaration(source, "const SEMVER_REGEX", ";\n"),
    declaration(source, "function refineUrlPart(", "\n}\n"),
    declaration(source, "const generatePath =", "\n};\n"),
    declaration(source, "const describeId =", "\n};\n"),
    "return { generatePath, describeId };",
  ].join("\n");
  return new Function(
    "slugify",
    "withLeadingSlash",
    "withoutTrailingSlash",
    code,
  )(slugify, withLeadingSlash, withoutTrailingSlash) as {
    generatePath: (
      path: string,
      options: { slugifyOptions: { lower: boolean } },
    ) => string;
    describeId: (id: string) => { stem: string };
  };
}

describe("content addresses", () => {
  const { generatePath, describeId } = contentPathGeneration();

  it("has enough cases to mean something", () => {
    expect(fixture.exact.length).toBeGreaterThan(50);
  });

  // The collection gives each file the id "content/<path>", and the path
  // transformer turns its stem into the address, with the lower case option
  // it is run with.
  it.each(fixture.exact)("gives %s the address %s", (file, address) => {
    const { stem } = describeId(`content/${file}`);
    expect(generatePath(stem, { slugifyOptions: { lower: true } })).toBe(
      address,
    );
  });
});
