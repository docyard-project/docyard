// packages/docyard-theme/remark/markdoc/integration.test.ts
//
// Exercises the real @markdoc/markdoc parser/transformer AND the real
// @nuxtjs/mdc stringifier (not hand-built fixtures) through the same
// parse -> transform -> toMdcAst -> stringify pipeline modules/markdoc.ts
// runs in content:file:beforeParse. This catches AST-shape and
// serialization bugs that hand-built fixtures / a hand-rolled serializer
// can miss.
import MarkdocDefault from "@markdoc/markdoc";
import {
  createMarkdownStringifier,
  createMarkdownParser,
} from "@nuxtjs/mdc/runtime";
import { describe, it, expect } from "vitest";
import { extractFrontmatter } from "./frontmatter";
import { mergeMarkdocConfig } from "./config";
import { stringifyMdcAst, toMdcAst } from "./to-mdc-ast";
import type { MarkdocRenderableTreeNode, MarkdocUserConfig } from "./types";

// Same loose interface modules/markdoc.ts casts the runtime-required
// @markdoc/markdoc module to — our MarkdocUserConfig/MarkdocTagSchema types
// are deliberately looser than Markdoc's own generated Config/Schema types,
// so the two don't structurally unify without this boundary cast.
interface MarkdocAPI {
  parse: (source: string) => unknown;
  transform: (ast: unknown, config: unknown) => MarkdocRenderableTreeNode;
}
const Markdoc = MarkdocDefault as unknown as MarkdocAPI;

const stringifyMdc = createMarkdownStringifier();
const parseMdc = await createMarkdownParser({});

/** Mirrors the beforeParse pipeline in modules/markdoc.ts, minus Nuxt/jiti. */
async function renderMarkdoc(
  source: string,
  userConfig: Partial<MarkdocUserConfig> = {},
): Promise<string> {
  const config = mergeMarkdocConfig(userConfig);
  const { body, frontmatter } = extractFrontmatter(source);

  const pageVariables: Record<string, unknown> = {};
  for (const [k, v] of Object.entries(frontmatter)) {
    pageVariables[k.replace(/^\$/, "")] = v;
  }

  const ast = Markdoc.parse(body);
  const renderable = Markdoc.transform(ast, {
    ...config,
    variables: {
      ...(config.variables ?? {}),
      ...pageVariables,
      docyard: { version: "1.2.3" },
    },
  });
  return stringifyMdcAst(toMdcAst(renderable), (tree) => stringifyMdc(tree));
}

describe("real Markdoc pipeline — variables", () => {
  it("resolves frontmatter keys as unprefixed Markdoc variables", async () => {
    const out = await renderMarkdoc(`---
title: My Page
version: 2
---

# {% $title %}

Version {% $version %}
`);
    expect(out).toContain("# My Page");
    expect(out).toContain("Version 2");
  });

  it("resolves the built-in $docyard.version variable", async () => {
    const out = await renderMarkdoc(
      `Built with docyard {% $docyard.version %}.`,
    );
    expect(out).toContain("Built with docyard 1.2.3.");
  });

  it("resolves user-config variables declared under an unprefixed key", async () => {
    const out = await renderMarkdoc(`{% $site.name %}`, {
      variables: { site: { name: "My Docs" } },
    });
    expect(out).toContain("My Docs");
  });
});

describe("real Markdoc pipeline — built-in functions", () => {
  it("resolves upper()/length()/default() against real page variables", async () => {
    const out = await renderMarkdoc(`---
title: My Page
---

Uppercase title: {% upper($title) %}
Description length: {% length($description) %} characters
Fallback value: {% default($subtitle, "Untitled") %}
`);
    expect(out).toContain("Uppercase title: MY PAGE");
    expect(out).toContain("Description length: 0 characters");
    expect(out).toContain("Fallback value: Untitled");
  });

  it("resolves equals() in a conditional", async () => {
    const out = await renderMarkdoc(
      `{% if equals($docyard.version, "1.2.3") %}Match{% else %}No match{% /if %}`,
    );
    expect(out).toContain("Match");
    expect(out).not.toContain("No match");
  });
});

describe("real Markdoc pipeline — lists", () => {
  // These verify round-trip structural fidelity (re-parse via @nuxtjs/mdc's
  // own parser, the one @nuxt/content actually uses downstream) rather than
  // asserting on the exact intermediate text — the stringifier's chosen
  // syntax can look ambiguous (e.g. "- - nested only") while still parsing
  // back to the correct nested structure through the parser it's paired with.
  it("keeps a nested list nested under its parent item instead of fusing the text", async () => {
    const out = await renderMarkdoc(`- Parent item
  - Child item
- Second parent
`);
    const reparsed = await parseMdc(out);
    const [outerList] = findByTag(reparsed.body, "ul");
    const items = outerList?.children ?? [];
    expect(items).toHaveLength(2);
    const [firstItem] = items;
    const [nestedList] = findByTag(firstItem, "ul");
    expect(nestedList).toBeDefined();
    expect(textOf(nestedList)).toContain("Child item");
  });

  it("honors an ordered list's starting number", async () => {
    const out = await renderMarkdoc(`5. Five\n6. Six\n`);
    const reparsed = await parseMdc(out);
    const [ol] = findByTag(reparsed.body, "ol");
    expect(ol?.props?.["start"]).toBe(5);
  });

  it("nests a li whose only content is a sublist, rather than losing it as literal text", async () => {
    const out = await renderMarkdoc(`-\n  - nested only\n`);
    const reparsed = await parseMdc(out);
    const [outerList] = findByTag(reparsed.body, "ul");
    const [outerItem] = outerList?.children ?? [];
    const [nestedList] = findByTag(outerItem, "ul");
    expect(nestedList).toBeDefined();
    expect(textOf(nestedList)).toBe("nested only");
  });

  it("honors a nested ol's start attribute when it's the item's only content", async () => {
    // The narrow case that doesn't round-trip is a *loose* list item — one
    // whose leading text is followed by a blank line before a nested list —
    // where that nested list is also an ol not starting at 1. @nuxtjs/mdc's
    // hast-to-mdast conversion doesn't mark such an item "loose" in this
    // specific combination (confirmed: it does add the blank line for two
    // consecutive paragraphs, just not for paragraph-then-non-1-start-ol),
    // so the sublist's own numbering can be lost on re-parse. That shape is
    // also the *only* way to reach it: Markdoc's own parser (verified) never
    // recognizes an ol-not-starting-at-1 as nested unless the author already
    // wrote the blank line themselves — a fairly deliberate, rare authoring
    // choice. When the item has no leading text at all, though (the far more
    // common case — see the previous test), it round-trips correctly:
    const nested = await renderMarkdoc(`-\n  5. item\n  6. item2\n`);
    const reparsed = await parseMdc(nested);
    const [outerList] = findByTag(reparsed.body, "ul");
    const [outerItem] = outerList?.children ?? [];
    const [nestedOl] = findByTag(outerItem, "ol");
    expect(nestedOl?.props?.["start"]).toBe(5);
    expect(textOf(nestedOl)).toContain("item");
    expect(textOf(nestedOl)).toContain("item2");
  });
});

