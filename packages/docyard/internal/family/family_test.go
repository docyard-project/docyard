package family_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/family"
)

const (
	rootSrc = "git+https://github.com/tue-p8n/tue-p8n.github.io"

	// rootSite is the [site] table of a root, before the lines a test adds.
	rootSite = "[site]\ntitle = \"P8N\"\nurl = \"https://tue-p8n.github.io\"\n"
	// rootFamily is a root's [family] with a bar and two members.
	rootFamily = `
[family]
switcher = true

[family.bar]
mark = "P8N"
label = "documentation"
sites = true

[[family.sites]]
label = "DeformOps"
url = "https://tue-p8n.github.io/deformops/"
description = "Deformable operations."
icon = "i-lucide-box"

[[family.sites]]
label = "PTWM"
url = "https://tue-p8n.github.io/ptwm"
`
)

// write creates the file at path, and the directories above it.
func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// tree writes files, by slash path, into a new directory and returns it.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	top := t.TempDir()
	for name, body := range files {
		write(t, filepath.Join(top, filepath.FromSlash(name)), body)
	}
	return top
}

// root writes a root whose docyard.toml has rootSite, then site, then
// rootFamily, then rest, beside files, and reads it.
func root(t *testing.T, site, rest string, files map[string]string) *family.Root {
	t.Helper()
	all := map[string]string{"docyard.toml": rootSite + site + rootFamily + rest}
	for name, body := range files {
		all[name] = body
	}
	r, err := family.ReadRoot(tree(t, all), "")
	if err != nil {
		t.Fatalf("ReadRoot: %v", err)
	}
	return r
}

// readRootFile writes body as the root's docyard.toml, beside files, and
// reads it.
func readRootFile(t *testing.T, body string, files map[string]string) (*family.Root, error) {
	t.Helper()
	all := map[string]string{"docyard.toml": body}
	for name, b := range files {
		all[name] = b
	}
	return family.ReadRoot(tree(t, all), "")
}

// member loads a member project at https://tue-p8n.github.io/deformops
// whose [site] table also holds site, and whose file ends in rest, beside
// files.
func member(t *testing.T, site, rest string, files map[string]string) *config.Project {
	t.Helper()
	return memberAt(t, "https://tue-p8n.github.io/deformops", site, rest, files)
}

func memberAt(t *testing.T, url, site, rest string, files map[string]string) *config.Project {
	t.Helper()
	all := map[string]string{
		"docyard.toml": "[site]\ntitle = \"DeformOps\"\nurl = \"" + url + "\"\n" + site +
			"[family]\nroot = \"" + rootSrc + "\"\n" + rest,
		"docs/index.md": "# DeformOps\n",
	}
	for name, body := range files {
		all[name] = body
	}
	dir := tree(t, all)
	p, err := config.Resolve(config.Source{Root: dir, Dir: dir})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	return p
}

func inherit(t *testing.T, p *config.Project, r *family.Root) []string {
	t.Helper()
	keys, err := family.Inherit(p, r)
	if err != nil {
		t.Fatalf("Inherit: %v", err)
	}
	return keys
}

func wantError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("no error; want one containing %q", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Errorf("error %q does not contain %q", err, want)
	}
}

func TestReadRootReadsOnlyItsKeys(t *testing.T) {
	r, err := readRootFile(t, rootSite+`assets = "public"
favicon = "/favicon.svg"
logo = { light = "logo.svg", future = 1 }
future = "a key of a newer Docyard"

[search]
backend = "future"

[newtable]
x = 1

[legal.cookies]
policy = true
contact = "a@b"
future = true
`+rootFamily, nil)
	if err != nil {
		t.Fatalf("ReadRoot: %v", err)
	}
	if r.Title != "P8N" || r.URL != "https://tue-p8n.github.io" || r.Assets != "public" || r.Favicon != "/favicon.svg" {
		t.Errorf("site keys: %+v", r)
	}
	if r.Cookies == nil || !r.Cookies.Policy || r.Cookies.Contact != "a@b" {
		t.Errorf("Cookies = %+v", r.Cookies)
	}
	if len(r.Family.Sites) != 2 || r.Family.Bar == nil || r.Family.Bar.Mark != "P8N" {
		t.Errorf("Family = %+v", r.Family)
	}
	if r.Lock != nil {
		t.Errorf("Lock = %+v; want nil without docyard.lock", r.Lock)
	}
	if r.Sitemap != nil || r.MarkdownPages != nil || r.LLMs != nil || r.PageActions != nil {
		t.Errorf("the switches the file leaves out are set: %+v", r)
	}
}

func TestReadRootDefaults(t *testing.T) {
	r, err := readRootFile(t, "[site]\nurl = \"https://tue-p8n.github.io\"\n"+rootFamily, nil)
	if err != nil {
		t.Fatalf("ReadRoot: %v", err)
	}
	if r.Title != config.DefaultTitle {
		t.Errorf("Title = %q; want %q", r.Title, config.DefaultTitle)
	}
	if r.Cookies != nil {
		t.Errorf("Cookies = %+v; want nil without [legal.cookies]", r.Cookies)
	}
}

