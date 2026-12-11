import { describe, expect, it } from "vitest";
import { linkifyTypeText, unlinkedSee } from "./apiRefs";

describe("linkifyTypeText", () => {
  const refs = [
    { text: "Area", id: "c.Area" },
    { text: "ops::Area", id: "c.ops.Area" },
    { text: "Vec", url: "https://doc.rust-lang.org/std/vec/struct.Vec.html" },
  ];

  it("links names at identifier boundaries, longest first", () => {
    expect(linkifyTypeText("Vec<Box<dyn Area>>", refs)).toEqual([
      { text: "Vec", id: undefined, url: refs[2]!.url },
      { text: "<Box<dyn " },
      { text: "Area", id: "c.Area", url: undefined },
      { text: ">>" },
    ]);
    expect(linkifyTypeText("ops::Area", refs)).toEqual([
      { text: "ops::Area", id: "c.ops.Area", url: undefined },
    ]);
  });

  it("does not link inside longer identifiers", () => {
    expect(linkifyTypeText("AreaMap and MyArea", refs)).toEqual([
      { text: "AreaMap and MyArea" },
    ]);
  });

  it("returns the text whole without refs", () => {
    expect(linkifyTypeText("int", undefined)).toEqual([{ text: "int" }]);
    expect(linkifyTypeText("", [])).toEqual([]);
  });
});

describe("unlinkedSee", () => {
  const links = [
    { text: "WorkerPool", id: "p.WorkerPool" },
    { text: "Guide", url: "https://example.org/guide" },
    { text: "Other", id: "p.Other" },
  ];

  it("drops the links the section already shows", () => {
    const md =
      "- [`WorkerPool`](docyard:p.WorkerPool): Runs jobs.\n- [Guide](https://example.org/guide)";
    expect(unlinkedSee(links, md)).toEqual([links[2]]);
  });

  it("keeps every link when the section links none", () => {
    expect(unlinkedSee(links, "Plain text.")).toEqual(links);
  });
});
