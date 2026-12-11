package schema_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

var update = flag.Bool("update", false, "rewrite the fixtures in canonical form")

func fixtures(t *testing.T) []string {
	t.Helper()
	paths, err := filepath.Glob("testdata/*.docs.json")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	return paths
}

func TestRoundtrip(t *testing.T) {
	f := schema.NewFile(schema.LangPython, "mypkg")
	f.Version = "1.0.0"
	f.Root = "mypkg"
	f.Items = []schema.Item{
		{ID: "mypkg", Kind: schema.KindModule},
		{
			ID:        "mypkg.fn",
			Kind:      schema.KindFunction,
			Signature: "def fn(x: int) -> int",
			Summary:   "Double x.",
			Params:    []schema.Param{{Name: "x", Kind: "positional", Type: "int", Doc: "Input value."}},
			Returns:   &schema.Returns{Type: "int", Doc: "Double of x."},
			Source:    &schema.Source{File: "mypkg/fn.py", Line: 10},
		},
	}
	schema.Normalize(&f)
	if err := schema.ValidateFile(f); err != nil {
		t.Fatalf("a minimal file should validate: %v", err)
	}
	b, err := schema.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	got, err := schema.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if got.Items[1].Name != "fn" || !slices.Equal(got.Items[1].Path, []string{"mypkg", "fn"}) || got.Items[1].Parent != "mypkg" {
		t.Errorf("derived fields: %+v", got.Items[1])
	}
	if got.Items[1].Returns == nil {
		t.Error("Returns lost in the round trip")
	}
}

// Every fixture validates, is in canonical form (so the field order is the
// struct order and the encoding is stable), and is unchanged by Normalize.
func TestFixturesAreValidAndCanonical(t *testing.T) {
	for _, path := range fixtures(t) {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if *update {
				var f schema.File
				if err := json.Unmarshal(raw, &f); err != nil {
					t.Fatal(err)
				}
				schema.Normalize(&f)
				schema.ApplySourceURLs(&f)
				if raw, err = schema.Marshal(f); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, raw, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := schema.Validate(raw); err != nil {
				t.Fatalf("Validate:\n%v", err)
			}
			f, err := schema.Decode(raw)
			if err != nil {
				t.Fatal(err)
			}
			again, err := schema.Marshal(f)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(raw, again) {
				t.Error("fixture is not canonical; run go test ./internal/schema -update")
			}
			schema.Normalize(&f)
			normalized, _ := schema.Marshal(f)
			if !bytes.Equal(raw, normalized) {
				t.Error("Normalize changes a canonical file")
			}
		})
	}
}