func TestReadRootFindsEitherFileName(t *testing.T) {
	top := tree(t, map[string]string{".docyard.toml": rootSite + rootFamily})
	r, err := family.ReadRoot(top, "")
	if err != nil {
		t.Fatalf("ReadRoot: %v", err)
	}
	if r.File != filepath.Join(top, ".docyard.toml") || r.Dir != top {
		t.Errorf("File %q, Dir %q", r.File, r.Dir)
	}

	_, err = family.ReadRoot(tree(t, map[string]string{"README.md": "x"}), "")
	wantError(t, err, "no docyard.toml in")

	both := tree(t, map[string]string{"docyard.toml": rootSite + rootFamily, ".docyard.toml": rootSite + rootFamily})
	_, err = family.ReadRoot(both, "")
	wantError(t, err, "keep one")
}

func TestReadRootReadsTheLock(t *testing.T) {
	r := root(t, "", "", map[string]string{
		"docyard.lock": `{"docyard": "1.1.0", "lockVersion": 1, "sources": {}}` + "\n",
	})
	if r.Lock == nil || r.Lock.Docyard != "1.1.0" {
		t.Errorf("Lock = %+v; want Docyard 1.1.0", r.Lock)
	}

	_, err := readRootFile(t, rootSite+rootFamily, map[string]string{"docyard.lock": "{"})
	wantError(t, err, "docyard.lock")
}

func TestReadRootIsStrictAboutFamily(t *testing.T) {
	body := strings.Replace(rootSite+rootFamily, "mark = \"P8N\"", "mark = \"P8N\"\ncolour = \"red\"", 1)
	_, err := readRootFile(t, body, nil)
	wantError(t, err, "docyard.toml: unknown keys: family.bar.colour")

	body = strings.Replace(rootSite+rootFamily, "icon = \"i-lucide-box\"", "icon = \"i-lucide-box\"\nfuture = 1", 1)
	_, err = readRootFile(t, body, nil)
	wantError(t, err, "unknown keys: family.sites.future")
}

func TestReadRootValidatesTheFamily(t *testing.T) {
	body := strings.Replace(rootSite+rootFamily, "https://tue-p8n.github.io/ptwm", "https://khws.io/ptwm", 1)
	_, err := readRootFile(t, body, nil)
	wantError(t, err, "family.sites[1].url: \"https://khws.io/ptwm\" is not on the origin of site.url")
}

// A member refuses a root whose bar its browser would refuse in sites.json,
// so no member builds from a root that every member's refresh rejects.
func TestReadRootValidatesTheBar(t *testing.T) {
	for _, tt := range []struct{ links, want string }{
		{`[{ label = "About", to = "/about/" }]`, `family.bar.links[0].to: "/about/" is not an absolute http or https address`},
		{`[{ label = "DeformOps", to = "https://tue-p8n.github.io/deformops/" }]`, `family.bar.links[0].to: "https://tue-p8n.github.io/deformops/" is the address of family.sites[0]`},
	} {
		body := strings.Replace(rootSite+rootFamily, "sites = true\n", "sites = true\nlinks = "+tt.links+"\n", 1)
		_, err := readRootFile(t, body, nil)
		wantError(t, err, tt.want)
	}
}

// A pinned root's site.url reaches every member (the root's menu entry), so
// ReadRoot holds it to the rules the root's own build applies.
func TestReadRootValidatesItsSiteURL(t *testing.T) {
	for name, address := range map[string]string{
		"an encoded slash":       "https://tue-p8n.github.io/a%2Fb/",
		"a query":                "https://tue-p8n.github.io/?q=1",
		"a fragment":             "https://tue-p8n.github.io/#top",
		"an encoded backslash":   "https://tue-p8n.github.io/a%5Cb/",
		"an encoded dot segment": "https://tue-p8n.github.io/%2e%2e/b/",
	} {
		body := strings.Replace(rootSite+rootFamily, "url = \"https://tue-p8n.github.io\"", "url = \""+address+"\"", 1)
		_, err := readRootFile(t, body, nil)
		if err == nil {
			t.Errorf("a root with site.url %q (%s) is accepted", address, name)
			continue
		}
		wantError(t, err, "site.url: \""+address+"\"")
	}
}

func TestReadRootRefusesANestedFamily(t *testing.T) {
	_, err := readRootFile(t, rootSite+"[family]\nroot = \"git+https://github.com/o/other\"\n", nil)
	wantError(t, err, "docyard.toml: the root names a root of its own (family.root); families do not nest")
}

func TestReadRootNeedsSites(t *testing.T) {
	_, err := readRootFile(t, rootSite+"[family.bar]\nmark = \"P8N\"\n", nil)
	wantError(t, err, "docyard.toml: the root lists no [[family.sites]]")

	_, err = readRootFile(t, rootSite, nil)
	wantError(t, err, "docyard.toml: the root lists no [[family.sites]]")
}

func TestReadRootRefusesAGitDesign(t *testing.T) {
	_, err := readRootFile(t, rootSite+"design = \"git+https://github.com/o/brand@v1#DESIGN.md\"\n"+rootFamily, nil)
	wantError(t, err, "site.design: a family root keeps its design in its own repository")
}

