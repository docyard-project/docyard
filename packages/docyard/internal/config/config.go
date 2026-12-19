// Package config reads docyard.toml, the one description of a Docyard project
// shared by the command line, the language bindings, and the Nix module.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// Filenames lists the names a project's configuration file may have. A
// directory holding more than one of them is an error.
var Filenames = []string{"docyard.toml", ".docyard.toml"}

// ErrNotFound is what Find wraps when no directory from the start upwards
// holds a configuration file, as opposed to a file that cannot be read or two
// files that conflict.
var ErrNotFound = errors.New(Filenames[0] + " not found")

// WorkspaceDir is the directory, relative to the project root, that holds
// everything the command line generates.
const WorkspaceDir = ".docyard"

// IgnoreWorkspace keeps the workspace directory out of version control even
// when the project's own .gitignore does not mention it, by writing a
// .gitignore inside it that ignores everything.
func IgnoreWorkspace(root string) error {
	dir := filepath.Join(root, WorkspaceDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*\n"), 0o644)
}

// Config is a parsed docyard.toml with its defaults applied.
type Config struct {
	Site     Site      `toml:"site"`
	Footer   Footer    `toml:"footer"`
	Search   Search    `toml:"search"`
	Extract  Extract   `toml:"extract"`
	APIs     []API     `toml:"api"`
	Python   Python    `toml:"python"`
	Versions *Versions `toml:"versions"`
	Render   Render    `toml:"render"`
	Deploy   Deploy    `toml:"deploy"`
	Dev      Dev       `toml:"dev"`
	Hooks    Hooks     `toml:"hooks"`
	Legal    Legal     `toml:"legal"`
	// Family makes the site the root of a family of sites, or a member of one.
	Family *Family           `toml:"family"`
	Env    map[string]string `toml:"env"`

	// set holds every dotted key the file sets, and each table above one.
	set map[string]bool
}

// IsSet reports whether the file the configuration was loaded from sets key,
// such as "site.design", as opposed to a default applying: a table is set when
// any key below it is, so "legal.cookies" is set by [legal.cookies] and by
// legal.cookies.policy alike. A configuration not made by Load sets nothing.
func (c *Config) IsSet(key string) bool { return c.set[key] }

// recordKeys fills the set IsSet reads from the keys the decoder found.
func (c *Config) recordKeys(keys []toml.Key) {
	c.set = map[string]bool{}
	for _, k := range keys {
		for i := range k {
			c.set[strings.Join(k[:i+1], ".")] = true
		}
	}
}

// Family is the [family] table. A root lists the sites of the family and
// gives its bar; a member names its root, and takes the root's design, bar,
// and menu from the root's repository at the commit docyard.lock pins.
type Family struct {
	// Root is a member's root: the root's repository, in the [[api]] src
	// form, with #dir naming the directory of the root's docyard.toml.
	Root string `toml:"root"`
	// Switcher makes the site title open a menu of the family's sites. A
	// root without it set has no menu; a member without it set keeps the
	// root's, and switcher = false turns the inherited menu off.
	Switcher *bool      `toml:"switcher"`
	Bar      *FamilyBar `toml:"bar"`
	// Sites are the members of a root, in the order the menu lists them.
	Sites []FamilySite `toml:"sites"`
}

// FamilyBar is [family.bar], the bar above the header.
type FamilyBar struct {
	Mark  string       `toml:"mark"`
	Label string       `toml:"label"`
	Links []FooterLink `toml:"links"`
	// Sites lists the members after the links.
	Sites bool `toml:"sites"`
}

// FamilySite is one [[family.sites]] table: a member of the family.
type FamilySite struct {
	Label string `toml:"label"`
	// URL is the member's address, on the root's origin and below the
	// root's path.
	URL         string `toml:"url"`
	Description string `toml:"description"`
	// Icon is an icon name, such as i-lucide-braces.
	Icon string `toml:"icon"`
	// Sitemap, unset or true, lists the member's sitemap.xml in the root's
	// sitemap index. Set it to false for a site that publishes none.
	Sitemap *bool `toml:"sitemap"`
	// LLMs, unset or true, links the member's llms.txt in the root's
	// llms.txt. Set it to false for a site that publishes none.
	LLMs *bool `toml:"llms"`
}

// PublishesSitemap reports whether the member publishes a sitemap.xml for
// the root's sitemap index to list.
func (s FamilySite) PublishesSitemap() bool { return s.Sitemap == nil || *s.Sitemap }

// PublishesLLMs reports whether the member publishes an llms.txt for the
// root's llms.txt to link.
func (s FamilySite) PublishesLLMs() bool { return s.LLMs == nil || *s.LLMs }

// IsMember reports whether the site names a root.
func (f *Family) IsMember() bool { return f != nil && f.Root != "" }

// IsRoot reports whether the site has a [family] table and names no root.
func (f *Family) IsRoot() bool { return f != nil && f.Root == "" }

// NormalizeSiteURL gives the form in which site addresses are compared: the
// scheme and host in lower case, without the scheme's default port (443 for
// https, 80 for http), and the path with its "." and ".." segments resolved,
// repeated slashes joined, and a trailing "/", without any user information,
// query, or fragment. An address that does not parse is returned as it is.
func NormalizeSiteURL(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return address
	}
	scheme, host := strings.ToLower(u.Scheme), strings.ToLower(u.Host)
	switch port := u.Port(); {
	case port == "" && strings.HasSuffix(host, ":"),
		scheme == "https" && port == "443",
		scheme == "http" && port == "80":
		host = strings.TrimSuffix(host, ":"+port)
	}
	clean := path.Clean("/" + u.Path)
	if clean != "/" {
		clean += "/"
	}
	resolved := url.URL{Path: clean}
	return scheme + "://" + host + resolved.EscapedPath()
}

