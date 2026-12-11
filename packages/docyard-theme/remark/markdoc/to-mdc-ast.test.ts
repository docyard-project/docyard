// packages/docyard-theme/remark/markdoc/to-mdc-ast.test.ts
import { describe, it, expect } from "vitest";
import { toMdcAst, toMdcName } from "./to-mdc-ast";
import type { MarkdocTag } from "./types";

// Helper: build a Tag node
function tag(
  name: string,
  attrs: Record<string, unknown> = {},
  children: (string | MarkdocTag)[] = [],
): MarkdocTag {
  return { $$mdtype: "Tag", name, attributes: attrs, children };
}

// Helper: build the expected root wrapping a single element/text child.
function root(child: unknown) {
  return { type: "root", children: [child] };
}

describe("toMdcName", () => {
  it("converts PascalCase to kebab-case", () => {
    expect(toMdcName("DocyardCallout")).toBe("docyard-callout");
  });
  it("converts a single word", () => {
    expect(toMdcName("Badge")).toBe("badge");
  });
  it("handles consecutive capitals (acronym)", () => {
    expect(toMdcName("MyAPIComponent")).toBe("my-a-p-i-component");
  });
});

describe("toMdcAst — string and null", () => {
  it("returns a text node for a string", () => {
    expect(toMdcAst("hello world")).toEqual(
      root({ type: "text", value: "hello world" }),
    );
  });
  it("returns an empty root for null", () => {
    expect(toMdcAst(null)).toEqual({ type: "root", children: [] });
  });
  it("returns an empty root for a boolean", () => {
    expect(toMdcAst(false)).toEqual({ type: "root", children: [] });
  });
  it("returns a text node for a number", () => {
    expect(toMdcAst(3)).toEqual(root({ type: "text", value: "3" }));
  });
});

describe("toMdcAst — root wrappers", () => {
  it("unwraps an article root into its children", () => {
    const node = tag("article", {}, [tag("p", {}, ["Hello"])]);
    expect(toMdcAst(node)).toEqual({
      type: "root",
      children: [
        {
          type: "element",
          tag: "p",
          props: {},
          children: [{ type: "text", value: "Hello" }],
        },
      ],
    });
  });
  it("unwraps a document root the same way", () => {
    const node = tag("document", {}, [tag("p", {}, ["Hello"])]);
    expect(toMdcAst(node).children).toHaveLength(1);
    expect(toMdcAst(node).children[0]).toMatchObject({ tag: "p" });
  });
});

