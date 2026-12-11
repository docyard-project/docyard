import type {
  DocyardFileMeta,
  DocyardItem,
  DocyardKind,
  DocyardSource,
  DocyardVisibility,
} from "../types/docyard-api";
import { displayPath } from "./apiId";
import { firstParagraphPlain, inlineToPlain } from "./apiMarkdown";

const KIND_LABELS: Record<DocyardKind, string> = {
  module: "Module",
  namespace: "Namespace",
  class: "Class",
  struct: "Struct",
  enum: "Enum",
  interface: "Interface",
  trait: "Trait",
  typealias: "Type alias",
  function: "Function",
  method: "Method",
  constructor: "Constructor",
  property: "Property",
  field: "Field",
  variable: "Variable",
  constant: "Constant",
  variant: "Variant",
  macro: "Macro",
  component: "Component",
  operation: "Operation",
  schema: "Schema",
};

// What a subkind shows instead of the plain kind label, keyed "kind/subkind".
// The subkinds are the ones the extractors emit (see the extraction docs); one
// that is not listed is shown as written, capitalized.
const SUBKIND_LABELS: Record<string, string> = {
  "module/package": "Package",
  "module/crate": "Crate",
  "module/library": "Library",
  "module/api": "API",
  "module/tag": "Tag",
  "module/schemas": "Schemas",
  "module/webhooks": "Webhooks",
  "class/dataclass": "Dataclass",
  "class/exception": "Exception",
  "class/namedtuple": "Named tuple",
  "class/typeddict": "Typed dict",
  "struct/tuple": "Tuple struct",
  "struct/unit": "Unit struct",
  "struct/union": "Union",
  "trait/protocol": "Protocol",
  "trait/auto": "Auto trait",
  "typealias/typevar": "Type variable",
  "typealias/newtype": "New type",
  "typealias/associated": "Associated type",
  "method/special": "Special method",
  "macro/declarative": "Declarative macro",
  "macro/derive": "Derive macro",
  "macro/attribute": "Attribute macro",
  "macro/function-like": "Function-like macro",
  "component/react": "React component",
  "component/vue": "Vue component",
  "schema/object": "Schema",
  "schema/one-of": "One of",
  "schema/any-of": "Any of",
  "schema/alias": "Schema alias",
  "schema/any": "Any value",
};

function capitalize(word: string): string {
  return word.charAt(0).toUpperCase() + word.slice(1).replace(/-/g, " ");
}

/**
 * Specific badge text for an item: "Dataclass", "Crate", "GET", "Webhook".
 * An enum's subkind is its value type (OpenAPI), shown after the kind.
 */
export function kindLabel(
  kind: DocyardKind,
  subkind?: string,
  webhook = false,
): string {
  if (webhook) return "Webhook";
  if (kind === "operation" && subkind) return subkind.toUpperCase();
  if (kind === "enum" && subkind) return `Enum of ${subkind}`;
  if (subkind)
    return SUBKIND_LABELS[`${kind}/${subkind}`] ?? capitalize(subkind);
  return KIND_LABELS[kind];
}

/** A visibility worth marking: public is the default and is not shown. */
export function visibilityLabel(
  visibility: DocyardVisibility | undefined,
): string | null {
  return visibility && visibility !== "public" ? visibility : null;
}

/** Qualified name in the language's own notation: `a.b.C`, `a::b::C`. */
export function qualifiedName(
  file: Pick<DocyardFileMeta, "language">,
  path: readonly string[],
): string {
  return displayPath(file.language, [...path]);
}

/** Heading, tab title, and share title of a page, in one notation. */
export function pageTitle(
  file: Pick<DocyardFileMeta, "language" | "name" | "title">,
  item: Pick<DocyardItem, "path"> | null,
): string {
  if (item === null) return file.title || file.name;
  return qualifiedName(file, item.path);
}

/** The text and target of an item's source reference, or null. */
export interface SourceRef {
  label: string;
  url?: string;
}

/**
 * The source reference of an item: a link when the file configured a URL
 * template, plain text otherwise. An alias entry shows none, because its
 * location is a private file that the reader does not import from.
 */
export function sourceRef(item: {
  source?: DocyardSource;
  aliasOf?: string;
}): SourceRef | null {
  if (!item.source || item.aliasOf) return null;
  const label = `${item.source.file}:${item.source.line}`;
  return item.source.url ? { label, url: item.source.url } : { label };
}

/**
 * Plain-text description of a page for its meta tags: the subject's summary,
 * else the first paragraph of its description, else a line naming the API.
 * On the index the subject is the API's root.
 */
export function pageDescription(view: {
  file: Pick<DocyardFileMeta, "name" | "title">;
  item: Pick<DocyardItem, "summary" | "description"> | null;
  root: Pick<DocyardItem, "summary" | "description"> | null;
}): string {
  const subject = view.item ?? view.root;
  if (subject?.summary) return inlineToPlain(subject.summary);
  if (subject?.description) {
    const text = firstParagraphPlain(subject.description);
    if (text) return text;
  }
  return `API reference of ${view.file.title || view.file.name}.`;
}
