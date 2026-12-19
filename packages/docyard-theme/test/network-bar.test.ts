import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { css, presets, rules, type Rule } from "./presetCss";

// The family bar (AppNetworkBar.vue) keeps its links on one line. When they
// do not fit, the row scrolls sideways, and each side with more links past it
// fades out, so a cut-off link reads as one of more. The component marks
// those sides with data-more-left and data-more-right; the fade is a mask
// whose width is --dy-network-fade, which main.css (loaded under every
// design) sets and the base design documents.

const read = (path: string) =>
  readFileSync(new URL(path, import.meta.url), "utf8");
const barVue = read("../app/components/AppNetworkBar.vue");
const themeCss = read("../app/assets/css/main.css");
const baseCss = css("base");

const style = barVue.match(/<style scoped>([\s\S]*?)<\/style>/)?.[1] ?? "";
const template = barVue.match(/<template>([\s\S]*)<\/template>/)?.[1] ?? "";
const sheet = rules(style);

// The declarations of the rules whose selector list is exactly selectors.
function body(selectors: string[]): string {
  const rule = sheet.find(
    (r) => JSON.stringify(r.selectors) === JSON.stringify(selectors),
  );
  return rule?.body ?? "";
}

// The value a rule body declares for a property, or undefined.
function value(text: string, property: string): string | undefined {
  const match = text.match(
    new RegExp(`(?:^|[;{\\s])${property}\\s*:\\s*([^;]+)`),
  );
  return match?.[1]!.replace(/\s+/g, " ").trim();
}

const masks = (rule: Rule) =>
  /(^|[;\s])(-webkit-)?mask(-image)?\s*:/.test(rule.body);

describe("the family bar's links", () => {
  it("keep to one line and scroll sideways without a scrollbar", () => {
    const links = body([".dy-network-links"]);
    expect(value(links, "display")).toBe("flex");
    expect(value(links, "flex-wrap")).toBe("nowrap");
    expect(value(links, "overflow-x")).toBe("auto");
    expect(value(links, "min-width")).toBe("0");
    expect(value(links, "scrollbar-width")).toBe("none");
    // A link scrolled into view by keyboard focus stops clear of the fade.
    expect(value(links, "scroll-padding-inline")).toBe(
      "var(--dy-network-fade)",
    );
    expect(
      value(body([".dy-network-links::-webkit-scrollbar"]), "display"),
    ).toBe("none");
    const link = body([".dy-network-link"]);
    expect(value(link, "flex-shrink")).toBe("0");
    expect(value(link, "white-space")).toBe("nowrap");
  });

  it("fade out only at a side with more links past it", () => {
    // No fade by default.
    const links = body([".dy-network-links"]);
    expect(value(links, "--dy-network-fade-left")).toBe("0px");
    expect(value(links, "--dy-network-fade-right")).toBe("0px");
    expect(masks({ selectors: [], body: links, within: [] })).toBe(false);
    // Each marked side takes the fade's width.
    expect(
      value(
        body([".dy-network-links[data-more-left]"]),
        "--dy-network-fade-left",
      ),
    ).toBe("var(--dy-network-fade)");
    expect(
      value(
        body([".dy-network-links[data-more-right]"]),
        "--dy-network-fade-right",
      ),
    ).toBe("var(--dy-network-fade)");
    // The mask applies only to a row marked on a side, and runs from the
    // left fade to the right one.
    const masked = sheet.filter(masks);
    expect(masked).toHaveLength(1);
    expect(masked[0]!.selectors).toEqual([
      ".dy-network-links[data-more-left]",
      ".dy-network-links[data-more-right]",
    ]);
    for (const property of ["mask-image", "-webkit-mask-image"]) {
      expect(value(masked[0]!.body, property)).toBe(
        "linear-gradient( to right, transparent, #000 var(--dy-network-fade-left), #000 calc(100% - var(--dy-network-fade-right)), transparent )",
      );
    }
  });

  it("are marked from their scroll position", () => {
    expect(template).toMatch(/ref="row"\s+class="dy-network-links"/);
    expect(template).toMatch(/:data-more-left="more\.left \|\| undefined"/);
    expect(template).toMatch(/:data-more-right="more\.right \|\| undefined"/);
    expect(template).toMatch(/@scroll\.passive="measure"/);
    expect(barVue).toMatch(/new ResizeObserver\(measure\)/);
    expect(barVue).toMatch(/scrollFade\(\{/);
  });

  it("take the fade's width from main.css, which every design loads", () => {
    const root = rules(themeCss).find(
      (r) =>
        r.within.length === 0 &&
        r.selectors.includes(":root") &&
        /--dy-network-fade\s*:/.test(r.body),
    );
    expect(root && value(root.body, "--dy-network-fade")).toBe("2rem");
    // The component reads the variable without a fallback of its own.
    expect(style).not.toMatch(/var\(\s*--dy-network-fade\s*,/);
    // The base design lists it among the variables a preset tunes.
    expect(baseCss).toMatch(/\* --dy-network-fade\s+width of the fade/);
  });

  it("are not clipped or masked by a preset", () => {
    for (const preset of presets) {
      for (const rule of rules(css(preset))) {
        if (!rule.selectors.some((s) => s.includes("dy-network-links")))
          continue;
        expect(masks(rule), `${preset}: ${rule.selectors}`).toBe(false);
        expect(
          /(^|[;\s])(overflow(-x)?|flex-wrap)\s*:/.test(rule.body),
          `${preset}: ${rule.selectors}`,
        ).toBe(false);
      }
    }
  });
});
