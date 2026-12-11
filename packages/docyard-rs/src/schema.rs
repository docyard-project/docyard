//! The Docyard API schema: the contents of a `*.docs.json` file, version 2.
//!
//! Fields that the extractor leaves out when empty default to empty values
//! here, so every field is always present on the Rust side. Prose fields are
//! Markdown; links to other documented symbols use `docyard:<id>`.

use serde::{Deserialize, Serialize};

/// The schema version this crate understands, as found in [`File::docyard`].
pub const SCHEMA_VERSION: &str = "2";

/// One extracted API: everything documented in one package, crate, module, or OpenAPI spec.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct File {
    /// Schema version, currently [`SCHEMA_VERSION`].
    pub docyard: String,
    /// `"python"`, `"rust"`, `"typescript"`, or `"openapi"`.
    pub language: String,
    /// API name, also the stem of the `.docs.json` file name.
    pub name: String,
    /// Display title, when the source has one.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub title: String,
    /// Version of the package, crate, or spec, when known.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub version: String,
    /// How prose fields are written; always `"markdown"`.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub format: String,
    /// Id of the root item.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub root: String,
    /// The extractor that wrote the file.
    #[serde(default)]
    pub generator: Generator,
    /// Where source links point.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub repository: Option<Repository>,
    /// For OpenAPI, the file name of the raw spec written next to the `.docs.json` file.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub spec: String,
    /// Servers the API is served from (OpenAPI).
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub servers: Vec<Server>,
    /// Authentication schemes (OpenAPI).
    #[serde(
        rename = "securitySchemes",
        default,
        skip_serializing_if = "Vec::is_empty"
    )]
    pub security_schemes: Vec<SecurityScheme>,
    /// Warnings and errors found while extracting.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub diagnostics: Vec<Diagnostic>,
    /// The documented symbols, parents before children.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub items: Vec<Item>,
}

/// The extractor that produced a file.
#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Generator {
    pub name: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub version: String,
    /// The tool the extractor drives, such as `griffe`.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub tool: String,
    #[serde(
        rename = "toolVersion",
        default,
        skip_serializing_if = "String::is_empty"
    )]
    pub tool_version: String,
}

/// Where the source links of a file point.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Repository {
    /// A URL template with `{path}`, `{line}`, and `{rev}`.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub url: String,
    /// The revision the template's `{rev}` stands for.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub rev: String,
}

/// A warning or error found while extracting.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Diagnostic {
    /// `"error"`, `"warning"`, or `"info"`.
    pub level: String,
    pub message: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub file: String,
    #[serde(default, skip_serializing_if = "is_zero")]
    pub line: u32,
}

/// One documented symbol: a function, class, method, type, endpoint, and so on.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Item {
    /// Stable id of the item; see the schema documentation for the grammar.
    pub id: String,
    /// One of the closed set of kinds (`"module"`, `"class"`, `"function"`, ...).
    pub kind: String,
    /// A finer label for display, such as `"dataclass"`.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub subkind: String,
    /// The item's own name, unescaped.
    pub name: String,
    /// Qualified name, one segment per element, root first.
    pub path: Vec<String>,
    /// The `id` of the enclosing item; empty on the root.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub parent: String,
    /// Position among its siblings, in source order.
    pub order: u32,
    /// Empty when public; otherwise `"protected"`, `"private"`, or `"internal"`.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub visibility: String,
    /// `"async"`, `"static"`, `"abstract"`, and so on.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub modifiers: Vec<String>,
    /// Set when the item has no declaration of its own.
    #[serde(default, skip_serializing_if = "std::ops::Not::not")]
    pub synthesized: bool,
    /// The declaration on one logical line.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub signature: String,
    /// Type of a field, property, variable, or constant.
    #[serde(rename = "type", default, skip_serializing_if = "String::is_empty")]
    pub ty: String,
    /// Initializer, discriminant, or default.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub value: String,
    /// Generic parameters.
    #[serde(rename = "typeParams", default, skip_serializing_if = "Vec::is_empty")]
    pub type_params: Vec<TypeParam>,
    /// Function parameters or component props.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub params: Vec<Param>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub returns: Option<Returns>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub yields: Option<Returns>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub raises: Vec<Raise>,
    /// Every public call form, in source order.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub overloads: Vec<Overload>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub decorators: Vec<Decorator>,
    /// Cargo features the item is gated by.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub features: Vec<String>,
    /// Direct supertypes.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub bases: Vec<Base>,
    /// The id of the declaring member, for an inherited entry.
    #[serde(
        rename = "inheritedFrom",
        default,
        skip_serializing_if = "String::is_empty"
    )]
    pub inherited_from: String,
    /// The canonical id this entry is another public path to.
    #[serde(rename = "aliasOf", default, skip_serializing_if = "String::is_empty")]
    pub alias_of: String,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub deprecated: Option<Deprecation>,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub since: String,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub see: Vec<Ref>,
    /// One line of inline Markdown.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub summary: String,
    /// Block Markdown.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub examples: Vec<Example>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub sections: Vec<Section>,
    /// Names in the signature and types that resolve to items or URLs.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub refs: Vec<Ref>,
    /// HTTP details of an OpenAPI operation.
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub http: Option<Http>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub source: Option<Source>,
}

