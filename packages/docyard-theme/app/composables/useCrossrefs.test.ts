import { describe, it, expect } from "vitest";
import { collect, type CrossrefEntry } from "./useCrossrefs";

// A minimark node is `[tag, props, ...children]`; a node list is an array whose
// first element is itself a node array. `collect` walks that structure and
// assigns per-kind, document-order numbers to ids matching
// `(fig|tbl|eq|sec|lst)-`.

describe("collect", () => {
  it("numbers each kind independently in document order", () => {
    const map: Record<string, CrossrefEntry> = {};
    const body = [
      ["div", { id: "fig-a" }],
      ["div", { id: "fig-b" }],
      ["div", { id: "tbl-x" }],
      ["p", {}, ["span", { id: "eq-1" }]],
    ];
    collect(body, {}, "/page", map);
    expect(map).toEqual({
      "fig-a": { kind: "fig", number: 1, path: "/page" },
      "fig-b": { kind: "fig", number: 2, path: "/page" },
      "tbl-x": { kind: "tbl", number: 1, path: "/page" },
      "eq-1": { kind: "eq", number: 1, path: "/page" },
    });
  });

  it("numbers sections and listings alongside floats", () => {
    const map: Record<string, CrossrefEntry> = {};
    const body = [
      ["h2", { id: "sec-intro" }],
      ["h2", { id: "sec-usage" }],
      ["pre", { id: "lst-main" }],
    ];
    collect(body, {}, "/page", map);
    expect(map).toEqual({
      "sec-intro": { kind: "sec", number: 1, path: "/page" },
      "sec-usage": { kind: "sec", number: 2, path: "/page" },
      "lst-main": { kind: "lst", number: 1, path: "/page" },
    });
  });

  it("ignores ids that are not a recognized crossref kind", () => {
    const map: Record<string, CrossrefEntry> = {};
    collect(
      [
        ["div", { id: "note-aside" }],
        ["div", { id: "plain" }],
      ],
      {},
      "/p",
      map,
    );
    expect(map).toEqual({});
  });

  it("recurses into nested children to find deep labels", () => {
    const map: Record<string, CrossrefEntry> = {};
    const body = [["section", {}, ["figure", { id: "fig-deep" }]]];
    collect(body, {}, "/nested", map);
    expect(map["fig-deep"]).toEqual({
      kind: "fig",
      number: 1,
      path: "/nested",
    });
  });

  it("keeps per-document counters separate but shares the output map", () => {
    const map: Record<string, CrossrefEntry> = {};
    collect([["div", { id: "fig-a" }]], {}, "/one", map);
    // Fresh per-doc counter -> figure numbering restarts at 1 on the next page.
    collect([["div", { id: "fig-b" }]], {}, "/two", map);
    expect(map["fig-a"]?.number).toBe(1);
    expect(map["fig-b"]?.number).toBe(1);
    expect(map["fig-b"]?.path).toBe("/two");
  });

  it("is a no-op for non-array input", () => {
    const map: Record<string, CrossrefEntry> = {};
    collect(undefined, {}, "/p", map);
    collect("text", {}, "/p", map);
    expect(map).toEqual({});
  });
});
