package site

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
)

// familyFiles are the files the family root p writes at the top of the site,
// so site.assets may not hold them: sites.json, and with a sitemap the
// family's index and the root's own pages, which the index names.
func familyFiles(p *config.Project) []string {
	if PublishesSitemapIndex(p) {
		return []string{"sites.json", "sitemap.xml", "sitemap_pages.xml"}
	}
	return []string{"sites.json"}
}

// faviconAddress is the favicon a member takes from its root, as a path
// below the site's public files, or "" without one.
func faviconAddress(f *config.FamilyView) string {
	if f == nil || f.Favicon == nil {
		return ""
	}
	address := path.Clean(strings.TrimLeft(f.Favicon.Public, "/"))
	// The copy stays in public/, whatever the view holds.
	if address == "." || !filepath.IsLocal(filepath.FromSlash(address)) {
		return ""
	}
	return address
}

// IsFamilyFavicon reports whether rel, a slash path below site.assets, is
// the address of the favicon the project takes from its family.
func IsFamilyFavicon(f *config.FamilyView, rel string) bool {
	address := faviconAddress(f)
	return address != "" && rel == address
}

// FamilyFileError is the error for a file of p's site.assets that the family
// owns the address of, or nil. rel is the file's slash path below
// site.assets, file where it is, assets the setting's value, and isDir
// whether it is a folder.
//
// A member serves its root's favicon at the root's address, so a file
// there must have the same contents. A root may not have the files it writes
// itself (familyFiles).
func FamilyFileError(p *config.Project, assets, rel, file string, isDir bool) error {
	f := p.Family
	if f == nil {
		return nil
	}
	if rel == faviconAddress(f) {
		same := false
		if !isDir {
			var err error
			if same, err = sameContents(f.Favicon.Source, file); err != nil {
				return fmt.Errorf("site.favicon: %w", err)
			}
		}
		if !same {
			return fmt.Errorf("site.favicon: the family's favicon %s and site.assets/%s differ; "+
				"set site.favicon to use your own, or remove the file", f.Favicon.Public, rel)
		}
	}
	if !f.Member {
		for _, name := range familyFiles(p) {
			if rel == name {
				return fmt.Errorf("site.assets: %s is written by the family root; remove it", path.Join(filepath.ToSlash(assets), rel))
			}
		}
	}
	return nil
}

// CheckFamilyFavicon fails when the project has a file at the address of the
// favicon it takes from its family, and the contents differ from the
// favicon's, or when the favicon's name holds a "%" (see NameError).
func CheckFamilyFavicon(p *config.Project) error {
	address := faviconAddress(p.Family)
	if address == "" {
		return nil
	}
	if err := NameError("site.favicon", p.Family.Favicon.Public, false); err != nil {
		return err
	}
	assets := p.Config.Site.Assets
	if assets == "" {
		return nil
	}
	file := filepath.Join(p.Root, assets, filepath.FromSlash(address))
	info, err := os.Stat(file)
	// A file where a folder of the address should be holds nothing there.
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("site.assets: %w", err)
	}
	return FamilyFileError(p, assets, address, file, info.IsDir())
}

// sameContents reports whether the files a and b hold the same bytes.
func sameContents(a, b string) (bool, error) {
	x, err := os.ReadFile(a)
	if err != nil {
		return false, err
	}
	y, err := os.ReadFile(b)
	if err != nil {
		return false, err
	}
	return bytes.Equal(x, y), nil
}

// copyFamilyFavicon puts the favicon the project takes from its family in
// the public files of the application at dir.
func copyFamilyFavicon(p *config.Project, dir string) error {
	address := faviconAddress(p.Family)
	if address == "" {
		return nil
	}
	if err := fsutil.CopyFile(p.Family.Favicon.Source, filepath.Join(dir, "public", filepath.FromSlash(address))); err != nil {
		return fmt.Errorf("site.favicon: %w", err)
	}
	return nil
}

// sitesFile is the root's /sites.json, for pages not built with Docyard
// and for members that refresh their bar and menu in the browser.
type sitesFile struct {
	Version  int      `json:"version"`
	Switcher bool     `json:"switcher"`
	Network  object   `json:"network,omitempty"`
	Sites    []object `json:"sites"`
}