func TestReadRootKeepsTheDesignInside(t *testing.T) {
	// The root's docyard.toml in site/, its design beside that directory:
	// inside the repository.
	top := tree(t, map[string]string{
		"site/docyard.toml": rootSite + "design = \"../brand/DESIGN.md\"\n" + rootFamily,
		"brand/DESIGN.md":   "---\nname: P8N\n---\n",
	})
	r, err := family.ReadRoot(top, "site")
	if err != nil {
		t.Fatalf("ReadRoot of #site with ../brand/DESIGN.md: %v", err)
	}
	if r.Dir != filepath.Join(top, "site") {
		t.Errorf("Dir = %q", r.Dir)
	}
	p := member(t, "", "", nil)
	inherit(t, p, r)
	if want := filepath.Join(top, "brand", "DESIGN.md"); p.Config.Site.Design != want {
		t.Errorf("Site.Design = %q; want %q", p.Config.Site.Design, want)
	}

	for _, c := range []struct {
		name, sub, design string
		files             map[string]string
		want              string
	}{
		{"above the top", "", "../x.md", nil, "site.design: \"../x.md\" leaves the root's repository"},
		{"above the top from a subdirectory", "site", "../../x.md", nil, "site.design: \"../../x.md\" leaves the root's repository"},
		{"an absolute path", "", "/etc/DESIGN.md", nil, "site.design: \"/etc/DESIGN.md\" leaves the root's repository"},
		{"a file the tree lacks", "", "brand/DESIGN.md", nil, "site.design: \"brand/DESIGN.md\" is not a file in the root's repository"},
		{"a directory", "", "brand", map[string]string{"brand/DESIGN.md": "x"}, "site.design: \"brand\" is not a file in the root's repository"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := "."
			if c.sub != "" {
				dir = c.sub
			}
			files := map[string]string{dir + "/docyard.toml": rootSite + "design = \"" + c.design + "\"\n" + rootFamily}
			for name, body := range c.files {
				files[name] = body
			}
			_, err := family.ReadRoot(tree(t, files), c.sub)
			wantError(t, err, c.want)
		})
	}
}

func TestReadRootKeepsLinkedFilesInside(t *testing.T) {
	outside := tree(t, map[string]string{"DESIGN.md": "---\nname: x\n---\n", "favicon.svg": "<svg/>"})
	for _, c := range []struct {
		name, site, link, target, want string
	}{
		{"design", "design = \"brand/DESIGN.md\"\n", "brand/DESIGN.md", "DESIGN.md", "site.design: \"brand/DESIGN.md\" leaves the root's repository"},
		{"the root's own DESIGN.md", "", "DESIGN.md", "DESIGN.md", "DESIGN.md leaves the root's repository"},
		{"favicon", "assets = \"public\"\nfavicon = \"/favicon.svg\"\n", "public/favicon.svg", "favicon.svg", "site.favicon: \"/favicon.svg\" leaves the root's repository"},
		{"assets", "assets = \"public\"\nfavicon = \"/favicon.svg\"\n", "public", "", "site.favicon: \"/favicon.svg\" leaves the root's repository"},
	} {
		t.Run(c.name, func(t *testing.T) {
			top := tree(t, map[string]string{"docyard.toml": rootSite + c.site + rootFamily})
			link := filepath.Join(top, filepath.FromSlash(c.link))
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(outside, c.target), link); err != nil {
				t.Skipf("cannot make a symbolic link: %v", err)
			}
			_, err := family.ReadRoot(top, "")
			wantError(t, err, c.want)
		})
	}
}

func TestReadRootKeepsTheFaviconInside(t *testing.T) {
	_, err := readRootFile(t, rootSite+"assets = \"public\"\nfavicon = \"/../../x.svg\"\n"+rootFamily, nil)
	wantError(t, err, "site.favicon: \"/../../x.svg\" leaves the root's repository")

	_, err = readRootFile(t, rootSite+"assets = \"../public\"\nfavicon = \"/favicon.svg\"\n"+rootFamily, nil)
	wantError(t, err, "site.favicon: \"/favicon.svg\" leaves the root's repository")
}

func TestReadRootKeepsItsDirectoryInside(t *testing.T) {
	top := tree(t, map[string]string{"docyard.toml": rootSite + rootFamily})
	_, err := family.ReadRoot(filepath.Join(top, "a"), "../..")
	wantError(t, err, "#../..: the root's directory leaves its repository")
}

func TestInheritAcceptsEitherSlash(t *testing.T) {
	r := root(t, "", "", nil)
	// The root writes the first member with a slash and the second without.
	for _, url := range []string{"https://tue-p8n.github.io/deformops", "https://tue-p8n.github.io/ptwm/", "HTTPS://tue-p8n.github.io:443/ptwm"} {
		p := memberAt(t, url, "", "", nil)
		if _, err := family.Inherit(p, r); err != nil {
			t.Errorf("member at %s: %v", url, err)
		}
	}
}

func TestInheritRefusesAStranger(t *testing.T) {
	r := root(t, "design = \"pontoon\"\n", "", nil)
	p := memberAt(t, "https://tue-p8n.github.io/other", "", "", nil)
	_, err := family.Inherit(p, r)
	wantError(t, err, "site.url: https://tue-p8n.github.io/other is not among the [[family.sites]] of "+rootSrc+
		"; add it to the root's docyard.toml, push it, and run docyard update family")
	if p.Config.Site.Design != "" || p.Family != nil {
		t.Errorf("a refused member changed: design %q, family %+v", p.Config.Site.Design, p.Family)
	}
}

