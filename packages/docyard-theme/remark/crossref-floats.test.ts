import { describe, it, expect } from "vitest";
import rehypeCrossrefFloats from "./crossref-floats";

interface HastNode {
  type: string;
  tagName?: string;
  properties?: Record<string, unknown>;
  children?: HastNode[];
  value?: string;
}

const run = (tree: HastNode): HastNode => {
  rehypeCrossrefFloats()(tree);
  return tree;
};

describe("rehypeCrossrefFloats", () => {
  it("rewrites a labeled figure image into a docyard-figure element", () => {
    const tree = run({
      type: "root",
      children: [
        {
          type: "element",
          tagName: "img",
          properties: { id: "fig-arch", src: "/a.svg", alt: "Arch" },
          children: [],
        },
      ],
    });
    expect(tree.children?.[0]).toEqual({
      type: "element",
      tagName: "docyard-figure",
      properties: { id: "fig-arch", src: "/a.svg", alt: "Arch" },
      children: [],
    });
  });

  it("leaves images without a fig- id unchanged", () => {
    const img: HastNode = {
      type: "element",
      tagName: "img",
      properties: { id: "tbl-data", src: "/t.svg" },
      children: [],
    };
    const tree = run({ type: "root", children: [img] });
    expect(tree.children?.[0]).toBe(img);
  });

  it("ignores an image with no id at all", () => {
    const img: HastNode = {
      type: "element",
      tagName: "img",
      properties: { src: "/x.svg" },
      children: [],
    };
    const tree = run({ type: "root", children: [img] });
    expect(tree.children?.[0]).toBe(img);
  });

  it("hoists a paragraph-wrapped figure out of the paragraph", () => {
    // Markdown wraps a standalone image in a <p>; the block <docyard-figure>
    // must replace the <p> rather than nest inside it (invalid HTML → hydration
    // mismatch). Whitespace-only text siblings are ignored.
    const tree = run({
      type: "root",
      children: [
        {
          type: "element",
          tagName: "p",
          children: [
            { type: "text", value: "\n" },
            {
              type: "element",
              tagName: "img",
              properties: { id: "fig-nested", src: "/n.svg" },
              children: [],
            },
          ],
        },
      ],
    });
    expect(tree.children?.[0]?.tagName).toBe("docyard-figure");
    expect(tree.children?.[0]?.properties?.id).toBe("fig-nested");
  });

  it("leaves a figure with surrounding text in place (not a standalone float)", () => {
    const tree = run({
      type: "root",
      children: [
        {
          type: "element",
          tagName: "p",
          children: [
            { type: "text", value: "see " },
            {
              type: "element",
              tagName: "img",
              properties: { id: "fig-inline", src: "/i.svg" },
              children: [],
            },
          ],
        },
      ],
    });
    // Paragraph is preserved; the image is still rewritten in place.
    expect(tree.children?.[0]?.tagName).toBe("p");
    expect(tree.children?.[0]?.children?.[1]?.tagName).toBe("docyard-figure");
  });

  it("is a no-op for a leaf node without children", () => {
    const leaf: HastNode = { type: "text" };
    expect(() => run(leaf)).not.toThrow();
  });
});
