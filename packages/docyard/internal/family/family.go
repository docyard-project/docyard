// Package family reads the root of a family of sites and applies to a member
// what it takes from its root: the design, the favicon, the cookie policy, the
// site switches, the bar, and the menu.
//
// A member reads only those keys and [family] from its root's file, so a root
// on a newer Docyard does not break a member over a key the member does not
// use; [family] itself is read strictly.
package family

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/site"
)

// Root is what a member reads from its root's docyard.toml: the inherited
// keys and [family], nothing else.
type Root struct {
	// Dir is the directory holding the root's docyard.toml.
	Dir string
	// File is the root's docyard.toml (or .docyard.toml).
	File string

	Title, URL, Assets, Design, Favicon string
	// The site switches; each is nil when the root's file leaves it out.
	Sitemap, MarkdownPages, LLMs, PageActions *bool
	// Cookies is nil when the file sets no [legal.cookies].
	Cookies *config.LegalCookies
	Family  config.Family
	// Lock is the root's docyard.lock, or nil when it has none.
	Lock *lock.File
}

// rootFile holds the keys a member reads from its root's file.
type rootFile struct {
	Site struct {
		Title         string `toml:"title"`
		URL           string `toml:"url"`
		Assets        string `toml:"assets"`
		Design        string `toml:"design"`
		Favicon       string `toml:"favicon"`
		Sitemap       *bool  `toml:"sitemap"`
		MarkdownPages *bool  `toml:"markdown_pages"`
		LLMs          *bool  `toml:"llms"`
		PageActions   *bool  `toml:"page_actions"`
	} `toml:"site"`
	Legal struct {
		Cookies *config.LegalCookies `toml:"cookies"`
	} `toml:"legal"`
	Family *config.Family `toml:"family"`
}

// presets lists the built-in designs once.
var presets = sync.OnceValues(site.Presets)

