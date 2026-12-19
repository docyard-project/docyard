import { describe, expect, it } from "vitest";
import { minimarkToHast } from "./tree";

describe("minimarkToHast", () => {
  it("writes elements and text as hast", () => {
    expect(
      minimarkToHast([["p", { "last-run": "x" }, "Hello ", ["em", {}, "you"]]]),
    ).toEqual({
      type: "root",
      children: [
        {
          type: "element",
          tagName: "p",
          properties: { "last-run": "x" },
          children: [
            { type: "text", value: "Hello " },
            {
              type: "element",
              tagName: "em",
              properties: {},
              children: [{ type: "text", value: "you" }],
            },
          ],
        },
      ],
    });
  });

  it("parses a JSON prop and keeps a malformed one as text", () => {
    const root = minimarkToHast([
      ["u-tabs", { ":items": '[{"label":"A"}]', ":open": "{not json" }],
    ]);
    const node = root.children[0];
    expect(node?.type === "element" && node.properties).toEqual({
      items: [{ label: "A" }],
      open: "{not json",
    });
  });

  it("gives every class list as an array", () => {
    const root = minimarkToHast([
      ["pre", { className: "language-ts shiki" }],
      ["span", { class: "line" }],
      ["div", { className: ["custom"] }],
    ]);
    const classes = root.children.map((n) =>
      n.type === "element" ? n.properties.className : undefined,
    );
    expect(classes).toEqual([["language-ts", "shiki"], ["line"], ["custom"]]);
  });
});
