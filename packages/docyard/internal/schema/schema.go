// Package schema defines the Docyard API documentation format, version 2: the
// <name>.docs.json file every extractor writes and the theme renders at
// /api/<name>.
//
// One shape serves every language. A file holds a tree of items (modules,
// classes, functions, REST operations, schemas, ...) linked by parent ids;
// the closed vocabularies below (kinds, parameter kinds, modifiers, ...) are
// shared by Python, Rust, TypeScript, and OpenAPI. The JSON field order is the
// struct field order, so output is byte-stable.
//
// Conventions that hold for the whole file
//
//   - Ids. Every item has an id, a dot-separated list of escaped name
//     segments; see id.go. The first segment is the root item. An id maps to a
//     URL slug by dropping that first segment.
//   - Markup. Every prose field is CommonMark with GFM tables (File.Format ==
//     "markdown"), and nothing else: no raw HTML, ATX headings of level 4 or
//     deeper only (no underlined headings), fenced code only (no indented code
//     blocks) with a language on every fence, and a link to another documented
//     symbol written [text](docyard:<id>). Summaries are one line of inline
//     Markdown. CleanMarkdown brings prose of unknown provenance into this form.
//   - Order. Siblings carry Order, their position in the source; ids and array
//     positions never carry meaning. Items appear parents-first, depth-first.
//   - Receivers. Params never lists a receiver (self, cls, Rust self); the
//     Signature still shows it.
//
// docs.schema.json is the JSON Schema of this file; Validate checks a file
// against it and against the rules JSON Schema cannot state.
package schema

// Version is the Docyard schema version embedded in every *.docs.json file.
// Increment it on breaking changes to field names or semantics. There is no
// reader for older versions.
const Version = "2"

// Format is the only value of File.Format: every prose field is CommonMark with
// GFM tables.
const Format = "markdown"

// Docyard languages, the values of File.Language.
const (
	LangPython     = "python"
	LangRust       = "rust"
	LangTypeScript = "typescript"
	LangOpenAPI    = "openapi"
)

// Languages lists the values of File.Language.
var Languages = []string{LangPython, LangRust, LangTypeScript, LangOpenAPI}

// File is the top-level structure of a *.docs.json file.
type File struct {
	// Docyard is the schema version, always Version.
	Docyard string `json:"docyard"`
	// Language is one of Languages.
	Language string `json:"language"`
	// Name is the API name: the file stem and the URL segment after /api/.
	Name string `json:"name"`
	// Title is the display title when it differs from the root item's name,
	// for example an OpenAPI info.title.
	Title string `json:"title,omitempty"`
	// Version is the documented package, crate, or API version ("" if unknown).
	Version string `json:"version,omitempty"`
	// Format is always Format.
	Format string `json:"format"`
	// Root is the id of the root item: the one item without a parent. It is
	// the package, crate, library, or API itself, and its id is one segment.
	Root string `json:"root"`
	// Generator identifies the extractor that wrote the file.
	Generator Generator `json:"generator"`
	// Repository says how Source locations turn into links.
	Repository *Repository `json:"repository,omitempty"`
	// Spec is the basename of the raw OpenAPI spec written beside the file
	// (language "openapi" only).
	Spec string `json:"spec,omitempty"`
	// Servers lists the base URLs of an OpenAPI API.
	Servers []Server `json:"servers,omitempty"`
	// SecuritySchemes lists the OpenAPI security scheme definitions that
	// HTTP.Security entries refer to by name.
	SecuritySchemes []SecurityScheme `json:"securitySchemes,omitempty"`
	// Diagnostics lists warnings and partial failures met while extracting,
	// in the order they occurred.
	Diagnostics []Diagnostic `json:"diagnostics,omitempty"`
	// Items is the whole tree, parents before children, siblings in source
	// order.
	Items []Item `json:"items"`

	// SpecContent holds the raw OpenAPI spec bytes. It is not serialized;
	// WriteFile writes it beside the docs file.
	SpecContent []byte `json:"-"`
}

