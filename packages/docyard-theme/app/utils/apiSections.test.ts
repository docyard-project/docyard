import { describe, expect, it } from "vitest";
import type { DocyardItem, ItemSummary } from "../types/docyard-api";
import {
  derivedLabel,
  nestedModules,
  pageBlocks,
  pageOutline,
  type BlockInput,
} from "./apiSections";

function item(extra: Partial<DocyardItem> = {}): DocyardItem {
  return {
    id: "pkg.f",
    kind: "function",
    name: "f",
    path: ["pkg", "f"],
    order: 0,
    ...extra,
  };
}

function summary(
  name: string,
  kind: ItemSummary["kind"],
  order: number,
): ItemSummary {
  return {
    id: `pkg.C.${name}`,
    name,
    kind,
    slug: ["C", name],
    order,
    deprecated: false,
  };
}

const empty: BlockInput = {
  item: null,
  root: null,
  members: [],
  derived: [],
  aliases: [],
  modules: [],
};

const ids = (input: BlockInput) => pageBlocks(input).map((b) => b.id);

describe("pageBlocks", () => {
  it("lists the parts of a function page in reading order", () => {
    const f = item({
      params: [{ name: "a", kind: "positional" }],
      returns: { type: "int" },
      raises: [{ type: "ValueError" }],
      examples: [{ code: "f(1)", language: "python" }],
      sections: [
        { kind: "notes", markdown: "x" },
        { kind: "warnings", markdown: "y" },
      ],
      see: [{ text: "g", id: "pkg.g" }],
    });
    expect(ids({ ...empty, item: f })).toEqual([
      "parameters",
      "returns",
      "raises",
      "examples",
      "notes",
      "warnings",
      "see-also",
    ]);
  });

  it("shows overloads only when there are two or more", () => {
    const one = item({ overloads: [{ signature: "f()" }] });
    const two = item({
      overloads: [{ signature: "f()" }, { signature: "f(a)" }],
    });
    expect(ids({ ...empty, item: one })).toEqual([]);
    expect(ids({ ...empty, item: two })).toEqual(["overloads"]);
  });

  it("leaves out the item's own parameters and return value when overloads document theirs", () => {
    const params = [{ name: "a", kind: "positional" as const, doc: "first" }];
    const returns = { type: "int" };
    const documented = item({
      params,
      returns,
      raises: [{ type: "RangeError" }],
      overloads: [
        { signature: "f(a)", params, returns },
        {
          signature: "f(a, b)",
          params: [{ name: "b", kind: "positional", doc: "second" }],
        },
      ],
    });
    expect(ids({ ...empty, item: documented })).toEqual([
      "overloads",
      "raises",
    ]);
    // An implementation whose overloads carry no prose keeps its own.
    const bare = item({
      params,
      returns: { type: "int", doc: "the value" },
      overloads: [{ signature: "f(a)" }, { signature: "f(a, b)" }],
    });
    expect(ids({ ...empty, item: bare })).toEqual([
      "overloads",
      "parameters",
      "returns",
    ]);
  });

  it("folds the see links into a see-also section", () => {
    const f = item({
      sections: [{ kind: "see-also", markdown: "More." }],
      see: [{ text: "g", id: "pkg.g" }],
    });
    const blocks = pageBlocks({ ...empty, item: f });
    expect(blocks.map((b) => b.id)).toEqual(["see-also"]);
    expect(blocks[0]?.withSee).toBe(true);
  });

  it("calls the parameters of a component Props", () => {
    const c = item({
      kind: "component",
      params: [{ name: "label", kind: "prop" }],
    });
    expect(pageBlocks({ ...empty, item: c })[0]).toMatchObject({
      id: "props",
      label: "Props",
    });
  });

  it("keeps ids unique when sections repeat", () => {
    const f = item({
      sections: [
        { kind: "notes", markdown: "a" },
        { kind: "notes", markdown: "b" },
        { kind: "other", title: "Thread safety", markdown: "c" },
      ],
    });
    expect(ids({ ...empty, item: f })).toEqual([
      "notes",
      "notes-2",
      "thread-safety",
    ]);
  });

  it("puts member groups after the description blocks", () => {
    const cls = item({
      kind: "class",
      examples: [{ code: "C()", language: "python" }],
    });
    const blocks = pageBlocks({
      ...empty,
      item: cls,
      members: [
        summary("run", "method", 1),
        summary("__init__", "constructor", 0),
      ],
    });
    expect(blocks.map((b) => b.id)).toEqual([
      "examples",
      "group-constructors",
      "group-methods",
    ]);
  });

  it("lists subclasses, implementors, and aliases last", () => {
    const trait = item({ kind: "trait" });
    const blocks = pageBlocks({
      ...empty,
      item: trait,
      derived: [summary("A", "struct", 0)],
      aliases: [summary("B", "trait", 1)],
    });
    expect(blocks.map((b) => [b.id, b.label])).toEqual([
      ["derived", "Implementors"],
      ["aliases", "Also available as"],
    ]);
    expect(derivedLabel("class")).toBe("Subclasses");
    expect(derivedLabel("interface")).toBe("Implementors");
  });

  it("builds the index page from the root, its members, and nested modules", () => {
    const root = item({
      id: "pkg",
      kind: "module",
      name: "pkg",
      path: ["pkg"],
      examples: [{ code: "import pkg", language: "python" }],
    });
    const blocks = pageBlocks({
      ...empty,
      root,
      members: [summary("Job", "class", 0)],
      modules: [summary("pool", "module", 1)],
    });
    expect(blocks.map((b) => b.id)).toEqual([
      "examples",
      "group-classes",
      "nested-modules",
    ]);
  });

  it("describes OpenAPI operations", () => {
    const op = item({
      kind: "operation",
      http: {
        method: "GET",
        route: "/widgets",
        request: { required: true },
        responses: [{ status: "200" }],
        security: [{ schemes: [{ name: "api_key" }] }],
      },
    });
    expect(ids({ ...empty, item: op })).toEqual([
      "request",
      "responses",
      "authentication",
    ]);
  });
});

describe("pageOutline", () => {
  it("links every block and nests member cards under their group", () => {
    const cls = item({
      kind: "class",
      id: "pkg.C",
      params: [{ name: "x", kind: "positional" }],
    });
    const blocks = pageBlocks({
      ...empty,
      item: cls,
      members: [summary("run", "method", 0), summary("stop", "method", 1)],
    });
    expect(pageOutline(blocks)).toEqual([
      { id: "parameters", text: "Parameters", depth: 2 },
      {
        id: "group-methods",
        text: "Methods",
        depth: 2,
        children: [
          { id: "m-run", text: "run", depth: 3 },
          { id: "m-stop", text: "stop", depth: 3 },
        ],
      },
    ]);
  });
});

describe("nestedModules", () => {
  it("keeps modules and namespaces below the first level", () => {
    const top = { ...summary("a", "module", 0), slug: ["a"] };
    const deep = { ...summary("b", "module", 0), slug: ["a", "b"] };
    const ns = { ...summary("c", "namespace", 0), slug: ["a", "c"] };
    const cls = { ...summary("D", "class", 0), slug: ["a", "D"] };
    expect(nestedModules([top, deep, ns, cls])).toEqual([deep, ns]);
  });
});