describe("toMdcAst — block elements", () => {
  it("maps p to a p element", () => {
    expect(toMdcAst(tag("p", {}, ["Hello"]))).toEqual(
      root({
        type: "element",
        tag: "p",
        props: {},
        children: [{ type: "text", value: "Hello" }],
      }),
    );
  });
  it("maps h1..h6 to the matching heading tag", () => {
    expect(toMdcAst(tag("h3", {}, ["Sub"]))).toEqual(
      root({
        type: "element",
        tag: "h3",
        props: {},
        children: [{ type: "text", value: "Sub" }],
      }),
    );
  });
  it("maps hr to an empty hr element", () => {
    expect(toMdcAst(tag("hr"))).toEqual(
      root({ type: "element", tag: "hr", props: {}, children: [] }),
    );
  });
  it("maps blockquote to a blockquote element", () => {
    const node = tag("blockquote", {}, [tag("p", {}, ["Quoted"])]);
    expect(toMdcAst(node)).toEqual(
      root({
        type: "element",
        tag: "blockquote",
        props: {},
        children: [
          {
            type: "element",
            tag: "p",
            props: {},
            children: [{ type: "text", value: "Quoted" }],
          },
        ],
      }),
    );
  });
  it("maps ul/li straight through with no manual indentation logic", () => {
    const node = tag("ul", {}, [
      tag("li", {}, ["alpha"]),
      tag("li", {}, ["beta"]),
    ]);
    expect(toMdcAst(node)).toEqual(
      root({
        type: "element",
        tag: "ul",
        props: {},
        children: [
          {
            type: "element",
            tag: "li",
            props: {},
            children: [{ type: "text", value: "alpha" }],
          },
          {
            type: "element",
            tag: "li",
            props: {},
            children: [{ type: "text", value: "beta" }],
          },
        ],
      }),
    );
  });
  it("carries a numeric ol start attribute into props", () => {
    const node = tag("ol", { start: 5 }, [tag("li", {}, ["five"])]);
    expect(toMdcAst(node)).toEqual(
      root({
        type: "element",
        tag: "ol",
        props: { start: 5 },
        children: [
          {
            type: "element",
            tag: "li",
            props: {},
            children: [{ type: "text", value: "five" }],
          },
        ],
      }),
    );
  });
  it("omits the start prop when ol has no start attribute", () => {
    const node = tag("ol", {}, [tag("li", {}, ["one"])]);
    const out = toMdcAst(node);
    expect(out.children[0]).toMatchObject({ tag: "ol", props: {} });
  });
  it("passes a nested ul straight through as a normal li child", () => {
    const nested = tag("ul", {}, [tag("li", {}, ["child"])]);
    const node = tag("ul", {}, [tag("li", {}, ["parent", nested])]);
    expect(toMdcAst(node)).toEqual(
      root({
        type: "element",
        tag: "ul",
        props: {},
        children: [
          {
            type: "element",
            tag: "li",
            props: {},
            children: [
              { type: "text", value: "parent" },
              {
                type: "element",
                tag: "ul",
                props: {},
                children: [
                  {
                    type: "element",
                    tag: "li",
                    props: {},
                    children: [{ type: "text", value: "child" }],
                  },
                ],
              },
            ],
          },
        ],
      }),
    );
  });
  it("renames the fence language attribute and moves content into props.code", () => {
    const node = tag("pre", { "data-language": "ts" }, ["const x = 1;"]);
    expect(toMdcAst(node)).toEqual(
      root({
        type: "element",
        tag: "pre",
        props: { language: "ts", code: "const x = 1;" },
        children: [],
      }),
    );
  });
  it("defaults the fence language to an empty string when absent", () => {
    const node = tag("pre", {}, ["plain"]);
    expect(toMdcAst(node)).toEqual(
      root({
        type: "element",
        tag: "pre",
        props: { language: "", code: "plain" },
        children: [],
      }),
    );
  });
});

describe("toMdcAst — inline elements", () => {
  it("maps strong/em/s/code to their matching tag", () => {
    expect(toMdcAst(tag("strong", {}, ["bold"]))).toEqual(
      root({
        type: "element",
        tag: "strong",
        props: {},
        children: [{ type: "text", value: "bold" }],
      }),
    );
    expect(toMdcAst(tag("s", {}, ["strike"]))).toEqual(
      root({
        type: "element",
        tag: "s",
        props: {},
        children: [{ type: "text", value: "strike" }],
      }),
    );
  });
  it("carries href into a's props", () => {
    const node = tag("a", { href: "https://example.com" }, ["Click"]);
    expect(toMdcAst(node)).toEqual(
      root({
        type: "element",
        tag: "a",
        props: { href: "https://example.com" },
        children: [{ type: "text", value: "Click" }],
      }),
    );
  });
  it("carries src/alt into img's props with no children", () => {
    const node = tag("img", { src: "/a.png", alt: "Alt text" });
    expect(toMdcAst(node)).toEqual(
      root({
        type: "element",
        tag: "img",
        props: { src: "/a.png", alt: "Alt text" },
        children: [],
      }),
    );
  });
  it("maps br to an empty br element", () => {
    expect(toMdcAst(tag("br"))).toEqual(
      root({ type: "element", tag: "br", props: {}, children: [] }),
    );
  });
});