// Generator identifies the program and tool that produced a file.
type Generator struct {
	// Name is the extractor, for example "docyard-python".
	Name string `json:"name"`
	// Version is the Docyard release that ran it.
	Version string `json:"version"`
	// Tool is the parser behind the extractor ("griffe", "rustdoc-json",
	// "typescript", "openapi"), and ToolVersion its version (for rustdoc, the
	// JSON format version).
	Tool        string `json:"tool,omitempty"`
	ToolVersion string `json:"toolVersion,omitempty"`
}

// Repository describes where the documented source is published.
type Repository struct {
	// URL is a template with the placeholders {path} (Source.File), {line}
	// (Source.Line), and {rev}. ExpandSourceURL fills it.
	URL string `json:"url,omitempty"`
	// Rev is the revision {rev} stands for (a commit hash); empty if unknown.
	Rev string `json:"rev,omitempty"`
}

// Diagnostic is a warning, error, or note raised while extracting.
type Diagnostic struct {
	// Level is one of DiagnosticLevels. An error means part of the API is
	// missing from the file.
	Level   string `json:"level"`
	Message string `json:"message"`
	// File and Line locate the cause in the source tree (File as in Source).
	File string `json:"file,omitempty"`
	Line int    `json:"line,omitempty"`
}

// Diagnostic levels.
const (
	LevelError   = "error"
	LevelWarning = "warning"
	LevelInfo    = "info"
)

// DiagnosticLevels lists the values of Diagnostic.Level.
var DiagnosticLevels = []string{LevelError, LevelWarning, LevelInfo}

// Item is one documented symbol, from a module down to a parameter-bearing
// member, or one REST operation or schema.
//
// Fields that do not apply to a kind are omitted, never emitted empty.
type Item struct {
	// ID identifies the item within the file; see id.go.
	ID string `json:"id"`
	// Kind is one of Kinds.
	Kind string `json:"kind"`
	// Subkind refines Kind for display, a lower-case word such as "dataclass"
	// or "package"; see the table in the documentation. It never changes how
	// an item is structured.
	Subkind string `json:"subkind,omitempty"`
	// Name is the item's own name as written in the source, without the
	// disambiguator the id may carry.
	Name string `json:"name"`
	// Path is the unescaped name of every id segment, root first. It is
	// derived from ID and exists for readers that do not parse ids.
	Path []string `json:"path"`
	// Parent is the id of the containing item; empty for the root only.
	Parent string `json:"parent,omitempty"`
	// Order is the zero-based position among the item's siblings in source
	// order. It is always written, 0 included.
	Order int `json:"order"`

	// Visibility is one of Visibilities; empty means public. Extractors omit
	// private items; "protected" and "internal" members are kept.
	Visibility string `json:"visibility,omitempty"`
	// Modifiers lists the item's modifiers, drawn from Modifiers, sorted
	// alphabetically.
	Modifiers []string `json:"modifiers,omitempty"`
	// Synthesized marks an item the language or the extractor implies and
	// that has no declaration of its own: an implicit parent module, a
	// generated constructor, the "schemas" group of an OpenAPI file.
	Synthesized bool `json:"synthesized,omitempty"`

	// Signature is the declaration in the language's own syntax on one
	// logical line, without body or trailing colon, brace, or semicolon, and
	// with generics, bounds, where clauses, modifiers, and defaults, for
	// example "pub fn lerp(a: f64, b: f64, t: f64) -> f64". It is never a
	// placeholder. Empty only for modules and namespaces.
	Signature string `json:"signature,omitempty"`
	// Type is the type of a field, property, variable, or constant, and the
	// aliased type of a typealias, as written.
	Type string `json:"type,omitempty"`
	// Value is the initializer of a constant or variable, the discriminant
	// of an enum variant, or the default of a field, as written (or
	// "<factory: dict>" for a default factory).
	Value string `json:"value,omitempty"`
	// TypeParams lists generic parameters in declaration order.
	TypeParams []TypeParam `json:"typeParams,omitempty"`
	// Params lists the parameters of a callable in declaration order, and the
	// props of a component. Receivers are omitted.
	Params []Param `json:"params,omitempty"`
	// Returns describes the return value of a callable.
	Returns *Returns `json:"returns,omitempty"`
	// Yields describes what a generator or iterator yields.
	Yields *Returns `json:"yields,omitempty"`
	// Raises lists the errors a callable documents.
	Raises []Raise `json:"raises,omitempty"`
	// Overloads lists every public call form in source order when there are
	// two or more. Signature, Params, and Returns then describe the
	// implementation (or, where the language hides it, Overloads[0]).
	Overloads []Overload `json:"overloads,omitempty"`
	// Decorators lists decorators and attributes that no other field carries.
	Decorators []Decorator `json:"decorators,omitempty"`
	// Features lists the cargo features that must be enabled to use the item.
	Features []string `json:"features,omitempty"`

	// Bases lists direct supertypes. Subclasses and implementors are derived
	// by readers from the inverse of this list.
	Bases []Base `json:"bases,omitempty"`
	// InheritedFrom is the id of the member declaration this item was
	// inherited from. Such an item is a slim entry (no description) that
	// extractors emit only when asked to.
	InheritedFrom string `json:"inheritedFrom,omitempty"`
	// AliasOf is the id of the canonical item when this entry is another
	// public path to it (a re-export or alias). The entry has no children.
	AliasOf string `json:"aliasOf,omitempty"`

	// Deprecated is non-nil when the item is deprecated, even if empty.
	Deprecated *Deprecation `json:"deprecated,omitempty"`
	// Since is the version that introduced the item.
	Since string `json:"since,omitempty"`
	// See lists related symbols and links: Text is the label, ID or URL the
	// target.
	See []Ref `json:"see,omitempty"`

	// Summary is the first sentence or paragraph, inline Markdown on one line.
	Summary string `json:"summary,omitempty"`
	// Description is the remaining documentation, block Markdown. It does not
	// repeat what Examples, Sections, Params, Returns, or Raises hold.
	Description string `json:"description,omitempty"`
	// Examples lists code examples.
	Examples []Example `json:"examples,omitempty"`
	// Sections lists named sections beyond the description.
	Sections []Section `json:"sections,omitempty"`

	// Refs resolves the names that occur in the item's signature and type
	// strings; see Ref.
	Refs []Ref `json:"refs,omitempty"`
	// HTTP holds what only an OpenAPI operation has (kind "operation").
	HTTP *HTTP `json:"http,omitempty"`
	// Source locates the declaration.
	Source *Source `json:"source,omitempty"`
}

