package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/site"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDesignFile(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "DESIGN.md"), "---\n---")
	write(t, filepath.Join(dir, "brand", "DESIGN.md"), "---\n---")
	write(t, filepath.Join(dir, "other", "custom.md"), "---\n---")
	empty := filepath.Join(dir, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct{ arg, want string }{
		{"", filepath.Join(dir, "DESIGN.md")},
		{".", filepath.Join(dir, "DESIGN.md")},
		{"brand", filepath.Join(dir, "brand", "DESIGN.md")},
		{filepath.Join(dir, "brand"), filepath.Join(dir, "brand", "DESIGN.md")},
		{"other/custom.md", filepath.Join(dir, "other", "custom.md")},
		// A name that is no file is a preset, which the build checks.
		{"beacon", "beacon"},
	} {
		got, err := designFile(dir, tc.arg)
		if err != nil || got != tc.want {
			t.Errorf("designFile(%q) = %q, %v; want %q", tc.arg, got, err, tc.want)
		}
	}

	if _, err := designFile(dir, "empty"); err == nil || !strings.Contains(err.Error(), "no DESIGN.md") {
		t.Errorf("a directory without a DESIGN.md: %v", err)
	}
	// A misspelled path is not taken for a preset name.
	if _, err := designFile(dir, "brand/DESING.md"); err == nil {
		t.Error("a missing file was taken for a preset")
	}
}

func TestCheckRoutesNamesTheMissingPages(t *testing.T) {
	routes, err := site.SpecimenRoutes(site.FullSpecimen)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	// A static build writes a page as route.html; the home page is index.html.
	for _, route := range routes {
		if route == "/guide/elements/components" {
			continue
		}
		file := filepath.FromSlash(route) + ".html"
		if route == "/" {
			file = "index.html"
		}
		write(t, filepath.Join(dir, file), "")
	}
	err = checkRoutes(site.FullSpecimen, dir)
	if err == nil || !strings.Contains(err.Error(), "/guide/elements/components") || strings.Contains(err.Error(), "/guide/authoring/quarto") {
		t.Fatalf("want an error naming only /guide/elements/components, got %v", err)
	}
	write(t, filepath.Join(dir, "guide", "elements", "components.html"), "")
	if err := checkRoutes(site.FullSpecimen, dir); err != nil {
		t.Fatal(err)
	}
}

func TestDevArgsPassTheHostOn(t *testing.T) {
	if got := (Specimen{}).devArgs(); len(got) != 0 {
		t.Errorf("no host: %v", got)
	}
	got := Specimen{Host: "100.64.0.1"}.devArgs()
	if len(got) != 2 || got[0] != "--host" || got[1] != "100.64.0.1" {
		t.Errorf("host: %v", got)
	}
}

func TestSpecimenURLSetsTheBasePath(t *testing.T) {
	p := &config.Project{Config: &config.Config{}}
	s := Specimen{URL: "https://example.org/themes/chart/specimen"}
	if err := s.configure(p, "chart"); err != nil {
		t.Fatal(err)
	}
	if got := p.Config.Site.BasePath(); got != "/themes/chart/specimen/" {
		t.Errorf("base path %q", got)
	}
	if got := p.Config.Site.Origin(); got != "https://example.org" {
		t.Errorf("origin %q", got)
	}
	if p.Config.Site.Design != "chart" || p.Config.Site.Output != "dist" {
		t.Errorf("design %q, output %q", p.Config.Site.Design, p.Config.Site.Output)
	}
}

func TestSpecimenRejectsAnAddressThatIsNoSiteURL(t *testing.T) {
	for _, address := range []string{"themes/chart", "/themes/chart/", "ftp://example.org/x", "https://", "https://example.org/x?preset=chart", "https://example.org/x#top"} {
		p := &config.Project{Config: &config.Config{}}
		err := Specimen{URL: address}.configure(p, "chart")
		if err == nil || !strings.Contains(err.Error(), "https://") {
			t.Errorf("--url %q: %v, want an error naming the expected form", address, err)
		}
	}
}

// A design preview is a sample of a design, not a site of its own, wherever
// it is served: both specimens build with every page unlisted and without a
// sitemap, with no setting in their docyard.toml.
func TestPreviewIsUnlistedWithoutASitemap(t *testing.T) {
	for _, kind := range []site.SpecimenKind{site.FullSpecimen, site.SampleSpecimen} {
		root := filepath.Join(t.TempDir(), string(kind))
		if err := site.UnpackSpecimen(kind, root); err != nil {
			t.Fatal(err)
		}
		p, err := config.Resolve(config.Source{ConfigPath: filepath.Join(root, config.Filenames[0]), Dir: root})
		if err != nil {
			t.Fatal(err)
		}
		// With a URL, a project would get a sitemap.
		s := Specimen{URL: "https://example.org/themes/chart/specimen/"}
		if err := s.configure(p, "chart"); err != nil {
			t.Fatal(err)
		}
		env, err := site.Env(p, t.TempDir(), nil, func(string) string { return "" })
		if err != nil {
			t.Fatal(err)
		}
		if env["DOCYARD_UNLISTED"] != "1" {
			t.Errorf("%s: DOCYARD_UNLISTED = %q, want 1", kind, env["DOCYARD_UNLISTED"])
		}
		if v, ok := env["DOCYARD_SITEMAP"]; ok {
			t.Errorf("%s: DOCYARD_SITEMAP = %q, want it unset", kind, v)
		}
	}
}

// A route ending in a slash is written as its directory's index.html, as
// the prerenderer writes it.
func TestRouteFileOfADirectoryAddress(t *testing.T) {
	for route, want := range map[string]string{
		"/":            "index.html",
		"/guide":       "guide.html",
		"/api/index/":  filepath.FromSlash("api/index/index.html"),
		"/api/widgets": filepath.FromSlash("api/widgets.html"),
	} {
		if got := routeFile(route); got != want {
			t.Errorf("routeFile(%q) = %q, want %q", route, got, want)
		}
	}
}

// The specimen shows the family it is given: the application it writes holds
// the family's bar.
func TestPreviewDesignShowsTheFamilyBar(t *testing.T) {
	root := filepath.Join(t.TempDir(), "sample")
	if err := site.UnpackSpecimen(site.SampleSpecimen, root); err != nil {
		t.Fatal(err)
	}
	p, err := config.Resolve(config.Source{ConfigPath: filepath.Join(root, config.Filenames[0]), Dir: root})
	if err != nil {
		t.Fatal(err)
	}
	s := Specimen{Check: true, Family: &config.FamilyView{
		RootTitle: "P8N",
		RootURL:   "https://example.org/",
		Bar:       &config.FamilyBar{Mark: "P8N"},
	}}
	if err := s.configure(p, "chart"); err != nil {
		t.Fatal(err)
	}
	dir, err := site.Materialize(p, filepath.Join(t.TempDir(), "app"))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := os.ReadFile(filepath.Join(dir, "app", "app.config.ts"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cfg), `"mark": "P8N"`) {
		t.Errorf("app.config.ts lacks the family's bar:\n%s", cfg)
	}
}
