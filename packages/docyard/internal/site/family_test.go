package site

import (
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
	root := &config.FamilyView{}
	for _, name := range []string{"sites.json", "sitemap_index.xml"} {
		err := FamilyFileError(root, "assets", name, filepath.Join(t.TempDir(), name), false)
		if want := "site.assets: assets/" + name + " is written by the family root; remove it"; err == nil || err.Error() != want {
			t.Errorf("%s: error %v, want %q", name, err, want)
		}
		// A member writes neither, and a file below a folder is another address.
		if err := FamilyFileError(&config.FamilyView{Member: true}, "assets", name, "", false); err != nil {
			t.Errorf("%s on a member: %v", name, err)
		}
		if err := FamilyFileError(root, "assets", "docs/"+name, "", false); err != nil {
			t.Errorf("docs/%s: %v", name, err)
		}
	}
	if err := FamilyFileError(nil, "assets", "sites.json", "", false); err != nil {
		t.Errorf("without a family: %v", err)
	}
}