func load(t *testing.T, name string) schema.File {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name+".docs.json"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := schema.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func item(f *schema.File, id string) *schema.Item {
	for i := range f.Items {
		if f.Items[i].ID == id {
			return &f.Items[i]
		}
	}
	panic("no item " + id)
}

func TestValidateRejects(t *testing.T) {
	const py = "docyard_demo_py"
	cases := []struct {
		name   string
		file   string
		mutate func(f *schema.File)
		want   string
	}{
		{"unknown kind", "python", func(f *schema.File) { item(f, py+".Job").Kind = "type" }, "is not one of"},
		{"bad id", "python", func(f *schema.File) { item(f, py+".Job").ID = "docyard_demo_py::Job" }, "does not match"},
		{"missing parent", "python", func(f *schema.File) { item(f, py+".Job").Parent = "nowhere" }, "parent"},
		{"parent after child", "python", func(f *schema.File) { f.Items[1], f.Items[2] = f.Items[2], f.Items[1] }, "before its parent"},
		{"duplicate order", "python", func(f *schema.File) { item(f, py+".Job").Order = item(f, py+".JobQueue").Order }, "order"},
		{"duplicate id", "python", func(f *schema.File) { f.Items = append(f.Items, *item(f, py+".Job")) }, "duplicate id"},
		{"wrong name", "python", func(f *schema.File) { item(f, py+".Job").Name = "Other" }, "name"},
		{"unresolved base", "python", func(f *schema.File) { item(f, py+".errors.QueueFull").Bases[0].ID = "nope" }, "not an item"},
		{"unresolved doc link", "python", func(f *schema.File) { f.Items[0].Description = "See [x](docyard:nope)." }, "does not name an item"},
		{"raw html", "python", func(f *schema.File) { f.Items[0].Description = "Use <b>bold</b>." }, "raw HTML"},
		{"generic outside code", "python", func(f *schema.File) { f.Items[0].Description = "A Vec<T> value." }, "raw HTML"},
		{"fence without language", "python", func(f *schema.File) { f.Items[0].Description = "```\ncode\n```" }, "without a language"},
		{"setext heading", "python", func(f *schema.File) { f.Items[0].Description = "Examples\n--------\n\ntext" }, "underlined"},
		{"indented code", "python", func(f *schema.File) { f.Items[0].Description = "Run:\n\n    x = 1\n" }, "indented code"},
		{"shallow heading", "python", func(f *schema.File) { f.Items[0].Description = "## Examples" }, "level 4"},
		{"multi-line summary", "python", func(f *schema.File) { f.Items[0].Summary = "a\nb" }, "summary"},
		{"default without optional", "python", func(f *schema.File) {
			item(f, py+".workers.scheduling.schedule").Params[1].Optional = false
		}, "optional"},
		{"params out of order", "python", func(f *schema.File) {
			p := item(f, py+".workers.scheduling.schedule").Params
			p[0], p[1] = p[1], p[0]
		}, "out of order"},
		{"missing signature", "python", func(f *schema.File) { item(f, py+".Job").Signature = "" }, "signature"},
		{"absolute source", "python", func(f *schema.File) { item(f, py+".Job").Source.File = "/abs/jobs.py" }, "relative"},
		{"alias with children", "python", func(f *schema.File) {
			f.Items = append(f.Items, schema.Item{ID: py + ".RetryPolicy.x", Kind: "field", Signature: "x: int", Name: "x", Path: []string{py, "RetryPolicy", "x"}, Parent: py + ".RetryPolicy"})
		}, "alias"},
		{"duplicate ref text", "python", func(f *schema.File) {
			it := item(f, py+".JobQueue")
			it.Refs = append(it.Refs, it.Refs[0])
		}, "twice"},
		{"ref with id and url", "python", func(f *schema.File) { item(f, py+".JobQueue").Refs[0].URL = "https://example.org" }, "exactly one"},
		{"variant outside enum", "python", func(f *schema.File) { item(f, py+".Priority").Kind = "class" }, "variant"},
		{"operation without http", "openapi", func(f *schema.File) { item(f, "widgets.Widgets.listWidgets").HTTP = nil }, "http"},
		{"unknown security scheme", "openapi", func(f *schema.File) {
			item(f, "widgets.Widgets.listWidgets").HTTP.Security[0].Schemes[0].Name = "nope"
		}, "securitySchemes"},
		{"in on a function", "python", func(f *schema.File) { item(f, py+".workers.scheduling.schedule").Params[0].In = "query" }, "in is set"},
		{"servers on non-openapi", "python", func(f *schema.File) { f.Servers = []schema.Server{{URL: "https://x"}} }, "openapi"},
		{"wrong version", "python", func(f *schema.File) { f.Docyard = "1" }, "version"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := load(t, tc.file)
			tc.mutate(&f)
			err := schema.ValidateFile(f)
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not mention %q", err, tc.want)
			}
		})
	}
}