// Kinds is the closed vocabulary of Item.Kind, shared by all languages.
//
//	module     a Python module or package, Rust module or crate root, TypeScript
//	           module or library root, and an OpenAPI API root, tag, or schema group
//	namespace  a TypeScript namespace
//	class      Python class, TypeScript class
//	struct     Rust struct (and union, subkind "union")
//	enum       Python Enum, Rust enum, TypeScript enum, OpenAPI enum schema
//	interface  TypeScript interface
//	trait      Rust trait, Python Protocol (subkind "protocol")
//	typealias  type alias, Rust associated type, Python TypeVar (subkind "typevar")
//	function   free function
//	method     function with a receiver or in a class, trait, or impl
//	constructor  Python __init__ or __new__ made visible, TypeScript constructor
//	property   accessor-backed member (Python @property, TypeScript get/set)
//	field      stored data member, including enum payload and schema properties
//	variable   module-level variable or static
//	constant   constant, associated constant
//	variant    enum member or Rust enum variant
//	macro      Rust macro
//	component  React or Vue component
//	operation  OpenAPI operation
//	schema     OpenAPI schema
const (
	KindModule      = "module"
	KindNamespace   = "namespace"
	KindClass       = "class"
	KindStruct      = "struct"
	KindEnum        = "enum"
	KindInterface   = "interface"
	KindTrait       = "trait"
	KindTypeAlias   = "typealias"
	KindFunction    = "function"
	KindMethod      = "method"
	KindConstructor = "constructor"
	KindProperty    = "property"
	KindField       = "field"
	KindVariable    = "variable"
	KindConstant    = "constant"
	KindVariant     = "variant"
	KindMacro       = "macro"
	KindComponent   = "component"
	KindOperation   = "operation"
	KindSchema      = "schema"
)

