import { describe, expect, it } from "vitest";
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

function vueFiles(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) =>
    entry.isDirectory()
      ? vueFiles(join(dir, entry.name))
      : entry.name.endsWith(".vue")
        ? [join(dir, entry.name)]
        : [],
  );
}

// The Vue compiler drops a leading `*` from a scoped selector, which leaves
// one that starts with a combinator ("+ .x[data-v-…]"). The production CSS
// minifier rejects that, and the whole site build fails.
describe("scoped styles", () => {
  it("have no selector that starts with a universal selector and a combinator", () => {
    const offenders: string[] = [];
    for (const file of vueFiles(join(__dirname, "../app"))) {
      const source = readFileSync(file, "utf8");
      for (const block of source.matchAll(
        /<style[^>]*\bscoped\b[^>]*>([\s\S]*?)<\/style>/g,
      )) {
        const css = block[1]!.replace(/\/\*[\s\S]*?\*\//g, "");
        for (const match of css.matchAll(/(?:^|[},])\s*\*\s*[+~>][^{]*\{/g))
          offenders.push(`${file}: ${match[0].trim()}`);
      }
    }
    expect(offenders).toEqual([]);
  });
});
