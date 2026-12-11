// The types of a `<name>.docs.json` file, schema version 2: the TypeScript
// twin of packages/docyard/internal/schema (a Go test fails when a field,
// enum, or the version drifts from it). packages/docyard-theme keeps a copy for
// the theme; keep the two the same.

export const DOCYARD_SCHEMA_VERSION = "2" as const;

export const DOCYARD_LANGUAGES = [
  "python",
  "rust",
  "typescript",
  "openapi",
] as const;
export type DocyardLanguage = (typeof DOCYARD_LANGUAGES)[number];

/** Closed vocabulary of `DocyardItem.kind`, shared by every language. */
export const DOCYARD_KINDS = [
  "module",
  "namespace",
  "class",
  "struct",
  "enum",
  "interface",
  "trait",
  "typealias",
  "function",
  "method",
  "constructor",
  "property",
  "field",
  "variable",
  "constant",
  "variant",
  "macro",
  "component",
  "operation",
  "schema",
] as const;
export type DocyardKind = (typeof DOCYARD_KINDS)[number];

export const DOCYARD_MODIFIERS = [
  "abstract",
  "async",
  "classmethod",
  "const",
  "default",
  "extern",
  "final",
  "generator",
  "non-exhaustive",
  "optional",
  "override",
  "readonly",
  "sealed",
  "static",
  "unsafe",
] as const;
export type DocyardModifier = (typeof DOCYARD_MODIFIERS)[number];

/** In the order a parameter list allows them; `prop` stands apart. */
export const DOCYARD_PARAM_KINDS = [
  "positional-only",
  "positional",
  "var-positional",
  "keyword-only",
  "var-keyword",
  "prop",
] as const;
export type DocyardParamKind = (typeof DOCYARD_PARAM_KINDS)[number];

export const DOCYARD_SECTION_KINDS = [
  "notes",
  "warnings",
  "see-also",
  "attributes",
  "safety",
  "errors",
  "panics",
  "other",
] as const;
export type DocyardSectionKind = (typeof DOCYARD_SECTION_KINDS)[number];

export type DocyardVisibility = "public" | "protected" | "private" | "internal";
export type DocyardTypeParamKind =
  | "type"
  | "const"
  | "lifetime"
  | "paramspec"
  | "typevartuple";
export type DocyardParamLocation = "path" | "query" | "header" | "cookie";
export type DocyardBaseRelation = "extends" | "implements";
export type DocyardDiagnosticLevel = "error" | "warning" | "info";
export type DocyardHttpMethod =
  | "GET"
  | "PUT"
  | "POST"
  | "DELETE"
  | "OPTIONS"
  | "HEAD"
  | "PATCH"
  | "TRACE";

export interface DocyardGenerator {
  name: string;
  version: string;
  tool?: string;
  toolVersion?: string;
}

export interface DocyardRepository {
  /** Template with `{path}`, `{line}`, and `{rev}`. */
  url?: string;
  rev?: string;
}

export interface DocyardDiagnostic {
  level: DocyardDiagnosticLevel;
  message: string;
  file?: string;
  line?: number;
}

export interface DocyardServer {
  url: string;
  description?: string;
}

export interface DocyardScope {
  name: string;
  description?: string;
}

export interface DocyardOAuthFlow {
  type: "implicit" | "password" | "clientCredentials" | "authorizationCode";
  authorizationUrl?: string;
  tokenUrl?: string;
  refreshUrl?: string;
  scopes?: DocyardScope[];
}

export interface DocyardSecurityScheme {
  name: string;
  type: "apiKey" | "http" | "oauth2" | "openIdConnect" | "mutualTLS";
  description?: string;
  scheme?: string;
  bearerFormat?: string;
  in?: "query" | "header" | "cookie";
  parameter?: string;
  openIdConnectUrl?: string;
  flows?: DocyardOAuthFlow[];
}

export interface DocyardSecurityUse {
  name: string;
  scopes?: string[];
}

/** One alternative: all of its schemes apply together. */
export interface DocyardSecurityRequirement {
  schemes: DocyardSecurityUse[];
}

export interface DocyardTypeParam {
  name: string;
  /** Absent means "type". */
  kind?: DocyardTypeParamKind;
  bound?: string;
  default?: string;
  doc?: string;
}

export interface DocyardParam {
  name: string;
  kind: DocyardParamKind;
  /** Location of an OpenAPI parameter; set on operation parameters only. */
  in?: DocyardParamLocation;
  type?: string;
  default?: string;
  /** A caller may leave the parameter out. Never set on variadic kinds. */
  optional?: boolean;
  doc?: string;
}

export interface DocyardReturns {
  type?: string;
  doc?: string;
}

export interface DocyardRaise {
  type: string;
  /** Resolved item id when the error type is documented in the file. */
  id?: string;
  doc?: string;
}

