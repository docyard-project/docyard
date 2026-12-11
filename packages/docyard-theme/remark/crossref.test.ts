import { describe, it, expect } from "vitest";
import remarkCrossref, { tokenizeCrossrefs } from "./crossref";

interface MdastNode {
  type: string;
  value?: string;
  data?: { hName?: string; hProperties?: Record<string, unknown> };
  children?: MdastNode[];
}

describe("tokenizeCrossrefs", () => {
  it("leaves plain text alone", () => {
    expect(tokenizeCrossrefs("nothing here")).toEqual([
      { kind: "text", value: "nothing here" },
    ]);
  });
  it("extracts @fig-, @tbl-, @eq- references", () => {
    expect(
      tokenizeCrossrefs("see @fig-arch and @tbl-data and @eq-emc"),
    ).toEqual([
      { kind: "text", value: "see " },
      { kind: "ref", target: "fig-arch" },
      { kind: "text", value: " and " },
      { kind: "ref", target: "tbl-data" },
      { kind: "text", value: " and " },
      { kind: "ref", target: "eq-emc" },
    ]);
  });
  it("ignores a plain @key (citation, not a crossref)", () => {
    expect(tokenizeCrossrefs("cite @smith2023 here")).toEqual([
      { kind: "text", value: "cite @smith2023 here" },
    ]);
  });
  it("does not match inside an email", () => {
    expect(tokenizeCrossrefs("a@fig-b.com")).toEqual([
      { kind: "text", value: "a@fig-b.com" },
    ]);
  });
  it("also matches @sec- and @lst- references", () => {
    expect(tokenizeCrossrefs("@sec-intro and @lst-main")).toEqual([
      { kind: "ref", target: "sec-intro" },
      { kind: "text", value: " and " },
      { kind: "ref", target: "lst-main" },
    ]);
  });
});

describe("remarkCrossref (mdast plugin)", () => {
  const run = (tree: MdastNode): MdastNode => {
    remarkCrossref()(tree);
    return tree;
  };

  it("leaves a text node without references untouched", () => {
    const text: MdastNode = { type: "text", value: "plain prose" };
    const tree = run({ type: "root", children: [text] });
    expect(tree.children).toEqual([text]);
    // The original node is preserved by reference when unchanged.
    expect(tree.children?.[0]).toBe(text);
  });

  it("splits a text node into text and cross-ref nodes", () => {
    const tree = run({
      type: "root",
      children: [{ type: "text", value: "see @fig-arch now" }],
    });
    expect(tree.children).toEqual([
      { type: "text", value: "see " },
      {
        type: "docyard-cross-ref",
        data: {
          hName: "docyard-cross-ref",
          hProperties: { target: "fig-arch" },
        },
        children: [],
      },
      { type: "text", value: " now" },
    ]);
  });

  it("recurses into non-text children", () => {
    const tree = run({
      type: "root",
      children: [
        {
          type: "paragraph",
          children: [{ type: "text", value: "@tbl-data" }],
        },
      ],
    });
    expect(tree.children?.[0]?.children?.[0]?.type).toBe("docyard-cross-ref");
  });
});
