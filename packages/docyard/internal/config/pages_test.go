package config_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
)

// The addresses are what the content collection of the theme gives the same
// file names (its path-meta transformer and slugify, run on them).
func TestContentAddress(t *testing.T) {
	cases := []struct{ file, want string }{
		{"index.md", "/"},
		{"2.docs/index.md", "/docs"},
		{"2.docs/5.nix.md", "/docs/nix"},
		{"3.themes/almanac.md", "/themes/almanac"},
		{"1.getting-started.md", "/getting-started"},
		{"About Us.md", "/about-us"},
		{"Café.md", "/cafe"},
		{"a_b.md", "/a_b"},
		{"A.B.md", "/a.b"},
		{"v1.2.x/index.md", "/v1.2.x"},
		{"1.0/page.md", "/1.0/page"},
		{"2024.md", "/2024"},
		{"10.2.intro.md", "/2.intro"},
		{"faq (old).md", "/faq-(old)"},
		{"index.draft.md", "/"},
		{"page.draft.md", "/page"},
		{"x/Y Z/Q!.md", "/x/y-z/q!"},
		{"docs.v2/index.md", "/docs.v2"},
		{"_hidden/x.md", "/_hidden/x"},
		{".dot/x.md", "/.dot/x"},
		{"a/2.b/3.index.qmd", "/a/b"},
		{"100.md", "/100"},
		{"a@b.md", "/a@b"},
		{"a&b.md", "/aandb"},
		{"a#b.md", "/ab"},
		{"ü.ipynb", "/u"},
		{"Ünïcode ß.md", "/unicode-ss"},
		{"a--b.md", "/a-b"},
		{"a - b.md", "/a-b"},
		{"index/x.md", "/x"},
		{"1.2.x/2.y.md", "/1.2.x/y"},
		{"4.authoring/2.citations.qmd", "/authoring/citations"},
		{"x.mdoc", "/x"},
		{"y.markdoc", "/y"},
		{"50%.md", "/50percent"},
		{"ÆØÅ.md", "/aeoa"},
	}
	for _, c := range cases {
		if got, ok := config.ContentAddress(c.file); !ok || got != c.want {
			t.Errorf("ContentAddress(%q) = %q, %v; want %q", c.file, got, ok, c.want)
		}
	}
}

func TestContentAddressSkipsOtherFiles(t *testing.T) {
	for _, file := range []string{"a.txt", "README", "x.MD", ".md", "dir/image.png", "notes.md.bak"} {
		if got, ok := config.ContentAddress(file); ok {
			t.Errorf("ContentAddress(%q) = %q; the collection reads no such file", file, got)
		}
	}
}

// Every page of the demo's content is written by a static build, at the
// address computed for it, and the pages the build writes besides are the
// ones the demo's own application, the listings, and the version prefix add.
func TestContentAddressesMatchTheDemoBuild(t *testing.T) {
	golden, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "demo", "test", "e2e", "__golden__", "static-filelist.txt"))
	if err != nil {
		t.Fatal(err)
	}
	built := map[string]bool{}
	for _, file := range strings.Fields(string(golden)) {
		if address, ok := strings.CutSuffix(file, ".html"); ok && !strings.HasPrefix(address, "api/") {
			built["/"+address] = true
		}
	}
	content := filepath.Join("..", "..", "..", "..", "demo", "content")
	computed := map[string]bool{}
	err = filepath.WalkDir(content, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(content, file)
		if address, ok := config.ContentAddress(filepath.ToSlash(rel)); ok {
			computed[address] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(computed) < 15 {
		t.Fatalf("only %d pages found in %s", len(computed), content)
	}
	for address := range computed {
		file := "/" + strings.TrimPrefix(address, "/")
		if address == "/" {
			file = "/index"
		}
		if !built[file] {
			t.Errorf("the page at %s is not in the build output", address)
		}
	}
	// Not content: the fallback pages, the demo's own pages, the listings, the
	// pages the command generates, and the pages of the version in content-v1.
	notContent := []string{"/200", "/404", "/benchmarks", "/landing-demo", "/preset-card", "/theme", "/blog", "/papers", "/legal/license", "/legal/cookies", "/v1", "/v1/references"}
	for file := range built {
		address := "/" + strings.TrimSuffix(strings.TrimPrefix(file, "/"), "index")
		if file == "/index" {
			address = "/"
		}
		if !computed[address] && !slices.Contains(notContent, file) {
			t.Errorf("the build output has %s, which no content file gives", file)
		}
	}
}

// project writes a project into a temporary directory and resolves it.
func project(t *testing.T, toml string, files ...string) (*config.Project, error) {
	t.Helper()
	root := t.TempDir()
	for _, file := range files {
		write(t, root, file, "---\ntitle: T\n---\n")
	}
	path := write(t, root, "docyard.toml", toml)
	return config.Resolve(config.Source{ConfigPath: path, Dir: root})
}

// The tree of the documentation site: numbered files and folders, index files,
// a Quarto file, and a folder of themes.
var docsSiteTree = []string{
	"docs/index.md",
	"docs/1.getting-started.md",
	"docs/2.docs/index.md",
	"docs/2.docs/2.configuration.md",
	"docs/2.docs/4.authoring/index.md",
	"docs/2.docs/4.authoring/2.citations.qmd",
	"docs/3.themes/index.md",
	"docs/3.themes/almanac.md",
	"docs/out/ignored.md",
}

func rule(pattern string) string {
	return "[render.route_rules.\"" + pattern + "\"]\nprerender = false\n"
}

func TestStaticBuildAcceptsRulesThatMatchNoPage(t *testing.T) {
	cases := map[string]string{
		"folders copied in after the build": "/themes/*/specimen/**",
		"a folder without pages":            "/elsewhere/**",
		"below a page":                      "/docs/configuration/extra/**",
		"a page's deeper folder":            "/getting-started/x/*",
		"nuxt's own routes":                 "/_og/**",
		"nuxt content's own routes":         "/__nuxt_content/**",
		"a payload without a page":          "/nothing/_payload.json",
		"api pages without an api":          "/api/**",
		"a folder the build leaves out":     "/out/**",
	}
	for name, pattern := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := project(t, "[site]\noutput = \"docs/out\"\n"+rule(pattern), docsSiteTree...); err != nil {
				t.Errorf("rejected %s: %v", pattern, err)
			}
		})
	}
	t.Run("the rule of the documentation site", func(t *testing.T) {
		if _, err := project(t, "[render.route_rules.\"/themes/*/specimen/**\"]\nprerender = false\n", docsSiteTree...); err != nil {
			t.Errorf("rejected: %v", err)
		}
	})
	t.Run("a page opted in", func(t *testing.T) {
		if _, err := project(t, "[render.route_rules.\"/docs/**\"]\nprerender = true\n", docsSiteTree...); err != nil {
			t.Errorf("rejected: %v", err)
		}
	})
	t.Run("a page opted out of a server build", func(t *testing.T) {
		if _, err := project(t, "[render]\nmode = \"hybrid\"\n"+rule("/docs/**"), docsSiteTree...); err != nil {
			t.Errorf("rejected: %v", err)
		}
	})
}