export interface DocyardOverload {
  signature: string;
  typeParams?: DocyardTypeParam[];
  params?: DocyardParam[];
  returns?: DocyardReturns;
  doc?: string;
}

export interface DocyardDecorator {
  name: string;
  text: string;
}

export interface DocyardBase {
  text: string;
  id?: string;
  relation: DocyardBaseRelation;
}

export interface DocyardDeprecation {
  since?: string;
  message?: string;
  /** Id of the item to use instead. */
  replacement?: string;
}

/**
 * In `DocyardItem.refs`: a name as it occurs in the item's signature and type
 * strings, resolved to an item id or an external URL; link every occurrence at
 * identifier boundaries, longest text first (see `linkifyTypeText`).
 * In `DocyardItem.see`: a link label and its target.
 */
export interface DocyardRef {
  text: string;
  id?: string;
  url?: string;
}

export interface DocyardExample {
  title?: string;
  /** Markdown that introduces the code. */
  text?: string;
  /** Code without fences or hidden lines. `pycon` transcripts keep prompts. */
  code: string;
  language: string;
  /** Kebab-case doctest flags: "no-run", "should-panic", "compile-fail", "ignore". */
  flags?: string[];
}

export interface DocyardSection {
  kind: DocyardSectionKind;
  /** Heading for kind "other". */
  title?: string;
  markdown: string;
}

export interface DocyardSource {
  /** Relative to the project root, forward slashes. */
  file: string;
  line: number;
  /** Link to the declaration; absent when the project configures none. */
  url?: string;
}

export interface DocyardContent {
  mediaType: string;
  type?: string;
  examples?: DocyardExample[];
}

export interface DocyardRequest {
  description?: string;
  required?: boolean;
  content?: DocyardContent[];
}

export interface DocyardResponse {
  /** "200", "404", "2XX", or "default". */
  status: string;
  description?: string;
  content?: DocyardContent[];
  headers?: DocyardParam[];
}

export interface DocyardHttp {
  method: DocyardHttpMethod;
  route: string;
  operationId?: string;
  tags?: string[];
  request?: DocyardRequest;
  responses?: DocyardResponse[];
  /** Effective alternatives; any one authorizes the call. Absent: none. */
  security?: DocyardSecurityRequirement[];
  servers?: DocyardServer[];
}

export interface DocyardItem {
  /** Dot-separated escaped segments, root first; see `app/utils/apiId.ts`. */
  id: string;
  kind: DocyardKind;
  /** Display refinement: "dataclass", "package", "exception", ... */
  subkind?: string;
  /** Own name without the id's disambiguator. */
  name: string;
  /** Unescaped names of the id's segments, root first. */
  path: string[];
  /** Id of the containing item; absent on the root only. */
  parent?: string;
  /** Zero-based position among siblings in source order. */
  order: number;
  visibility?: DocyardVisibility;
  modifiers?: DocyardModifier[];
  synthesized?: boolean;
  /** Language-native one-line declaration. Absent on modules and namespaces. */
  signature?: string;
  /** Type of a field, property, variable, or constant; target of an alias. */
  type?: string;
  /** Initializer, discriminant, or default as written. */
  value?: string;
  typeParams?: DocyardTypeParam[];
  params?: DocyardParam[];
  returns?: DocyardReturns;
  yields?: DocyardReturns;
  raises?: DocyardRaise[];
  /** Every public call form, when there are two or more. */
  overloads?: DocyardOverload[];
  decorators?: DocyardDecorator[];
  /** Cargo features needed to use the item. */
  features?: string[];
  bases?: DocyardBase[];
  inheritedFrom?: string;
  /** Canonical item id when this entry is another public path to it. */
  aliasOf?: string;
  /** Present (possibly empty) when the item is deprecated. */
  deprecated?: DocyardDeprecation;
  since?: string;
  see?: DocyardRef[];
  /** One line of inline Markdown. */
  summary?: string;
  description?: string;
  examples?: DocyardExample[];
  sections?: DocyardSection[];
  refs?: DocyardRef[];
  http?: DocyardHttp;
  source?: DocyardSource;
}

export interface DocyardFile {
  docyard: typeof DOCYARD_SCHEMA_VERSION;
  language: DocyardLanguage;
  /** API name: file stem and the URL segment after /api/. */
  name: string;
  title?: string;
  version?: string;
  format: "markdown";
  /** Id of the root item. */
  root: string;
  generator: DocyardGenerator;
  repository?: DocyardRepository;
  /** Basename of the raw OpenAPI spec beside the file. */
  spec?: string;
  servers?: DocyardServer[];
  securitySchemes?: DocyardSecurityScheme[];
  diagnostics?: DocyardDiagnostic[];
  items: DocyardItem[];
}