// FamilyView is what a site shows of its family, for app.config.ts, the
// sitemap index, and sites.json. A root builds it from its own table; a
// member from its root's at the locked commit.
type FamilyView struct {
	// The addresses are as the root's docyard.toml writes them; only the
	// comparison of site.url with the members' addresses normalizes them
	// (NormalizeSiteURL).
	RootTitle, RootURL string
	Switcher           bool
	Bar                *FamilyBar
	Sites              []FamilySite // the members, in file order
	Member             bool
	BarInherited       bool // a member's bar came from the root, so the browser may refresh it
	MenuInherited      bool
	Favicon            *InheritedFile
}

// InheritedFile is a file a member takes from its root's tree.
type InheritedFile struct {
	// Public is the address the member serves it at, such as "/favicon.svg".
	Public string
	// Source is the absolute file in the root's tree.
	Source string
}

// Legal is the [legal] table: the license page and the cookie policy the
// command writes. A page the project has at the same path, such as
// legal/privacy.md, is never replaced.
type Legal struct {
	License LegalLicense `toml:"license"`
	Cookies LegalCookies `toml:"cookies"`
}

// LegalLicense is [legal.license]: the license page at /legal/license, with a
// card for the software license and one for the documentation license.
type LegalLicense struct {
	// Page writes the license page.
	Page bool `toml:"page"`
	// Software is the license of the software, as an SPDX expression: one
	// identifier, or identifiers joined by one OR or one AND. Empty reads the
	// license files at the project root and names each one by its text.
	Software string `toml:"software"`
	// Documentation is the license of the documentation text: one identifier.
	// Empty leaves the documentation section out.
	Documentation string `toml:"documentation"`
	// Files gives the file that holds the text of each software license, by
	// identifier, relative to the project root. An identifier not given here
	// is looked for by the names its license usually has.
	Files map[string]string `toml:"files"`
}

// LegalCookies is [legal.cookies]: the generated cookie policy.
type LegalCookies struct {
	// Policy writes the cookie policy at /legal/cookies.
	Policy bool `toml:"policy"`
	// Contact is how readers reach the operator about the policy: an email
	// address, an https URL, or one line of text, at most 200 characters.
	// It is required when Policy is set.
	Contact string `toml:"contact"`
}