// SitesJSON is the root's /sites.json:
// {"version":1,"switcher":…,"network":…,"sites":[root, members…]}, with
// network as app.config.ts writes header.network (absent without a bar),
// and each site {label, to, description?, icon?} at its address as the
// root's docyard.toml writes it.
func SitesJSON(f *config.FamilyView) []byte {
	file := sitesFile{Version: 1, Switcher: f.Switcher, Sites: familyMenu(f)}
	if f.Bar != nil {
		file.Network = familyBar(f)
	}
	// Marshaling these values cannot fail.
	b, _ := json.MarshalIndent(file, "", "  ")
	return append(b, '\n')
}

// SitemapIndex lists the sitemaps the root's sitemap index names: the
// root's own sitemap_pages.xml, then the sitemap.xml of each member that publishes one
// (FamilySite.PublishesSitemap).
// The forms differ on purpose. A member's address is the one its entry in
// [[family.sites]] holds, as written (the same address its link in the bar
// and the menu has, and the one config validates: no query, no backslash, no
// encoded slash). The root's is rebuilt from site.url in the form the
// robots.txt check compares in, with its origin and its base path.
func SitemapIndex(f *config.FamilyView) []string {
	out := []string{rootSitemap(f.RootURL)}
	for _, s := range f.Sites {
		if s.PublishesSitemap() {
			out = append(out, withSlash(s.URL)+"sitemap.xml")
		}
	}
	return out
}

// rootSitemap is the address of the root's sitemap_pages.xml: the origin of its
// address, the path as written but without repeated slashes at its ends
// (BasePath trims them, and decodes escapes, which a <loc> must keep), then
// the file name.
func rootSitemap(rootURL string) string {
	u, err := url.Parse(rootURL)
	if err != nil {
		return withSlash(rootURL) + "sitemap_pages.xml"
	}
	site := config.Site{URL: rootURL}
	dir := "/"
	if trimmed := strings.Trim(u.EscapedPath(), "/"); trimmed != "" {
		dir = "/" + trimmed + "/"
	}
	return site.Origin() + dir + "sitemap_pages.xml"
}

// withSlash is a site's address with a trailing slash, so a file name can
// follow it; the family's addresses are as the user wrote them.
func withSlash(address string) string {
	if strings.HasSuffix(address, "/") {
		return address
	}
	return address + "/"
}

// publishesFamily reports whether p is a family root whose build publishes
// the family's files: not a member, and not a design preview.
func publishesFamily(p *config.Project) bool {
	return p.Family != nil && !p.Family.Member && !p.Preview
}

// PublishesSitemapIndex reports whether the build of p publishes the
// family's sitemap index: p is a family root, not a preview, with a
// sitemap (site.sitemap and site.url).
func PublishesSitemapIndex(p *config.Project) bool {
	return publishesFamily(p) && p.Config.Site.WantsSitemap() && p.Config.Site.URL != ""
}

// checkFamilyFiles fails when site.assets holds, at its top, a file or
// folder that the family root writes (FamilyFileError).
func checkFamilyFiles(p *config.Project) error {
	assets := p.Config.Site.Assets
	if p.Family == nil || p.Family.Member || assets == "" {
		return nil
	}
	for _, name := range familyFiles(p) {
		file := filepath.Join(p.Root, assets, name)
		info, err := os.Stat(file)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			continue
		}
		if err != nil {
			return fmt.Errorf("site.assets: %w", err)
		}
		if err := FamilyFileError(p, assets, name, file, info.IsDir()); err != nil {
			return err
		}
	}
	return nil
}

// writeSitesJSON writes the root's sites.json into the public files of the
// application at dir.
func writeSitesJSON(p *config.Project, dir string) error {
	if !publishesFamily(p) {
		return nil
	}
	return fsutil.WriteFile(filepath.Join(dir, "public", "sites.json"), bytes.NewReader(SitesJSON(p.Family)))
}

// FamilyLink is one member's llms.txt as the root's llms.txt links it.
type FamilyLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// FamilyLLMs lists the llms.txt of each member whose entry does not set
// llms = false (FamilySite.PublishesLLMs), at <address with slash>llms.txt.
func FamilyLLMs(f *config.FamilyView) []FamilyLink {
	var out []FamilyLink
	for _, s := range f.Sites {
		if s.PublishesLLMs() {
			out = append(out, FamilyLink{Label: s.Label, URL: withSlash(s.URL) + "llms.txt"})
		}
	}
	return out
}
