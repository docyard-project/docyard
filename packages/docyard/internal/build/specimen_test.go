package build

import (
	"encoding/json"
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
	err = checkRoutes(site.FullSpecimen, dir, nil)
	if err == nil || !strings.Contains(err.Error(), "/guide/elements/components") || strings.Contains(err.Error(), "/guide/authoring/quarto") {
		t.Fatalf("want an error naming only /guide/elements/components, got %v", err)
	}
	write(t, filepath.Join(dir, "guide", "elements", "components.html"), "")
	if err := checkRoutes(site.FullSpecimen, dir, nil); err != nil {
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
	if !strings.Contains(string(cfg), `"mark": "P8N"`) || strings.Contains(string(cfg), `"mark": "Docyard"`) {
		t.Errorf("app.config.ts lacks the family's bar, or has the sample's:\n%s", cfg)
	}
}

// specimenApp unpacks a specimen, configures it with s, and writes its
// application, which it returns with the configured project.
func specimenApp(t *testing.T, kind site.SpecimenKind, s Specimen) (*config.Project, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), string(kind))
	if err := site.UnpackSpecimen(kind, root); err != nil {
		t.Fatal(err)
	}
	p, err := config.Resolve(config.Source{ConfigPath: filepath.Join(root, config.Filenames[0]), Dir: root})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.configure(p, "chart"); err != nil {
		t.Fatal(err)
	}
	dir, err := site.Materialize(p, filepath.Join(t.TempDir(), "app"))
	if err != nil {
		t.Fatal(err)
	}
	return p, dir
}

// appConfig reads the app.config.ts in the application dir.
func appConfig(t *testing.T, dir string) (text string, value map[string]any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "app", "app.config.ts"))
	if err != nil {
		t.Fatal(err)
	}
	text = string(b)
	_, body, ok := strings.Cut(text, "defineAppConfig(")
	body, _, ok2 := strings.Cut(body, ");\n")
	if !ok || !ok2 {
		t.Fatalf("app.config.ts:\n%s", text)
	}
	if err := json.Unmarshal([]byte(body), &value); err != nil {
		t.Fatalf("app.config.ts: %v\n%s", err, text)
	}
	return text, value
}

// Outside a family, both specimens are standalone sites: no family bar, and
// the site title links home instead of opening a menu.
func TestPreviewDesignOutsideAFamilyIsStandalone(t *testing.T) {
	for _, kind := range []site.SpecimenKind{site.SampleSpecimen, site.FullSpecimen} {
		p, dir := specimenApp(t, kind, Specimen{Check: true, URL: "https://example.org/themes/chart/specimen/"})
		if p.Family != nil {
			t.Errorf("%s: it has the family %+v, want none", kind, p.Family)
		}
		_, cfg := appConfig(t, dir)
		header, _ := cfg["header"].(map[string]any)
		for _, key := range []string{"network", "sites"} {
			if v, ok := header[key]; ok {
				t.Errorf("%s: header.%s = %v, want it unset", kind, key, v)
			}
		}
		docyard, _ := cfg["docyard"].(map[string]any)
		if v, ok := docyard["family"]; ok {
			t.Errorf("%s: docyard.family = %v, want it unset", kind, v)
		}
	}
}

// A design preview publishes nothing of the family it shows: no sites.json,
// no sitemap index, and no links to the members' LLM files of a root, and no
// address from which a member's page would refresh its bar and menu.
func TestPreviewPublishesNothingOfAFamily(t *testing.T) {
	member := &config.FamilyView{
		RootTitle: "P8N", RootURL: "https://example.org/",
		Switcher: true, Bar: &config.FamilyBar{Mark: "P8N", Sites: true},
		Sites:  []config.FamilySite{{Label: "DeformOps", URL: "https://example.org/themes/chart/specimen/"}},
		Member: true, BarInherited: true, MenuInherited: true,
	}
	root := *member
	root.Member, root.BarInherited, root.MenuInherited = false, false, false
	// Outside a preview the member's application names both keys this test
	// looks for, so their absence below is the preview's doing.
	if text := site.AppConfig(&config.Config{}, member, false); !strings.Contains(text, `"sitesJson": "https://example.org/sites.json"`) || !strings.Contains(text, `"refresh"`) {
		t.Fatalf("a member outside a preview: app.config.ts names no sitesJson or refresh:\n%s", text)
	}
	for name, view := range map[string]*config.FamilyView{"a root": &root, "a member": member} {
		p, dir := specimenApp(t, site.SampleSpecimen, Specimen{Check: true, URL: "https://example.org/themes/chart/specimen/", Family: view})
		if p.Family == nil {
			t.Fatalf("%s: no family", name)
		}
		for _, file := range []string{"sites.json", "sitemap.xml", "sitemap_pages.xml", "robots.txt"} {
			if _, err := os.Stat(filepath.Join(dir, "public", file)); err == nil {
				t.Errorf("%s: the preview has public/%s", name, file)
			}
		}
		text, _ := appConfig(t, dir)
		for _, key := range []string{"sitesJson", "sites.json", "refresh"} {
			if strings.Contains(text, key) {
				t.Errorf("%s: app.config.ts names %s:\n%s", name, key, text)
			}
		}
		env, err := site.Env(p, t.TempDir(), nil, func(string) string { return "" })
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"DOCYARD_SITEMAP", "DOCYARD_SITEMAP_INDEX", "DOCYARD_FAMILY_LLMS"} {
			if v, ok := env[key]; ok {
				t.Errorf("%s: %s = %q, want it unset", name, key, v)
			}
		}
	}
}

