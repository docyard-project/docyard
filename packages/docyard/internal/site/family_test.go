package site

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
)

// asObjects reads a JSON array of objects.
func asObjects(t *testing.T, v any) []map[string]any {
	t.Helper()
	list, ok := v.([]any)
	if !ok {
		t.Fatalf("%v is not a list", v)
	}
	out := make([]map[string]any, len(list))
	for i, item := range list {
		if out[i], ok = item.(map[string]any); !ok {
			t.Fatalf("%v is not an object", item)
		}
	}
	return out
}

var p8nMembers = []config.FamilySite{
	{Label: "DeformOps", URL: "https://tue-p8n.github.io/deformops/", Description: "Deformable operations.", Icon: "i-lucide-box"},
	{Label: "PTWM", URL: "https://tue-p8n.github.io/ptwm/"},
}

func TestAppConfigWritesTheFamilyBar(t *testing.T) {
	got := appConfigFor(t, "", &config.FamilyView{
		RootTitle: "P8N",
		RootURL:   "https://tue-p8n.github.io/",
		Bar:       &config.FamilyBar{Mark: "P8N", Label: "documentation", Sites: true},
		Sites:     p8nMembers,
		Member:    true,
	})
	network := got["header"]["network"].(map[string]any)
	if network["mark"] != "P8N" || network["label"] != "documentation" || network["url"] != "https://tue-p8n.github.io/" {
		t.Errorf("header.network = %v", network)
	}
	want := []map[string]any{
		{"label": "DeformOps", "to": "https://tue-p8n.github.io/deformops/"},
		{"label": "PTWM", "to": "https://tue-p8n.github.io/ptwm/"},
	}
	if links := asObjects(t, network["links"]); !reflect.DeepEqual(links, want) {
		t.Errorf("header.network.links = %v, want the two members in order and not the root", links)
	}
	if _, ok := got["header"]["sites"]; ok {
		t.Errorf("header.sites = %v without the switcher", got["header"]["sites"])
	}

	// Links come first, and the members only when the bar lists them.
	bar := &config.FamilyBar{Mark: "P8N", Label: "documentation", Links: []config.FooterLink{{Label: "Guide", To: "https://tue-p8n.github.io/guide"}}}
	got = appConfigFor(t, "", &config.FamilyView{RootURL: "https://tue-p8n.github.io/", Bar: bar, Sites: p8nMembers})
	network = got["header"]["network"].(map[string]any)
	if links := asObjects(t, network["links"]); !reflect.DeepEqual(links, []map[string]any{{"label": "Guide", "to": "https://tue-p8n.github.io/guide"}}) {
		t.Errorf("header.network.links = %v, want the link alone", links)
	}
	bar.Sites = true
	got = appConfigFor(t, "", &config.FamilyView{RootURL: "https://tue-p8n.github.io/", Bar: bar, Sites: p8nMembers})
	if links := asObjects(t, got["header"]["network"].(map[string]any)["links"]); len(links) != 3 || links[0]["label"] != "Guide" || links[2]["label"] != "PTWM" {
		t.Errorf("header.network.links = %v, want the link, then the members", links)
	}

	// A bar without links and members still has a list.
	got = appConfigFor(t, "", &config.FamilyView{RootURL: "https://tue-p8n.github.io/", Bar: &config.FamilyBar{Mark: "P8N"}})
	if links, ok := got["header"]["network"].(map[string]any)["links"].([]any); !ok || len(links) != 0 {
		t.Errorf("header.network.links = %v, want an empty list", got["header"]["network"])
	}
}