// Site holds the site's identity and the project directories it is built from.
type Site struct {
	Title       string `toml:"title"`
	Description string `toml:"description"`
	// URL is the address the site is published at. Its path is the base path
	// every asset URL is built with.
	URL  string `toml:"url"`
	Repo string `toml:"repo"`

	Content    string `toml:"content"`
	Assets     string `toml:"assets"`
	Components string `toml:"components"`
	// CSS lists stylesheets of the project that load after the design's own,
	// so a site can restyle a shared design without a design of its own.
	CSS    []string `toml:"css"`
	Output string   `toml:"output"`

	// Design is a built-in preset name, a path to a DESIGN.md file,
	// a DESIGN.md in a git repository (git+https://...@<tag>#brand/DESIGN.md,
	// whose commit docyard.lock pins), "none",
	// or empty: the project's DESIGN.md if it has one, else the default preset.
	// deps.Resolve replaces a git design with the absolute path of that file
	// in the fetched tree, and family.Inherit gives a member that sets none
	// its root's design.
	Design string `toml:"design"`
	// Navigation is "sidebar", "tabs", "header", or empty: the design chooses.
	Navigation string `toml:"navigation"`
	// Sitemap, unset or true, publishes sitemap.xml for a site with a URL.
	Sitemap *bool `toml:"sitemap"`
	// MarkdownPages, unset or true, publishes each page as Markdown.
	MarkdownPages *bool `toml:"markdown_pages"`
	// LLMs, unset or true, publishes llms.txt and llms-full.txt.
	LLMs *bool `toml:"llms"`
	// PageActions, unset or true, shows the row of page actions.
	PageActions *bool   `toml:"page_actions"`
	Favicon     string  `toml:"favicon"`
	Logo        Logo    `toml:"logo"`
	OGImage     OGImage `toml:"og_image"`

	// NuxtProject is the directory of a Nuxt application the project maintains
	// itself. Empty means the command line manages the application.
	NuxtProject string `toml:"nuxt_project"`
}

// WantsSitemap reports whether the site asks for a sitemap: it does not turn
// the sitemap off. It does not look at the URL; callers do.
func (s Site) WantsSitemap() bool {
	return s.Sitemap == nil || *s.Sitemap
}

// WantsMarkdownPages reports whether the site publishes its pages as Markdown:
// it does not turn them off. A page's front matter overrides it.
func (s Site) WantsMarkdownPages() bool {
	return s.MarkdownPages == nil || *s.MarkdownPages
}

// WantsLLMs reports whether the site publishes llms.txt and llms-full.txt:
// it does not turn them off. A page's front matter overrides it.
func (s Site) WantsLLMs() bool {
	return s.LLMs == nil || *s.LLMs
}

// ShowsPageActions reports whether pages show the row of page actions: the
// site does not turn it off. A page's front matter overrides it.
func (s Site) ShowsPageActions() bool {
	return s.PageActions == nil || *s.PageActions
}

// Origin is the scheme and host of the site URL, without its path.
// The path is the base path, which the site's modules add themselves.
func (s Site) Origin() string {
	u, err := url.Parse(s.URL)
	if err != nil {
		return s.URL
	}
	return u.Scheme + "://" + u.Host
}

// BasePath is the path part of the site URL, with a leading and trailing slash.
func (s Site) BasePath() string {
	u, err := url.Parse(s.URL)
	if err != nil {
		return "/"
	}
	trimmed := strings.Trim(u.Path, "/")
	if trimmed == "" {
		return "/"
	}
	return "/" + trimmed + "/"
}

// Logo is the header image for each color mode. Without one, the header
// shows the site title alone.
type Logo struct {
	Light string `toml:"light"`
	Dark  string `toml:"dark"`
	Alt   string `toml:"alt"`
	// Text is whether the site title is shown beside the logo; it is by
	// default. Set it to false for a logo that already contains the name.
	Text *bool `toml:"text"`
}

// HasImage reports whether the project sets a logo image.
func (l Logo) HasImage() bool { return l.Light != "" || l.Dark != "" }