// Kinds lists the values of Item.Kind.
var Kinds = []string{
	KindModule, KindNamespace, KindClass, KindStruct, KindEnum, KindInterface,
	KindTrait, KindTypeAlias, KindFunction, KindMethod, KindConstructor,
	KindProperty, KindField, KindVariable, KindConstant, KindVariant,
	KindMacro, KindComponent, KindOperation, KindSchema,
}

// Visibilities lists the values of Item.Visibility. Empty means public.
var Visibilities = []string{"public", "protected", "private", "internal"}

// Modifiers lists the values of Item.Modifiers.
//
//	abstract        cannot be instantiated or must be overridden
//	async           coroutine or async function
//	classmethod     Python @classmethod
//	const           Rust const fn, TypeScript const enum
//	default         Rust trait method with a default body
//	extern          Rust extern fn
//	final           cannot be overridden or subclassed
//	generator       yields instead of returning
//	non-exhaustive  Rust #[non_exhaustive]
//	optional        member may be absent (TypeScript "name?", OpenAPI property
//	                not in required)
//	override        overrides a base member
//	readonly        cannot be assigned (TypeScript readonly, frozen dataclass,
//	                OpenAPI readOnly)
//	sealed          closed set of subtypes
//	static          no receiver: Python @staticmethod, TypeScript static, Rust
//	                associated function without self
//	unsafe          Rust unsafe
var Modifiers = []string{
	"abstract", "async", "classmethod", "const", "default", "extern", "final",
	"generator", "non-exhaustive", "optional", "override", "readonly", "sealed",
	"static", "unsafe",
}

// TypeParam is a generic parameter.
type TypeParam struct {
	Name string `json:"name"`
	// Kind is one of TypeParamKinds; empty means "type".
	Kind string `json:"kind,omitempty"`
	// Bound is the constraint as written ("Scalar", "int | str", "usize" for a
	// const parameter).
	Bound   string `json:"bound,omitempty"`
	Default string `json:"default,omitempty"`
	// Doc is Markdown.
	Doc string `json:"doc,omitempty"`
}

// TypeParamKinds lists the values of TypeParam.Kind.
var TypeParamKinds = []string{"type", "const", "lifetime", "paramspec", "typevartuple"}

// Param is a parameter of a callable, a prop of a component, or a parameter
// of an OpenAPI operation.
type Param struct {
	Name string `json:"name"`
	// Kind is one of ParamKinds. Operation parameters use "keyword-only".
	Kind string `json:"kind"`
	// In is the location of an OpenAPI parameter, one of ParamLocations.
	In   string `json:"in,omitempty"`
	Type string `json:"type,omitempty"`
	// Default is the default value as written; "<factory: dict>" for a
	// dataclass default factory. A parameter with a default is optional.
	Default string `json:"default,omitempty"`
	// Optional means a caller may leave the parameter out. It is not set for
	// variadic kinds.
	Optional bool `json:"optional,omitempty"`
	// Doc is Markdown.
	Doc string `json:"doc,omitempty"`
}

// ParamKinds lists the values of Param.Kind in the order the language allows
// them in a parameter list (props stand apart).
//
//	positional-only  Python before "/"
//	positional       passable by position or by name
//	var-positional   *args, Rust and TypeScript rest parameters
//	keyword-only     after "*" in Python, and named inputs such as OpenAPI parameters
//	var-keyword      **kwargs
//	prop             component prop
var ParamKinds = []string{
	"positional-only", "positional", "var-positional", "keyword-only",
	"var-keyword", "prop",
}

// ParamLocations lists the values of Param.In.
var ParamLocations = []string{"path", "query", "header", "cookie"}

// Returns describes a return or yield value.
type Returns struct {
	Type string `json:"type,omitempty"`
	// Doc is Markdown.
	Doc string `json:"doc,omitempty"`
}

// Raise describes an error a callable documents.
type Raise struct {
	Type string `json:"type"`
	// ID is the resolved item id when the type is documented in this file.
	ID string `json:"id,omitempty"`
	// Doc is Markdown.
	Doc string `json:"doc,omitempty"`
}

