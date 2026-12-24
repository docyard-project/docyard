import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { css, rules } from "./presetCss";

// Rules shared by every design that reach the header, the footer, tables,
// and inline code. Each case names what a site showed without it.

const headerVue = readFileSync(
  new URL("../app/components/AppHeader.vue", import.meta.url),
  "utf8",
);
const headerStyle = headerVue.match(/<style>([\s\S]*?)<\/style>/)?.[1] ?? "";
const base = rules(css("base"));
const flat = (text: string) => text.replace(/\s+/g, " ").trim();
const bodies = (selector: string) =>
  base
    .filter((rule) => rule.selectors.map(flat).includes(selector))
    .map((rule) => flat(rule.body))
    .join(" ");

describe("the site header", () => {
  it("keeps its hairline off the other <header> elements", () => {
    // A bare "header" drew the line through the badges of the API cards.
    for (const rule of rules(headerStyle))
      if (/box-shadow/.test(rule.body))
        expect(rule.selectors).toEqual([':where(header[data-slot="root"])']);
  });

  it("gives its links the look of its buttons", () => {
    // The GitHub icon kept the page's text color on a colored header.
    const right =
      ':where(header[data-slot="root"], [role="dialog"] > [data-slot="header"]) :where([data-slot="right"] > :is(button, a)';
    expect(bodies(`${right})`)).toContain("color: var(--dy-control-color)");
    expect(bodies(`${right}:hover)`)).toContain(
      "color: var(--dy-control-hover-color)",
    );
  });

  it("marks an active entry that is a button", () => {
    // "More" was white on white while the current page was inside it.
    expect(headerVue).toContain('{ ...link, class: "dy-nav-active" }');
    const nav = css("base")
      .replace(/\/\*[\s\S]*?\*\//g, "")
      .replace(/\s+/g, "");
    const active =
      ':where([data-slot="link"]:is([data-active],[aria-current="page"],.dy-nav-active))';
    expect(nav).toContain(`${active}{color:var(--dy-nav-active-color`);
    expect(nav).toContain(
      `${active}::before{background:var(--dy-nav-active-bg`,
    );
  });
});

describe("the footer", () => {
  it("colors its icon links as its text links", () => {
    // The GitHub icon was black on a black footer.
    expect(bodies(":where(footer) :where(.dy-variant-ghost)")).toContain(
      "color: var(--dy-footer-link-color)",
    );
  });
});

describe("page content", () => {
  it("draws no vertical cell borders, on the landing page either", () => {
    expect(bodies(".docs-prose :where(table) :where(th, td)")).toContain(
      "border-inline: 0",
    );
  });

  it("keeps long inline code inside the column", () => {
    const code = bodies(":where(:not(pre) > code.inline-block)");
    expect(code).toContain("max-width: 100%");
    expect(code).toContain("overflow-wrap: break-word");
  });
});
