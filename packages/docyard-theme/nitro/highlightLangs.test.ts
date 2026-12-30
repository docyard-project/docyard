import { describe, expect, it } from "vitest";
import { FENCE_LANG_ALIASES } from "../remark/fences";
import { highlightLangs } from "./highlightLangs";

interface Grammar {
  name: string;
  aliases?: string[];
}

describe("highlightLangs", () => {
  // The highlighter colors a fence by a name outside the list only after a
  // page with a listed name of the same language, so a missing name shows up
  // as code that is colored in one build and plain in the next.
  it("lists every name of each language", async () => {
    const known = new Set<string>([
      ...highlightLangs,
      ...Object.keys(FENCE_LANG_ALIASES),
    ]);
    const missing: string[] = [];
    for (const lang of highlightLangs) {
      const module = (await import(`@shikijs/langs/${lang}`)) as {
        default: Grammar[];
      };
      // A module ends with its own grammar, after those it embeds.
      const { name, aliases = [] } = module.default.at(-1)!;
      for (const other of [name, ...aliases]) {
        if (!known.has(other)) missing.push(`${lang}: ${other}`);
      }
    }
    expect(missing).toEqual([]);
  });

  it("lists each name once", () => {
    expect(new Set(highlightLangs).size).toBe(highlightLangs.length);
  });
});