// ShowsText reports whether the site title is shown beside the logo.
func (l Logo) ShowsText() bool { return l.Text == nil || *l.Text }

// OGImage controls the generated social cards.
type OGImage struct {
	Enabled  *bool  `toml:"enabled"`
	Template string `toml:"template"`
}

// IsEnabled reports whether social cards are generated; they are by default.
func (o OGImage) IsEnabled() bool { return o.Enabled == nil || *o.Enabled }

// Footer replaces the footer columns the theme derives from the content.
type Footer struct {
	Columns []FooterColumn `toml:"columns"`
}

// FooterColumn is one headed list of links.
type FooterColumn struct {
	Title string       `toml:"title" json:"title"`
	Links []FooterLink `toml:"links" json:"links"`
}

// FooterLink is one footer link.
type FooterLink struct {
	Label string `toml:"label" json:"label"`
	To    string `toml:"to" json:"to"`
}

// Search selects the search backend.
type Search struct {
	Backend string  `toml:"backend"`
	Algolia Algolia `toml:"algolia"`
}

// Algolia holds the public DocSearch identifiers.
type Algolia struct {
	AppID     string `toml:"app_id"`
	APIKey    string `toml:"api_key"`
	IndexName string `toml:"index_name"`
}

// Extract holds the options that apply to every API's extraction.
type Extract struct {
	// Strict makes an API fail when its extraction reports a warning, as the
	// --strict flag does. An error diagnostic fails an API either way.
	Strict bool `toml:"strict"`
}

// API describes one extraction target. Options that belong to one language are
// rejected on the others (see Validate).
type API struct {
	Language string `toml:"language"` // "python" | "rust" | "typescript" | "openapi"
	// Src is where the API's code comes from (see source.Parse): a local path
	// (Python: the package directory or its parent; Rust: the crate
	// directory; TypeScript: the entry file or its directory; OpenAPI: the
	// spec file), or a git repository or registry release.
	Src  string `toml:"src"`
	Name string `toml:"name"` // override for output filename stem
	// Versions makes the API versioned: version patterns, exact versions, and
	// branch names (see apiversion). Empty leaves the API unversioned.
	Versions []string `toml:"versions"`

	// Entry names what to document inside Src. Python: the importable
	// top-level package name, a single identifier (default: the base name of
	// Src). TypeScript: the entry file relative to Src when Src is a directory
	// (default: index.ts, then src/index.ts).
	Entry string `toml:"entry"`
	// DocstringStyle is the Python docstring convention: "auto" (also when
	// empty), "google", "numpy", or "sphinx".
	DocstringStyle string `toml:"docstring_style"`
	// Features lists cargo features enabled while documenting a Rust crate;
	// AllFeatures enables every one. They are exclusive.
	Features    []string `toml:"features"`
	AllFeatures bool     `toml:"all_features"`
	// Tsconfig is the tsconfig.json a TypeScript API is compiled with
	// (default: the closest one above the entry).
	Tsconfig string `toml:"tsconfig"`
	// SourceURL links each item's source: a URL template with {path} (the
	// file relative to the project root), {line}, and {rev} (the commit the
	// documentation was extracted at). Empty leaves sources unlinked.
	SourceURL string `toml:"source_url"`
}

// Languages of an [[api]] table.
const (
	LangPython     = "python"
	LangRust       = "rust"
	LangTypeScript = "typescript"
	LangOpenAPI    = "openapi"
)

// DocstringStyles lists the values of API.DocstringStyle.
var DocstringStyles = []string{"auto", "google", "numpy", "sphinx"}

// Style returns the Python docstring style with the default applied.
func (a API) Style() string {
	if a.DocstringStyle == "" {
		return "auto"
	}
	return a.DocstringStyle
}

// Python lists the distributions hosted at the site's package index.
type Python struct {
	IndexPath string    `toml:"index_path"`
	Packages  []Package `toml:"packages"`
}

