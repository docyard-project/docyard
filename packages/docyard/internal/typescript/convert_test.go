package typescript

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// convert turns the script's keys into ids, links, and project-relative paths.
// It needs no Node, so these checks run everywhere.
func TestConvert(t *testing.T) {
	project := filepath.FromSlash("/proj")
	src := func(rel string, line int) *rawSource {
		return &rawSource{File: filepath.Join(project, filepath.FromSlash(rel)), Line: line}
	}
	p := &payload{
		Version:     "1.0.0",
		ToolVersion: "5.9.3",
		PackageDir:  project,
		Externals:   map[string]string{"Promise": "https://example.com/promise"},
		Diagnostics: []schema.Diagnostic{
			{Level: schema.LevelWarning, Message: "TS2307: Cannot find module 'x'.", File: filepath.Join(project, "src", "a.ts"), Line: 3},
			{Level: schema.LevelInfo, Message: "note"},
		},
		Items: []rawItem{
			{Key: "1", Kind: "module", Subkind: "library", Name: "ignored", Summary: "The library.", Source: src("src/index.ts", 1)},
			{Key: "2", ParentKey: "1", Kind: "constant", Name: "Mode", Signature: "const Mode: number", Source: src("src/a.ts", 4)},
			{Key: "3", ParentKey: "1", Kind: "typealias", Name: "Mode", Signature: "type Mode = number", Type: "number",
				Summary: "See [`Mode`](docyard-key:2).   Two\nlines.", Source: &rawSource{File: filepath.FromSlash("/elsewhere/x.ts"), Line: 9}},
			{Key: "4", ParentKey: "1", Kind: "function", Name: "load", Signature: "function load(p: string): Promise<Mode>",
				Description: "Loads. See [`Mode`](docyard-key:3) and [the web](https://example.com).\n\n# Heading",
				Params:      []schema.Param{{Name: "p", Kind: "positional", Type: "string", Doc: "A [`Mode`](docyard-key:2)."}},
				Returns:     &schema.Returns{Type: "Promise<Mode>", Doc: "Loaded."},
				Raises:      []rawRaise{{Type: "Mode", Key: "3", Doc: "Always."}, {Type: "Error"}},
				Deprecated:  &rawDeprecation{Message: "Use [`Mode`](docyard-key:2).", ReplacementKey: "2"},
				See:         []rawRef{{Text: "Mode", Key: "3"}, {Text: "spec", URL: "https://example.com/spec"}},
				Overloads: []schema.Overload{
					{Signature: "function load(p: string): Promise<Mode>", Doc: "One [`Mode`](docyard-key:2)."},
					{Signature: "function load(p: number): Promise<Mode>"},
				},
				Sections: []schema.Section{{Kind: "see-also", Markdown: "[`Mode`](docyard-key:2)"}},
				Examples: []schema.Example{{Code: "load('x')", Language: "typescript", Text: "Use [`Mode`](docyard-key:3)."}},
				Source:   src("src/a.ts", 7)},
			{Key: "5", ParentKey: "1", Kind: "function", Name: "alias", Signature: "export { load as alias }", AliasOfKey: "4"},
			{Key: "6", ParentKey: "1", Kind: "class", Name: "Box", Signature: "class Box", Bases: []rawBase{{Text: "Mode", Key: "3", Relation: "extends"}, {Text: "Error", Relation: "extends"}}},
		},
	}
	f, err := convert(Options{Name: "my-lib"}, p)
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.ValidateFile(*f); err != nil {
		t.Fatalf("the converted file does not conform:\n%v", err)
	}
	if f.Root != "my-lib" || f.Version != "1.0.0" || f.Generator.Tool != "typescript" || f.Generator.ToolVersion != "5.9.3" {
		t.Errorf("file: got root=%q version=%q generator=%+v", f.Root, f.Version, f.Generator)
	}

	byID := map[string]schema.Item{}
	for _, it := range f.Items {
		byID[it.ID] = it
	}
	// The root takes the API name, whatever the script called it.
	if byID["my-lib"].Name != "my-lib" {
		t.Errorf("root: got %+v", byID["my-lib"])
	}
	// Siblings of one name are told apart by kind, in source order.
	if byID["my-lib.Mode"].Kind != "constant" || byID["my-lib.Mode~typealias"].Kind != "typealias" {
		t.Errorf("ids: got %v", ids(f))
	}
	if byID["my-lib.Mode~typealias"].Name != "Mode" {
		t.Errorf("a disambiguated item keeps its own name, got %q", byID["my-lib.Mode~typealias"].Name)
	}
	// Orders count siblings in emission order, from zero.
	for i, id := range []string{"my-lib.Mode", "my-lib.Mode~typealias", "my-lib.load", "my-lib.alias", "my-lib.Box"} {
		if byID[id].Order != i {
			t.Errorf("%s.Order: got %d, want %d", id, byID[id].Order, i)
		}
	}
	// Keys inside prose become ids, in every prose field.
	load := byID["my-lib.load"]
	for name, text := range map[string]string{
		"summary of Mode~typealias": byID["my-lib.Mode~typealias"].Summary,
		"description":               load.Description,
		"param doc":                 load.Params[0].Doc,
		"deprecated":                load.Deprecated.Message,
		"overload doc":              load.Overloads[0].Doc,
		"section":                   load.Sections[0].Markdown,
		"example text":              load.Examples[0].Text,
	} {
		if strings.Contains(text, "docyard-key") || !strings.Contains(text, "](docyard:my-lib.Mode") {
			t.Errorf("%s: got %q, want docyard links", name, text)
		}
	}
	if !strings.Contains(load.Description, "[the web](https://example.com)") {
		t.Errorf("description: got %q, other links are kept", load.Description)
	}
	// Markdown contract: headings start at level 4.
	if !strings.Contains(load.Description, "#### Heading") {
		t.Errorf("description: got %q, want the heading moved to level 4", load.Description)
	}
	if got := byID["my-lib.Mode~typealias"].Summary; got != "See [`Mode`](docyard:my-lib.Mode). Two lines." {
		t.Errorf("summary: got %q, want one line", got)
	}
	// Ids of structured references.
	if load.Raises[0].ID != "my-lib.Mode~typealias" || load.Raises[1].ID != "" {
		t.Errorf("Raises: got %+v", load.Raises)
	}
	if load.Deprecated.Replacement != "my-lib.Mode" {
		t.Errorf("Deprecated.Replacement: got %q", load.Deprecated.Replacement)
	}
	if len(load.See) != 2 || load.See[0].ID != "my-lib.Mode~typealias" || load.See[0].URL != "" || load.See[1].URL == "" || load.See[1].ID != "" {
		t.Errorf("See: got %+v", load.See)
	}
	if b := byID["my-lib.Box"].Bases; len(b) != 2 || b[0].ID != "my-lib.Mode~typealias" || b[1].ID != "" {
		t.Errorf("Bases: got %+v", b)
	}
	if byID["my-lib.alias"].AliasOf != "my-lib.load" {
		t.Errorf("AliasOf: got %q", byID["my-lib.alias"].AliasOf)
	}
	// Refs resolve after ids exist.
	if r := byID["my-lib.load"].Refs; len(r) == 0 || r[0].Text != "Promise" || r[0].URL == "" {
		t.Errorf("load.Refs: got %+v, want the external Promise first", r)
	}
	// Source paths are relative to the root; a file outside it has none.
	if s := load.Source; s == nil || s.File != "src/a.ts" || s.Line != 7 {
		t.Errorf("load.Source: got %+v", s)
	}
	if byID["my-lib.Mode~typealias"].Source != nil {
		t.Error("a declaration outside the project root has no source")
	}
	// Diagnostics too.
	if len(f.Diagnostics) != 2 || f.Diagnostics[0].File != "src/a.ts" || f.Diagnostics[1].File != "" {
		t.Errorf("Diagnostics: got %+v", f.Diagnostics)
	}
}

// An explicit project root wins over the package directory.
func TestConvertRoot(t *testing.T) {
	project := filepath.FromSlash("/proj")
	p := &payload{
		PackageDir: filepath.Join(project, "pkg"),
		Items: []rawItem{
			{Key: "1", Kind: "module", Name: "x", Source: &rawSource{File: filepath.Join(project, "pkg", "index.ts"), Line: 1}},
		},
	}
	f, err := convert(Options{Name: "x", Root: project}, p)
	if err != nil {
		t.Fatal(err)
	}
	if s := f.Items[0].Source; s == nil || s.File != "pkg/index.ts" {
		t.Errorf("Source: got %+v, want pkg/index.ts", s)
	}
	f, err = convert(Options{Name: "x"}, p)
	if err != nil {
		t.Fatal(err)
	}
	if s := f.Items[0].Source; s == nil || s.File != "index.ts" {
		t.Errorf("Source: got %+v, want index.ts relative to the package", s)
	}
}

func ids(f *schema.File) []string {
	out := make([]string, len(f.Items))
	for i, it := range f.Items {
		out[i] = it.ID
	}
	return out
}
