package rust

import (
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

func resolverFrom(m map[string]string) linkResolver {
	return func(key string) (string, bool) {
		d, ok := m[key]
		return d, ok
	}
}

func TestRewriteLinks(t *testing.T) {
	links := resolverFrom(map[string]string{
		"`Point`":      "docyard:pkg.Point",
		"shapes::Area": "docyard:pkg.shapes.Area",
		"Vec":          "https://example.invalid/Vec",
		"hidden":       "",
		"label":        "docyard:pkg.Label",
	})
	for _, tc := range []struct{ name, in, want string }{
		{"shortcut", "See [`Point`] now.", "See [`Point`](docyard:pkg.Point) now."},
		{"inline", "The [area](shapes::Area) trait.", "The [area](docyard:pkg.shapes.Area) trait."},
		{"inline with title", `A [x](shapes::Area "t").`, "A [x](docyard:pkg.shapes.Area)."},
		{"reference", "A [thing][Vec] here.", "A [thing](https://example.invalid/Vec) here."},
		{"reference definition", "Use [it].\n\n[it]: label\n", "Use [it](docyard:pkg.Label).\n\n"},
		{"target without a page", "A [the thing](hidden) here.", "A the thing here."},
		{"external url stays", "A [site](https://example.org/) here.", "A [site](https://example.org/) here."},
		{"unknown shortcut stays", "An [unknown] link.", "An [unknown] link."},
		{"code span", "Literal `[`Point`]` text.", "Literal `[`Point`]` text."},
		{"image", "![`Point`](shapes::Area)", "![`Point`](shapes::Area)"},
		{"fence", "```\n[`Point`]\n```", "```\n[`Point`]\n```"},
		{"escaped", `\[` + "`Point`" + `]`, `\[` + "`Point`" + `]`},
	} {
		if got := rewriteLinks(tc.in, links); got != tc.want {
			t.Errorf("%s:\n got %q\nwant %q", tc.name, got, tc.want)
		}
	}
}

func TestStripHidden(t *testing.T) {
	in := "use a::b;\n# let hidden = 1;\n#\n    # indented hidden\n## shown\n#[derive(Debug)]\n#![allow(unused)]\nlet x = \"# not a line start\";"
	want := "use a::b;\n# shown\n#[derive(Debug)]\n#![allow(unused)]\nlet x = \"# not a line start\";"
	if got := stripHidden(in); got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestParseFenceInfo(t *testing.T) {
	for in, want := range map[string]fenceInfo{
		"":                    {Lang: "rust"},
		"rust":                {Lang: "rust"},
		"no_run":              {Lang: "rust", Flags: []string{"no-run"}},
		"should_panic":        {Lang: "rust", Flags: []string{"should-panic"}},
		"compile_fail,E0277":  {Lang: "rust", Flags: []string{"compile-fail"}},
		"rust,ignore":         {Lang: "rust", Flags: []string{"ignore"}},
		"ignore-wasm32":       {Lang: "rust", Flags: []string{"ignore"}},
		"edition2021,no_run":  {Lang: "rust", Flags: []string{"no-run"}},
		"text":                {Lang: "text"},
		"toml":                {Lang: "toml"},
		"should_panic no_run": {Lang: "rust", Flags: []string{"no-run", "should-panic"}},
	} {
		got := parseFenceInfo(in)
		if got.Lang != want.Lang || strings.Join(got.Flags, ",") != strings.Join(want.Flags, ",") {
			t.Errorf("%q: got %+v, want %+v", in, got, want)
		}
	}
}

func TestSplitDocs(t *testing.T) {
	text := "First line\nof the summary.\n\nBody text.\n\n```\nlet a = 1;\n# let hidden = 2;\n```\n\n" +
		"# Errors\n\nReturns [`E`](docyard:pkg.E).\n\n# Examples\n\nIntro prose.\n\n```rust,no_run\nrun();\n```\n\n## Second\n\n```\nsecond();\n```\n\nTrailing prose.\n\n" +
		"# Panics\n\nPanics.\n\n# Safety\n\nCaller beware.\n\n# Notes\n\nKept <b>here</b>.\n"
	p := splitDocs(text)
	if p.Summary != "First line of the summary." {
		t.Errorf("summary %q", p.Summary)
	}
	for _, want := range []string{"Body text.", "```rust\nlet a = 1;\n```", "#### Notes", `Kept \<b>here\</b>.`, "Trailing prose."} {
		if !strings.Contains(p.Description, want) {
			t.Errorf("description lacks %q:\n%s", want, p.Description)
		}
	}
	for _, gone := range []string{"hidden", "Errors", "Examples", "Panics", "Safety"} {
		if strings.Contains(p.Description, gone) {
			t.Errorf("description still has %q:\n%s", gone, p.Description)
		}
	}
	if len(p.Examples) != 2 {
		t.Fatalf("examples: %+v", p.Examples)
	}
	if e := p.Examples[0]; e.Text != "Intro prose." || e.Code != "run();" || strings.Join(e.Flags, ",") != "no-run" || e.Language != "rust" {
		t.Errorf("first example: %+v", e)
	}
	if e := p.Examples[1]; e.Title != "Second" || e.Code != "second();" {
		t.Errorf("second example: %+v", e)
	}
	var kinds []string
	for _, s := range p.Sections {
		kinds = append(kinds, s.Kind)
	}
	if strings.Join(kinds, ",") != "errors,panics,safety" {
		t.Errorf("sections %v", kinds)
	}
	if got := docLinks(p.Sections[0].Markdown); len(got) != 1 || got[0].Label != "E" || got[0].ID != "pkg.E" {
		t.Errorf("links of the errors section: %+v", got)
	}
}

func TestSplitDocsLeavesNothingForTheSchemaToReject(t *testing.T) {
	p := splitDocs("Summary.\n\n# Heading\n\n    indented code\n\n```\nuntagged\n```\n\nRaw <div>html</div>.")
	f := schema.File{Docyard: schema.Version, Language: schema.LangRust, Name: "x", Format: schema.Format, Root: "x",
		Items: []schema.Item{{ID: "x", Kind: schema.KindModule, Summary: p.Summary, Description: p.Description}}}
	schema.Normalize(&f)
	if err := schema.Check(f); err != nil {
		t.Errorf("description %q does not conform: %v", p.Description, err)
	}
}

func TestSplitDocsWithoutText(t *testing.T) {
	if p := splitDocs("  \n"); p.Summary != "" || p.Description != "" || p.Examples != nil {
		t.Errorf("empty docs gave %+v", p)
	}
	if p := splitDocs("# Examples\n\n```\nx();\n```"); p.Summary != "" || len(p.Examples) != 1 {
		t.Errorf("docs that start with a section gave %+v", p)
	}
}