// Overload is one public call form of an overloaded callable.
type Overload struct {
	Signature  string      `json:"signature"`
	TypeParams []TypeParam `json:"typeParams,omitempty"`
	Params     []Param     `json:"params,omitempty"`
	Returns    *Returns    `json:"returns,omitempty"`
	// Doc is Markdown specific to this form.
	Doc string `json:"doc,omitempty"`
}

// Decorator is a decorator or attribute, for example @dataclass(frozen=True)
// or #[repr(u8)].
type Decorator struct {
	// Name is the decorator's name without arguments ("dataclass", "repr").
	Name string `json:"name"`
	// Text is the decorator as written, including arguments and sigil.
	Text string `json:"text"`
}

// Base is a direct supertype.
type Base struct {
	// Text is the type as written ("Generic[T]", "Display").
	Text string `json:"text"`
	// ID is the resolved item id when documented in this file.
	ID string `json:"id,omitempty"`
	// Relation is one of BaseRelations: "extends" for base classes, parent
	// interfaces, supertraits, and allOf schemas; "implements" for
	// implemented interfaces and traits.
	Relation string `json:"relation"`
}

// BaseRelations lists the values of Base.Relation.
var BaseRelations = []string{"extends", "implements"}

// Deprecation marks an item as deprecated.
type Deprecation struct {
	// Since is the version that deprecated the item.
	Since string `json:"since,omitempty"`
	// Message is the reason, Markdown.
	Message string `json:"message,omitempty"`
	// Replacement is the id of the item to use instead, when known.
	Replacement string `json:"replacement,omitempty"`
}

// Ref ties a piece of text to the item or page it names. It serves two
// purposes with one shape.
//
// In Item.Refs, Text is a name exactly as it occurs in the item's signature,
// type strings, bases, and decorators ("Widget", "ops::Area", "Vec"); a reader
// links every occurrence at identifier boundaries, longest Text first. Text
// is unique within an item, so one name resolves to one target. Exactly one of
// ID (a documented item) and URL (external documentation) is set.
//
// In Item.See, Text is the link label and ID or URL the target.
type Ref struct {
	Text string `json:"text"`
	ID   string `json:"id,omitempty"`
	URL  string `json:"url,omitempty"`
}

// Example is a code example.
type Example struct {
	// Title is an optional heading, plain text.
	Title string `json:"title,omitempty"`
	// Text is optional prose that introduces the code, Markdown.
	Text string `json:"text,omitempty"`
	// Code is the code without fences, without hidden scaffolding lines, and
	// without callout markers. REPL transcripts (Language "pycon") keep their
	// prompts; readers drop prompts and output when copying.
	Code string `json:"code"`
	// Language is the fence language ("python", "rust", "typescript", "json",
	// "bash", "pycon", "text").
	Language string `json:"language"`
	// Flags are doctest flags in kebab case: "no-run", "should-panic",
	// "compile-fail", "ignore".
	Flags []string `json:"flags,omitempty"`
}

// Section is a named block of documentation beyond the description.
type Section struct {
	// Kind is one of SectionKinds.
	Kind string `json:"kind"`
	// Title is the heading for kind "other"; empty otherwise.
	Title string `json:"title,omitempty"`
	// Markdown is the section body.
	Markdown string `json:"markdown"`
}

// SectionKinds lists the values of Section.Kind. "see-also" holds prose that
// could not be turned into Item.See entries; "attributes" holds class
// attribute docs that no field item took over.
var SectionKinds = []string{
	"notes", "warnings", "see-also", "attributes", "safety", "errors",
	"panics", "other",
}

// Source locates a declaration.
type Source struct {
	// File is relative to the project root (the directory of docyard.toml),
	// with forward slashes, no leading slash, and no "..".
	File string `json:"file"`
	// Line is one-based.
	Line int `json:"line"`
	// URL is the link to the declaration, from Repository.URL; empty when
	// the project configures none.
	URL string `json:"url,omitempty"`
}