func TestInheritTakesTheDesign(t *testing.T) {
	r := root(t, "design = \"brand/DESIGN.md\"\n", "", map[string]string{"brand/DESIGN.md": "---\nname: P8N\n---\n"})
	p := member(t, "", "", nil)
	keys := inherit(t, p, r)
	if want := filepath.Join(r.Dir, "brand", "DESIGN.md"); p.Config.Site.Design != want {
		t.Errorf("Site.Design = %q; want %q", p.Config.Site.Design, want)
	}
	if !slices.Contains(keys, "site.design") {
		t.Errorf("keys %v lack site.design", keys)
	}
}

func TestInheritTakesTheRootsDesignAsWritten(t *testing.T) {
	for _, c := range []struct {
		name, site string
		files      map[string]string
		want       func(r *family.Root) string
	}{
		{"a preset", "design = \"pontoon\"\n", nil, func(*family.Root) string { return "pontoon" }},
		{"none", "design = \"none\"\n", nil, func(*family.Root) string { return "none" }},
		{"the root's DESIGN.md", "", map[string]string{"DESIGN.md": "---\nname: P8N\n---\n"},
			func(r *family.Root) string { return filepath.Join(r.Dir, "DESIGN.md") }},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := root(t, c.site, "", c.files)
			p := member(t, "", "", nil)
			keys := inherit(t, p, r)
			if want := c.want(r); p.Config.Site.Design != want {
				t.Errorf("Site.Design = %q; want %q", p.Config.Site.Design, want)
			}
			if !slices.Contains(keys, "site.design") {
				t.Errorf("keys %v lack site.design", keys)
			}
		})
	}

	// A root with neither a design nor a DESIGN.md uses the default preset,
	// which the member's empty design already means.
	p := member(t, "", "", nil)
	keys := inherit(t, p, root(t, "", "", nil))
	if p.Config.Site.Design != "" || slices.Contains(keys, "site.design") {
		t.Errorf("Site.Design = %q, keys %v; want \"\" and no site.design", p.Config.Site.Design, keys)
	}
}

func TestOwnDesignWins(t *testing.T) {
	r := root(t, "design = \"brand/DESIGN.md\"\n", "", map[string]string{"brand/DESIGN.md": "---\nname: P8N\n---\n"})

	p := member(t, "design = \"pontoon\"\n", "", nil)
	if keys := inherit(t, p, r); p.Config.Site.Design != "pontoon" || slices.Contains(keys, "site.design") {
		t.Errorf("own preset: Site.Design = %q, keys %v", p.Config.Site.Design, keys)
	}

	p = member(t, "", "", map[string]string{"DESIGN.md": "---\nname: DeformOps\n---\n"})
	if keys := inherit(t, p, r); p.Config.Site.Design != "" || slices.Contains(keys, "site.design") {
		t.Errorf("own DESIGN.md: Site.Design = %q, keys %v", p.Config.Site.Design, keys)
	}

	// The member's file sets the key, though to the value that means "the
	// default": its choice still wins.
	p = member(t, "design = \"\"\n", "", nil)
	if keys := inherit(t, p, r); p.Config.Site.Design != "" || slices.Contains(keys, "site.design") {
		t.Errorf("own empty design: Site.Design = %q, keys %v", p.Config.Site.Design, keys)
	}
}

func TestInheritTakesTheFavicon(t *testing.T) {
	r := root(t, "assets = \"public\"\nfavicon = \"/favicon.svg\"\n", "", map[string]string{"public/favicon.svg": "<svg/>"})
	p := member(t, "", "", nil)
	keys := inherit(t, p, r)
	if p.Config.Site.Favicon != "/favicon.svg" || !slices.Contains(keys, "site.favicon") {
		t.Errorf("Site.Favicon = %q, keys %v", p.Config.Site.Favicon, keys)
	}
	want := config.InheritedFile{Public: "/favicon.svg", Source: filepath.Join(r.Dir, "public", "favicon.svg")}
	if f := p.Family.Favicon; f == nil || *f != want {
		t.Errorf("Family.Favicon = %+v; want %+v", f, want)
	}

	p = member(t, "favicon = \"/own.svg\"\n", "", nil)
	keys = inherit(t, p, r)
	if p.Config.Site.Favicon != "/own.svg" || p.Family.Favicon != nil || slices.Contains(keys, "site.favicon") {
		t.Errorf("own favicon: Site.Favicon = %q, Family.Favicon = %+v, keys %v", p.Config.Site.Favicon, p.Family.Favicon, keys)
	}
}