// Package describes one Python distribution hosted at a PEP 503 "simple"
// index alongside the documentation site: exactly one of Src (build with
// `uv build`) or Prebuilt (already-built artifacts hosted by reference,
// e.g. built by a separate CI matrix and uploaded elsewhere) must be set.
type Package struct {
	Name string `toml:"name"` // display / index name

	// Src builds the project with `uv build`. Project root containing
	// pyproject.toml.
	Src string `toml:"src"`

	// Prebuilt hosts already-built artifacts as-is: no build step, and no
	// local copy of the file. Each entry's URL is what pip downloads from.
	Prebuilt []PrebuiltArtifact `toml:"prebuilt"`

	// IndexPath is a subpath under the index root (e.g. "cu128"), giving
	// this package its own index tree instead of the shared root one. Set
	// it when the same project name needs several independently-installed
	// variants (e.g. one per accelerator build) that pip cannot otherwise
	// distinguish within a single index. "" (the default) writes to the
	// index root.
	//
	// It must be a relative path that stays inside the index root, and must
	// not collide with a project's normalized name at the same level: both
	// are rejected by pypi.BuildAll rather than silently written out.
	IndexPath string `toml:"index_path"`
}

// PrebuiltArtifact is one already-built distribution file (wheel or sdist)
// hosted by reference rather than built locally.
type PrebuiltArtifact struct {
	Filename string `toml:"filename"` // e.g. mylib-1.0.0+cu128-cp313-cp313-manylinux_2_28_x86_64.whl
	URL      string `toml:"url"`      // where pip downloads the file from
	// SHA256 is a bare 64-character hex digest (either case; normalized to
	// lowercase, the form pip compares against). A Nix SRI string
	// ("sha256-<base64>=") is rejected: it is the same hash in an encoding
	// pip does not read.
	SHA256 string `toml:"sha256"`
}

// Versions builds past releases, found from git tags, beside the current one.
type Versions struct {
	Granularity string   `toml:"granularity"` // "major" | "minor" | "patch"
	Filter      string   `toml:"filter"`      // regular expression applied to tags
	ContentPath string   `toml:"content_path"`
	Exclude     []string `toml:"exclude"` // version slugs left out
}

// DefaultVersionFilter matches release tags and leaves out pre-releases.
const DefaultVersionFilter = `^v[0-9]+\.[0-9]+\.[0-9]+$`

// Render selects when pages are rendered and what runs them.
type Render struct {
	Mode           string                    `toml:"mode"`
	Target         string                    `toml:"target"`
	Prerender      []string                  `toml:"prerender"`
	RouteRules     map[string]map[string]any `toml:"route_rules"`
	ContentRuntime string                    `toml:"content_runtime"`
	// OGImages has a Cloudflare server render the social images of the
	// pages it renders on request. Rendering one takes more CPU time than
	// the Workers Free plan allows a request.
	OGImages bool `toml:"og_images"`
}

// IsCloudflare reports whether the render target is a Cloudflare runtime.
func (r Render) IsCloudflare() bool {
	return r.Target == "cloudflare-pages" || r.Target == "cloudflare-workers"
}

// PrerendersEveryContentPage reports whether the build prerenders every
// content page, linked or not, because nothing renders one on request: a
// static build has no server, and the server of a hybrid site on Cloudflare
// reads content only from D1. The theme decides the same in
// resolveContentPrerender (testdata/content-prerender.json holds the cases
// both are tested with).
func (r Render) PrerendersEveryContentPage() bool {
	return r.Mode == "static" || r.Mode == "hybrid" && r.IsCloudflare() && r.ContentRuntime != "d1"
}

// RendersSocialImagesOnRequest reports whether the site's server renders the
// social image of a page on request, at an address signed with a secret: a
// Node server always does, and a Cloudflare one with render.og_images. A
// static build renders every image while building.
func (c *Config) RendersSocialImagesOnRequest() bool {
	r := c.Render
	return c.Site.OGImage.IsEnabled() && r.Mode != "static" && (!r.IsCloudflare() || r.OGImages)
}