describe("toMdcAst — GFM table", () => {
  it("passes table/thead/tbody/tr/th/td straight through", () => {
    const thead = tag("thead", {}, [
      tag("tr", {}, [tag("th", {}, ["A"]), tag("th", {}, ["B"])]),
    ]);
    const tbody = tag("tbody", {}, [
      tag("tr", {}, [tag("td", {}, ["1"]), tag("td", {}, ["2"])]),
    ]);
    const node = tag("table", {}, [thead, tbody]);
    expect(toMdcAst(node)).toEqual(
      root({
        type: "element",
        tag: "table",
        props: {},
        children: [
          {
            type: "element",
            tag: "thead",
            props: {},
            children: [
              {
                type: "element",
                tag: "tr",
                props: {},
                children: [
                  {
                    type: "element",
                    tag: "th",
                    props: {},
                    children: [{ type: "text", value: "A" }],
                  },
                  {
                    type: "element",
                    tag: "th",
                    props: {},
                    children: [{ type: "text", value: "B" }],
                  },
                ],
              },
            ],
          },
          {
            type: "element",
            tag: "tbody",
            props: {},
            children: [
              {
                type: "element",
                tag: "tr",
                props: {},
                children: [
                  {
                    type: "element",
                    tag: "td",
                    props: {},
                    children: [{ type: "text", value: "1" }],
                  },
                  {
                    type: "element",
                    tag: "td",
                    props: {},
                    children: [{ type: "text", value: "2" }],
                  },
                ],
              },
            ],
          },
        ],
      }),
    );
  });
});

describe("toMdcAst — custom MDC components", () => {
  it("converts a custom tag's render name to kebab-case and passes attributes through as props", () => {
    const node = tag("DocyardCallout", { type: "warning" }, [
      tag("p", {}, ["Watch out"]),
    ]);
    expect(toMdcAst(node)).toEqual(
      root({
        type: "element",
        tag: "docyard-callout",
        props: { type: "warning" },
        children: [
          {
            type: "element",
            tag: "p",
            props: {},
            children: [{ type: "text", value: "Watch out" }],
          },
        ],
      }),
    );
  });

  it("passes attribute values of any type straight through unmodified", () => {
    const node = tag("Widget", {
      count: 3,
      active: true,
      title: null,
      data: { x: 1 },
    });
    expect(toMdcAst(node)).toEqual(
      root({
        type: "element",
        tag: "widget",
        props: { count: 3, active: true, title: null, data: { x: 1 } },
        children: [],
      }),
    );
  });

  it("passes a self-closing custom tag through with empty children", () => {
    const node = tag("DocyardFigure", { src: "/img.png", alt: "Alt" });
    expect(toMdcAst(node)).toEqual(
      root({
        type: "element",
        tag: "docyard-figure",
        props: { src: "/img.png", alt: "Alt" },
        children: [],
      }),
    );
  });

  it("wraps DocyardEquation's src attribute as $$...$$ display-math child content", () => {
    // DocyardEquation.vue renders via <slot/>, not a `src` prop — there is no
    // such prop on the component, so passing `src` straight through (like
    // every other custom tag) would silently render nothing.
    const node = tag("DocyardEquation", { src: "E = mc^2", id: "eq-1" });
    expect(toMdcAst(node)).toEqual(
      root({
        type: "element",
        tag: "docyard-equation",
        props: { id: "eq-1" },
        children: [{ type: "text", value: "$$\nE = mc^2\n$$" }],
      }),
    );
  });

  it("preserves nested custom components without any colon-depth bookkeeping", () => {
    const inner = tag("DocyardCallout", { type: "note" }, [
      tag("p", {}, ["inner"]),
    ]);
    const outer = tag("DocyardStep", { title: "S1" }, [inner]);
    expect(toMdcAst(outer)).toEqual(
      root({
        type: "element",
        tag: "docyard-step",
        props: { title: "S1" },
        children: [
          {
            type: "element",
            tag: "docyard-callout",
            props: { type: "note" },
            children: [
              {
                type: "element",
                tag: "p",
                props: {},
                children: [{ type: "text", value: "inner" }],
              },
            ],
          },
        ],
      }),
    );
  });
});