// HTTP carries the REST facts of an OpenAPI operation. The operation is
// still an Item: Params hold its path, query, header, and cookie parameters,
// Returns its primary success response, Deprecated, Summary, and Description
// as for any callable; Parent is its first tag.
type HTTP struct {
	// Method is the upper-case HTTP method ("GET").
	Method string `json:"method"`
	// Route is the path template ("/widgets/{id}").
	Route string `json:"route"`
	// OperationID is the spec's operationId, empty when it has none (the
	// item name is then synthesized).
	OperationID string `json:"operationId,omitempty"`
	// Tags lists every tag; the item sits under the first, and under the
	// tag "default" without any.
	Tags []string `json:"tags,omitempty"`
	// Request describes the request body.
	Request *Request `json:"request,omitempty"`
	// Responses lists every response in spec order, "default" last.
	Responses []Response `json:"responses,omitempty"`
	// Security lists the effective alternatives: any one requirement
	// authorizes the call. Empty means no authentication.
	Security []SecurityRequirement `json:"security,omitempty"`
	// Servers overrides File.Servers for this operation.
	Servers []Server `json:"servers,omitempty"`
}

// HTTPMethods lists the values of HTTP.Method.
var HTTPMethods = []string{"GET", "PUT", "POST", "DELETE", "OPTIONS", "HEAD", "PATCH", "TRACE"}

// Request describes a request body.
type Request struct {
	// Description is Markdown.
	Description string    `json:"description,omitempty"`
	Required    bool      `json:"required,omitempty"`
	Content     []Content `json:"content,omitempty"`
}

// Response describes one response of an operation.
type Response struct {
	// Status is "200", "404", a range such as "2XX", or "default".
	Status string `json:"status"`
	// Description is Markdown.
	Description string    `json:"description,omitempty"`
	Content     []Content `json:"content,omitempty"`
	// Headers lists response headers as parameters with In "header".
	Headers []Param `json:"headers,omitempty"`
}

// Content is a body in one media type.
type Content struct {
	// MediaType is for example "application/json".
	MediaType string `json:"mediaType"`
	// Type is the body schema rendered like any type string, so names in it
	// resolve through the operation's Refs.
	Type     string    `json:"type,omitempty"`
	Examples []Example `json:"examples,omitempty"`
}

// SecurityRequirement is one alternative: all of its Schemes apply together.
type SecurityRequirement struct {
	Schemes []SecurityUse `json:"schemes"`
}

// SecurityUse names a File.SecuritySchemes entry and the scopes required.
type SecurityUse struct {
	Name   string   `json:"name"`
	Scopes []string `json:"scopes,omitempty"`
}

// SecurityScheme is an OpenAPI security scheme definition.
type SecurityScheme struct {
	Name string `json:"name"`
	// Type is one of SecuritySchemeTypes.
	Type string `json:"type"`
	// Description is Markdown.
	Description string `json:"description,omitempty"`
	// Scheme is the HTTP authorization scheme ("bearer", "basic").
	Scheme       string `json:"scheme,omitempty"`
	BearerFormat string `json:"bearerFormat,omitempty"`
	// In and Parameter locate an apiKey: one of "query", "header", "cookie",
	// and the key's name.
	In               string      `json:"in,omitempty"`
	Parameter        string      `json:"parameter,omitempty"`
	OpenIDConnectURL string      `json:"openIdConnectUrl,omitempty"`
	Flows            []OAuthFlow `json:"flows,omitempty"`
}

// SecuritySchemeTypes lists the values of SecurityScheme.Type.
var SecuritySchemeTypes = []string{"apiKey", "http", "oauth2", "openIdConnect", "mutualTLS"}

// OAuthFlow is one OAuth2 flow.
type OAuthFlow struct {
	// Type is one of OAuthFlowTypes.
	Type             string  `json:"type"`
	AuthorizationURL string  `json:"authorizationUrl,omitempty"`
	TokenURL         string  `json:"tokenUrl,omitempty"`
	RefreshURL       string  `json:"refreshUrl,omitempty"`
	Scopes           []Scope `json:"scopes,omitempty"`
}

// OAuthFlowTypes lists the values of OAuthFlow.Type.
var OAuthFlowTypes = []string{"implicit", "password", "clientCredentials", "authorizationCode"}

// Scope is an OAuth2 scope.
type Scope struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// Server is a base URL of an API.
type Server struct {
	URL string `json:"url"`
	// Description is Markdown.
	Description string `json:"description,omitempty"`
}