func TestStaticBuildRejectsRulesThatMatchAPage(t *testing.T) {
	cases := []struct{ name, pattern, page string }{
		{"a page's folder", "/guide/**", "/guide"},
		{"a numbered file", "/getting-started", "/getting-started"},
		{"the payload of a numbered file", "/getting-started/*", "/getting-started"},
		{"a folder with an index file", "/docs/**", "/docs"},
		{"a page below a numbered folder", "/docs/configuration", "/docs/configuration"},
		{"a Quarto file", "/docs/authoring/citations", "/docs/authoring/citations"},
		{"a wildcard over a folder of pages", "/themes/*", "/themes"},
		{"a page of a folder of pages", "/themes/almanac", "/themes/almanac"},
		{"every route", "/**", "/"},
		{"the home page payload", "/_payload.json", "/"},
		{"the payload of a page", "/docs/_payload.json", "/docs"},
		{"the blog listing", "/blog/**", "/blog"},
		{"the papers listing", "/papers", "/papers"},
		{"the license page", "/legal/license", "/legal/license"},
		{"the cookie policy", "/legal/cookies", "/legal/cookies"},
		{"the pages of an api", "/api/pets/**", "/api/pets"},
		{"a page of an api", "/api/pets/default/list_pets", "/api/pets"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tree := append([]string{"docs/guide.md"}, docsSiteTree...)
			toml := "[legal.license]\nsoftware = \"MIT\"\n[legal.cookies]\npolicy = true\ncontact = \"a@example.org\"\n[[api]]\nlanguage = \"openapi\"\nname = \"pets\"\nsrc = \"pets.yaml\"\n" + rule(c.pattern)
			_, err := project(t, toml, tree...)
			if err == nil {
				t.Fatalf("accepted %s", c.pattern)
			}
			for _, want := range []string{"render.route_rules: " + `"` + c.pattern + `"`, `the page "` + c.page + `"`, `render.mode = "hybrid"`} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not mention %q", err, want)
				}
			}
		})
	}
	t.Run("a static build on cloudflare", func(t *testing.T) {
		toml := "[render]\ntarget = \"cloudflare-pages\"\n" + rule("/guide/**")
		if _, err := project(t, toml, "docs/guide.md"); err == nil {
			t.Error("accepted")
		}
	})
}

// A project with an application of its own, or with other versions, has pages
// its files do not show, so every route that is not Nuxt's own counts.
func TestStaticBuildWithPagesItCannotSeeRejectsAnyRoute(t *testing.T) {
	for name, toml := range map[string]string{
		"an application of its own": "[site]\nnuxt_project = \".\"\n",
		"versions":                  "[versions]\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := project(t, toml+rule("/anything/**")); err == nil {
				t.Error("accepted a rule for /anything/**")
			}
			if _, err := project(t, toml+rule("/_og/**")+rule("/__nuxt_content/**")); err != nil {
				t.Errorf("rejected Nuxt's own routes: %v", err)
			}
			if _, err := project(t, toml+rule("/_payload.json")); err == nil {
				t.Error("accepted a rule for /_payload.json")
			}
		})
	}
}

// The license page is written only when the project declares a license or
// keeps a license file, so a rule for the folder of a page that is not there
// breaks nothing.
func TestStaticBuildAcceptsRulesForAMissingLicensePage(t *testing.T) {
	if _, err := project(t, rule("/legal/**"), "docs/guide.md"); err != nil {
		t.Errorf("rejected with no license: %v", err)
	}
	if _, err := project(t, rule("/legal/**"), "docs/guide.md", "LICENSE"); err == nil {
		t.Error("accepted with a license file at the root")
	}
}
