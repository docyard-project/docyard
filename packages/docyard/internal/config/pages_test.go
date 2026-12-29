package config_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
)

// The fixture of file names and addresses is also read by the theme's test of
// the content collection (packages/docyard-theme/nitro/contentAddresses.test.ts),
// which computes each address with the collection's own code.
func TestContentAddress(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "content-addresses.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct{ Exact [][2]string }
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Exact) < 50 {
		t.Fatalf("only %d cases in the fixture", len(fixture.Exact))
	}
	for _, c := range fixture.Exact {
		if got, ok := config.ContentAddress(c[0]); !ok || got != c[1] {
			t.Errorf("ContentAddress(%q) = %q, %v; want %q", c[0], got, ok, c[1])
		}
	}
}

// A name with a character beyond printable ASCII, or a colon, is spelled by
// the collection in ways the command does not copy, so its segment stands for
// any name ("?").
func TestContentAddressMarksNamesItCannotSpell(t *testing.T) {
	cases := []struct{ file, want string }{
		{"Đorđe.md", "/?"},
		{"Привет.md", "/?"},
		{"Привет/index.md", "/?"},
		{"Привет/page.md", "/?/page"},
		{"2.docs/Привет/3.page.md", "/docs/?/page"},
		{"a\u00a0b.md", "/?"},
		{"a\u2003b.md", "/?"},
		{"a\vb.md", "/?"},
		{"a:b.md", "/?"},
		{"sub/a:b/c.md", "/sub/?/c"},
		{"Café.md", "/?"},
		{"it’s.md", "/?"},
		{"a–b.md", "/?"},
		{"Ķ.md", "/?"},
	}
	for _, c := range cases {
		if got, ok := config.ContentAddress(c.file); !ok || got != c.want {
			t.Errorf("ContentAddress(%q) = %q, %v; want %q", c.file, got, ok, c.want)
		}
	}
}