func TestAppConfigWritesTheMenu(t *testing.T) {
	links := []config.FooterLink{
		{Label: "GitHub", To: "https://github.com/khwstolle"},
		{Label: "Blog", To: "https://khws.io/blog"},
		{Label: "Contact", To: "https://khws.io/contact"},
	}
	got := appConfigFor(t, "", &config.FamilyView{
		RootTitle: "All projects",
		RootURL:   "https://docs.khws.io/",
		Switcher:  true,
		Bar:       &config.FamilyBar{Mark: "KHWS", Label: "docs", Links: links},
		Sites:     p8nMembers,
	})
	menu := asObjects(t, got["header"]["sites"])
	if len(menu) != 3 {
		t.Fatalf("header.sites = %v, want the root and two members", menu)
	}
	if want := map[string]any{"label": "All projects", "to": "https://docs.khws.io/"}; !reflect.DeepEqual(menu[0], want) {
		t.Errorf("header.sites[0] = %v, want %v", menu[0], want)
	}
	if want := map[string]any{
		"label": "DeformOps", "to": "https://tue-p8n.github.io/deformops/",
		"description": "Deformable operations.", "icon": "i-lucide-box",
	}; !reflect.DeepEqual(menu[1], want) {
		t.Errorf("header.sites[1] = %v, want %v", menu[1], want)
	}
	if want := map[string]any{"label": "PTWM", "to": "https://tue-p8n.github.io/ptwm/"}; !reflect.DeepEqual(menu[2], want) {
		t.Errorf("header.sites[2] = %v, want %v (no empty description or icon)", menu[2], want)
	}
	bar := asObjects(t, got["header"]["network"].(map[string]any)["links"])
	if len(bar) != 3 || bar[0]["label"] != "GitHub" || bar[2]["to"] != "https://khws.io/contact" {
		t.Errorf("header.network.links = %v, want exactly the three links", bar)
	}

	// Without a bar, only the menu.
	got = appConfigFor(t, "", &config.FamilyView{RootTitle: "All projects", RootURL: "https://docs.khws.io/", Switcher: true, Sites: p8nMembers})
	if _, ok := got["header"]["network"]; ok {
		t.Errorf("header.network = %v without a bar", got["header"]["network"])
	}
	if _, ok := got["header"]["sites"]; !ok {
		t.Error("header.sites is missing")
	}
}

func TestAppConfigFamilyAddresses(t *testing.T) {
	got := appConfigFor(t, "", &config.FamilyView{
		RootTitle: "P8N",
		RootURL:   "https://tue-p8n.github.io",
		Switcher:  true,
		Bar:       &config.FamilyBar{Mark: "P8N", Sites: true},
		Sites:     []config.FamilySite{{Label: "PTWM", URL: "https://tue-p8n.github.io/ptwm"}},
	})
	// The addresses are written as the user gave them: a page written as
	// ptwm.html is found at /ptwm, and on some hosts not at /ptwm/.
	menu := asObjects(t, got["header"]["sites"])
	if menu[0]["to"] != "https://tue-p8n.github.io" || menu[1]["to"] != "https://tue-p8n.github.io/ptwm" {
		t.Errorf("header.sites = %v, want the addresses as given", menu)
	}
	sites := asObjects(t, got["docyard"]["family"].(map[string]any)["sites"])
	if len(sites) != 1 || sites[0]["to"] != "https://tue-p8n.github.io/ptwm" {
		t.Errorf("docyard.family.sites = %v, want the address as given", sites)
	}
	network := got["header"]["network"].(map[string]any)
	if network["url"] != "https://tue-p8n.github.io" || asObjects(t, network["links"])[0]["to"] != "https://tue-p8n.github.io/ptwm" {
		t.Errorf("header.network = %v, want the addresses as given", network)
	}
}

// On a member, the landing cards list the same sites as on the root: every
// member, the one being built among them.
func TestAppConfigListsTheWholeFamilyOnAMember(t *testing.T) {
	got := appConfigFor(t, "[site]\nurl = \"https://tue-p8n.github.io/deformops/\"\n", &config.FamilyView{
		RootTitle: "P8N",
		RootURL:   "https://tue-p8n.github.io/",
		Bar:       &config.FamilyBar{Mark: "P8N"},
		Sites:     p8nMembers,
		Member:    true,
	})
	want := []map[string]any{
		{"label": "DeformOps", "to": "https://tue-p8n.github.io/deformops/", "description": "Deformable operations.", "icon": "i-lucide-box"},
		{"label": "PTWM", "to": "https://tue-p8n.github.io/ptwm/"},
	}
	if sites := asObjects(t, got["docyard"]["family"].(map[string]any)["sites"]); !reflect.DeepEqual(sites, want) {
		t.Errorf("docyard.family.sites = %v, want every member, this one included", sites)
	}
}