// Deploy describes where `docyard deploy` publishes the site.
type Deploy struct {
	Provider     string `toml:"provider"`
	ProjectName  string `toml:"project_name"`
	Branch       string `toml:"branch"`
	D1DatabaseID string `toml:"d1_database_id"`

	// Repository pushes the built files to a branch of another repository:
	// "owner/name" on GitHub, or any git URL.
	Repository string   `toml:"repository"`
	Path       string   `toml:"path"` // directory within that branch
	Keep       []string `toml:"keep"` // directories other projects publish there
}

// Dev configures the development server.
type Dev struct {
	Port int `toml:"port"`
}

// Hooks are shell commands run in the project root.
type Hooks struct {
	BeforeBuild string `toml:"before_build"`
}

// ReservedEnv lists the variables that decide what is being built. Setting them
// under [env] would make the environment disagree with the output, so the keys
// that control them are used instead.
var ReservedEnv = []string{
	"DOCYARD_CONTENT_DIR",
	"DOCYARD_FAMILY_LLMS",
	"DOCYARD_FILE_NAMES",
	"DOCYARD_LLMS",
	"DOCYARD_MARKDOWN_PAGES",
	"DOCYARD_OG_IMAGES",
	"DOCYARD_PAGE_ACTIONS",
	"DOCYARD_RENDER_MODE",
	"DOCYARD_RENDER_TARGET",
	"DOCYARD_SITEMAP",
	"DOCYARD_SITEMAP_INDEX",
	"DOCYARD_SKIP",
	"DOCYARD_THEME_PATH",
	"DOCYARD_UNLISTED",
	"DOCYARD_VERSIONS",
	"NUXT_APP_BASE_URL",
}

// DefaultTitle is the site title of a file that sets none.
const DefaultTitle = "Docs"

func defaults() Config {
	return Config{
		Site: Site{
			Title:   DefaultTitle,
			Content: "docs",
			Output:  "dist",
			OGImage: OGImage{Template: "DocyardCard"},
		},
		Search: Search{Backend: "content"},
		Python: Python{IndexPath: "simple"},
		Render: Render{Mode: "static", Target: "node", ContentRuntime: "build"},
		Deploy: Deploy{Provider: "none"},
		Dev:    Dev{Port: 3000},
		Legal:  Legal{License: LegalLicense{Page: true}},
	}
}

// replacedAPIKeys names every [[api]] table that still uses crate, which src
// replaced. The decoder reports unknown keys without the table's index, so the
// file is read again as plain tables.
func replacedAPIKeys(path string) []string {
	var raw struct {
		API []map[string]any `toml:"api"`
	}
	if _, err := toml.DecodeFile(path, &raw); err != nil {
		return []string{"api.crate: replaced by src"}
	}
	var out []string
	for i, table := range raw.API {
		if _, ok := table["crate"]; ok {
			out = append(out, fmt.Sprintf("api[%d].crate: replaced by src", i))
		}
	}
	return out
}

// Load reads, defaults, and validates the configuration file at path.
func Load(path string) (*Config, error) {
	cfg := defaults()
	meta, err := toml.DecodeFile(path, &cfg)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if undecoded := meta.Undecoded(); len(undecoded) > 0 {
		var keys, replaced []string
		crate := false
		for _, k := range undecoded {
			switch {
			// [[api]] crate became src.
			case len(k) == 2 && k[0] == "api" && k[1] == "crate":
				crate = true
			// An unlisted site became unlisted pages.
			case len(k) == 2 && k[0] == "site" && k[1] == "unlisted":
				replaced = append(replaced, "site.unlisted: replaced by unlisted: true in a page's front matter")
			// The decoder reports the nested values of a route rule, which
			// Config.Validate checks key by key.
			case len(k) > 3 && k[0] == "render" && k[1] == "route_rules":
			default:
				keys = append(keys, k.String())
			}
		}
		if crate {
			replaced = append(replaced, replacedAPIKeys(path)...)
		}
		sort.Strings(keys)
		var problems []string
		if len(keys) > 0 {
			problems = append(problems, "unknown keys: "+strings.Join(keys, ", "))
		}
		problems = append(problems, replaced...)
		if len(problems) > 0 {
			return nil, fmt.Errorf("%s: %s", path, strings.Join(problems, "\n"))
		}
	}
	// The decoder leaves a rule that is not a table empty.
	for _, pattern := range sortedKeys(cfg.Render.RouteRules) {
		if meta.Type("render", "route_rules", pattern) != "Hash" {
			return nil, fmt.Errorf("%s: render.route_rules.%q: must be a table of route rule options", path, pattern)
		}
	}
	if v := cfg.Versions; v != nil {
		if !meta.IsDefined("versions", "granularity") {
			v.Granularity = "minor"
		}
		if !meta.IsDefined("versions", "filter") {
			v.Filter = DefaultVersionFilter
		}
	}
	cfg.recordKeys(meta.Keys())
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("%s:\n%w", path, err)
	}
	return &cfg, nil
}

