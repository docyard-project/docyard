import { describe, expect, it } from "vitest";
import type { DocyardKind, ItemSummary } from "../types/docyard-api";
import { groupId, groupMembers } from "./apiMembers";

let n = 0;
function m(
  name: string,
  kind: DocyardKind,
  order: number,
  extra: Partial<ItemSummary> = {},
): ItemSummary {
  n += 1;
  return {
    id: `pkg.${name}~${n}`,
    name,
    kind,
    slug: [name],
    order,
    deprecated: false,
    ...extra,
  };
}

const keys = (g: ReturnType<typeof groupMembers>) => g.map((x) => x.key);
const names = (g: ReturnType<typeof groupMembers>, key: string) =>
  g.find((x) => x.key === key)?.items.map((i) => i.name);

describe("groupMembers in a class", () => {
  const members = [
    m("__iter__", "method", 6),
    m("enqueue", "method", 3),
    m("__init__", "constructor", 0),
    m("size", "property", 5),
    m("maxsize", "field", 1),
    m("__enter__", "method", 7),
    m("get", "method", 2),
    m("created_at", "field", 4),
  ];

  it("orders groups constructor, fields, properties, methods, special methods", () => {
    expect(keys(groupMembers("class", members))).toEqual([
      "constructors",
      "fields",
      "properties",
      "methods",
      "special-methods",
    ]);
  });

  it("keeps source order inside a group", () => {
    const groups = groupMembers("class", members);
    expect(names(groups, "methods")).toEqual(["get", "enqueue"]);
    expect(names(groups, "fields")).toEqual(["maxsize", "created_at"]);
    expect(names(groups, "special-methods")).toEqual(["__iter__", "__enter__"]);
  });

  it("uses plural headings", () => {
    const labels = groupMembers("class", members).map((g) => g.label);
    expect(labels).toEqual([
      "Constructors",
      "Fields",
      "Properties",
      "Methods",
      "Special methods",
    ]);
  });

  it("lists inherited members after the class's own", () => {
    const groups = groupMembers("class", [
      m("toString", "method", 0, { inheritedFrom: "pkg.Base.toString" }),
      m("create", "method", 5),
    ]);
    expect(names(groups, "methods")).toEqual(["create", "toString"]);
  });
});

describe("groupMembers in an enum", () => {
  it("shows Variants first, in declaration order", () => {
    const groups = groupMembers("enum", [
      m("Second", "variant", 1),
      m("First", "variant", 0),
      m("Third", "variant", 2),
      m("describe", "method", 3),
    ]);
    expect(keys(groups)).toEqual(["variants", "methods"]);
    expect(groups[0]?.label).toBe("Variants");
    expect(names(groups, "variants")).toEqual(["First", "Second", "Third"]);
  });
});

describe("groupMembers in a trait or struct", () => {
  it("keeps associated items apart from methods and nested types", () => {
    const groups = groupMembers("trait", [
      m("area", "method", 2),
      m("Output", "typealias", 0),
      m("ID", "constant", 1),
      m("Inner", "struct", 3),
    ]);
    expect(keys(groups)).toEqual([
      "constants",
      "associated-types",
      "nested-types",
      "methods",
    ]);
  });
});

describe("groupMembers in a module", () => {
  it("groups by kind with modules first and functions after the types", () => {
    const groups = groupMembers("module", [
      m("sum", "function", 4),
      m("Point", "struct", 1),
      m("ops", "module", 0),
      m("ORIGIN", "constant", 6),
      m("Shape", "trait", 2),
      m("Meters", "typealias", 3),
      m("point", "macro", 5),
    ]);
    expect(keys(groups)).toEqual([
      "modules",
      "structs",
      "traits",
      "type-aliases",
      "functions",
      "macros",
      "constants",
    ]);
  });

  it("treats a missing parent kind as a module", () => {
    expect(keys(groupMembers(undefined, [m("A", "class", 0)]))).toEqual([
      "classes",
    ]);
  });

  it("omits empty groups and returns nothing for no members", () => {
    expect(groupMembers("module", [])).toEqual([]);
  });

  it("lists OpenAPI operations and schemas", () => {
    const groups = groupMembers("module", [
      m("Widget", "schema", 1),
      m("listWidgets", "operation", 0),
    ]);
    expect(keys(groups)).toEqual(["schemas", "operations"]);
  });
});

describe("groupId", () => {
  it("prefixes keys so ids cannot collide with member anchors", () => {
    expect(groupId("methods")).toBe("group-methods");
  });
});