func TestAppConfigWithoutAFamily(t *testing.T) {
	got := appConfig(t, "")
	if _, ok := got["header"]["network"]; ok {
		t.Error("header.network is set")
	}
	if _, ok := got["header"]["sites"]; ok {
		t.Error("header.sites is set")
	}
	if _, ok := got["docyard"]["family"]; ok {
		t.Error("docyard.family is set")
	}
}

// familyFavicon is a member's project whose root's favicon is in a file of
// another tree, with the view that says so.
func familyFavicon(t *testing.T, toml string, files ...string) (*config.Project, string) {
	t.Helper()
	source := filepath.Join(t.TempDir(), "public", "favicon.svg")
	if err := os.MkdirAll(filepath.Dir(source), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("<svg id=\"root\"/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := project(t, toml, files...)
	p.Family = &config.FamilyView{
		Member:  true,
		Favicon: &config.InheritedFile{Public: "/favicon.svg", Source: source},
	}
	return p, source
}

func TestMaterializeCopiesTheFamilyFavicon(t *testing.T) {
	p, _ := familyFavicon(t, "[site]\nassets = \"assets\"\n", "assets/robots.txt", "x")
	dir, err := Materialize(p, filepath.Join(t.TempDir(), "app"))
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(dir, "public", "favicon.svg")); got != "<svg id=\"root\"/>" {
		t.Errorf("public/favicon.svg = %q, want the root's file", got)
	}
	if !exists(filepath.Join(dir, "public", "robots.txt")) {
		t.Error("site.assets was not copied")
	}

	// Without site.assets, and below a folder.
	p, _ = familyFavicon(t, "")
	p.Family.Favicon.Public = "/brand/icon.svg"
	dir, err = Materialize(p, filepath.Join(t.TempDir(), "app"))
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(dir, "public", "brand", "icon.svg")); got != "<svg id=\"root\"/>" {
		t.Errorf("public/brand/icon.svg = %q, want the root's file", got)
	}
}