/// A generic parameter.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct TypeParam {
    pub name: String,
    /// `"type"` (default), `"const"`, `"lifetime"`, `"paramspec"`, or `"typevartuple"`.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub kind: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub bound: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub default: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub doc: String,
}

/// A function parameter or a component prop.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Param {
    pub name: String,
    /// `"positional-only"`, `"positional"`, `"var-positional"`, `"keyword-only"`, `"var-keyword"`, or `"prop"`.
    pub kind: String,
    /// For an operation parameter: `"path"`, `"query"`, `"header"`, or `"cookie"`.
    #[serde(rename = "in", default, skip_serializing_if = "String::is_empty")]
    pub location: String,
    #[serde(rename = "type", default, skip_serializing_if = "String::is_empty")]
    pub ty: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub default: String,
    /// Set when the parameter may be left out.
    #[serde(default, skip_serializing_if = "std::ops::Not::not")]
    pub optional: bool,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub doc: String,
}

/// The return value of a function or method.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Returns {
    #[serde(rename = "type", default, skip_serializing_if = "String::is_empty")]
    pub ty: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub doc: String,
}

/// An exception a function may raise.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Raise {
    #[serde(rename = "type")]
    pub ty: String,
    /// The resolved item, when it is documented.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub id: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub doc: String,
}

/// One call form of an overloaded function.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Overload {
    pub signature: String,
    #[serde(rename = "typeParams", default, skip_serializing_if = "Vec::is_empty")]
    pub type_params: Vec<TypeParam>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub params: Vec<Param>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub returns: Option<Returns>,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub doc: String,
}

/// A decorator or attribute not carried by another field.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Decorator {
    pub name: String,
    pub text: String,
}

/// A direct supertype.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Base {
    pub text: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub id: String,
    /// `"extends"` or `"implements"`.
    pub relation: String,
}

/// A deprecation notice.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Deprecation {
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub since: String,
    /// Markdown.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub message: String,
    /// The id of the replacement.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub replacement: String,
}

/// A name that resolves to an item in the file or to an external URL.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Ref {
    pub text: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub id: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub url: String,
}

/// A code example.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Example {
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub title: String,
    /// Markdown caption.
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub text: String,
    /// Code without fences or hidden lines.
    pub code: String,
    pub language: String,
    /// `"no-run"`, `"should-panic"`, and so on.
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub flags: Vec<String>,
}

/// A named block of prose that has no field of its own.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Section {
    /// `"notes"`, `"warnings"`, `"see-also"`, `"attributes"`, `"safety"`, `"errors"`, `"panics"`, or `"other"`.
    pub kind: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub title: String,
    pub markdown: String,
}

/// Where a symbol is defined.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Source {
    /// Relative to the project root.
    pub file: String,
    pub line: u32,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub url: String,
}

/// The HTTP details of an OpenAPI operation.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Http {
    /// Upper case.
    pub method: String,
    pub route: String,
    #[serde(
        rename = "operationId",
        default,
        skip_serializing_if = "String::is_empty"
    )]
    pub operation_id: String,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub tags: Vec<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub request: Option<Request>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub responses: Vec<Response>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub security: Vec<SecurityRequirement>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub servers: Vec<Server>,
}

/// A request body.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Request {
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
    #[serde(default, skip_serializing_if = "std::ops::Not::not")]
    pub required: bool,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub content: Vec<Content>,
}

/// A response.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Response {
    pub status: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub content: Vec<Content>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub headers: Vec<Param>,
}

/// A media type of a body.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Content {
    #[serde(rename = "mediaType")]
    pub media_type: String,
    #[serde(rename = "type", default, skip_serializing_if = "String::is_empty")]
    pub ty: String,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub examples: Vec<Example>,
}

/// One alternative way to authenticate.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct SecurityRequirement {
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub schemes: Vec<SecurityUse>,
}

/// A scheme and the scopes an operation needs from it.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct SecurityUse {
    pub name: String,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub scopes: Vec<String>,
}

/// An authentication scheme.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct SecurityScheme {
    pub name: String,
    /// `"apiKey"`, `"http"`, `"oauth2"`, `"openIdConnect"`, or `"mutualTLS"`.
    #[serde(rename = "type")]
    pub ty: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub scheme: String,
    #[serde(
        rename = "bearerFormat",
        default,
        skip_serializing_if = "String::is_empty"
    )]
    pub bearer_format: String,
    #[serde(rename = "in", default, skip_serializing_if = "String::is_empty")]
    pub location: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub parameter: String,
    #[serde(
        rename = "openIdConnectUrl",
        default,
        skip_serializing_if = "String::is_empty"
    )]
    pub open_id_connect_url: String,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub flows: Vec<OAuthFlow>,
}

/// An OAuth 2.0 flow.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct OAuthFlow {
    #[serde(rename = "type")]
    pub ty: String,
    #[serde(
        rename = "authorizationUrl",
        default,
        skip_serializing_if = "String::is_empty"
    )]
    pub authorization_url: String,
    #[serde(rename = "tokenUrl", default, skip_serializing_if = "String::is_empty")]
    pub token_url: String,
    #[serde(
        rename = "refreshUrl",
        default,
        skip_serializing_if = "String::is_empty"
    )]
    pub refresh_url: String,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub scopes: Vec<Scope>,
}

/// An OAuth scope.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Scope {
    pub name: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
}

/// A server an API is served from.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Server {
    pub url: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
}

fn is_zero(n: &u32) -> bool {
    *n == 0
}