// Source says where a project's configuration comes from. Empty fields are
// derived: the file is searched for from Root, or else from Dir upwards, and
// the root is the file's directory.
type Source struct {
	ConfigPath string
	Root       string
	Dir        string // the working directory
}

// Project is a loaded configuration and the directory its paths refer to.
type Project struct {
	Config     *Config
	ConfigPath string
	Root       string
	// Family is what the site shows of its family; nil without one. The
	// command fills it, after the lock is read.
	Family *FamilyView
	// Preview marks a project that `docyard design preview` builds to show a
	// design: every page is unlisted and the site has no sitemap. The command
	// sets it; docyard.toml cannot.
	Preview bool
}

// Resolve locates and loads a project's configuration. When only the route
// rules do not fit the project's files, the project is returned with the
// error.
func Resolve(src Source) (*Project, error) {
	abs := func(p string) string {
		if filepath.IsAbs(p) {
			return filepath.Clean(p)
		}
		return filepath.Join(src.Dir, p)
	}

	var root, path string
	if src.Root != "" {
		root = abs(src.Root)
	}
	switch {
	case src.ConfigPath != "":
		path = abs(src.ConfigPath)
	case root != "":
		found, err := FileIn(root)
		if err != nil {
			return nil, err
		}
		if found == "" {
			return nil, fmt.Errorf("no %s in %s", Filenames[0], root)
		}
		path = found
	default:
		found, err := Find(src.Dir)
		if err != nil {
			return nil, err
		}
		path = found
	}
	if root == "" {
		root = filepath.Dir(path)
	}

	cfg, err := Load(path)
	if err != nil {
		return nil, err
	}
	project := &Project{Config: cfg, ConfigPath: path, Root: root}
	// The route rules are checked against the project's files. The project
	// goes with the error, which wraps a *RouteRulesError, so `docyard check`
	// can report it among its other problems.
	if err := project.ValidateRoutes(); err != nil {
		return project, fmt.Errorf("%s:\n%w", path, err)
	}
	return project, nil
}

// Find returns the configuration file in dir or its closest parent that has one.
func Find(dir string) (string, error) {
	start, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for current := start; ; current = filepath.Dir(current) {
		found, err := FileIn(current)
		if err != nil || found != "" {
			return found, err
		}
		if filepath.Dir(current) == current {
			return "", fmt.Errorf("%w (searched up from %s); run `docyard init` to create one", ErrNotFound, start)
		}
	}
}

// FileIn returns the configuration file in dir, or "" when dir has none.
// A directory holding more than one of Filenames is an error.
func FileIn(dir string) (string, error) {
	var found []string
	for _, name := range Filenames {
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		switch {
		case err == nil && !info.IsDir():
			found = append(found, path)
		case err != nil && !isNotExist(err):
			return "", err
		}
	}
	switch len(found) {
	case 0:
		return "", nil
	case 1:
		return found[0], nil
	default:
		return "", fmt.Errorf("%s has both %s and %s; keep one", dir, Filenames[0], Filenames[1])
	}
}

func isNotExist(err error) bool { return os.IsNotExist(err) || err == fs.ErrNotExist }
