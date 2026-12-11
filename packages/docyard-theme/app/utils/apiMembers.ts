import type { DocyardKind, ItemSummary } from "../types/docyard-api";

/** Members of one kind under one heading. */
export interface MemberGroup {
  /** Stable key; the heading id is `groupId(key)`. */
  key: string;
  /** Plural heading text. */
  label: string;
  items: ItemSummary[];
}

/** Id of a group's heading on the page. */
export function groupId(key: string): string {
  return `group-${key}`;
}

const CONTAINERS = new Set<DocyardKind>(["module", "namespace"]);

interface GroupSpec {
  key: string;
  label: string;
}

// Group order inside a module or namespace: structure first, then the types
// it defines, then what a caller uses.
const CONTAINER_GROUPS: Partial<Record<DocyardKind, GroupSpec>> = {
  module: { key: "modules", label: "Modules" },
  namespace: { key: "namespaces", label: "Namespaces" },
  class: { key: "classes", label: "Classes" },
  struct: { key: "structs", label: "Structs" },
  enum: { key: "enums", label: "Enums" },
  interface: { key: "interfaces", label: "Interfaces" },
  trait: { key: "traits", label: "Traits" },
  component: { key: "components", label: "Components" },
  schema: { key: "schemas", label: "Schemas" },
  typealias: { key: "type-aliases", label: "Type aliases" },
  function: { key: "functions", label: "Functions" },
  macro: { key: "macros", label: "Macros" },
  operation: { key: "operations", label: "Operations" },
  variable: { key: "variables", label: "Variables" },
  constant: { key: "constants", label: "Constants" },
  // Listed last; a module holds none of these in practice.
  method: { key: "methods", label: "Methods" },
  constructor: { key: "constructors", label: "Constructors" },
  property: { key: "properties", label: "Properties" },
  field: { key: "fields", label: "Fields" },
  variant: { key: "variants", label: "Variants" },
};
const CONTAINER_ORDER = Object.keys(CONTAINER_GROUPS) as DocyardKind[];

// Group order inside a type: how to make one, what it holds, what it does.
const TYPE_GROUPS: GroupSpec[] = [
  { key: "constructors", label: "Constructors" },
  { key: "variants", label: "Variants" },
  { key: "fields", label: "Fields" },
  { key: "properties", label: "Properties" },
  { key: "constants", label: "Constants" },
  { key: "associated-types", label: "Associated types" },
  { key: "nested-types", label: "Nested types" },
  { key: "methods", label: "Methods" },
  { key: "special-methods", label: "Special methods" },
  { key: "other", label: "Other members" },
];

const DUNDER = /^__[A-Za-z0-9_]+__$/;
const NESTED_TYPES = new Set<DocyardKind>([
  "class",
  "struct",
  "enum",
  "interface",
  "trait",
  "module",
  "namespace",
]);

function typeGroupKey(m: ItemSummary): string {
  switch (m.kind) {
    case "constructor":
      return "constructors";
    case "variant":
      return "variants";
    case "field":
    case "variable":
      return "fields";
    case "property":
      return "properties";
    case "constant":
      return "constants";
    case "typealias":
      return "associated-types";
    case "method":
    case "function":
    case "macro":
      return DUNDER.test(m.name) ? "special-methods" : "methods";
    default:
      return NESTED_TYPES.has(m.kind) ? "nested-types" : "other";
  }
}

/**
 * Splits an item's members into headed groups in reading order. Inside a
 * group the item's own members come first in source order, then the ones it
 * inherits, also in source order.
 */
export function groupMembers(
  parentKind: DocyardKind | undefined,
  members: readonly ItemSummary[],
): MemberGroup[] {
  const container = parentKind === undefined || CONTAINERS.has(parentKind);
  const buckets = new Map<string, MemberGroup>();
  const specs = new Map<string, GroupSpec>();
  const rank = new Map<string, number>();

  if (container) {
    CONTAINER_ORDER.forEach((kind, i) => {
      const spec = CONTAINER_GROUPS[kind]!;
      specs.set(kind, spec);
      rank.set(spec.key, i);
    });
  } else {
    TYPE_GROUPS.forEach((spec, i) => {
      specs.set(spec.key, spec);
      rank.set(spec.key, i);
    });
  }

  for (const m of members) {
    const spec = specs.get(container ? m.kind : typeGroupKey(m))!;
    let group = buckets.get(spec.key);
    if (!group) {
      group = { key: spec.key, label: spec.label, items: [] };
      buckets.set(spec.key, group);
    }
    group.items.push(m);
  }

  const bySource = (a: ItemSummary, b: ItemSummary) =>
    Number(a.inheritedFrom !== undefined) -
      Number(b.inheritedFrom !== undefined) ||
    a.order - b.order ||
    a.name.localeCompare(b.name);
  return [...buckets.values()]
    .map((g) => ({ ...g, items: [...g.items].sort(bySource) }))
    .sort((a, b) => rank.get(a.key)! - rank.get(b.key)!);
}
