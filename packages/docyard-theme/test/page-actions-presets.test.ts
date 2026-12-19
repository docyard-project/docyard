import { describe, expect, it } from "vitest";
import {
  compare,
  css,
  notLists,
  presets,
  rules,
  specificity,
} from "./presetCss";

// The page actions are quiet text links. A preset that dresses the buttons
// in page content as keys or framed controls must leave them out, as it
// leaves out the code block's copy button.
describe("page actions under the presets", () => {
  it("computes specificity as the cascade does", () => {
    expect(specificity(".a .b::before")).toEqual([0, 2, 1]);
    expect(
      specificity(
        ':where(.a, .b, header[data-slot="root"]) button:hover::before',
      ),
    ).toEqual([0, 1, 2]);
    expect(specificity(":is(.a, #b) p:not(.c, .d)")).toEqual([1, 1, 1]);
  });

  it("leaves the actions out wherever the copy button is left out", () => {
    for (const preset of presets) {
      for (const rule of rules(css(preset))) {
        for (const selector of rule.selectors) {
          for (const list of notLists(selector)) {
            if (!list.includes(".docyard-code-block__copy")) continue;
            expect(list, `${preset}: ${selector}`).toContain(".dy-page-action");
          }
        }
      }
    }
  });

  it("keeps the marks a preset draws around buttons off the actions", () => {
    // A bare button in page content, in any state, with a mark before or
    // after it.
    const marks = /(^|[\s>+~])button(:[\w-]+(\([^)]*\))?)*::(before|after)$/;
    for (const preset of presets) {
      const all = rules(css(preset));
      for (const rule of all) {
        if (!/\bcontent\s*:/.test(rule.body)) continue;
        for (const selector of rule.selectors) {
          if (!marks.test(selector)) continue;
          if (!/\.(docs-prose|dy-paper)\b/.test(selector)) continue;
          if (notLists(selector).some((l) => l.includes(".dy-page-action")))
            continue;
          const pseudo = selector.endsWith("::before") ? "before" : "after";
          const exemption = all.some(
            (other) =>
              /\bcontent\s*:\s*none\b/.test(other.body) &&
              other.selectors.some(
                (s) =>
                  s.endsWith(`.dy-page-action::${pseudo}`) &&
                  compare(specificity(s), specificity(selector)) > 0,
              ),
          );
          expect(exemption, `${preset}: ${selector}`).toBe(true);
        }
      }
    }
  });
});