describe("real Markdoc pipeline — tables", () => {
  it("escapes a literal pipe inside a table cell", async () => {
    const out = await renderMarkdoc(
      `| A | B |\n| --- | --- |\n| a\\|b | 2 |\n`,
    );
    expect(out).toContain("a\\|b");
  });
});

describe("real Markdoc pipeline — custom component round-trip", () => {
  it("round-trips equation's src as $$...$$ math child content, not a prop", async () => {
    // DocyardEquation.vue has no `src` prop — it renders via <slot/> — so
    // `src` must become the math content, not a passed-through attribute.
    const out = await renderMarkdoc(`{% equation src="E = mc^2" id="eq-1" /%}`);
    const reparsed = await parseMdc(out);
    const found = findByTag(reparsed.body, "docyard-equation");
    expect(found).toHaveLength(1);
    expect(found[0]?.props).toEqual({ id: "eq-1" });
    expect(textOf(found[0])).toContain("E = mc^2");
  });

  it("keeps equation TeX unescaped and on its own lines (display math)", async () => {
    // The stringifier would otherwise escape `_` to `\_`, which KaTeX
    // typesets as a literal underscore, and single-line `$$...$$` parses as
    // inline math.
    const src = String.raw`\int_{0}^{\infty} e^{-x^2} dx = \frac{\sqrt{\pi}}{2}`;
    // Markdoc string attributes take JSON-style escapes, so the source
    // doubles each backslash.
    const attr = src.replaceAll("\\", "\\\\");
    const out = await renderMarkdoc(`{% equation src="${attr}" id="eq-g" /%}`);
    expect(out).toContain(`$$\n${src}\n$$`);
    expect(out).not.toContain(String.raw`\_`);
  });

  it("round-trips a fully-populated self-closing tag (figure) via whatever MDC syntax the stringifier chooses", async () => {
    // With 4 attributes and no children, @nuxtjs/mdc's stringifier emits a
    // YAML-frontmatter-style attribute block instead of `{attr="val"}` — a
    // cosmetic difference in stored source text. The property that matters
    // is round-trip fidelity: the same props come back out.
    const out = await renderMarkdoc(
      `{% figure src="/a.png" alt="Alt text" caption="A caption" id="fig-1" /%}`,
    );
    const reparsed = await parseMdc(out);
    const found = findByTag(reparsed.body, "docyard-figure");
    expect(found).toHaveLength(1);
    expect(found[0]?.props).toEqual({
      src: "/a.png",
      alt: "Alt text",
      caption: "A caption",
      id: "fig-1",
    });
  });

  it("round-trips a block component with children (callout)", async () => {
    const out = await renderMarkdoc(
      `{% callout type="warning" title="Watch out" %}\nBe careful.\n{% /callout %}`,
    );
    const reparsed = await parseMdc(out);
    const found = findByTag(reparsed.body, "docyard-callout");
    expect(found).toHaveLength(1);
    expect(found[0]?.props).toEqual({ type: "warning", title: "Watch out" });
  });

  it("round-trips a custom table tag wrapping a real pipe table", async () => {
    const out = await renderMarkdoc(
      `{% table caption="A table" id="tbl-1" %}\n| A | B |\n| --- | --- |\n| 1 | 2 |\n{% /table %}`,
    );
    const reparsed = await parseMdc(out);
    const found = findByTag(reparsed.body, "docyard-table");
    expect(found).toHaveLength(1);
    expect(found[0]?.props).toEqual({ caption: "A table", id: "tbl-1" });
  });
});

interface MdcParsedNode {
  type?: string;
  tag?: string;
  value?: string;
  props?: Record<string, unknown>;
  children?: MdcParsedNode[];
}

function findByTag(
  node: MdcParsedNode | undefined,
  targetTag: string,
  results: MdcParsedNode[] = [],
): MdcParsedNode[] {
  if (!node) return results;
  if (node.tag === targetTag) results.push(node);
  for (const child of node.children ?? []) findByTag(child, targetTag, results);
  return results;
}

function textOf(node: MdcParsedNode | string | undefined): string {
  if (typeof node === "string") return node;
  if (!node) return "";
  if (node.type === "text") return node.value ?? "";
  return (node.children ?? []).map((c) => textOf(c)).join("");
}
