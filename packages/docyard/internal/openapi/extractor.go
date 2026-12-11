// Package openapi extracts an OpenAPI 3.0 or 3.1 spec into the Docyard schema.
//
// The mapping, in short. The API is the root module (subkind "api"); each tag is
// a module (subkind "tag") holding its operations; webhooks sit in a
// synthesized "webhooks" module; component schemas sit in a synthesized
// "schemas" module, an object as a schema with its properties as fields and an
// enum as an enum with its values as variants. An operation with several tags
// is one item under its first tag, and lists every tag in its http.tags. Names
// of component schemas in type strings resolve through the item's refs.
//
// The spec is read as an ordered node tree, so every list in the output
// follows the source and the output is byte-stable.
package openapi

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// Options selects the spec to extract.
type Options struct {
	// Name is the API name; it names the root item and the raw spec copy. Empty
	// means DefaultName(Src).
	Name string
	// Src is the spec file (.yaml, .yml, or .json), an absolute path or one
	// relative to the working directory.
	Src string
	// Root is the absolute project root. When set, items and diagnostics carry
	// the spec's path relative to it and the line of their definition; when
	// empty they carry no source location.
	Root string
}

// DefaultName is the API name for a spec file that has none configured: the
// file name without its extension and without a trailing ".openapi" or
// ".swagger" ("widgets.openapi.yaml" is "widgets").
func DefaultName(src string) string {
	base := filepath.Base(src)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	for _, suffix := range []string{".openapi", ".swagger"} {
		if trimmed := strings.TrimSuffix(base, suffix); trimmed != "" {
			base = trimmed
		}
	}
	return base
}

var supportedVersion = regexp.MustCompile(`^3\.[01](\.[0-9]+)?(-.+)?$`)

// Extract reads the OpenAPI 3.x spec at opts.Src and returns the docs file:
// the item tree, the spec title and version, file-level servers and security
// schemes, and the raw spec bytes to write beside it (File.Spec names that
// copy, for example "rest-api.openapi.yaml").
func Extract(opts Options) (*schema.File, error) {
	ext := strings.ToLower(filepath.Ext(opts.Src))
	switch ext {
	case ".json", ".yaml", ".yml":
	default:
		return nil, fmt.Errorf("unsupported spec extension %q: use .json, .yaml, or .yml", ext)
	}
	raw, err := os.ReadFile(opts.Src)
	if err != nil {
		return nil, fmt.Errorf("read spec: %w", err)
	}
	root, err := parseSpec(raw, ext)
	if err != nil {
		return nil, fmt.Errorf("parse spec %s: %w", filepath.Base(opts.Src), err)
	}
	if !isMapping(root) {
		return nil, fmt.Errorf("%s is not an OpenAPI document: the top level must be an object", filepath.Base(opts.Src))
	}
	if err := checkVersion(filepath.Base(opts.Src), root); err != nil {
		return nil, err
	}

	name := opts.Name
	if name == "" {
		name = DefaultName(opts.Src)
	}
	d := &doc{root: root, ids: schema.NewIDAllocator()}
	if opts.Root != "" {
		d.file = schema.ProjectPath(opts.Root, "", opts.Src)
	}

	f := schema.NewFile(schema.LangOpenAPI, name)
	f.Generator.Tool = "openapi"
	f.Generator.ToolVersion = field(root, "openapi")
	info := get(root, "info")
	f.Version = field(info, "version")
	f.Title = schema.CleanInline(field(info, "title"))
	f.Spec = name + ".openapi" + ext
	f.SpecContent = raw
	f.SecuritySchemes = d.securitySchemes()
	f.Servers = d.serversOf(root)
	f.Items = d.build(name, info)
	f.Root = d.rootID
	f.Diagnostics = d.diags
	schema.Normalize(&f)
	return &f, nil
}

// parseSpec reads the spec into a node tree: a JSON file with the JSON parser,
// anything else with the YAML one. The result is the top-level value, nil for
// an empty document.
func parseSpec(raw []byte, ext string) (*yaml.Node, error) {
	if ext == ".json" {
		return parseJSON(raw)
	}
	var tree yaml.Node
	if err := yaml.Unmarshal(raw, &tree); err != nil {
		return nil, err
	}
	if tree.Kind != yaml.DocumentNode || len(tree.Content) == 0 {
		return nil, nil
	}
	return deref(tree.Content[0]), nil
}