func TestMaterializeRefusesAFaviconClash(t *testing.T) {
	p, source := familyFavicon(t, "[site]\nassets = \"assets\"\n", "assets/favicon.svg", "<svg id=\"own\"/>")
	_, err := Materialize(p, filepath.Join(t.TempDir(), "app"))
	want := "site.favicon: the family's favicon /favicon.svg and site.assets/favicon.svg differ; " +
		"set site.favicon to use your own, or remove the file"
	if err == nil || err.Error() != want {
		t.Fatalf("error %v, want %q", err, want)
	}

	// The same bytes are no clash.
	if err := os.WriteFile(filepath.Join(p.Root, "assets", "favicon.svg"), []byte("<svg id=\"root\"/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir, err := Materialize(p, filepath.Join(t.TempDir(), "app"))
	if err != nil {
		t.Fatalf("the same bytes: %v", err)
	}
	if got := read(t, filepath.Join(dir, "public", "favicon.svg")); got != read(t, source) {
		t.Errorf("public/favicon.svg = %q", got)
	}

	// A folder at the address is a clash too.
	p, _ = familyFavicon(t, "[site]\nassets = \"assets\"\n", "assets/favicon.svg/x.txt", "x")
	if _, err := Materialize(p, filepath.Join(t.TempDir(), "app")); err == nil || !strings.Contains(err.Error(), "differ") {
		t.Errorf("a folder at the favicon's address: %v", err)
	}
}

// The favicon comes from the root's tree, not site.assets, so its name gets
// the check the files of site.assets get.
func TestMaterializeRefusesAPercentInTheFamilyFavicon(t *testing.T) {
	p, _ := familyFavicon(t, "")
	p.Family.Favicon.Public = "/100%.svg"
	dir := filepath.Join(t.TempDir(), "app")
	_, err := Materialize(p, dir)
	want := `site.favicon: the file /100%.svg has "%" in its name, which addresses read as the start of a percent escape; rename it without "%"`
	if err == nil || err.Error() != want {
		t.Fatalf("error %v, want %q", err, want)
	}
	if exists(dir) {
		t.Error("Materialize wrote the application before the check")
	}
}

// A view whose favicon address leaves public/ copies nothing: the guard is
// in this package, not only in the reader of the root.
func TestMaterializeKeepsTheFamilyFaviconInPublic(t *testing.T) {
	for _, address := range []string{"/../escape.svg", "/a/../../escape.svg", "/.."} {
		p, _ := familyFavicon(t, "")
		p.Family.Favicon.Public = address
		parent := t.TempDir()
		dir, err := Materialize(p, filepath.Join(parent, "app"))
		if err != nil {
			t.Fatalf("%s: %v", address, err)
		}
		if exists(filepath.Join(dir, "escape.svg")) || exists(filepath.Join(parent, "escape.svg")) {
			t.Errorf("%s: the favicon was written outside public/", address)
		}
		if exists(filepath.Join(dir, "public", "escape.svg")) {
			t.Errorf("%s: the favicon was written below public/ at a name the address does not give", address)
		}
	}
}

// A file where a folder of the favicon's address should be is no file at
// that address, so it clashes with nothing.
func TestCheckFamilyFaviconIgnoresAFileAboveTheAddress(t *testing.T) {
	p, _ := familyFavicon(t, "[site]\nassets = \"assets\"\n", "assets/brand", "a file, not a folder")
	p.Family.Favicon.Public = "/brand/icon.svg"
	if err := CheckFamilyFavicon(p); err != nil {
		t.Errorf("CheckFamilyFavicon: %v", err)
	}
}

func TestFamilyFileErrorRefusesTheFilesARootWrites(t *testing.T) {
	root := project(t, "[site]\nurl = \"https://example.org\"\n")
	root.Family = &config.FamilyView{}
	member := project(t, "[site]\nurl = \"https://example.org/a\"\n")
	member.Family = &config.FamilyView{Member: true}
	for _, name := range []string{"sites.json", "sitemap.xml", "sitemap_pages.xml"} {
		err := FamilyFileError(root, "assets", name, filepath.Join(t.TempDir(), name), false)
		if want := "site.assets: assets/" + name + " is written by the family root; remove it"; err == nil || err.Error() != want {
			t.Errorf("%s: error %v, want %q", name, err, want)
		}
		// A member writes none of them, and a file below a folder is another address.
		if err := FamilyFileError(member, "assets", name, "", false); err != nil {
			t.Errorf("%s on a member: %v", name, err)
		}
		if err := FamilyFileError(root, "assets", "docs/"+name, "", false); err != nil {
			t.Errorf("docs/%s: %v", name, err)
		}
	}
	if err := FamilyFileError(project(t, ""), "assets", "sites.json", "", false); err != nil {
		t.Errorf("without a family: %v", err)
	}
	// A root without a sitemap writes no index, so it may ship its own.
	for _, toml := range []string{"", "[site]\nurl = \"https://example.org\"\nsitemap = false\n"} {
		p := project(t, toml)
		p.Family = &config.FamilyView{}
		for _, name := range []string{"sitemap.xml", "sitemap_pages.xml"} {
			if err := FamilyFileError(p, "assets", name, "", false); err != nil {
				t.Errorf("%q: %s: %v", toml, name, err)
			}
		}
		if err := FamilyFileError(p, "assets", "sites.json", "", false); err == nil {
			t.Errorf("%q: accepted sites.json", toml)
		}
	}
}

// khwsView is a root's view of its family in the form docs.khws.io uses: a
// bar of three links without the members, and the menu.
func khwsView() *config.FamilyView {
	return &config.FamilyView{
		RootTitle: "All projects",
		RootURL:   "https://docs.khws.io/",
		Switcher:  true,
		Bar: &config.FamilyBar{Mark: "KHWS", Label: "docs", Links: []config.FooterLink{
			{Label: "GitHub", To: "https://github.com/khwstolle"},
			{Label: "Blog", To: "https://khws.io/blog"},
			{Label: "Contact", To: "https://khws.io/contact"},
		}},
		Sites: []config.FamilySite{
			{Label: "Laco", URL: "https://docs.khws.io/laco/", Description: "Configuration.", Icon: "i-lucide-braces"},
			{Label: "Expath", URL: "https://docs.khws.io/expath"},
		},
	}
}

// decodeSites decodes sites.json.
func decodeSites(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var file map[string]any
	if err := json.Unmarshal(b, &file); err != nil {
		t.Fatalf("sites.json: %v\n%s", err, b)
	}
	return file
}

func TestSitesJSON(t *testing.T) {
	file := decodeSites(t, SitesJSON(khwsView()))
	if file["version"] != float64(1) || file["switcher"] != true {
		t.Errorf("version %v, switcher %v; want 1 and true", file["version"], file["switcher"])
	}
	network, _ := file["network"].(map[string]any)
	if network["url"] != "https://docs.khws.io/" || network["mark"] != "KHWS" || network["label"] != "docs" {
		t.Errorf("network = %v", network)
	}
	if links := asObjects(t, network["links"]); len(links) != 3 || links[0]["to"] != "https://github.com/khwstolle" {
		t.Errorf("network.links = %v, want the three links", links)
	}
	sites := asObjects(t, file["sites"])
	if len(sites) != 3 || sites[0]["label"] != "All projects" || sites[0]["to"] != "https://docs.khws.io/" {
		t.Fatalf("sites = %v, want the root, then the two members", sites)
	}
	if sites[1]["icon"] != "i-lucide-braces" || sites[1]["description"] != "Configuration." {
		t.Errorf("sites[1] = %v", sites[1])
	}
	// Addresses as the root's file writes them; nothing left empty.
	if want := map[string]any{"label": "Expath", "to": "https://docs.khws.io/expath"}; !reflect.DeepEqual(sites[2], want) {
		t.Errorf("sites[2] = %v, want %v", sites[2], want)
	}

	// The same bar and menu as the application's.
	got := appConfigFor(t, "", khwsView())
	if !reflect.DeepEqual(file["network"], got["header"]["network"]) || !reflect.DeepEqual(file["sites"], got["header"]["sites"]) {
		t.Errorf("sites.json %v differs from app.config.ts %v", file, got["header"])
	}

	// Without a bar, no network key; without the switcher, still the sites.
	v := khwsView()
	v.Bar, v.Switcher = nil, false
	file = decodeSites(t, SitesJSON(v))
	if _, ok := file["network"]; ok {
		t.Errorf("network = %v without a bar", file["network"])
	}
	if file["switcher"] != false || len(asObjects(t, file["sites"])) != 3 {
		t.Errorf("sites.json without a bar or menu = %v", file)
	}
}

func TestSitemapIndex(t *testing.T) {
	off := false
	v := &config.FamilyView{
		RootURL: "https://example.org",
		Sites: []config.FamilySite{
			{Label: "A", URL: "https://example.org/a/"},
			{Label: "B", URL: "https://example.org/b/", Sitemap: &off},
			// Written without its trailing slash.
			{Label: "C", URL: "https://example.org/c"},
		},
	}
	want := []string{"https://example.org/sitemap_pages.xml", "https://example.org/a/sitemap.xml", "https://example.org/c/sitemap.xml"}
	if got := SitemapIndex(v); !reflect.DeepEqual(got, want) {
		t.Errorf("SitemapIndex = %q, want %q", got, want)
	}
	v.RootURL = "https://example.org/docs/"
	if got := SitemapIndex(v)[0]; got != "https://example.org/docs/sitemap_pages.xml" {
		t.Errorf("the root's sitemap is %q", got)
	}
}

// The root's entry is built from the origin and the base path, as the robots
// check builds the index's address, so repeated slashes at the ends of the
// path do not reach the list, and an escape stays one.
func TestSitemapIndexNamesTheRootInOneForm(t *testing.T) {
	for address, want := range map[string]string{
		"https://example.org/docs//":    "https://example.org/docs/sitemap_pages.xml",
		"https://example.org//docs":     "https://example.org/docs/sitemap_pages.xml",
		"https://example.org//":         "https://example.org/sitemap_pages.xml",
		"https://example.org/my%20site": "https://example.org/my%20site/sitemap_pages.xml",
	} {
		got := SitemapIndex(&config.FamilyView{RootURL: address})[0]
		if got != want {
			t.Errorf("RootURL %q: the root's sitemap is %q, want %q", address, got, want)
		}
	}
}

// rootProject is a family root's project with its view.
func rootProject(t *testing.T, toml string, files ...string) *config.Project {
	t.Helper()
	p := project(t, toml, files...)
	p.Family = khwsView()
	return p
}

func TestMaterializeWritesSitesJSON(t *testing.T) {
	p := rootProject(t, "[site]\nurl = \"https://docs.khws.io\"\nassets = \"assets\"\n", "assets/robots.txt", "x")
	dir, err := Materialize(p, filepath.Join(t.TempDir(), "app"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "public", "sites.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != string(SitesJSON(p.Family)) {
		t.Errorf("public/sites.json = %s, want SitesJSON's", b)
	}
	if !exists(filepath.Join(dir, "public", "robots.txt")) {
		t.Error("site.assets was not copied")
	}
}

func TestMaterializeWritesNoSitesJSONOnAMember(t *testing.T) {
	for name, view := range map[string]*config.FamilyView{"a member": {Member: true, RootURL: "https://docs.khws.io/"}, "no family": nil} {
		p := project(t, "[site]\nurl = \"https://docs.khws.io/laco/\"\n")
		p.Family = view
		dir, err := Materialize(p, filepath.Join(t.TempDir(), "app"))
		if err != nil {
			t.Fatal(err)
		}
		if exists(filepath.Join(dir, "public", "sites.json")) {
			t.Errorf("%s has public/sites.json", name)
		}
	}
}

func TestMaterializeRefusesFamilyFiles(t *testing.T) {
	for _, name := range []string{"sites.json", "sitemap.xml", "sitemap_pages.xml"} {
		p := rootProject(t, "[site]\nurl = \"https://docs.khws.io\"\nassets = \"assets\"\n", "assets/"+name, "{}")
		dir := filepath.Join(t.TempDir(), "app")
		_, err := Materialize(p, dir)
		if want := "site.assets: assets/" + name + " is written by the family root; remove it"; err == nil || err.Error() != want {
			t.Errorf("%s: error %v, want %q", name, err, want)
		}
		if exists(dir) {
			t.Errorf("%s: the application was written", name)
		}
		// A member's site.assets may hold it.
		p.Family = &config.FamilyView{Member: true}
		if _, err := Materialize(p, filepath.Join(t.TempDir(), "app")); err != nil {
			t.Errorf("%s on a member: %v", name, err)
		}
	}
	// A folder at the address is refused as well.
	p := rootProject(t, "[site]\nurl = \"https://docs.khws.io\"\nassets = \"assets\"\n", "assets/sites.json/x", "{}")
	if _, err := Materialize(p, filepath.Join(t.TempDir(), "app")); err == nil || !strings.Contains(err.Error(), "assets/sites.json is written by the family root") {
		t.Errorf("a folder: error %v", err)
	}
}

func TestEnvNamesTheSitemapIndex(t *testing.T) {
	p := rootProject(t, "[site]\nurl = \"https://docs.khws.io\"\n")
	got := env(t, p, nil, nil)
	var list []string
	if err := json.Unmarshal([]byte(got["DOCYARD_SITEMAP_INDEX"]), &list); err != nil {
		t.Fatalf("DOCYARD_SITEMAP_INDEX = %q: %v", got["DOCYARD_SITEMAP_INDEX"], err)
	}
	if want := SitemapIndex(p.Family); !reflect.DeepEqual(list, want) || len(list) != 3 {
		t.Errorf("DOCYARD_SITEMAP_INDEX = %q, want %q", list, want)
	}

	for name, p := range map[string]*config.Project{
		"sitemap = false": rootProject(t, "[site]\nurl = \"https://docs.khws.io\"\nsitemap = false\n"),
		"no site.url":     rootProject(t, ""),
		"a member":        project(t, "[site]\nurl = \"https://docs.khws.io/laco/\"\n"),
		"no family":       project(t, "[site]\nurl = \"https://docs.khws.io\"\n"),
		"a preview":       rootProject(t, "[site]\nurl = \"https://docs.khws.io\"\n"),
	} {
		switch name {
		case "a member":
			p.Family = &config.FamilyView{Member: true, RootURL: "https://docs.khws.io/", Sites: khwsView().Sites}
		case "a preview":
			p.Preview = true
		}
		if v, ok := env(t, p, nil, nil)["DOCYARD_SITEMAP_INDEX"]; ok {
			t.Errorf("%s: DOCYARD_SITEMAP_INDEX = %q, want it unset", name, v)
		}
	}
}

func TestEnvLinksTheFamilysLLMFiles(t *testing.T) {
	off := false
	view := khwsView()
	view.Sites = append(view.Sites, config.FamilySite{Label: "Page", URL: "https://docs.khws.io/page/", LLMs: &off})
	p := project(t, "[site]\nurl = \"https://docs.khws.io\"\n")
	p.Family = view
	var links []map[string]string
	got := env(t, p, nil, nil)
	if err := json.Unmarshal([]byte(got["DOCYARD_FAMILY_LLMS"]), &links); err != nil {
		t.Fatalf("DOCYARD_FAMILY_LLMS = %q: %v", got["DOCYARD_FAMILY_LLMS"], err)
	}
	// Each member's llms.txt, the address given its slash; not one whose
	// entry sets llms = false.
	want := []map[string]string{
		{"label": "Laco", "url": "https://docs.khws.io/laco/llms.txt"},
		{"label": "Expath", "url": "https://docs.khws.io/expath/llms.txt"},
	}
	if !reflect.DeepEqual(links, want) {
		t.Errorf("DOCYARD_FAMILY_LLMS = %v, want %v", links, want)
	}

	noneListed := khwsView()
	for i := range noneListed.Sites {
		noneListed.Sites[i].LLMs = &off
	}
	for name, c := range map[string]struct {
		toml string
		view *config.FamilyView
	}{
		"llms = false":     {"[site]\nurl = \"https://docs.khws.io\"\nllms = false\n", khwsView()},
		"a member":         {"[site]\nurl = \"https://docs.khws.io/laco/\"\n", &config.FamilyView{Member: true, RootURL: "https://docs.khws.io/", Sites: khwsView().Sites}},
		"no family":        {"[site]\nurl = \"https://docs.khws.io\"\n", nil},
		"no member listed": {"[site]\nurl = \"https://docs.khws.io\"\n", noneListed},
		"a preview":        {"[site]\nurl = \"https://docs.khws.io\"\n", khwsView()},
	} {
		p := project(t, c.toml)
		p.Family = c.view
		p.Preview = name == "a preview"
		if v, ok := env(t, p, nil, nil)["DOCYARD_FAMILY_LLMS"]; ok {
			t.Errorf("%s: DOCYARD_FAMILY_LLMS = %q, want it unset", name, v)
		}
	}
}
