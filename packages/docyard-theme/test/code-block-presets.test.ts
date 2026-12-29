import { describe, expect, it } from "vitest";
import { css, presets, rules } from "./presetCss";

// A fence without a highlighted language, such as ```text, has no .line
// elements and so no line numbers. A preset that takes the listing's inline
// padding away, because the numbers' column stands in for it, must give
// such a listing padding of its own, or its text sits against the frame.
const ZERO = /^0(px|r?em)?$/;

describe("a listing without line numbers", () => {
  const unpadded = presets.filter((preset) =>
    [...css(preset).matchAll(/--dy-code-pad-inline\s*:\s*([^;]+);/g)].some(
      ([, value]) => ZERO.test(value!.trim()),
    ),
  );

  it("is checked on a preset that needs it", () => {
    expect(unpadded).toContain("pontoon");
  });

  for (const preset of unpadded) {
    it(`has inline padding in ${preset}`, () => {
      const padding = rules(css(preset))
        .filter((rule) =>
          rule.selectors.some((s) =>
            /pre\b.*code:not\(:has\(\.line\)\)$/.test(s),
          ),
        )
        .map(
          (rule) =>
            rule.body.match(/padding-inline(?:-start)?\s*:\s*([^;]+)/)?.[1],
        )
        .filter((value) => value !== undefined);
      expect(padding).toHaveLength(1);
      expect(padding[0]!.trim()).not.toMatch(ZERO);
    });
  }
});