// The extensions of the pages the command counts are the ones the theme's
// collection includes.
func TestPageExtensionsAreTheCollectionsInclude(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "templates", "site", "content.config.ts"))
	if err != nil {
		t.Fatal(err)
	}
	includes := regexp.MustCompile(`include:\s*"\*\*/\*\.\{([^}]*)\}"`).FindAllStringSubmatch(string(raw), -1)
	if len(includes) == 0 {
		t.Fatal("no include glob in the content collection")
	}
	for _, m := range includes {
		var want []string
		for _, ext := range strings.Split(m[1], ",") {
			want = append(want, "."+ext)
		}
		got := config.PageExtensions()
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(want, got) {
			t.Errorf("the collection includes %v, the command counts %v", want, got)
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
	for _, file := range goldenFiles(golden) {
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

// A page's Markdown address is a file of a static build as well.
func TestStaticBuildRejectsRulesForMarkdownAddresses(t *testing.T) {
	cases := []struct{ name, pattern, page string }{
		{"a page", "/guide.md", "/guide"},
		{"the home page", "/index.md", "/"},
		{"a page below a numbered folder", "/docs/configuration.md", "/docs/configuration"},
		{"a page of a folder of pages", "/themes/almanac.md", "/themes/almanac"},
		{"the index of an api", "/api/pets.md", "/api/pets"},
		{"the blog listing", "/blog.md", "/blog"},
		{"the papers listing", "/papers.md", "/papers"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tree := append([]string{"docs/guide.md"}, docsSiteTree...)
			toml := "[[api]]\nlanguage = \"openapi\"\nname = \"pets\"\nsrc = \"pets.yaml\"\n" + rule(c.pattern)
			_, err := project(t, toml, tree...)
			if err == nil {
				t.Fatalf("accepted %s", c.pattern)
			}
			if !strings.Contains(err.Error(), `the page "`+c.page+`"`) {
				t.Errorf("error %q does not name the page %q", err, c.page)
			}
		})
	}
	t.Run("names the Markdown", func(t *testing.T) {
		_, err := project(t, rule("/guide.md"), "docs/guide.md")
		if err == nil || !strings.Contains(err.Error(), `matches the Markdown of the page "/guide"`) {
			t.Errorf("want an error naming the Markdown of /guide, got %v", err)
		}
	})
	t.Run("a site without Markdown pages", func(t *testing.T) {
		toml := "[site]\nmarkdown_pages = false\n" + rule("/guide.md")
		if _, err := project(t, toml, "docs/guide.md"); err != nil {
			t.Errorf("rejected a rule for Markdown the build does not write: %v", err)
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

func TestStaticBuildRejectsRulesThatMayMatchAPageItCannotSpell(t *testing.T) {
	tree := []string{"docs/Привет/page.md", "docs/ok.md"}
	for _, pattern := range []string{"/page", "/x/page", "/ok/page", "/*/page", "/a/**"} {
		_, err := project(t, rule(pattern), tree...)
		if err == nil || !strings.Contains(err.Error(), "may match the page from docs/Привет/page.md") {
			t.Errorf("%s: want an error that names the file, got %v", pattern, err)
		}
	}
	// What it can spell still narrows the match.
	for _, pattern := range []string{"/x/y", "/ok/deeper", "/page/more"} {
		if _, err := project(t, rule(pattern), tree...); err != nil {
			t.Errorf("rejected %s, which cannot match /?/page or /ok: %v", pattern, err)
		}
	}
}

// A name the collection spells as nothing is no segment, and one with a colon
// is more than one, so the address the command computes has the wrong number
// of segments: 🎉.md is /, and a:b.md is /a/b.
func TestStaticBuildRejectsRulesForNamesThatChangeTheSegmentCount(t *testing.T) {
	cases := []struct{ name, file, pattern string }{
		{"an emoji is no segment", "🎉.md", "/"},
		{"an emoji below a folder", "guide/🎉.md", "/guide"},
		{"an emoji between folders", "guide/🎉/index.md", "/guide"},
		{"a colon makes two segments", "a:b.md", "/a/b"},
		{"a colon below a folder", "x/a:b.md", "/x/a/b"},
		{"a colon makes three segments", "a:b:c.md", "/a/b/c"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := project(t, rule(c.pattern), "docs/"+c.file); err == nil {
				t.Errorf("accepted %s", c.pattern)
			}
		})
	}
}

// What the build writes besides pages counts as well.
func TestStaticBuildRejectsRulesForGeneratedFiles(t *testing.T) {
	site := "[site]\nurl = \"https://example.org\"\n"
	root := site + "[[family.sites]]\nlabel = \"A\"\nurl = \"https://example.org/a/\"\n"
	cases := []struct{ name, toml, pattern, file string }{
		{"llms.txt", "", "/llms.txt", "/llms.txt"},
		{"llms-full.txt", "", "/llms-*", ""},
		{"the blog feed", "", "/blog/rss.xml", "/blog/rss.xml"},
		{"the sitemap", site, "/sitemap.xml", "/sitemap.xml"},
		{"a family root's own pages", root, "/sitemap_pages.xml", "/sitemap_pages.xml"},
		{"a family root's sites.json", root, "/sites.json", "/sites.json"},
		{"sites.json without a family", site, "/sites.json", ""},
		{"robots.txt", site, "/robots.txt", "/robots.txt"},
		{"a route to prerender", "[render]\nprerender = [\"/extra.json\"]\n", "/extra.json", "/extra.json"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := project(t, c.toml+rule(c.pattern), "docs/guide.md")
			if c.file == "" {
				if err != nil {
					t.Errorf("rejected %s: %v", c.pattern, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), `matches the file "`+c.file+`"`) {
				t.Errorf("want an error that it matches the file %s, got %v", c.file, err)
			}
		})
	}
	t.Run("a sitemap that is not written", func(t *testing.T) {
		for _, toml := range []string{"", site + "sitemap = false\n"} {
			if _, err := project(t, toml+rule("/sitemap.xml"), "docs/guide.md"); err != nil {
				t.Errorf("rejected a rule for a sitemap the build does not write: %v", err)
			}
		}
	})
	t.Run("LLM files that are not written", func(t *testing.T) {
		for _, pattern := range []string{"/llms.txt", "/llms-full.txt"} {
			if _, err := project(t, "[site]\nllms = false\n"+rule(pattern), "docs/guide.md"); err != nil {
				t.Errorf("rejected a rule for %s, which the build does not write: %v", pattern, err)
			}
		}
	})
	t.Run("robots.txt below a path", func(t *testing.T) {
		toml := "[site]\nurl = \"https://example.org/docs/\"\n" + rule("/robots.txt")
		if _, err := project(t, toml, "docs/guide.md"); err != nil {
			t.Errorf("rejected: %v", err)
		}
	})
	t.Run("a robots.txt of the project", func(t *testing.T) {
		toml := "[site]\nassets = \"public\"\n" + rule("/robots.txt")
		if _, err := project(t, toml, "docs/guide.md", "public/robots.txt"); err == nil {
			t.Error("accepted")
		}
	})
}

func TestStaticBuildFollowsLinksInTheContentDirectory(t *testing.T) {
	root := t.TempDir()
	write(t, root, "shared/linked.md", "x")
	write(t, root, "docs/index.md", "x")
	if err := os.Symlink(filepath.Join(root, "shared"), filepath.Join(root, "docs", "folder")); err != nil {
		t.Skip("no symbolic links:", err)
	}
	// A link back to the directory above must not loop; one to nothing is skipped.
	if err := os.Symlink(filepath.Join(root, "docs"), filepath.Join(root, "docs", "folder", "back")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "missing"), filepath.Join(root, "docs", "gone")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "shared", "linked.md"), filepath.Join(root, "docs", "alias.md")); err != nil {
		t.Fatal(err)
	}
	for _, pattern := range []string{"/folder/linked", "/alias"} {
		path := write(t, root, "docyard.toml", rule(pattern))
		if _, err := config.Resolve(config.Source{ConfigPath: path, Dir: root}); err == nil {
			t.Errorf("accepted %s, the address of a page behind a link", pattern)
		}
	}
	path := write(t, root, "docyard.toml", rule("/folder/back/nothing"))
	if _, err := config.Resolve(config.Source{ConfigPath: path, Dir: root}); err != nil {
		t.Errorf("rejected a rule for no page: %v", err)
	}
}

// The content directory is read only when a rule opts a route out.
func TestStaticBuildReadsNoFilesWithoutAnOptOut(t *testing.T) {
	root := t.TempDir()
	write(t, root, "docs/guide.md", "x")
	if err := os.Chmod(filepath.Join(root, "docs"), 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(filepath.Join(root, "docs"), 0o755) })
	if _, err := os.ReadDir(filepath.Join(root, "docs")); err == nil {
		t.Skip("the directory is readable anyway (running as root)")
	}
	path := write(t, root, "docyard.toml", "[render.route_rules.\"/a/**\"]\nprerender = true\n")
	if _, err := config.Resolve(config.Source{ConfigPath: path, Dir: root}); err != nil {
		t.Errorf("read the content directory without an opt-out: %v", err)
	}
	path = write(t, root, "docyard.toml", rule("/a/**"))
	if _, err := config.Resolve(config.Source{ConfigPath: path, Dir: root}); err == nil {
		t.Error("an unreadable content directory was taken for an empty one")
	}
}

// The error names the content file of a page, as the project writes the
// content directory, so a name the command cannot work out can be found.
func TestStaticBuildNamesTheFileOfThePage(t *testing.T) {
	_, err := project(t, rule("/anything"), "docs/🎉.md")
	if err == nil || !strings.Contains(err.Error(), "may match the page from docs/🎉.md, whose address the command cannot work out") {
		t.Errorf("a page it cannot spell: %v", err)
	}
	_, err = project(t, rule("/guide"), "docs/2.guide.md")
	if err == nil || !strings.Contains(err.Error(), `matches the page "/guide" (from docs/2.guide.md)`) {
		t.Errorf("a page it can spell: %v", err)
	}
	_, err = project(t, "[site]\ncontent = \"pages\"\n"+rule("/sub/x"), "pages/sub/x.md")
	if err == nil || !strings.Contains(err.Error(), "(from pages/sub/x.md)") {
		t.Errorf("a content directory of its own: %v", err)
	}
}

// Where a rule is checked without the project's pages (a hybrid site on
// Cloudflare without D1, a static project with pages its files do not show),
// a route below a segment starting with "_" is taken for Nuxt's own, but a
// content file can have such an address too, and then the rule drops it.
func TestRulesForNuxtsRoutesRejectAContentPageThere(t *testing.T) {
	for name, toml := range map[string]string{
		"hybrid on cloudflare without d1": "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-pages\"\n",
		"an application of its own":       "[site]\nnuxt_project = \".\"\n",
		"versions":                        "[versions]\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := project(t, toml+rule("/_foo"), "docs/_foo.md", "docs/guide.md")
			if err == nil {
				t.Fatal("accepted a rule for the page of docs/_foo.md")
			}
			for _, want := range []string{`render.route_rules: "/_foo"`, `the page "/_foo" (from docs/_foo.md)`} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not mention %q", err, want)
				}
			}
			if _, err := project(t, toml+rule("/_og/**")+rule("/_ipx/**"), "docs/guide.md", "docs/_partials/x.txt"); err != nil {
				t.Errorf("rejected Nuxt's own routes in a tree without such pages: %v", err)
			}
		})
	}
}

// The files of a golden file list, one per line. A file name may hold a
// space, such as the page of a TypeScript index signature
// ("[key: string].html"), and a checkout that converts line endings ends
// each line in "\r\n".
func goldenFiles(golden []byte) []string {
	var files []string
	for _, line := range strings.Split(string(golden), "\n") {
		if line = strings.TrimSuffix(line, "\r"); line != "" {
			files = append(files, line)
		}
	}
	return files
}

func TestGoldenFilesReadsOneFilePerLine(t *testing.T) {
	got := goldenFiles([]byte("a.html\r\napi/x/[key: string].html\r\n\r\nb.md\n"))
	want := []string{"a.html", "api/x/[key: string].html", "b.md"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("goldenFiles = %q, want %q", got, want)
	}
}