// checkVersion accepts OpenAPI 3.0 and 3.1 and explains anything else.
func checkVersion(file string, root *yaml.Node) error {
	if sw := field(root, "swagger"); sw != "" {
		return fmt.Errorf("%s is a Swagger %s document; Docyard reads OpenAPI 3.0 and 3.1 only, so convert the spec to OpenAPI 3 first (for example with swagger2openapi)", file, sw)
	}
	v := field(root, "openapi")
	switch {
	case v == "":
		return fmt.Errorf("%s has no openapi field, so it is not an OpenAPI 3 document", file)
	case !supportedVersion.MatchString(v):
		return fmt.Errorf("%s declares OpenAPI %s; Docyard reads OpenAPI 3.0 and 3.1 only", file, v)
	}
	return nil
}

// tagModule is a tag as declared or as used by an operation.
type tagModule struct {
	name        string
	node        *yaml.Node // the declaration, nil when only operations use it
	keyLine     int
	id          string
	synthesized bool
}

// build allocates every id, then builds the item tree. Ids come first so that
// refs and replacement links can name items that appear later in the output.
func (d *doc) build(name string, info *yaml.Node) []schema.Item {
	d.rootID = d.ids.Child("", name, "")
	d.schemaIDs = map[string]string{}
	d.opIDs = map[string]string{}

	// Tags: declared ones first, in order, then the ones operations use.
	var tags []*tagModule
	byName := map[string]*tagModule{}
	addTag := func(tag string, n *yaml.Node, line int) *tagModule {
		if t, ok := byName[tag]; ok {
			return t
		}
		t := &tagModule{name: tag, node: n, keyLine: line, synthesized: n == nil}
		t.id = d.ids.Child(d.rootID, tag, "tag")
		byName[tag] = t
		tags = append(tags, t)
		return t
	}
	for _, tn := range seq(get(d.root, "tags")) {
		if tag := field(tn, "name"); tag != "" {
			addTag(tag, deref(tn), deref(tn).Line)
		}
	}
	ops := d.collectOperations(get(d.root, "paths"), false)
	webhooks := d.collectOperations(get(d.root, "webhooks"), true)
	for i := range ops {
		tag := "default"
		if len(ops[i].tags) > 0 {
			tag = ops[i].tags[0]
		}
		ops[i].parent = addTag(tag, nil, 0).id
	}
	var webhookGroup string
	if len(webhooks) > 0 {
		webhookGroup = d.ids.Child(d.rootID, "webhooks", "webhooks")
		for i := range webhooks {
			webhooks[i].parent = webhookGroup
		}
	}

	// Component schemas.
	schemaPairs := pairs(get(get(d.root, "components"), "schemas"))
	var schemaGroup string
	if len(schemaPairs) > 0 {
		schemaGroup = d.ids.Child(d.rootID, "schemas", "schemas")
		for _, p := range schemaPairs {
			d.schemaIDs[p.key] = d.ids.Child(schemaGroup, p.key, "schema")
		}
	}

	// Operations, claimed in source order within each parent.
	all := append(ops, webhooks...)
	for i := range all {
		all[i].id = d.ids.Child(all[i].parent, all[i].name(), "operation")
		if opID := field(all[i].op, "operationId"); opID != "" {
			if _, dup := d.opIDs[opID]; !dup {
				d.opIDs[opID] = all[i].id
			}
		}
	}

	// Items.
	summary, description := splitDoc(field(info, "summary"), field(info, "description"))
	items := []schema.Item{{
		ID:          d.rootID,
		Kind:        schema.KindModule,
		Subkind:     "api",
		Summary:     summary,
		Description: joinParagraphs(description, aboutList(info)),
		See:         seeLinks(d.root),
		Source:      d.source(1),
	}}
	for _, t := range tags {
		it := schema.Item{ID: t.id, Kind: schema.KindModule, Subkind: "tag", Synthesized: t.synthesized}
		if t.node != nil {
			it.Summary, it.Description = splitDoc(field(t.node, "summary"), field(t.node, "description"))
			it.See = seeLinks(t.node)
			it.Source = d.source(t.keyLine)
		}
		items = append(items, it)
	}
	if webhookGroup != "" {
		items = append(items, schema.Item{
			ID: webhookGroup, Kind: schema.KindModule, Subkind: "webhooks", Synthesized: true,
			Summary: "Requests this API sends to a URL you provide.",
		})
	}
	if schemaGroup != "" {
		items = append(items, schema.Item{ID: schemaGroup, Kind: schema.KindModule, Subkind: "schemas", Synthesized: true})
	}
	for _, o := range all {
		items = append(items, d.operationItem(o))
	}
	for _, p := range schemaPairs {
		items = append(items, d.schemaItems(p.key, p)...)
	}
	return items
}