// A member's preview shows what the member's site shows, so it serves the
// favicon the member takes from its root.
func TestPreviewOfAMemberKeepsTheRootsFavicon(t *testing.T) {
	icon := filepath.Join(t.TempDir(), "root-icon.svg")
	write(t, icon, "<svg>root</svg>")
	member := &config.FamilyView{
		RootTitle: "P8N", RootURL: "https://example.org/",
		Bar:    &config.FamilyBar{Mark: "P8N"},
		Sites:  []config.FamilySite{{Label: "DeformOps", URL: "https://example.org/themes/chart/specimen/"}},
		Member: true, BarInherited: true,
		Favicon: &config.InheritedFile{Public: "/brand/root-icon.svg", Source: icon},
	}
	_, dir := specimenApp(t, site.SampleSpecimen, Specimen{Check: true, URL: "https://example.org/themes/chart/specimen/", Family: member})
	if b, err := os.ReadFile(filepath.Join(dir, "public", "brand", "root-icon.svg")); err != nil || string(b) != "<svg>root</svg>" {
		t.Errorf("public/brand/root-icon.svg = %q, %v; want the root's favicon", b, err)
	}
}

// The specimen's home page must show the bar and the menu of the family it
// shows, and neither when it shows none. A class name in a style sheet is not
// the element.
func TestCheckRoutesComparesTheBarAndTheMenu(t *testing.T) {
	routes, err := site.SpecimenRoutes(site.SampleSpecimen)
	if err != nil {
		t.Fatal(err)
	}
	built := func(home string) string {
		dir := t.TempDir()
		for _, route := range routes {
			write(t, filepath.Join(dir, routeFile(route)), "")
		}
		write(t, filepath.Join(dir, "index.html"), home)
		return dir
	}
	style := `<style>.dy-network{color:red}.dy-switcher{color:red}</style>`
	bar := `<div class="dy-network" data-v-1>`
	button := `<button type="button" class="dy-switcher" aria-label="Switch site"><span class="dy-switcher-title">`
	view := &config.FamilyView{Switcher: true, Bar: &config.FamilyBar{Mark: "P8N"}}
	for _, tc := range []struct {
		name, home string
		view       *config.FamilyView
		want       string
	}{
		{"no bar", style + button, view, "the sample's home page has no element with the class dy-network, the family bar"},
		{"no menu", style + bar + `<span class="dy-switcher-title">`, view, "the sample's home page has no element with the class dy-switcher, the site menu button"},
		{"both", style + bar + button, view, ""},
		{"the bar among other classes", `<div class="x dy-network y">` + `<button class="a dy-switcher">`, view, ""},
		{"a bar and no menu to show", style + bar, &config.FamilyView{Bar: &config.FamilyBar{Mark: "P8N"}}, ""},
		{"a menu and no bar to show", style + button, &config.FamilyView{Switcher: true}, ""},
		{"no family", style, nil, ""},
		{"no family and a bar", style + bar, nil, "the sample's home page has an element with the class dy-network, the family bar, without a family that has one"},
		{"no family and a menu", style + button, nil, "the sample's home page has an element with the class dy-switcher, the site menu button, without a family that has one"},
		{"a menu the family lacks", bar + button, &config.FamilyView{Bar: &config.FamilyBar{Mark: "P8N"}}, "the sample's home page has an element with the class dy-switcher, the site menu button, without a family that has one"},
	} {
		err := checkRoutes(site.SampleSpecimen, built(tc.home), tc.view)
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("%s: %v", tc.name, err)
		case tc.want != "" && (err == nil || err.Error() != tc.want):
			t.Errorf("%s: got %v, want %q", tc.name, err, tc.want)
		}
	}
}
