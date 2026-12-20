package site

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/versions"
)

// project builds a project directory from a docyard.toml and further files.
func project(t *testing.T, toml string, files ...string) *config.Project {
	t.Helper()
	root := t.TempDir()
	put := func(name, body string) {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("docyard.toml", toml)
	for i := 0; i+1 < len(files); i += 2 {
		put(files[i], files[i+1])
	}
	p, err := config.Resolve(config.Source{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return string(b)
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func TestPresetsListsTheEmbeddedDesigns(t *testing.T) {
	names, err := Presets()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"buoy", "pontoon"} {
		if !slices.Contains(names, want) {
			t.Errorf("presets %v lack %q", names, want)
		}
	}
	if slices.Contains(names, "base") {
		t.Error("base is shared by the presets, not one a project picks")
	}
}

func TestMaterializeWritesTheApplication(t *testing.T) {
	p := project(t, `[site]
title = "Pets"
assets = "web/public"
components = "web/components"
`,
		"docs/index.md", "# Hi",
		"web/public/logo.svg", "<svg/>",
		"web/components/LatencyDemo.vue", "<template/>",
	)
	ws, err := Materialize(p, "")
	if err != nil {
		t.Fatal(err)
	}
	if ws != filepath.Join(p.Root, ".docyard", "site") {
		t.Errorf("workspace = %s", ws)
	}
	for _, name := range []string{
		"package.json", "bun.lock", "nuxt.config.ts", "content.config.ts",
		"theme/nuxt.config.ts", "theme/designs/pontoon/DESIGN.md",
		// The design module reads its default tokens from here.
		"theme/DESIGN.md",
		"public/logo.svg",
		// Components under components/content are global, so Markdown can use them.
		"app/components/content/LatencyDemo.vue",
	} {
		if !exists(filepath.Join(ws, name)) {
			t.Errorf("missing %s", name)
		}
	}
	if got := read(t, filepath.Join(ws, "app/app.config.ts")); !strings.Contains(got, `"Pets"`) {
		t.Errorf("app config lacks the title:\n%s", got)
	}
	// Tailwind needs a literal path to find classes used inside Markdown.
	css := read(t, filepath.Join(ws, "app/assets/css/site.css"))
	if !strings.Contains(css, `@source "`+filepath.ToSlash(filepath.Join(p.Root, "docs"))+`";`) {
		t.Errorf("site.css lacks the content source:\n%s", css)
	}
	if got := read(t, filepath.Join(p.Root, ".docyard", ".gitignore")); strings.TrimSpace(got) != "*" {
		t.Errorf(".docyard/.gitignore = %q", got)
	}
}

func TestMaterializeDropsStaleFilesButKeepsDependencies(t *testing.T) {
	p := project(t, "", "docs/index.md", "# Hi")
	ws, err := Materialize(p, "")
	if err != nil {
		t.Fatal(err)
	}
	// An API that has since been removed from the configuration must not keep
	// rendering from its old JSON.
	stale := filepath.Join(ws, "public", "docyard", "gone.docs.json")
	dep := filepath.Join(ws, "node_modules", "nuxt", "package.json")
	for _, path := range []string{stale, dep} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Materialize(p, ""); err != nil {
		t.Fatal(err)
	}
	if exists(stale) {
		t.Error("stale API JSON survived")
	}
	if !exists(dep) {
		t.Error("installed dependencies were removed")
	}
}

func TestMaterializeRefusesAForeignDirectory(t *testing.T) {
	p := project(t, "", "docs/index.md", "# Hi")
	dir := t.TempDir()
	precious := filepath.Join(dir, "thesis.tex")
	if err := os.WriteFile(precious, []byte("years of work"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Materialize(p, dir); err == nil {
		t.Fatal("wrote into a directory it did not create")
	}
	if !exists(precious) {
		t.Fatal("deleted a file it did not create")
	}
	empty := filepath.Join(t.TempDir(), "export")
	for range 2 {
		if _, err := Materialize(p, empty); err != nil {
			t.Fatalf("new directory, then its own: %v", err)
		}
	}
}

func appConfig(t *testing.T, toml string) map[string]map[string]any {
	t.Helper()
	return appConfigFor(t, toml, nil)
}

func appConfigFor(t *testing.T, toml string, f *config.FamilyView) map[string]map[string]any {
	t.Helper()
	src := AppConfig(project(t, toml).Config, f, false)
	_, body, ok := strings.Cut(src, "defineAppConfig(")
	if !ok {
		t.Fatalf("not an app config:\n%s", src)
	}
	var out map[string]map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimSpace(body), ");")), &out); err != nil {
		t.Fatalf("%v\n%s", err, src)
	}
	return out
}

func TestAppConfig(t *testing.T) {
	plain := appConfig(t, "")
	// Left unset, the theme's own favicon and header mark apply.
	for _, section := range []struct{ name, key string }{{"docyard", "favicon"}, {"header", "logo"}, {"footer", "columns"}} {
		if _, ok := plain[section.name][section.key]; ok {
			t.Errorf("%s.%s should be left to the theme", section.name, section.key)
		}
	}
	if len(plain["header"]["links"].([]any)) != 0 {
		t.Errorf("header = %v", plain["header"])
	}
	// Left unset, the design chooses how the site navigates.
	if _, ok := plain["header"]["navigation"]; ok {
		t.Errorf("header.navigation should be left to the design: %v", plain["header"])
	}
	for _, mode := range []string{"sidebar", "tabs", "header"} {
		got := appConfig(t, "[site]\nnavigation = \""+mode+"\"")
		if got["header"]["navigation"] != mode {
			t.Errorf("navigation %q: header = %v", mode, got["header"])
		}
	}

	full := appConfig(t, `[site]
title = "Pets"
repo = "https://example.org/pets"
navigation = "header"
favicon = "/f.svg"
logo = { dark = "/d.svg" }
[search]
backend = "algolia"
algolia = { app_id = "A", api_key = "K", index_name = "I" }
[[footer.columns]]
title = "Docs"
links = [{ label = "Guide", to = "/docs" }]
`)
	if full["header"]["navigation"] != "header" || full["docyard"]["favicon"] != "/f.svg" {
		t.Errorf("header/docyard = %v / %v", full["header"], full["docyard"])
	}
	logo := full["header"]["logo"].(map[string]any)
	if logo["dark"] != "/d.svg" || logo["alt"] != "Pets" || logo["text"] != true {
		t.Errorf("logo = %v", logo)
	}
	logoOnly := appConfig(t, "[site]\ntitle = \"Pets\"\nlogo = { dark = \"/d.svg\", text = false }\n")["header"]["logo"].(map[string]any)
	if logoOnly["text"] != false {
		t.Errorf("logo-only = %v", logoOnly)
	}
	if _, ok := appConfig(t, "[site]\ntitle = \"Pets\"\n")["header"]["logo"]; ok {
		t.Error("a site without a logo sets no header.logo")
	}
	if len(full["header"]["links"].([]any)) != 1 || len(full["footer"]["columns"].([]any)) != 1 {
		t.Errorf("links/columns missing: %v %v", full["header"], full["footer"])
	}
	algolia := full["docyard"]["search"].(map[string]any)["algolia"].(map[string]any)
	if algolia["appId"] != "A" || algolia["indexName"] != "I" {
		t.Errorf("algolia = %v", algolia)
	}
}

func env(t *testing.T, p *config.Project, slots []versions.Slot, outer map[string]string) map[string]string {
	t.Helper()
	got, err := Env(p, filepath.Join(p.Root, "ws"), slots, func(k string) string { return outer[k] })
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestEnvDescribesTheBuild(t *testing.T) {
	p := project(t, `[site]
title = "Pets"
url = "https://example.github.io/pets"
content = "docs"
output = "docs/dist"
assets = "docs/public"
css = ["docs/site.css"]
[search]
backend = "pagefind"
[render]
mode = "hybrid"
prerender = ["/x"]
[env]
MY_FLAG = "1"
`)
	got := env(t, p, nil, nil)
	want := map[string]string{
		"DOCYARD_THEME_PATH":  filepath.Join(p.Root, "ws", "theme"),
		"DOCYARD_CONTENT_DIR": filepath.Join(p.Root, "docs"),
		"DOCYARD_SITE_TITLE":  "Pets",
		// The site URL carries the origin only; the path is the base URL,
		// which the theme's modules add to every absolute address.
		"NUXT_PUBLIC_SITE_URL":       "https://example.github.io",
		"NUXT_APP_BASE_URL":          "/pets/",
		"DOCYARD_SEARCH_BACKEND":     "pagefind",
		"DOCYARD_RENDER_MODE":        "hybrid",
		"DOCYARD_RENDER_TARGET":      "node",
		"DOCYARD_CONTENT_RUNTIME":    "build",
		"DOCYARD_D1_BINDING":         "DB",
		"DOCYARD_RENDER_PRERENDER":   `["/x"]`,
		"DOCYARD_RENDER_ROUTE_RULES": `{}`,
		"DOCYARD_THEME_MODE":         "auto",
		// The theme must not run its own extraction.
		"DOCYARD_SKIP": "1",
		// The site has a URL and is listed, so the theme writes a sitemap.
		"DOCYARD_SITEMAP": "1",
		// The page settings are all on unless the project turns one off.
		"DOCYARD_MARKDOWN_PAGES": "1",
		"DOCYARD_LLMS":           "1",
		"DOCYARD_PAGE_ACTIONS":   "1",
		// A build output or asset folder inside the content must not be read
		// back as pages.
		"DOCYARD_CONTENT_EXCLUDE": `["dist/**","public/**"]`,
		"DOCYARD_SITE_CSS":        `["` + filepath.Join(p.Root, "docs", "site.css") + `"]`,
		"NUXT_TELEMETRY_DISABLED": "1",
		"NODE_OPTIONS":            "--max-old-space-size=8192",
		"MY_FLAG":                 "1",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	if _, ok := got["DOCYARD_VERSIONS"]; ok {
		t.Error("DOCYARD_VERSIONS set for an unversioned build")
	}
}

func TestEnvPassesThePageSettings(t *testing.T) {
	for _, c := range []struct {
		toml                       string
		markdown, llms, pageAction string
	}{
		{"", "1", "1", "1"},
		{"[site]\nmarkdown_pages = false\n", "0", "1", "1"},
		{"[site]\nllms = false\npage_actions = false\n", "1", "0", "0"},
		// An application of the project's own gets the same values.
		{"[site]\nmarkdown_pages = false\nnuxt_project = \"app\"\n", "0", "1", "1"},
	} {
		got := env(t, project(t, c.toml), nil, nil)
		for k, want := range map[string]string{
			"DOCYARD_MARKDOWN_PAGES": c.markdown,
			"DOCYARD_LLMS":           c.llms,
			"DOCYARD_PAGE_ACTIONS":   c.pageAction,
		} {
			if got[k] != want {
				t.Errorf("%q: %s = %q, want %q", c.toml, k, got[k], want)
			}
		}
	}
}

func TestEnvPassesTheFileNamesOfThePlatform(t *testing.T) {
	defer func(was string) { goos = was }(goos)
	for _, c := range []struct{ goos, outer, want string }{
		{"linux", "", "posix"},
		{"darwin", "", "posix"},
		{"windows", "", "windows"},
		// The caller's choice wins on any platform.
		{"linux", "windows", "windows"},
		{"windows", "posix", "posix"},
	} {
		goos = c.goos
		got := env(t, project(t, ""), nil, map[string]string{"DOCYARD_FILE_NAMES": c.outer})
		if got["DOCYARD_FILE_NAMES"] != c.want {
			t.Errorf("on %s with %q: DOCYARD_FILE_NAMES = %q, want %q", c.goos, c.outer, got["DOCYARD_FILE_NAMES"], c.want)
		}
	}
	_, err := Env(project(t, ""), "ws", nil, func(k string) string {
		if k == "DOCYARD_FILE_NAMES" {
			return "dos"
		}
		return ""
	})
	if err == nil || !strings.Contains(err.Error(), `DOCYARD_FILE_NAMES: "dos" is neither "posix" nor "windows"`) {
		t.Errorf("err = %v", err)
	}
}

func TestEnvKeepsTheCallersNodeOptions(t *testing.T) {
	got := env(t, project(t, ""), nil, map[string]string{"NODE_OPTIONS": "--max-old-space-size=100"})
	if _, ok := got["NODE_OPTIONS"]; ok {
		t.Error("overrode NODE_OPTIONS the caller set")
	}
}

func TestEnvListsVersions(t *testing.T) {
	got := env(t, project(t, "[versions]\n"), []versions.Slot{{Slug: "v1.0", Tag: "v1.0.0", ContentDir: "/c"}}, nil)
	if got["DOCYARD_VERSIONS"] != `[{"slug":"v1.0","tag":"v1.0.0","contentDir":"/c"}]` {
		t.Errorf("DOCYARD_VERSIONS = %s", got["DOCYARD_VERSIONS"])
	}
}

func TestEnvSelectsTheDesign(t *testing.T) {
	// The theme looks for DESIGN.md beside the application, which is the
	// workspace, so the project's file has to be named explicitly.
	p := project(t, "", "DESIGN.md", "---\n---")
	got := env(t, p, nil, nil)
	if got["DOCYARD_THEME_MODE"] != "path" || got["DOCYARD_THEME_PATH_OVERRIDE"] != filepath.Join(p.Root, "DESIGN.md") {
		t.Errorf("own DESIGN.md: %s %s", got["DOCYARD_THEME_MODE"], got["DOCYARD_THEME_PATH_OVERRIDE"])
	}

	got = env(t, project(t, "[site]\ndesign = \"buoy\""), nil, nil)
	if got["DOCYARD_THEME_MODE"] != "json" || got["DOCYARD_THEME_JSON_OVERRIDE"] != `{"extends":"buoy"}` {
		t.Errorf("preset: %s %s", got["DOCYARD_THEME_MODE"], got["DOCYARD_THEME_JSON_OVERRIDE"])
	}

	p = project(t, "[site]\ndesign = \"brand/DESIGN.md\"", "brand/DESIGN.md", "---\n---")
	got = env(t, p, nil, nil)
	if got["DOCYARD_THEME_MODE"] != "path" || got["DOCYARD_THEME_PATH_OVERRIDE"] != filepath.Join(p.Root, "brand", "DESIGN.md") {
		t.Errorf("file: %s %s", got["DOCYARD_THEME_MODE"], got["DOCYARD_THEME_PATH_OVERRIDE"])
	}

	// An absolute path is used as it is, not joined onto the project root.
	elsewhere := filepath.Join(t.TempDir(), "DESIGN.md")
	if err := os.WriteFile(elsewhere, []byte("---\n---"), 0o644); err != nil {
		t.Fatal(err)
	}
	p = project(t, "")
	p.Config.Site.Design = elsewhere
	got = env(t, p, nil, nil)
	if got["DOCYARD_THEME_MODE"] != "path" || got["DOCYARD_THEME_PATH_OVERRIDE"] != elsewhere {
		t.Errorf("absolute file: %s %s", got["DOCYARD_THEME_MODE"], got["DOCYARD_THEME_PATH_OVERRIDE"])
	}

	if got = env(t, project(t, "[site]\ndesign = \"none\""), nil, nil); got["DOCYARD_THEME_MODE"] != "disabled" {
		t.Errorf("none: %s", got["DOCYARD_THEME_MODE"])
	}

	_, err := Env(project(t, "[site]\ndesign = \"bouy\""), "ws", nil, func(string) string { return "" })
	if err == nil || !strings.Contains(err.Error(), "buoy") {
		t.Errorf("a misspelled preset should list the presets, got %v", err)
	}
}

// Cloudflare renders social images on request only when the project asks.
func TestEnvTurnsOnSocialImagesOnCloudflare(t *testing.T) {
	cf := "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-workers\"\n"
	if got := env(t, project(t, cf+"og_images = true"), nil, nil); got["DOCYARD_OG_IMAGES"] != "1" {
		t.Errorf("DOCYARD_OG_IMAGES = %q, want 1", got["DOCYARD_OG_IMAGES"])
	}
	if v, ok := env(t, project(t, cf), nil, nil)["DOCYARD_OG_IMAGES"]; ok {
		t.Errorf("DOCYARD_OG_IMAGES = %q without og_images", v)
	}
}

// A project with its own Nuxt application keeps its identity there.
func TestEnvForAnOwnNuxtProject(t *testing.T) {
	p := project(t, "[site]\nnuxt_project = \"web\"\n[render]\nmode = \"ssr\"")
	got := env(t, p, nil, nil)
	for _, key := range []string{"DOCYARD_THEME_PATH", "DOCYARD_CONTENT_DIR", "DOCYARD_SITE_TITLE", "NUXT_APP_BASE_URL", "DOCYARD_THEME_MODE"} {
		if v, ok := got[key]; ok {
			t.Errorf("%s = %q should be left to the application", key, v)
		}
	}
	if got["DOCYARD_RENDER_MODE"] != "ssr" || got["DOCYARD_SKIP"] != "1" {
		t.Errorf("build settings missing: %v", got)
	}
}

func TestEnvPointsTheThemeAtGeneratedContent(t *testing.T) {
	p := project(t, "[site]\ntitle = \"T\"\n")
	env, err := Env(p, filepath.Join("work", "app"), nil, func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(p.Root, ".docyard", "generated", "content")
	if env["DOCYARD_GENERATED_DIR"] != want {
		t.Errorf("DOCYARD_GENERATED_DIR = %q, want %q", env["DOCYARD_GENERATED_DIR"], want)
	}
}

func TestEnvMarksAPreviewUnlisted(t *testing.T) {
	// A design preview is a sample of a design, so every page is unlisted and
	// it has no sitemap, even with a site URL. docyard.toml cannot ask for this.
	for _, toml := range []string{
		"[site]\nurl = \"https://example.org/specimen\"\n",
		"[site]\nurl = \"https://example.org/specimen\"\nnuxt_project = \"app\"\n",
	} {
		p := project(t, toml)
		p.Preview = true
		got := env(t, p, nil, nil)
		if got["DOCYARD_UNLISTED"] != "1" {
			t.Errorf("%q: DOCYARD_UNLISTED = %q, want 1", toml, got["DOCYARD_UNLISTED"])
		}
		if v, ok := got["DOCYARD_SITEMAP"]; ok {
			t.Errorf("%q: a preview has DOCYARD_SITEMAP = %q", toml, v)
		}
	}
	// An ordinary project is listed; its pages are unlisted one by one.
	if got := env(t, project(t, "[site]\nurl = \"https://example.org\"\n"), nil, nil); got["DOCYARD_UNLISTED"] != "" {
		t.Errorf("a project has DOCYARD_UNLISTED = %q", got["DOCYARD_UNLISTED"])
	}
}

func TestEnvTurnsOnTheSitemap(t *testing.T) {
	for _, c := range []struct {
		name, toml, want string
	}{
		{"url", "[site]\nurl = \"https://example.org/repo\"\n", "1"},
		{"no url", "", ""},
		{"opted out", "[site]\nurl = \"https://example.org/repo\"\nsitemap = false\n", ""},
		{"own application", "[site]\nurl = \"https://example.org/repo\"\nnuxt_project = \"app\"\n", "1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := env(t, project(t, c.toml), nil, nil); got["DOCYARD_SITEMAP"] != c.want {
				t.Errorf("DOCYARD_SITEMAP = %q, want %q", got["DOCYARD_SITEMAP"], c.want)
			}
		})
	}
}

// A member names the root's sites.json and what of its family the browser
// may refresh from it: the bar when it came from the root, the menu when it
// is on. The root, a site outside a family, and a preview name neither.
func TestAppConfigRefreshOnAMember(t *testing.T) {
	member := func(rootURL string, inheritBar bool) *config.FamilyView {
		f := &config.FamilyView{
			RootTitle: "KHWS", RootURL: rootURL, Switcher: true,
			Bar:    &config.FamilyBar{Mark: "KHWS"},
			Sites:  []config.FamilySite{{Label: "Laco", URL: "https://docs.khws.io/laco/"}},
			Member: true, BarInherited: inheritBar, MenuInherited: true,
		}
		return f
	}
	family := func(f *config.FamilyView, preview bool) map[string]any {
		t.Helper()
		src := AppConfig(project(t, "").Config, f, preview)
		_, body, _ := strings.Cut(src, "defineAppConfig(")
		var out map[string]map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimSpace(body), ");")), &out); err != nil {
			t.Fatalf("%v\n%s", err, src)
		}
		got, _ := out["docyard"]["family"].(map[string]any)
		return got
	}
	refresh := func(bar, menu bool) map[string]any { return map[string]any{"bar": bar, "menu": menu} }

	for _, tc := range []struct {
		name    string
		view    *config.FamilyView
		refresh map[string]any
	}{
		{"inherited bar and menu", member("https://docs.khws.io/", true), refresh(true, true)},
		// The root's address as written without its slash gets one before sites.json.
		{"a root address without its slash", member("https://docs.khws.io", true), refresh(true, true)},
		// The member's own [family.bar] is not the root's to change.
		{"its own bar", member("https://docs.khws.io/", false), refresh(false, true)},
	} {
		got := family(tc.view, false)
		if got["sitesJson"] != "https://docs.khws.io/sites.json" {
			t.Errorf("%s: sitesJson = %v, want https://docs.khws.io/sites.json", tc.name, got["sitesJson"])
		}
		if !reflect.DeepEqual(got["refresh"], tc.refresh) {
			t.Errorf("%s: refresh = %v, want %v", tc.name, got["refresh"], tc.refresh)
		}
	}

	// The menu turned off is nothing to refresh.
	off := member("https://docs.khws.io/", true)
	off.Switcher, off.MenuInherited = false, false
	if got := family(off, false)["refresh"]; !reflect.DeepEqual(got, refresh(true, false)) {
		t.Errorf("menu off: refresh = %v", got)
	}

	root := member("https://docs.khws.io/", false)
	root.Member, root.MenuInherited = false, false
	for name, got := range map[string]map[string]any{
		"the root":          family(root, false),
		"a member, preview": family(member("https://docs.khws.io/", true), true),
		"a root, preview":   family(root, true),
	} {
		if got == nil {
			t.Fatalf("%s: no docyard.family", name)
		}
		for _, key := range []string{"sitesJson", "refresh"} {
			if v, ok := got[key]; ok {
				t.Errorf("%s: docyard.family.%s = %v, want none", name, key, v)
			}
		}
	}
}