func TestValidateRejectsStructure(t *testing.T) {
	good, _ := os.ReadFile("testdata/python.docs.json")
	var m map[string]any
	_ = json.Unmarshal(good, &m)
	cases := map[string]func(){
		"unknown field":   func() { m["extra"] = 1 },
		"missing root":    func() { delete(m, "root") },
		"null items":      func() { m["items"] = nil },
		"bad language":    func() { m["language"] = "go" },
		"bad format":      func() { m["format"] = "html" },
		"empty generator": func() { m["generator"] = map[string]any{} },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			var c map[string]any
			_ = json.Unmarshal(good, &c)
			m = c
			mutate()
			b, _ := json.Marshal(m)
			if err := schema.Validate(b); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestOldVersionIsRejectedClearly(t *testing.T) {
	v1 := []byte(`{"docyard":"1","language":"python","name":"x","items":[]}`)
	for _, err := range []error{schema.Validate(v1), func() error { _, e := schema.Decode(v1); return e }()} {
		if err == nil || !strings.Contains(err.Error(), "unsupported docs file version") {
			t.Errorf("want a version error, got %v", err)
		}
	}
}

func TestNormalize(t *testing.T) {
	f := schema.NewFile(schema.LangRust, "crate")
	f.Items = []schema.Item{
		{ID: "crate.a.b.C", Kind: "struct", Signature: "struct C", Order: 7},
		{ID: "crate.a.b.D", Kind: "struct", Signature: "struct D", Order: 3},
		{ID: "crate.z", Kind: "function", Signature: "fn z()"},
	}
	schema.Normalize(&f)
	var ids []string
	for _, it := range f.Items {
		ids = append(ids, it.ID)
	}
	want := []string{"crate", "crate.a", "crate.a.b", "crate.a.b.D", "crate.a.b.C", "crate.z"}
	if !slices.Equal(ids, want) {
		t.Fatalf("order: got %v, want %v", ids, want)
	}
	if f.Root != "crate" || !f.Items[0].Synthesized || !f.Items[1].Synthesized {
		t.Errorf("root %q, root synthesized %v", f.Root, f.Items[0].Synthesized)
	}
	if f.Items[3].Order != 0 || f.Items[4].Order != 1 {
		t.Errorf("orders not renumbered: %d %d", f.Items[3].Order, f.Items[4].Order)
	}
	if err := schema.ValidateFile(f); err != nil {
		t.Errorf("normalized file should validate: %v", err)
	}
}

func TestSourceURLs(t *testing.T) {
	if got := schema.ExpandSourceURL("https://h/{rev}/{path}#L{line}", "src/my file.rs", 7, "abc"); got != "https://h/abc/src/my%20file.rs#L7" {
		t.Errorf("ExpandSourceURL: %s", got)
	}
	for _, bad := range []string{"https://h/x", "https://h/{pth}", "ftp://h/{path}", "{path}"} {
		if schema.CheckSourceURLTemplate(bad) == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
	if err := schema.CheckSourceURLTemplate("https://github.com/o/r/blob/{rev}/{path}#L{line}"); err != nil {
		t.Error(err)
	}
	f := schema.NewFile(schema.LangPython, "p")
	f.Repository = &schema.Repository{URL: "https://h/{rev}/{path}"}
	f.Items = []schema.Item{{ID: "p", Kind: "module", Source: &schema.Source{File: "p/__init__.py", Line: 1}}}
	schema.ApplySourceURLs(&f)
	if f.Items[0].Source.URL != "" || len(f.Diagnostics) != 1 {
		t.Errorf("without a revision no URL is set and a warning is added: %+v %+v", f.Items[0].Source, f.Diagnostics)
	}
}

func TestIDs(t *testing.T) {
	for name, want := range map[string]string{
		"plain_name1": "plain_name1", "[Symbol.iterator]": "%5BSymbol%2Eiterator%5D",
		"a~b": "a%7Eb", "100%": "100%25", "é": "é", "a b": "a%20b", "/pets/{id}": "%2Fpets%2F%7Bid%7D",
	} {
		got := schema.EscapeSegment(name)
		if got != want {
			t.Errorf("EscapeSegment(%q) = %q, want %q", name, got, want)
		}
		back, err := schema.UnescapeSegment(got)
		if err != nil || back != name {
			t.Errorf("round trip of %q gave %q, %v", name, back, err)
		}
		if !schema.ValidID(got) {
			t.Errorf("escaped segment %q is not a valid id", got)
		}
	}
	id := schema.JoinID("pkg", "Class", "[Symbol.iterator]")
	names, err := schema.Names(id)
	if err != nil || !slices.Equal(names, []string{"pkg", "Class", "[Symbol.iterator]"}) {
		t.Errorf("Names(%q) = %v, %v", id, names, err)
	}
	if schema.ParentID(id) != "pkg.Class" || schema.ParentID("pkg") != "" {
		t.Error("ParentID")
	}
	if got := schema.Slug("pkg.Class.m"); !slices.Equal(got, []string{"Class", "m"}) || schema.FromSlug("pkg", got) != "pkg.Class.m" {
		t.Errorf("Slug: %v", got)
	}
	if len(schema.Slug("pkg")) != 0 || schema.FromSlug("pkg", nil) != "pkg" {
		t.Error("the root has an empty slug")
	}
	for _, bad := range []string{"", ".", "a..b", "a.", "a b", "a::b", "a/b", "a~", "a~B", "a#b", "%zz", "a%2"} {
		if schema.ValidID(bad) {
			t.Errorf("%q should not be a valid id", bad)
		}
	}
	if !schema.ValidID("p.point~macro") || !schema.ValidID("p.from~2") {
		t.Error("suffixes are valid")
	}

	a := schema.NewIDAllocator()
	got := []string{
		a.Child("p", "point", "function"), a.Child("p", "point", "macro"),
		a.Child("p", "from", ""), a.Child("p", "from", ""), a.Child("p", "from", ""),
	}
	want := []string{"p.point", "p.point~macro", "p.from", "p.from~2", "p.from~3"}
	if !slices.Equal(got, want) {
		t.Errorf("allocator: got %v, want %v", got, want)
	}
}

// ---- drift between the Go types, the JSON Schema, and the TypeScript types

var defTypes = map[string]reflect.Type{
	"generator": reflect.TypeOf(schema.Generator{}), "repository": reflect.TypeOf(schema.Repository{}),
	"diagnostic": reflect.TypeOf(schema.Diagnostic{}), "server": reflect.TypeOf(schema.Server{}),
	"scope": reflect.TypeOf(schema.Scope{}), "oauthFlow": reflect.TypeOf(schema.OAuthFlow{}),
	"securityScheme": reflect.TypeOf(schema.SecurityScheme{}), "securityUse": reflect.TypeOf(schema.SecurityUse{}),
	"securityRequirement": reflect.TypeOf(schema.SecurityRequirement{}), "typeParam": reflect.TypeOf(schema.TypeParam{}),
	"param": reflect.TypeOf(schema.Param{}), "returns": reflect.TypeOf(schema.Returns{}),
	"raise": reflect.TypeOf(schema.Raise{}), "overload": reflect.TypeOf(schema.Overload{}),
	"decorator": reflect.TypeOf(schema.Decorator{}), "base": reflect.TypeOf(schema.Base{}),
	"deprecation": reflect.TypeOf(schema.Deprecation{}), "ref": reflect.TypeOf(schema.Ref{}),
	"example": reflect.TypeOf(schema.Example{}), "section": reflect.TypeOf(schema.Section{}),
	"source": reflect.TypeOf(schema.Source{}), "content": reflect.TypeOf(schema.Content{}),
	"request": reflect.TypeOf(schema.Request{}), "response": reflect.TypeOf(schema.Response{}),
	"http": reflect.TypeOf(schema.HTTP{}), "item": reflect.TypeOf(schema.Item{}),
}

type jsonField struct {
	name     string
	required bool
}

func jsonFields(typ reflect.Type) []jsonField {
	var out []jsonField
	for i := range typ.NumField() {
		tag := typ.Field(i).Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		parts := strings.Split(tag, ",")
		out = append(out, jsonField{parts[0], !slices.Contains(parts[1:], "omitempty")})
	}
	return out
}

func schemaDoc(t *testing.T) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(schema.JSONSchema(), &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestJSONSchemaMatchesGoTypes(t *testing.T) {
	doc := schemaDoc(t)
	defs := doc["$defs"].(map[string]any)
	check := func(name string, node map[string]any, typ reflect.Type) {
		props := node["properties"].(map[string]any)
		var have, wantProps, wantReq, haveReq []string
		for k := range props {
			have = append(have, k)
		}
		for _, f := range jsonFields(typ) {
			wantProps = append(wantProps, f.name)
			if f.required {
				wantReq = append(wantReq, f.name)
			}
		}
		reqs, _ := node["required"].([]any)
		for _, r := range reqs {
			haveReq = append(haveReq, r.(string))
		}
		for _, s := range [][]string{have, wantProps, wantReq, haveReq} {
			sort.Strings(s)
		}
		if !slices.Equal(have, wantProps) {
			t.Errorf("%s: schema properties %v, Go fields %v", name, have, wantProps)
		}
		if !slices.Equal(haveReq, wantReq) {
			t.Errorf("%s: schema required %v, Go fields without omitempty %v", name, haveReq, wantReq)
		}
		if node["additionalProperties"] != false {
			t.Errorf("%s: additionalProperties must be false", name)
		}
	}
	check("file", doc, reflect.TypeOf(schema.File{}))
	for name, typ := range defTypes {
		node, ok := defs[name].(map[string]any)
		if !ok {
			t.Errorf("no $defs/%s", name)
			continue
		}
		check(name, node, typ)
	}
}

func TestJSONSchemaEnumsMatchGoLists(t *testing.T) {
	doc := schemaDoc(t)
	defs := doc["$defs"].(map[string]any)
	enumOf := func(node any) []string {
		m := node.(map[string]any)
		if items, ok := m["items"].(map[string]any); ok {
			m = items
		}
		var out []string
		for _, e := range m["enum"].([]any) {
			out = append(out, e.(string))
		}
		return out
	}
	prop := func(def, name string) any {
		return defs[def].(map[string]any)["properties"].(map[string]any)[name]
	}
	cases := []struct {
		what string
		got  []string
		want []string
	}{
		{"language", enumOf(doc["properties"].(map[string]any)["language"]), schema.Languages},
		{"item.kind", enumOf(prop("item", "kind")), schema.Kinds},
		{"item.modifiers", enumOf(prop("item", "modifiers")), schema.Modifiers},
		{"item.visibility", enumOf(prop("item", "visibility")), schema.Visibilities},
		{"typeParam.kind", enumOf(prop("typeParam", "kind")), schema.TypeParamKinds},
		{"param.kind", enumOf(prop("param", "kind")), schema.ParamKinds},
		{"param.in", enumOf(prop("param", "in")), schema.ParamLocations},
		{"base.relation", enumOf(prop("base", "relation")), schema.BaseRelations},
		{"section.kind", enumOf(prop("section", "kind")), schema.SectionKinds},
		{"http.method", enumOf(prop("http", "method")), schema.HTTPMethods},
		{"securityScheme.type", enumOf(prop("securityScheme", "type")), schema.SecuritySchemeTypes},
		{"oauthFlow.type", enumOf(prop("oauthFlow", "type")), schema.OAuthFlowTypes},
		{"diagnostic.level", enumOf(prop("diagnostic", "level")), schema.DiagnosticLevels},
	}
	for _, c := range cases {
		if !slices.Equal(c.got, c.want) {
			t.Errorf("%s: schema %v, Go %v", c.what, c.got, c.want)
		}
	}
	if c := doc["properties"].(map[string]any)["docyard"].(map[string]any)["const"]; c != schema.Version {
		t.Errorf("schema pins version %v, Go has %v", c, schema.Version)
	}
}

// Two TypeScript copies of the types live outside the Go module, one for the
// theme and one for the @docyard/core binding; each check is skipped where only
// the Go module is present.
func TestTypeScriptTypesMatchGoTypes(t *testing.T) {
	for name, path := range map[string]string{
		"theme": "../../../docyard-theme/app/types/docyard-api.ts",
		"core":  "../../../docyard-js/src/types.ts",
	} {
		t.Run(name, func(t *testing.T) {
			checkTypeScriptTypes(t, path)
		})
	}
}

func checkTypeScriptTypes(t *testing.T, path string) {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("TypeScript types not present: %v", err)
	}
	text := string(src)
	types := []reflect.Type{reflect.TypeOf(schema.File{})}
	for _, typ := range defTypes {
		types = append(types, typ)
	}
	for _, typ := range types {
		for _, f := range jsonFields(typ) {
			if !regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(f.name) + `\??:`).MatchString(text) {
				t.Errorf("%s.%s is missing from %s", typ.Name(), f.name, path)
			}
		}
	}
	list := func(name string) []string {
		m := regexp.MustCompile(`export const ` + name + ` = \[([^\]]*)\] as const`).FindStringSubmatch(text)
		if m == nil {
			t.Errorf("%s has no const %s", path, name)
			return nil
		}
		var out []string
		for _, s := range regexp.MustCompile(`"([^"]*)"`).FindAllStringSubmatch(m[1], -1) {
			out = append(out, s[1])
		}
		return out
	}
	for name, want := range map[string][]string{
		"DOCYARD_KINDS": schema.Kinds, "DOCYARD_MODIFIERS": schema.Modifiers,
		"DOCYARD_PARAM_KINDS": schema.ParamKinds, "DOCYARD_SECTION_KINDS": schema.SectionKinds,
		"DOCYARD_LANGUAGES": schema.Languages,
	} {
		if got := list(name); !slices.Equal(got, want) {
			t.Errorf("%s: TypeScript %v, Go %v", name, got, want)
		}
	}
	if !strings.Contains(text, `DOCYARD_SCHEMA_VERSION = "`+schema.Version+`"`) {
		t.Errorf("%s does not declare schema version %s", path, schema.Version)
	}
}

func TestCleanMarkdown(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Use <b>bold</b> and `<i>code</i>`.", "Use \\<b>bold\\</b> and `<i>code</i>`."},
		{"# Examples\n\n```\nx < y\n```\n\n## More", "#### Examples\n\n```text\nx < y\n```\n\n##### More"},
		{"#### Already fine\n\n```rust\nlet v: Vec<u8>;\n```", "#### Already fine\n\n```rust\nlet v: Vec<u8>;\n```"},
		{"a `` ` `` <T> b", "a `` ` `` \\<T> b"},
		{"  padded  ", "padded"},
		{"Examples\n--------\n\nSee below.\n\nTitle\n=====", "##### Examples\n\nSee below.\n\n#### Title"},
		{"Run:\n\n    x = <y>\n    z\n\nAfter.", "Run:\n\n```text\nx = <y>\nz\n```\n\nAfter."},
		{"- item\n\n    continued <b>\n", "- item\n\n    continued \\<b>"},
	}
	for _, c := range cases {
		got := schema.CleanMarkdown(c.in)
		if got != c.want {
			t.Errorf("CleanMarkdown(%q) = %q, want %q", c.in, got, c.want)
		}
		if again := schema.CleanMarkdown(got); again != got {
			t.Errorf("not idempotent on %q: %q", got, again)
		}
	}
	if got := schema.CleanInline("one\n two  <b>x</b>"); got != "one two \\<b>x\\</b>" {
		t.Errorf("CleanInline: %q", got)
	}
	f := load(t, "python")
	f.Items[0].Description = schema.CleanMarkdown("# Title\n\n<div>x</div>\n\n```\ncode\n```")
	if err := schema.ValidateFile(f); err != nil {
		t.Errorf("cleaned prose should validate: %v", err)
	}
}