func TestInheritTakesTheFaviconPathWithoutAFile(t *testing.T) {
	// The root names a favicon its assets lack, or an address elsewhere:
	// the member takes the setting and copies no file.
	for _, site := range []string{
		"assets = \"public\"\nfavicon = \"/favicon.svg\"\n",
		"favicon = \"/favicon.svg\"\n",
		"assets = \"public\"\nfavicon = \"https://cdn.example/favicon.svg\"\n",
	} {
		r := root(t, site, "", nil)
		p := member(t, "", "", nil)
		keys := inherit(t, p, r)
		if p.Config.Site.Favicon != r.Favicon || p.Family.Favicon != nil || !slices.Contains(keys, "site.favicon") {
			t.Errorf("%s: Site.Favicon = %q, Family.Favicon = %+v, keys %v", site, p.Config.Site.Favicon, p.Family.Favicon, keys)
		}
	}
}

func TestInheritTakesTheCookiePolicy(t *testing.T) {
	r := root(t, "", "\n[legal.cookies]\npolicy = true\ncontact = \"a@b\"\n", nil)
	p := member(t, "", "", nil)
	keys := inherit(t, p, r)
	if c := p.Config.Legal.Cookies; !c.Policy || c.Contact != "a@b" || !slices.Contains(keys, "legal.cookies") {
		t.Errorf("Legal.Cookies = %+v, keys %v", c, keys)
	}

	p = member(t, "", "\n[legal.cookies]\npolicy = false\n", nil)
	keys = inherit(t, p, r)
	if c := p.Config.Legal.Cookies; c.Policy || c.Contact != "" || slices.Contains(keys, "legal.cookies") {
		t.Errorf("own policy: Legal.Cookies = %+v, keys %v", c, keys)
	}

	p = member(t, "", "", nil)
	keys = inherit(t, p, root(t, "", "", nil))
	if c := p.Config.Legal.Cookies; c.Policy || slices.Contains(keys, "legal.cookies") {
		t.Errorf("root without a policy: Legal.Cookies = %+v, keys %v", c, keys)
	}
}

func TestInheritTakesTheSiteSwitches(t *testing.T) {
	for _, s := range []struct {
		key   string // the key below [site]
		value func(config.Site) *bool
		wants func(config.Site) bool
	}{
		{"markdown_pages", func(s config.Site) *bool { return s.MarkdownPages }, config.Site.WantsMarkdownPages},
		{"llms", func(s config.Site) *bool { return s.LLMs }, config.Site.WantsLLMs},
		{"page_actions", func(s config.Site) *bool { return s.PageActions }, config.Site.ShowsPageActions},
		{"sitemap", func(s config.Site) *bool { return s.Sitemap }, config.Site.WantsSitemap},
	} {
		key := "site." + s.key
		t.Run(s.key, func(t *testing.T) {
			// The root turns the switch off and the member leaves it out:
			// the member's is off too.
			r := root(t, s.key+" = false\n", "", nil)
			p := member(t, "", "", nil)
			keys := inherit(t, p, r)
			if v := s.value(p.Config.Site); v == nil || *v || s.wants(p.Config.Site) || !slices.Contains(keys, key) {
				t.Errorf("inherited: %s = %v, keys %v; want false and %s among the keys", key, v, keys, key)
			}
			// The member's copy is its own.
			*s.value(p.Config.Site) = true
			if *s.value(config.Site{
				Sitemap: r.Sitemap, MarkdownPages: r.MarkdownPages, LLMs: r.LLMs, PageActions: r.PageActions,
			}) {
				t.Errorf("setting the member's %s changed the root's", key)
			}

			// The member turns it on itself: its own value wins.
			p = member(t, s.key+" = true\n", "", nil)
			keys = inherit(t, p, r)
			if v := s.value(p.Config.Site); v == nil || !*v || slices.Contains(keys, key) {
				t.Errorf("member's own: %s = %v, keys %v; want true and %s not among the keys", key, v, keys, key)
			}

			// Neither file sets it: the default holds.
			p = member(t, "", "", nil)
			keys = inherit(t, p, root(t, "", "", nil))
			if v := s.value(p.Config.Site); v != nil || !s.wants(p.Config.Site) || slices.Contains(keys, key) {
				t.Errorf("neither: %s = %v, keys %v; want unset, on, and %s not among the keys", key, v, keys, key)
			}
		})
	}
}

func TestInheritLeavesIdentityAlone(t *testing.T) {
	r := root(t, `description = "The P8N projects."
repo = "https://github.com/tue-p8n/tue-p8n.github.io"
css = ["root.css"]
navigation = "tabs"

[site.logo]
light = "logo.svg"
text = false
`, `
[[footer.columns]]
title = "P8N"
links = [{ label = "Home", to = "/" }]

[search]
backend = "algolia"

[legal.license]
page = false
`, nil)
	p := member(t, "", "", nil)
	before := *p.Config
	keys := inherit(t, p, r)
	c := p.Config
	if c.Site.Title != "DeformOps" || c.Site.Description != before.Site.Description || c.Site.Repo != "" ||
		len(c.Site.CSS) != 0 || c.Site.Navigation != "" || c.Site.Logo.HasImage() || !c.Site.Logo.ShowsText() {
		t.Errorf("site changed: %+v", c.Site)
	}
	if c.Site.URL != "https://tue-p8n.github.io/deformops" {
		t.Errorf("Site.URL = %q", c.Site.URL)
	}
	if len(c.Footer.Columns) != 0 || c.Search.Backend != "content" || !c.Legal.License.Page {
		t.Errorf("footer %+v, search %+v, license %+v", c.Footer, c.Search, c.Legal.License)
	}
	if len(keys) != 0 {
		t.Errorf("keys = %v; want none from a root that sets no inherited key", keys)
	}
}

