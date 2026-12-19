import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import {
  compare,
  css,
  presets,
  rules,
  specificity,
  type Rule,
} from "./presetCss";

// The site menu button (AppSiteSwitcher.vue) is a <button> in the header and
// reads as a form field. A preset that takes the padding off the header's
// buttons must give it back to the button, in the same media block and with
// a more specific selector, or the menu's title sits against its border.

// A selector for every button in the header that does not leave the site
// menu button out.
const headerButton = /\bheader\b.*\sbutton(:[\w-]+(\([^)]*\))?)*$/;
const leavesOut = (selector: string) =>
  /:not\([^)]*\.dy-switcher/.test(selector);

// The last padding a rule body declares, without !important.
function padding(body: string): string | undefined {
  const all = [...body.matchAll(/(?:^|[;{\s])padding\s*:\s*([^;]+)/g)];
  return all
    .at(-1)?.[1]!
    .replace(/!important/, "")
    .trim();
}

// Whether every length of a padding value is zero.
const isZero = (value: string) =>
  value.split(/\s+/).every((part) => /^0(px|r?em)?$/.test(part));

// The value of a custom property a stylesheet sets on :root or html.
function rootValue(sheet: Rule[], name: string): string | undefined {
  for (const rule of sheet) {
    if (!rule.selectors.some((s) => /(^|\s)(:root|html)$/.test(s))) continue;
    const match = rule.body.match(new RegExp(`${name}\\s*:\\s*([^;]+)`));
    if (match) return match[1]!.trim();
  }
  return undefined;
}

// A padding value with its var() resolved against the preset's and the base
// design's root variables; undefined when a variable has no value and no
// fallback, which leaves the padding at zero.
function resolve(value: string, sheets: Rule[][]): string | undefined {
  const match = value.match(/^var\(\s*(--[\w-]+)\s*(?:,\s*(.+))?\)$/);
  if (!match) return value;
  for (const sheet of sheets) {
    const set = rootValue(sheet, match[1]!);
    if (set) return resolve(set, sheets);
  }
  return match[2] === undefined ? undefined : resolve(match[2].trim(), sheets);
}

// The header rules of a stylesheet that take the padding off the site menu
// button without a later, more specific rule in the same block giving it
// back.
function unpaddedSwitchers(text: string, base = ""): string[] {
  const sheet = rules(text);
  const sheets = [sheet, rules(base)];
  const problems: string[] = [];
  sheet.forEach((rule, index) => {
    const value = padding(rule.body);
    if (value === undefined || !isZero(value)) return;
    for (const selector of rule.selectors) {
      if (!headerButton.test(selector) || leavesOut(selector)) continue;
      const restored = sheet.some((other, at) => {
        if (JSON.stringify(other.within) !== JSON.stringify(rule.within))
          return false;
        const pad = padding(other.body);
        const resolved = pad === undefined ? undefined : resolve(pad, sheets);
        if (resolved === undefined || isZero(resolved)) return false;
        return other.selectors.some((s) => {
          if (!/\.dy-switcher$/.test(s)) return false;
          const order = compare(specificity(s), specificity(selector));
          return order > 0 || (order === 0 && at > index);
        });
      });
      if (!restored) problems.push(`${[...rule.within, selector].join(" ")}`);
    }
  });
  return problems;
}

// The theme's own stylesheet, loaded under every design, and the component.
const read = (path: string) =>
  readFileSync(new URL(path, import.meta.url), "utf8");
const themeCss = read("../app/assets/css/main.css");
const switcherVue = read("../app/components/AppSiteSwitcher.vue");

describe("the site menu button under the presets", () => {
  it("finds a header rule that takes the padding off the button", () => {
    const zeroed = `@media (max-width: 40rem) { html:root header[data-slot="root"] button { padding: 0; } }`;
    expect(unpaddedSwitchers(zeroed)).toHaveLength(1);
    // A rule outside the media block does not give the padding back there.
    expect(
      unpaddedSwitchers(
        `${zeroed} html:root header[data-slot="root"] button.dy-switcher { padding: 0.3rem; }`,
      ),
    ).toHaveLength(1);
    // A rule no more specific than the header's loses to it.
    expect(
      unpaddedSwitchers(
        `@media (max-width: 40rem) { .dy-switcher { padding: 0.3rem; } html:root header[data-slot="root"] button { padding: 0; } }`,
      ),
    ).toHaveLength(1);
    // A variable with no value and no fallback leaves the padding at zero.
    expect(
      unpaddedSwitchers(
        `@media (max-width: 40rem) { html:root header[data-slot="root"] button { padding: 0; } html:root header[data-slot="root"] button.dy-switcher { padding: var(--dy-switcher-pad); } }`,
      ),
    ).toHaveLength(1);
  });

  it("accepts a rule that gives the padding back", () => {
    for (const restore of [
      "padding: 0.3rem 0.5rem",
      "padding: var(--dy-switcher-pad, 0.3rem 0.5rem)",
    ]) {
      expect(
        unpaddedSwitchers(
          `@media (max-width: 40rem) { html:root header[data-slot="root"] button { padding: 0; } html:root header[data-slot="root"] button.dy-switcher { ${restore}; } }`,
        ),
      ).toEqual([]);
    }
    expect(
      unpaddedSwitchers(
        `@media (max-width: 40rem) { html:root header[data-slot="root"] button { padding: 0; } html:root header[data-slot="root"] button.dy-switcher { padding: var(--dy-switcher-pad); } }`,
        ":root { --dy-switcher-pad: 0.3rem 0.5rem; }",
      ),
    ).toEqual([]);
    // A header rule that leaves the button out needs nothing.
    expect(
      unpaddedSwitchers(`header button:not(.dy-switcher) { padding: 0; }`),
    ).toEqual([]);
  });

  it("keeps the button's padding in every preset", () => {
    for (const preset of presets) {
      expect(
        unpaddedSwitchers(css(preset), css("base") + themeCss),
        preset,
      ).toEqual([]);
    }
  });

  // The theme's main.css, which every design loads, holds the default; the
  // component and the presets read the variable without repeating it.
  it("declares the button's default padding once", () => {
    const pad = resolve("var(--dy-switcher-pad)", [rules(themeCss)]);
    expect(pad && !isZero(pad)).toBe(true);
    const fallback = /var\(\s*--dy-switcher-pad\s*,/;
    expect(switcherVue).toMatch(/padding:\s*var\(--dy-switcher-pad\)/);
    expect(switcherVue).not.toMatch(fallback);
    for (const preset of presets) {
      expect(css(preset), preset).not.toMatch(fallback);
    }
  });
});