// ReadRoot reads the root's docyard.toml in the directory sub (a slash path,
// "" for the top) of the repository tree top. It fails when [family] has a
// key this Docyard does not know or breaks a rule of a root's table, when the
// file names a root of its own or lists no sites, and when the root's design
// or favicon lies outside top, symbolic links followed. It reads the
// docyard.lock beside the file when there is one.
func ReadRoot(top, sub string) (*Root, error) {
	top, dir, err := rootDir(top, sub)
	if err != nil {
		return nil, err
	}
	file, err := config.FileIn(dir)
	if err != nil {
		// The message names the directory, which is in a cache.
		return nil, errors.New(strings.ReplaceAll(err.Error(), dir, "the root's directory"))
	}
	if file == "" {
		return nil, fmt.Errorf("no %s in the root's directory", config.Filenames[0])
	}
	// Errors name the file within the root, not its place on this machine.
	name := path.Join(sub, filepath.Base(file))
	// A linked file would read another tree's configuration.
	if err := keepInside(top, sub, file); err != nil {
		return nil, err
	}

	var raw rootFile
	raw.Site.Title = config.DefaultTitle
	meta, err := toml.DecodeFile(file, &raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var unknown []string
	for _, k := range meta.Undecoded() {
		if k[0] == "family" {
			unknown = append(unknown, k.String())
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, fmt.Errorf("%s: unknown keys: %s", name, strings.Join(unknown, ", "))
	}

	f := raw.Family
	switch {
	case f.IsMember():
		return nil, fmt.Errorf("%s: the root names a root of its own (family.root); families do not nest", name)
	case f == nil || len(f.Sites) == 0:
		return nil, fmt.Errorf("%s: the root lists no [[family.sites]], so it has no members", name)
	}
	c := &config.Config{Site: config.Site{URL: raw.Site.URL, Design: raw.Site.Design}, Family: f}
	// The root's address reaches every member (the root's menu entry and the
	// check of the members' addresses), so a pinned root is held to the rules
	// its own build applies.
	if err := errors.Join(c.ValidateSiteURL(), c.ValidateFamily()); err != nil {
		return nil, fmt.Errorf("%s:\n%w", name, err)
	}

	r := &Root{
		Dir:           dir,
		File:          file,
		Title:         raw.Site.Title,
		URL:           raw.Site.URL,
		Assets:        raw.Site.Assets,
		Design:        raw.Site.Design,
		Favicon:       raw.Site.Favicon,
		Sitemap:       raw.Site.Sitemap,
		MarkdownPages: raw.Site.MarkdownPages,
		LLMs:          raw.Site.LLMs,
		PageActions:   raw.Site.PageActions,
		Cookies:       raw.Legal.Cookies,
		Family:        *f,
	}
	if err := r.checkFiles(top); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if r.Cookies != nil {
		if err := r.Cookies.Validate(); err != nil {
			return nil, fmt.Errorf("%s:\n%w", name, err)
		}
	}

	if r.Lock, err = readLock(top, sub, dir); err != nil {
		return nil, err
	}
	return r, nil
}

// ReadLock reads the docyard.lock in the directory sub (a slash path, "" for
// the top) of the repository tree top, and nothing else: not the root's
// docyard.toml, which may use keys only a newer Docyard knows. It returns
// nil when there is no lock, and fails when the directory or the lock lies
// outside top, symbolic links followed.
func ReadLock(top, sub string) (*lock.File, error) {
	top, dir, err := rootDir(top, sub)
	if err != nil {
		return nil, err
	}
	return readLock(top, sub, dir)
}

// rootDir checks that the directory sub (a slash path, "" for the top) stays
// inside the tree top, symbolic links followed, and returns top as an
// absolute path and the directory.
func rootDir(top, sub string) (absTop, dir string, err error) {
	if absTop, err = filepath.Abs(top); err != nil {
		return "", "", err
	}
	rel := filepath.FromSlash(sub)
	if rel == "" {
		rel = "."
	}
	if !filepath.IsLocal(rel) {
		return "", "", fmt.Errorf("#%s: the root's directory leaves its repository", sub)
	}
	dir = filepath.Join(absTop, rel)
	// A linked directory would read another tree's configuration and lock.
	if _, err := inside(absTop, dir); errors.Is(err, errLeaves) {
		return "", "", fmt.Errorf("#%s: the root's directory leaves its repository", sub)
	} else if err != nil {
		return "", "", fmt.Errorf("#%s: %w", sub, err)
	}
	return absTop, dir, nil
}

// keepInside fails when file, in the root's directory sub, lies outside top
// once symbolic links are followed.
func keepInside(top, sub, file string) error {
	if _, err := inside(top, file); err != nil {
		return named(path.Join(sub, filepath.Base(file)), err)
	}
	return nil
}

// readLock reads the docyard.lock in the root's directory dir, or returns
// nil when there is none.
func readLock(top, sub, dir string) (*lock.File, error) {
	path := filepath.Join(dir, lock.FileName)
	// A linked file would name another tree's Docyard version.
	if err := keepInside(top, sub, path); err != nil {
		return nil, err
	}
	f, err := lock.Read(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, lockError(path, err)
	}
	return f, nil
}

// lockError describes a root's lock that exists but cannot be read, with
// its name and no path, since the path is in a cache, and with the fix
// that fits: the root's lock may come from a newer Docyard than this one.
func lockError(path string, err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return fmt.Errorf("%s cannot be read: %s", lock.FileName, pathErr.Err)
	}
	msg := lock.FileName + ": " + strings.TrimPrefix(err.Error(), path+": ")
	if errors.Is(err, lock.ErrNewerFormat) {
		return fmt.Errorf("%s; upgrade Docyard to read it", msg)
	}
	return fmt.Errorf("%s; upgrade Docyard to read it, or repair the file in the root and push it", msg)
}

// checkFiles fails when the root's design, the extra.css beside it, or the
// favicon lies outside top. A design must be a file; the extra.css and the
// favicon file may be missing. The favicon's path may not climb with "..",
// since a member serves the file at that path.
func (r *Root) checkFiles(top string) error {
	design, err := r.design()
	if err != nil {
		return err
	}
	if filepath.IsAbs(design) {
		name := "DESIGN.md"
		if r.Design != "" {
			name = fmt.Sprintf("site.design: %q", r.Design)
		}
		if absolute(r.Design) {
			return named(name, errLeaves)
		}
		found, err := inside(top, design)
		if err != nil {
			return named(name, err)
		}
		if !found {
			return fmt.Errorf("%s is not a file in the root's repository", name)
		}
		// The theme publishes the extra.css beside the design.
		if _, err := inside(top, filepath.Join(filepath.Dir(design), "extra.css")); err != nil {
			return named(name+": extra.css", err)
		}
	}
	if file := r.faviconFile(); file != "" {
		name := fmt.Sprintf("site.favicon: %q", r.Favicon)
		if absolute(r.Assets) {
			return named(name, errLeaves)
		}
		if _, err := inside(top, file); err != nil {
			return named(name, err)
		}
		if slices.Contains(strings.FieldsFunc(r.Favicon, func(c rune) bool { return c == '/' || c == '\\' }), "..") {
			return fmt.Errorf("%s has a \"..\" segment; name a file below site.assets", name)
		}
	}
	return nil
}

var errLeaves = errors.New("leaves the root's repository")

// named puts name before err: "<name> leaves the root's repository", or
// "<name>: <err>".
func named(name string, err error) error {
	if errors.Is(err, errLeaves) {
		return fmt.Errorf("%s %w", name, err)
	}
	return fmt.Errorf("%s: %w", name, err)
}

// absolute reports whether a path the root's file gives is absolute, also
// when it is written with a leading slash on Windows.
func absolute(path string) bool {
	return filepath.IsAbs(path) || strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\`)
}

// inside fails with errLeaves when file lies outside top, before or after
// following symbolic links, and reports whether it is a file that exists.
func inside(top, file string) (found bool, err error) {
	found, err = fsutil.Inside(top, file)
	if errors.Is(err, fsutil.ErrOutside) {
		return false, errLeaves
	}
	return found, err
}

// design is the root's design as a member uses it: a preset or "none" as
// written, a path as the absolute path below r.Dir, and no design as the
// DESIGN.md in r.Dir when there is one, else "".
func (r *Root) design() (string, error) {
	switch d := r.Design; d {
	case "":
		own := filepath.Join(r.Dir, "DESIGN.md")
		if exists(own) {
			return own, nil
		}
		return "", nil
	case "none":
		return d, nil
	}
	names, err := presets()
	if err != nil {
		return "", err
	}
	if slices.Contains(names, r.Design) {
		return r.Design, nil
	}
	return filepath.Join(r.Dir, filepath.FromSlash(r.Design)), nil
}

// faviconFile is where the root's favicon would be in its assets, or ""
// when the root has no assets or the favicon is an address elsewhere.
func (r *Root) faviconFile() string {
	if r.Favicon == "" || r.Assets == "" || strings.Contains(r.Favicon, "://") {
		return ""
	}
	return filepath.Join(r.Dir, filepath.FromSlash(r.Assets), filepath.FromSlash(strings.TrimPrefix(r.Favicon, "/")))
}

// Own is a root's view of its own [family] table; nil for a member or a
// site without [family].
func Own(c *config.Config) *config.FamilyView {
	f := c.Family
	if !f.IsRoot() {
		return nil
	}
	return &config.FamilyView{
		RootTitle: c.Site.Title,
		RootURL:   c.Site.URL,
		Switcher:  f.Switcher != nil && *f.Switcher,
		Bar:       f.Bar,
		Sites:     slices.Clone(f.Sites),
	}
}

// Inherit applies the root to the member p and sets p.Family to the
// member's view of the family. It returns the keys the root supplied, in a
// fixed order. A key the member's file sets is the member's own and is left
// alone, and so is the design of a member with a DESIGN.md at its root.
// It fails, changing nothing, when the member's site.url is not among the
// root's sites, when the member replaces a bar the root does not have, or
// when a link of the member's bar names a member the root's bar lists.
// A member's own bar replaces the mark, the label, and the links; whether
// it lists the members is the root's sites.
func Inherit(p *config.Project, r *Root) ([]string, error) {
	c := p.Config
	if !c.Family.IsMember() {
		return nil, errors.New("family.root: the site names no root to inherit from")
	}
	src := c.Family.Root
	own := config.NormalizeSiteURL(c.Site.URL)
	if !slices.ContainsFunc(r.Family.Sites, func(s config.FamilySite) bool {
		return config.NormalizeSiteURL(s.URL) == own
	}) {
		return nil, fmt.Errorf("site.url: %s is not among the [[family.sites]] of %s; "+
			"add it to the root's docyard.toml, push it, and run docyard update family", c.Site.URL, src)
	}
	if c.Family.Bar != nil && r.Family.Bar == nil {
		return nil, fmt.Errorf("family.bar: %s has no bar to replace", src)
	}
	// A member's own bar lists the members when the root's does (sites is
	// the root's key), so a link of its own to a member would show it twice.
	if own := c.Family.Bar; own != nil && r.Family.Bar.Sites {
		for i, link := range own.Links {
			if slices.ContainsFunc(r.Family.Sites, func(s config.FamilySite) bool { return s.URL == link.To }) {
				return nil, fmt.Errorf("family.bar.links[%d].to: %q is the address of a member that the bar of %s lists (sites = true); remove the link",
					i, link.To, src)
			}
		}
	}

	design := ""
	if !c.IsSet("site.design") && !exists(filepath.Join(p.Root, "DESIGN.md")) {
		var err error
		if design, err = r.design(); err != nil {
			return nil, err
		}
	}

	view := &config.FamilyView{
		RootTitle: r.Title,
		RootURL:   r.URL,
		Sites:     slices.Clone(r.Family.Sites),
		Member:    true,
	}
	if c.Family.Bar != nil {
		bar := *c.Family.Bar
		bar.Links = slices.Clone(bar.Links)
		bar.Sites = r.Family.Bar.Sites
		view.Bar = &bar
	} else if r.Family.Bar != nil {
		bar := *r.Family.Bar
		bar.Links = slices.Clone(bar.Links)
		view.Bar, view.BarInherited = &bar, true
	}
	menuOff := c.Family.Switcher != nil && !*c.Family.Switcher
	view.Switcher = r.Family.Switcher != nil && *r.Family.Switcher && !menuOff
	view.MenuInherited = view.Switcher

	var keys []string
	if design != "" {
		c.Site.Design = design
		keys = append(keys, "site.design")
	}
	if !c.IsSet("site.favicon") && r.Favicon != "" {
		c.Site.Favicon = r.Favicon
		keys = append(keys, "site.favicon")
		if file := r.faviconFile(); file != "" && isFile(file) {
			view.Favicon = &config.InheritedFile{Public: "/" + strings.TrimPrefix(r.Favicon, "/"), Source: file}
		}
	}
	for _, s := range []struct {
		key  string
		root *bool
		own  **bool
	}{
		{"site.sitemap", r.Sitemap, &c.Site.Sitemap},
		{"site.markdown_pages", r.MarkdownPages, &c.Site.MarkdownPages},
		{"site.llms", r.LLMs, &c.Site.LLMs},
		{"site.page_actions", r.PageActions, &c.Site.PageActions},
	} {
		if s.root != nil && !c.IsSet(s.key) {
			v := *s.root
			*s.own = &v
			keys = append(keys, s.key)
		}
	}
	if !c.IsSet("legal.cookies") && r.Cookies != nil {
		c.Legal.Cookies = *r.Cookies
		keys = append(keys, "legal.cookies")
	}
	p.Family = view
	return keys, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