func TestInheritRefusesAProjectWithoutARoot(t *testing.T) {
	dir := tree(t, map[string]string{"docyard.toml": "[site]\nurl = \"https://tue-p8n.github.io/deformops\"\n"})
	p, err := config.Resolve(config.Source{Root: dir, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	_, err = family.Inherit(p, root(t, "", "", nil))
	wantError(t, err, "family.root")
}

func TestMemberView(t *testing.T) {
	r := root(t, "", "", nil)
	p := member(t, "", "", nil)
	inherit(t, p, r)
	v := p.Family
	if v == nil {
		t.Fatal("Family is nil")
	}
	if v.RootTitle != "P8N" || v.RootURL != "https://tue-p8n.github.io" || !v.Member {
		t.Errorf("root %q %q, member %v", v.RootTitle, v.RootURL, v.Member)
	}
	if v.Bar == nil || v.Bar.Mark != "P8N" || v.Bar.Label != "documentation" || !v.Bar.Sites || !v.BarInherited {
		t.Errorf("bar %+v, inherited %v", v.Bar, v.BarInherited)
	}
	if !v.Switcher || !v.MenuInherited {
		t.Errorf("switcher %v, inherited %v", v.Switcher, v.MenuInherited)
	}
	if len(v.Sites) != 2 || v.Sites[0].Label != "DeformOps" || v.Sites[0].Description != "Deformable operations." ||
		v.Sites[0].Icon != "i-lucide-box" || v.Sites[1].URL != "https://tue-p8n.github.io/ptwm" {
		t.Errorf("sites %+v", v.Sites)
	}
	if r.Family.Sites[1].URL != "https://tue-p8n.github.io/ptwm" {
		t.Errorf("the view changed the root's sites: %+v", r.Family.Sites)
	}
}

func TestMemberOfARootWithoutAMenu(t *testing.T) {
	body := strings.Replace(rootSite+rootFamily, "switcher = true\n", "", 1)
	r, err := readRootFile(t, body, nil)
	if err != nil {
		t.Fatal(err)
	}
	p := member(t, "", "", nil)
	inherit(t, p, r)
	if p.Family.Switcher || p.Family.MenuInherited {
		t.Errorf("switcher %v, inherited %v; want neither", p.Family.Switcher, p.Family.MenuInherited)
	}
}

func TestMemberReplacesTheBarAndTurnsTheMenuOff(t *testing.T) {
	r := root(t, "", "", nil)
	p := member(t, "", "switcher = false\n\n[family.bar]\nmark = \"DO\"\n", nil)
	inherit(t, p, r)
	v := p.Family
	if v.Bar == nil || v.Bar.Mark != "DO" || v.BarInherited {
		t.Errorf("bar %+v, inherited %v", v.Bar, v.BarInherited)
	}
	if v.Switcher || v.MenuInherited {
		t.Errorf("switcher %v, inherited %v", v.Switcher, v.MenuInherited)
	}
	if len(v.Sites) != 2 {
		t.Errorf("sites %+v; the member still lists the family", v.Sites)
	}

	body := strings.Replace(rootSite+rootFamily, "[family.bar]\nmark = \"P8N\"\nlabel = \"documentation\"\nsites = true\n", "", 1)
	r, err := readRootFile(t, body, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Family.Bar != nil {
		t.Fatalf("the root has a bar: %+v", r.Family.Bar)
	}
	p = member(t, "", "[family.bar]\nmark = \"DO\"\n", nil)
	_, err = family.Inherit(p, r)
	wantError(t, err, "family.bar: "+rootSrc+" has no bar to replace")
}

func TestOwnView(t *testing.T) {
	dir := tree(t, map[string]string{
		"docyard.toml": `[site]
title = "All projects"
url = "https://docs.khws.io"

[family]
switcher = true

[family.bar]
mark = "KHWS.IO"
links = [{ label = "Profile", to = "https://khws.io/" }]

[[family.sites]]
label = "Laco"
url = "https://docs.khws.io/laco"

[[family.sites]]
label = "Evaluators"
url = "https://docs.khws.io/evaluators/"
`,
	})
	p, err := config.Resolve(config.Source{Root: dir, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	v := family.Own(p.Config)
	if v == nil {
		t.Fatal("Own = nil")
	}
	if v.RootURL != "https://docs.khws.io" || v.RootTitle != "All projects" || v.Member || !v.Switcher {
		t.Errorf("view %+v", v)
	}
	if v.Bar == nil || v.Bar.Mark != "KHWS.IO" || v.BarInherited || v.MenuInherited || v.Favicon != nil {
		t.Errorf("bar %+v, inherited %v %v, favicon %+v", v.Bar, v.BarInherited, v.MenuInherited, v.Favicon)
	}
	if len(v.Sites) != 2 || v.Sites[0].Label != "Laco" || v.Sites[0].URL != "https://docs.khws.io/laco" || v.Sites[1].URL != "https://docs.khws.io/evaluators/" {
		t.Errorf("sites %+v", v.Sites)
	}
}

func TestOwnIsNilForAMemberOrWithoutAFamily(t *testing.T) {
	if v := family.Own(member(t, "", "", nil).Config); v != nil {
		t.Errorf("member: Own = %+v", v)
	}
	dir := tree(t, map[string]string{"docyard.toml": "[site]\ntitle = \"A\"\n"})
	p, err := config.Resolve(config.Source{Root: dir, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if v := family.Own(p.Config); v != nil {
		t.Errorf("no family: Own = %+v", v)
	}
}

func TestReadRootKeepsTheExtraCSSInside(t *testing.T) {
	outside := tree(t, map[string]string{"extra.css": "body { background: url(secret) }"})
	for _, c := range []struct {
		name, site, dir, want string
	}{
		{"beside a design path", "design = \"brand/DESIGN.md\"\n", "brand", "site.design: \"brand/DESIGN.md\": extra.css leaves the root's repository"},
		{"beside the root's own DESIGN.md", "", "", "DESIGN.md: extra.css leaves the root's repository"},
	} {
		t.Run(c.name, func(t *testing.T) {
			design := filepath.ToSlash(filepath.Join(c.dir, "DESIGN.md"))
			top := tree(t, map[string]string{
				"docyard.toml": rootSite + c.site + rootFamily,
				design:         "---\nname: P8N\n---\n",
			})
			link := filepath.Join(top, c.dir, "extra.css")
			if err := os.Symlink(filepath.Join(outside, "extra.css"), link); err != nil {
				t.Skipf("cannot make a symbolic link: %v", err)
			}
			_, err := family.ReadRoot(top, "")
			wantError(t, err, c.want)

			// The same file inside the tree is fine.
			if err := os.Remove(link); err != nil {
				t.Fatal(err)
			}
			write(t, link, "body { color: red }")
			if _, err := family.ReadRoot(top, ""); err != nil {
				t.Errorf("an extra.css inside the tree: %v", err)
			}
		})
	}
}

func TestReadRootFollowsALinkedDirectory(t *testing.T) {
	outside := tree(t, map[string]string{"docyard.toml": rootSite + rootFamily})
	top := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(top, "site")); err != nil {
		t.Skipf("cannot make a symbolic link: %v", err)
	}
	_, err := family.ReadRoot(top, "site")
	wantError(t, err, "#site: the root's directory leaves its repository")
}

func TestReadRootRefusesADesignDirectory(t *testing.T) {
	_, err := readRootFile(t, rootSite+rootFamily, map[string]string{"DESIGN.md/x": "x"})
	wantError(t, err, "DESIGN.md is not a file in the root's repository")
}

func TestReadRootRefusesAFaviconThatClimbs(t *testing.T) {
	// The file lies inside the tree, but its public path would leave the
	// member's public directory.
	_, err := readRootFile(t, rootSite+"assets = \"public/icons\"\nfavicon = \"/../favicon.svg\"\n"+rootFamily,
		map[string]string{"public/favicon.svg": "<svg/>"})
	wantError(t, err, "site.favicon: \"/../favicon.svg\" has a \"..\" segment")
}

func TestReadRootChecksTheCookiePolicy(t *testing.T) {
	_, err := readRootFile(t, rootSite+rootFamily+"\n[legal.cookies]\npolicy = true\n", nil)
	wantError(t, err, "legal.cookies.contact: required with policy = true")
}

// A member's own [family.bar] replaces the mark, the label, and the links;
// sites is the root's key, so the bar lists the members when the root's does.
func TestMemberBarListsTheMembersWhenTheRootsDoes(t *testing.T) {
	r := root(t, "", "", nil)
	if !r.Family.Bar.Sites {
		t.Fatal("the root's bar does not list its members")
	}
	p := member(t, "", "[family.bar]\nmark = \"DO\"\nlinks = [{ label = \"Code\", to = \"https://github.com/tue-p8n/deformops\" }]\n", nil)
	inherit(t, p, r)
	if b := p.Family.Bar; b == nil || b.Mark != "DO" || !b.Sites || p.Family.BarInherited {
		t.Errorf("bar %+v, inherited %v; want the member's, listing the members", b, p.Family.BarInherited)
	}
	if r.Family.Bar.Mark != "P8N" {
		t.Errorf("the root's bar changed: %+v", r.Family.Bar)
	}

	// A link to a member the bar lists would show that member twice.
	p = member(t, "", "[family.bar]\nlinks = [{ label = \"DeformOps\", to = \"https://tue-p8n.github.io/deformops/\" }]\n", nil)
	_, err := family.Inherit(p, r)
	wantError(t, err, "family.bar.links[0].to: \"https://tue-p8n.github.io/deformops/\" is the address of a member that the bar of "+rootSrc+
		" lists (sites = true); remove the link")
}

func TestInheritedBarIsACopy(t *testing.T) {
	body := strings.Replace(rootSite+rootFamily, "sites = true\n", "sites = true\nlinks = [{ label = \"Home\", to = \"https://p8n.example/\" }]\n", 1)
	r, err := readRootFile(t, body, nil)
	if err != nil {
		t.Fatal(err)
	}
	p := member(t, "", "", nil)
	inherit(t, p, r)
	p.Family.Bar.Links[0].Label = "Changed"
	if got := r.Family.Bar.Links[0].Label; got != "Home" {
		t.Errorf("changing the member's bar changed the root's link to %q", got)
	}
}

// A docyard.toml or docyard.lock linked to a file outside the tree would
// read another repository's configuration or version.
func TestReadRootKeepsItsFilesInside(t *testing.T) {
	outside := tree(t, map[string]string{
		"docyard.toml": rootSite + rootFamily,
		"docyard.lock": "{\n  \"docyard\": \"9.9.9\",\n  \"lockVersion\": 1,\n  \"sources\": {}\n}\n",
	})
	for _, c := range []struct {
		name, want string
		files      map[string]string
	}{
		{"docyard.toml", "site/docyard.toml leaves the root's repository", nil},
		{"docyard.lock", "site/docyard.lock leaves the root's repository", map[string]string{"site/docyard.toml": rootSite + rootFamily}},
	} {
		t.Run(c.name, func(t *testing.T) {
			top := tree(t, c.files)
			link := filepath.Join(top, "site", c.name)
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(outside, c.name), link); err != nil {
				t.Skipf("cannot make a symbolic link: %v", err)
			}
			_, err := family.ReadRoot(top, "site")
			wantError(t, err, c.want)
		})
	}
}

// The theme reads the extra.css in the directory of the design's path as
// the member passes it, not beside the file a link points to, so that is
// the extra.css that must stay inside.
func TestReadRootChecksTheExtraCSSTheThemeReads(t *testing.T) {
	outside := tree(t, map[string]string{"extra.css": "body { background: url(secret) }"})
	for _, c := range []struct {
		name, link, want string
	}{
		{"beside the link", "brand/extra.css", "site.design: \"brand/DESIGN.md\": extra.css leaves the root's repository"},
		{"beside the linked file", "other/extra.css", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			top := tree(t, map[string]string{
				"docyard.toml":    rootSite + "design = \"brand/DESIGN.md\"\n" + rootFamily,
				"other/DESIGN.md": "---\nname: P8N\n---\n",
			})
			if err := os.MkdirAll(filepath.Join(top, "brand"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join("..", "other", "DESIGN.md"), filepath.Join(top, "brand", "DESIGN.md")); err != nil {
				t.Skipf("cannot make a symbolic link: %v", err)
			}
			if err := os.Symlink(filepath.Join(outside, "extra.css"), filepath.Join(top, filepath.FromSlash(c.link))); err != nil {
				t.Fatal(err)
			}
			_, err := family.ReadRoot(top, "")
			if c.want == "" {
				if err != nil {
					t.Fatalf("the theme never reads %s: %v", c.link, err)
				}
				return
			}
			wantError(t, err, c.want)
		})
	}
}

// An error names the file within the root's repository, and no path on
// this machine, since the tree is in a cache.
func TestReadRootErrorsNameTheFileWithinTheRoot(t *testing.T) {
	for _, sub := range []string{"", "site"} {
		name := "docyard.toml"
		if sub != "" {
			name = sub + "/docyard.toml"
		}
		t.Run("#"+sub, func(t *testing.T) {
			body := strings.Replace(rootSite+rootFamily, "mark = \"P8N\"", "mark = \"P8N\"\ncolour = \"red\"", 1)
			top := tree(t, map[string]string{name: body})
			_, err := family.ReadRoot(top, sub)
			wantError(t, err, name+": unknown keys: family.bar.colour")
			if strings.Contains(err.Error(), top) {
				t.Errorf("error %q names the tree %s", err, top)
			}

			top = tree(t, map[string]string{"README.md": "x"})
			_, err = family.ReadRoot(top, "")
			wantError(t, err, "no docyard.toml in the root's directory")
			if strings.Contains(err.Error(), top) {
				t.Errorf("error %q names the tree %s", err, top)
			}
		})
	}

	both := tree(t, map[string]string{"docyard.toml": rootSite + rootFamily, ".docyard.toml": rootSite + rootFamily})
	_, err := family.ReadRoot(both, "")
	wantError(t, err, "the root's directory has both docyard.toml and .docyard.toml; keep one")
}

// The root's lock is named, with the fix that fits, and not placed in a
// path of the cache: a newer format needs a newer Docyard, and so may a
// field this one does not know.
func TestReadLockErrorsNameTheFixAndNoPath(t *testing.T) {
	for _, c := range []struct{ name, body, want string }{
		{"newer format", `{"lockVersion": 2, "sources": {}}`,
			"docyard.lock: lockVersion 2 is not supported; this Docyard reads 1; upgrade Docyard to read it"},
		{"unknown field", `{"lockVersion": 1, "sources": {}, "future": 1}`,
			`docyard.lock: json: unknown field "future"; upgrade Docyard to read it, or repair the file in the root and push it`},
	} {
		t.Run(c.name, func(t *testing.T) {
			top := tree(t, map[string]string{"docyard.lock": c.body})
			_, err := family.ReadLock(top, "")
			if err == nil || err.Error() != c.want {
				t.Errorf("error %v, want %q", err, c.want)
			}
		})
	}
}
