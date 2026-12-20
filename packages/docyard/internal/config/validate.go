package config

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/apiversion"
	"github.com/docyard-project/docyard/packages/docyard/internal/license"
	"github.com/docyard-project/docyard/packages/docyard/internal/openapi"
	docschema "github.com/docyard-project/docyard/packages/docyard/internal/schema"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
)

var sha256Hex = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

// Validate reports every problem that can be found without reading the project.
func (c *Config) Validate() error {
	var problems []error
	fail := func(format string, args ...any) {
		problems = append(problems, fmt.Errorf(format, args...))
	}
	oneOf := func(key, value string, allowed ...string) {
		if !slices.Contains(allowed, value) {
			fail("%s: %q is not one of %s", key, value, strings.Join(allowed, ", "))
		}
	}

	oneOf("site.navigation", c.Site.Navigation, "", "sidebar", "tabs", "header")
	oneOf("search.backend", c.Search.Backend, "content", "pagefind", "algolia")
	oneOf("render.mode", c.Render.Mode, "static", "hybrid", "ssr")
	oneOf("render.target", c.Render.Target, "node", "cloudflare-pages", "cloudflare-workers")
	oneOf("render.content_runtime", c.Render.ContentRuntime, "build", "d1")
	oneOf("deploy.provider", c.Deploy.Provider, "none", "github-pages", "cloudflare-pages", "cloudflare-workers")

	c.validateSite(fail)
	c.validateFamily(fail)
	c.validateLegal(fail)
	c.validateRender(fail)
	c.validateDeploy(fail)
	c.validatePython(fail)

	for i, api := range c.APIs {
		api.validate(fail, fmt.Sprintf("api[%d]", i))
	}
	c.validateAPINames(fail)

	if v := c.Versions; v != nil {
		oneOf("versions.granularity", v.Granularity, "major", "minor", "patch")
		if _, err := regexp.Compile(v.Filter); err != nil {
			fail("versions.filter: %v", err)
		}
	}
	if c.Dev.Port < 1 || c.Dev.Port > 65535 {
		fail("dev.port: %d is not a port number", c.Dev.Port)
	}
	if _, ok := c.Env["NUXT_OG_IMAGE_SECRET"]; ok {
		fail("env.NUXT_OG_IMAGE_SECRET: a secret does not belong in docyard.toml; set it in the environment docyard build runs in")
	}
	for _, key := range ReservedEnv {
		if _, ok := c.Env[key]; ok {
			fail("env.%s: set by the command line from [site], [render], [versions], and the platform it runs on; remove it", key)
		}
	}
	return errors.Join(problems...)
}

type failer func(format string, args ...any)

var pythonPackageName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Validate reports every problem of one [[api]] table, as Config.Validate
// would. It serves the command line, which builds a table from flags.
func (a API) Validate() error {
	var problems []error
	a.validate(func(format string, args ...any) {
		problems = append(problems, fmt.Errorf(format, args...))
	}, "api")
	return errors.Join(problems...)
}

func (api API) validate(fail failer, prefix string) {
	key := func(name string) string { return prefix + "." + name }
	only := func(name string, set bool, languages ...string) {
		if set && !slices.Contains(languages, api.Language) {
			fail("%s: only used by %s APIs", key(name), strings.Join(languages, " and "))
		}
	}
	switch api.Language {
	case "python", "typescript", "openapi", "rust":
	default:
		fail("%s: %q is not one of python, rust, typescript, openapi", key("language"), api.Language)
		return
	}
	if api.Src == "" {
		fail("%s: required for a %s API", key("src"), api.Language)
	} else {
		api.validateSource(fail, key)
	}

	only("entry", api.Entry != "", "python", "typescript")
	only("docstring_style", api.DocstringStyle != "", "python")
	only("features", len(api.Features) > 0, "rust")
	only("all_features", api.AllFeatures, "rust")
	only("tsconfig", api.Tsconfig != "", "typescript")

	if api.DocstringStyle != "" && !slices.Contains(DocstringStyles, api.DocstringStyle) {
		fail("%s: %q is not one of %s", key("docstring_style"), api.DocstringStyle, strings.Join(DocstringStyles, ", "))
	}
	if len(api.Features) > 0 && api.AllFeatures {
		fail("%s: cannot be combined with all_features", key("features"))
	}
	for _, f := range api.Features {
		if f == "" || strings.ContainsAny(f, " \t,") {
			fail("%s: %q is not a feature name", key("features"), f)
		}
	}
	switch api.Language {
	case "python":
		if api.Entry != "" && !pythonPackageName.MatchString(api.Entry) {
			fail("%s: %q is not an importable top-level package name", key("entry"), api.Entry)
		}
	case "typescript":
		if api.Entry != "" && !isIndexPath(api.Entry) {
			fail("%s: %q must be a path inside the src directory", key("entry"), api.Entry)
		}
	}
	if api.SourceURL != "" {
		if err := docschema.CheckSourceURLTemplate(api.SourceURL); err != nil {
			fail("%s: %v", key("source_url"), err)
		}
	}
}

// sourceLanguage is the one language a registry or https source holds.
var sourceLanguage = map[source.Kind]string{
	source.KindPyPI:   LangPython,
	source.KindNPM:    LangTypeScript,
	source.KindCrates: LangRust,
	source.KindHTTPS:  LangOpenAPI,
}

// validateSource checks src and versions together: a remote source holds the
// language its registry serves and is pinned, either by a version in src or by
// versions.
func (api API) validateSource(fail failer, key func(string) string) {
	spec, err := source.Parse(api.Src)
	if err != nil {
		fail("%s: %v", key("src"), err)
		return
	}
	if lang, only := sourceLanguage[spec.Kind]; only && lang != api.Language {
		fail("%s: %s sources hold %s APIs, and this one is %s", key("src"), spec.Kind, lang, api.Language)
	}
	versioned := api.Versions != nil
	switch {
	case spec.Kind == source.KindHTTPS && versioned:
		fail("%s: an https source offers no versions", key("versions"))
		return
	case spec.Version != "" && versioned:
		fail("%s: src already names the version %q; remove one of them", key("versions"), spec.Version)
		return
	case spec.Remote() && spec.Kind != source.KindHTTPS && spec.Version == "" && !versioned:
		fail("%s: a %s source needs a version: add @<version> to src, or list versions", key("src"), spec.Kind)
	}
	if versioned {
		branches := spec.Kind == source.KindPath || spec.Kind == source.KindGit
		if err := apiversion.Check(api.Versions, branches); err != nil {
			fail("%s: %v", key("versions"), err)
		}
	}
}

// EffectiveName is the API's name: the file stem of its <name>.docs.json and
// the URL segment after /api/. It is Name when set, else derived from the
// source: the entry package or the directory of a Python package, the file
// stem of a TypeScript entry or an OpenAPI spec (without a trailing
// ".openapi" or ".swagger"), and the directory of a Rust crate (extraction
// uses the package name in the crate's Cargo.toml instead, which cargo needs).
// A remote source stands in for the path by its package name (a Python
// distribution name written as an import name, an npm name without its
// scope), the #path inside it, or the repository name.
func (a API) EffectiveName() string {
	if a.Name != "" {
		return a.Name
	}
	if a.Language == "python" && a.Entry != "" {
		return a.Entry
	}
	src := strings.ReplaceAll(a.Src, "\\", "/")
	spec, err := source.Parse(a.Src)
	if err == nil && spec.Remote() {
		switch {
		case spec.Sub != "":
			src = spec.Sub
		case spec.Kind == source.KindGit:
			src = strings.TrimSuffix(strings.TrimRight(spec.URL, "/"), ".git")
		case spec.Kind == source.KindHTTPS:
			// The path alone: a query or fragment is no part of the name.
			src = spec.URL
			if u, err := url.Parse(spec.URL); err == nil {
				src = u.Path
			}
		case spec.Kind == source.KindPyPI:
			return strings.NewReplacer("-", "_", ".", "_").Replace(strings.ToLower(spec.Name))
		default:
			return path.Base(spec.Name)
		}
	}
	src = strings.TrimRight(src, "/")
	switch a.Language {
	case "python", "rust":
		return path.Base(src)
	case "typescript":
		base := path.Base(src)
		return strings.TrimSuffix(strings.TrimSuffix(base, ".d.ts"), path.Ext(base))
	case "openapi":
		return openapi.DefaultName(src)
	}
	return ""
}

// validateAPINames requires every API to have a name that is one file name and
// one URL segment, and no two APIs to share a name. Names are compared without
// regard to case because the files they name collide on case-insensitive file
// systems, and so would the URLs people type.
func (c *Config) validateAPINames(fail failer) {
	seen := map[string]int{}
	for i, api := range c.APIs {
		if !slices.Contains([]string{LangPython, LangRust, LangTypeScript, LangOpenAPI}, api.Language) {
			continue // reported by validate
		}
		if api.Language == LangRust && api.Name == "" {
			continue // named by the package in its Cargo.toml when extracted
		}
		name := api.EffectiveName()
		key := fmt.Sprintf("api[%d].name", i)
		derived := ""
		if api.Name == "" {
			derived = " (derived from the source path; set name to choose another)"
		}
		if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) || strings.HasPrefix(name, "@") {
			fail("%s: %q is not a usable API name%s; it is a file name and a URL segment, so it cannot be empty, start with @, or contain a path separator", key, name, derived)
			continue
		}
		folded := strings.ToLower(name)
		if first, dup := seen[folded]; dup {
			other := c.APIs[first].EffectiveName()
			if other == name {
				fail("%s: %q is already the name of api[%d]; every API needs its own name", key, name, first)
			} else {
				fail("%s: %q and the name %q of api[%d] are the same file and URL once case is ignored", key, name, other, first)
			}
			continue
		}
		seen[folded] = i
	}
}

// validateLegal checks the [legal] tables. Every value is checked here, so a
// mistake names its key and the values it accepts.
func (c *Config) validateLegal(fail failer) {
	l := c.Legal.License
	software, _, err := license.ParseExpression(l.Software)
	if err != nil {
		fail("legal.license.software: %v", err)
	}
	if l.Documentation != "" {
		if _, ok := license.Lookup(l.Documentation); !ok {
			fail("legal.license.documentation: %q is not a known license (known: %s)", l.Documentation, strings.Join(license.IDs(), ", "))
		}
	}
	for _, id := range sortedKeys(l.Files) {
		key := "legal.license.files." + id
		if !slices.Contains(software, id) {
			fail("%s: %s is not one of the software licenses (%s)", key, id, strings.Join(software, ", "))
		}
		if err := checkProjectFile(l.Files[id]); err != nil {
			fail("%s: %v", key, err)
		}
	}
	c.Legal.Cookies.validate(fail)
}

// Validate reports the problems of a [legal.cookies] table alone. It serves
// a member, which takes the table from its root's file.
func (l LegalCookies) Validate() error {
	var problems []error
	l.validate(func(format string, args ...any) {
		problems = append(problems, fmt.Errorf(format, args...))
	})
	return errors.Join(problems...)
}

func (l LegalCookies) validate(fail failer) {
	if contact := l.Contact; strings.ContainsAny(contact, "\r\n") || len([]rune(contact)) > 200 {
		fail("legal.cookies.contact: must be one line of at most 200 characters")
	} else if l.Policy && strings.TrimSpace(contact) == "" {
		fail("legal.cookies.contact: required with policy = true, so readers know whom to ask about the policy")
	}
}

// checkProjectFile accepts a relative path that stays inside the project.
func checkProjectFile(name string) error {
	switch {
	case name == "":
		return errors.New("the path is empty")
	case strings.HasPrefix(name, "/") || strings.Contains(name, `\`) || filepath.IsAbs(name):
		return fmt.Errorf("%q must be a relative path with forward slashes", name)
	}
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return fmt.Errorf("%q must stay inside the project", name)
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ValidateSiteURL reports the problems of site.url alone. It serves a
// member, which reads only some keys of its root's file.
func (c *Config) ValidateSiteURL() error {
	var problems []error
	c.validateSiteURL(func(format string, args ...any) {
		problems = append(problems, fmt.Errorf(format, args...))
	})
	return errors.Join(problems...)
}

// validateSiteURL checks the address of the site, which is also the address
// of a family member in its root's [[family.sites]].
func (c *Config) validateSiteURL(fail failer) {
	address := c.Site.URL
	if address == "" {
		return
	}
	u, err := url.Parse(address)
	switch {
	case err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "":
		fail("site.url: %q is not an http or https address", address)
	case !isASCII(u.Hostname()):
		fail("site.url: %s", nonASCIIHost(address, u))
	case u.User != nil:
		// A member's address in [[family.sites]] may not hold it either,
		// and the comparison of the two drops it.
		fail("site.url: %q holds user information; write the site's address without it", address)
	case strings.ContainsAny(address, "?#"):
		// The address is joined with file names (sitemap.xml, robots.txt),
		// and an empty query or fragment leaves no other trace.
		fail("site.url: %q holds a query or a fragment; write the site's address alone", address)
	case hasHiddenSegment(address):
		// The base path is the decoded path, so "%2F" would read as a
		// separator there and as part of a segment in the address; a
		// browser reads "\" as "/"; and an encoded dot segment climbs.
		fail("site.url: %q holds a backslash, an encoded slash, or an encoded dot segment; write the path with \"/\" and plain segments", address)
	}
}

func (c *Config) validateSite(fail failer) {
	s := c.Site
	c.validateSiteURL(fail)

	for _, file := range s.CSS {
		switch {
		case !isInside(file):
			fail("site.css: %q must be a file inside the project", file)
		case !strings.HasSuffix(file, ".css"):
			fail("site.css: %q must be a .css file", file)
		}
	}

	if strings.HasPrefix(s.Design, "git+") {
		if spec, err := source.Parse(s.Design); err != nil {
			fail("site.design: %v", err)
		} else if !strings.HasSuffix(spec.Sub, ".md") {
			fail("site.design: a git design names its DESIGN.md with #path, such as git+https://github.com/org/site@design-v1#brand/DESIGN.md")
		}
	}

	if !s.Logo.ShowsText() && !s.Logo.HasImage() {
		fail("site.logo.text: false hides the site title, so it needs site.logo.light or site.logo.dark")
	}

	sources := []struct{ key, value string }{
		{"site.content", s.Content},
		{"site.assets", s.Assets},
		{"site.components", s.Components},
		{"site.nuxt_project", s.NuxtProject},
	}
	if s.Content == "" {
		fail("site.content: required")
	}
	for _, src := range sources {
		// An application of the project's own may be the project itself.
		own := src.key == "site.nuxt_project" && src.value != "" && path.Clean(src.value) == "."
		if src.value != "" && !own && !isInside(src.value) {
			fail("%s: %q must be a directory inside the project", src.key, src.value)
		}
	}

	// The output directory is removed before it is written, so it must not be,
	// or hold, anything the project keeps.
	if !isInside(s.Output) {
		fail("site.output: %q must be a directory inside the project; it is removed before each build", s.Output)
		return
	}
	if contains(WorkspaceDir, s.Output) {
		fail("site.output: %q is inside %s, which is rewritten on every run", s.Output, WorkspaceDir)
	}
	for _, src := range sources {
		if src.value != "" && contains(s.Output, src.value) {
			fail("site.output: %q holds %s (%q), which a build would delete", s.Output, src.key, src.value)
		}
	}
	if s.NuxtProject == "" {
		return
	}
	// The output replaces what Nitro built, so it cannot be where Nitro
	// builds. The managed application builds inside the workspace.
	nitro := []string{path.Join(s.NuxtProject, ".output")}
	if c.Render.Mode != "static" && c.Render.Target == "cloudflare-pages" {
		nitro = append(nitro, path.Join(s.NuxtProject, "dist"))
	}
	for _, tree := range nitro {
		if contains(s.Output, tree) || contains(tree, s.Output) {
			fail("site.output: %q overlaps %q, where Nitro builds the application; choose another directory", s.Output, tree)
		}
	}
}

// ValidateFamily reports the problems of the [family] table alone, with the
// keys of [site] it is checked against. It serves a member, which reads only
// these keys of its root's file.
func (c *Config) ValidateFamily() error {
	var problems []error
	c.validateFamily(func(format string, args ...any) {
		problems = append(problems, fmt.Errorf(format, args...))
	})
	return errors.Join(problems...)
}

// validateFamily checks the [family] table. A member names its root and
// lists no sites; a root lists the members' addresses, which must lie below its
// own. The command checks a member against its root's table when it reads it.
func (c *Config) validateFamily(fail failer) {
	f := c.Family
	if f == nil {
		return
	}
	if f.Root == "" && len(f.Sites) == 0 && f.Bar == nil {
		fail("family: set root (a member) or [[family.sites]] or [family.bar] (a root)")
	}
	if f.Root != "" && len(f.Sites) > 0 {
		fail("family.root and family.sites: a member lists no sites; its root does")
	}
	if c.Site.URL == "" {
		fail("site.url: a family site needs its address")
	}
	if c.Site.NuxtProject != "" {
		fail("family: needs the managed application; an application of the project's own sets its header itself")
	}

	if f.IsMember() {
		spec, err := source.Parse(f.Root)
		switch {
		case err != nil:
			fail("family.root: %v", err)
		case spec.Kind != source.KindGit:
			fail("family.root: %q is not a Git repository; write it as git+https://github.com/org/site", f.Root)
		}
		if f.Switcher != nil && *f.Switcher {
			fail("family.switcher: a member can only turn the inherited menu off (switcher = false)")
		}
		if b := f.Bar; b != nil && b.Mark == "" && b.Label == "" && len(b.Links) == 0 {
			fail("family.bar: a member's bar replaces the contents of the inherited one, which cannot be removed; give it a mark, a label, or links")
		}
		if b := f.Bar; b != nil && (b.Sites || c.IsSet("family.bar.sites")) {
			fail("family.bar.sites: a key of the root (%s), whose bar lists the members; a member's own bar shows only its own links, so remove the key", f.Root)
		}
	} else {
		if f.Switcher != nil && *f.Switcher && len(f.Sites) == 0 {
			fail("family.switcher: the menu needs [[family.sites]]")
		}
		if strings.HasPrefix(c.Site.Design, "git+") {
			fail("site.design: a family root keeps its design in its own repository")
		}
	}

	if f.Bar != nil {
		c.validateFamilyBar(fail)
	}

	own := siteAddress(c.Site.URL)
	seen := map[string]int{}
	for i, site := range f.Sites {
		key := func(name string) string { return fmt.Sprintf("family.sites[%d].%s", i, name) }
		if site.Label == "" {
			fail("%s: required", key("label"))
		}
		if site.Icon != "" && !strings.HasPrefix(site.Icon, "i-") {
			fail("%s: %q is not an icon name; icon names start with i-, as in i-lucide-braces", key("icon"), site.Icon)
		}
		if site.URL == "" {
			fail("%s: required", key("url"))
			continue
		}
		u, err := url.Parse(site.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			fail("%s: %q is not an absolute http or https address", key("url"), site.URL)
			continue
		}
		if !isASCII(u.Hostname()) {
			fail("%s: %s", key("url"), nonASCIIHost(site.URL, u))
			continue
		}
		// A "?" or "#" cannot stand in a URL unescaped for anything else, and
		// an empty query or fragment leaves no other trace.
		if u.User != nil || strings.ContainsAny(site.URL, "?#") {
			fail("%s: %q holds user information, a query, or a fragment; write the site's address alone", key("url"), site.URL)
			continue
		}
		// Browsers read "\" as "/", so "..\" climbs out of the root's path
		// where the comparison below sees one segment.
		if hasHiddenSegment(site.URL) {
			fail("%s: %q holds a backslash, an encoded slash, or an encoded dot segment; write the path with \"/\" and plain segments", key("url"), site.URL)
			continue
		}
		address := NormalizeSiteURL(site.URL)
		if first, ok := seen[address]; ok {
			fail("%s: %q is the address of family.sites[%d] too", key("url"), site.URL, first)
		} else {
			seen[address] = i
		}
		if own == "" {
			// site.url is missing or malformed, which is reported above.
			continue
		}
		switch {
		case !sameOrigin(address, own):
			fail("%s: %q is not on the origin of site.url (%s)", key("url"), site.URL, c.Site.URL)
		case address == own || !strings.HasPrefix(address, own):
			fail("%s: %q must lie below the path of site.url (%s)", key("url"), site.URL, c.Site.URL)
		}
	}
}

// validateFamilyBar checks the links of [family.bar] by the rules a
// member's browser applies to the bar of the root's sites.json: each address
// is an absolute http or https address, since a relative one would resolve
// below each member's own path, and no address repeats among the links and
// the members that sites = true lists after them. The one gap is a host
// that url.Parse accepts and a browser refuses, such as malformed punycode.
func (c *Config) validateFamilyBar(fail failer) {
	b := c.Family.Bar
	seen := map[string]string{}
	for i, link := range b.Links {
		key := fmt.Sprintf("family.bar.links[%d]", i)
		if link.Label == "" {
			fail("%s.label: required", key)
		}
		if link.To == "" {
			fail("%s.to: required", key)
			continue
		}
		u, err := url.Parse(link.To)
		switch {
		case scriptScheme(link.To):
			fail("%s.to: %q runs script; write the full http or https address of a page", key, link.To)
			continue
		case err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || !validPort(u.Port()):
			fail("%s.to: %q is not an absolute http or https address; write the full address, such as %s",
				key, link.To, barExample(c.Site.URL, link.To))
			continue
		}
		if first, ok := seen[link.To]; ok {
			fail("%s.to: %q is the address of %s too; give each link its own address", key, link.To, first)
			continue
		}
		seen[link.To] = key
	}
	if !b.Sites {
		return
	}
	for i, site := range c.Family.Sites {
		if first, ok := seen[site.URL]; ok {
			fail("%s.to: %q is the address of family.sites[%d], which family.bar.sites = true lists in the bar too; remove the link or set sites = false",
				first, site.URL, i)
		}
	}
}

// validPort reports whether a URL's port, "" when it has none, is one a
// browser accepts: at most 65535.
func validPort(port string) bool {
	if port == "" {
		return true
	}
	n, err := strconv.Atoi(port)
	return err == nil && n <= 65535
}

// scriptScheme reports whether an address uses a scheme that runs script or
// embeds a document (javascript:, data:, vbscript:), read as a browser reads
// it: leading spaces and control characters dropped, tabs and line breaks
// dropped anywhere, and case ignored.
func scriptScheme(address string) bool {
	text := strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, address)
	text = strings.TrimLeftFunc(text, func(r rune) bool { return r <= 0x20 })
	lower := strings.ToLower(text)
	for _, scheme := range []string{"javascript:", "data:", "vbscript:"} {
		if strings.HasPrefix(lower, scheme) {
			return true
		}
	}
	return false
}

// barExample is the address a relative bar link most likely means: the link
// resolved against site.url, or against https://example.org/ without one.
func barExample(site, to string) string {
	base, err := url.Parse(site)
	if err != nil || base.Scheme == "" || base.Host == "" {
		base, _ = url.Parse("https://example.org/")
	}
	ref, err := url.Parse(to)
	if err != nil || (ref.Scheme != "" && ref.Scheme != "http" && ref.Scheme != "https") {
		return base.Scheme + "://" + base.Host + "/"
	}
	return base.ResolveReference(ref).String()
}

// nonASCIIHost says that an address has a host outside ASCII, written or
// percent-encoded, and names the host's ASCII form when asciiHost can give
// it. The sitemap, the robots file, and the links of llms.txt need one
// written form of each address, and hosts and browsers compare the ASCII one.
func nonASCIIHost(address string, u *url.URL) string {
	msg := fmt.Sprintf("%q has a host with non-ASCII characters; write the host in its ASCII form", address)
	if ascii, ok := asciiHost(u.Hostname()); ok {
		msg += ", " + ascii
	}
	return msg
}

// hasEncodedSlash reports whether an address holds "%2F" in either case.
func hasEncodedSlash(address string) bool {
	return strings.Contains(strings.ToLower(address), "%2f")
}

// hasHiddenSegment reports whether an address holds a backslash, written or
// encoded, an encoded slash, or a "." or ".." segment written with an encoded
// dot: forms read as a path separator or a dot segment, by a browser or by
// the base path, which is the decoded path.
func hasHiddenSegment(address string) bool {
	lower := strings.ToLower(address)
	if strings.Contains(lower, `\`) || strings.Contains(lower, "%5c") || hasEncodedSlash(address) {
		return true
	}
	for _, segment := range strings.Split(lower, "/") {
		if strings.Contains(segment, "%2e") {
			if dots := strings.ReplaceAll(segment, "%2e", "."); dots == "." || dots == ".." {
				return true
			}
		}
	}
	return false
}

// siteAddress is the normalized address of the site, or empty when it is not
// an absolute http or https address.
func siteAddress(address string) string {
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	return NormalizeSiteURL(address)
}

// sameOrigin reports whether two normalized addresses have one scheme and host.
func sameOrigin(a, b string) bool {
	origin := func(address string) string {
		u, err := url.Parse(address)
		if err != nil {
			return ""
		}
		return u.Scheme + "://" + u.Host
	}
	return origin(a) == origin(b)
}

func (c *Config) validateRender(fail failer) {
	r := c.Render
	if r.ContentRuntime == "d1" {
		if !r.IsCloudflare() {
			fail("render.content_runtime: \"d1\" requires a Cloudflare render.target")
		}
		if r.Mode == "static" {
			fail("render.content_runtime: \"d1\" is not used by a static site, which renders every page while building")
		}
		if c.Deploy.D1DatabaseID == "" {
			fail("deploy.d1_database_id: required with render.content_runtime = \"d1\" (create one with `wrangler d1 create <project_name>-content`)")
		}
	}
	if r.Mode == "ssr" && r.IsCloudflare() && r.ContentRuntime != "d1" {
		fail("render.content_runtime: must be \"d1\" for server rendering on Cloudflare, which cannot run native SQLite")
	}
	validateRouteRules(r.RouteRules, fail)
	// The server of a hybrid site on Cloudflare without D1 reads content only
	// from D1, so it serves just the pages it prerendered, and a page a rule
	// keeps from being prerendered answers 404. (A static build has no server;
	// Project.ValidateRoutes checks it, with the project's pages, and checks
	// the rules this leaves alone against the content pages.)
	if r.Mode != "static" && r.PrerendersEveryContentPage() {
		for _, pattern := range sortedKeys(r.RouteRules) {
			if r.RouteRules[pattern]["prerender"] == false && mayMatchContentPage(pattern) {
				fail("render.route_rules: %q sets prerender = false, but a hybrid site on Cloudflare renders the pages it does not prerender only with render.content_runtime = \"d1\"", pattern)
			}
		}
	}
	if r.OGImages {
		if r.Mode == "static" || !r.IsCloudflare() {
			fail("render.og_images: only for a hybrid or ssr site on a Cloudflare target; a Node server and a static build always render social images")
		}
		if !c.Site.OGImage.IsEnabled() {
			fail("render.og_images: site.og_image.enabled is false, so no page names a social image to render")
		}
	}
	if r.Mode == "ssr" && c.Search.Backend == "pagefind" {
		fail("search.backend: pagefind indexes prerendered pages, which render.mode = \"ssr\" does not produce")
	}
}

// mayMatchContentPage reports whether a route rule pattern can match a page,
// one that reads the content collection included: every page the theme
// renders does, because each one queries the site navigation
// (useSiteNavigation() in the theme's app/app.vue, which queries the content
// collection), so only the routes below a segment starting with "_" are left
// out, which belong to Nuxt and its modules (/_nuxt/, /_og/, /__nuxt_content/).
// A content file can have such an address too (docs/_foo.md is /_foo), so
// Project.ValidateRoutes checks those routes against the content pages.
// The payload of a page, _payload.json, is not left out: a static build writes
// it beside the page (the home page's is /_payload.json), so a rule that keeps
// it from being prerendered drops the file.
func mayMatchContentPage(pattern string) bool {
	if path.Base(pattern) == "_payload.json" {
		return true
	}
	return !strings.HasPrefix(strings.TrimLeft(pattern, "/"), "_")
}

func (c *Config) validateDeploy(fail failer) {
	d := c.Deploy
	switch d.Provider {
	case "cloudflare-pages", "cloudflare-workers":
		if d.ProjectName == "" {
			fail("deploy.project_name: required for %s", d.Provider)
		}
		if c.Render.Mode != "static" && c.Render.Target != d.Provider {
			fail("deploy.provider: %q must match render.target (%q) unless the site is static", d.Provider, c.Render.Target)
		}
	case "github-pages":
		if c.Render.Mode != "static" {
			fail("deploy.provider: GitHub Pages serves static sites only, and render.mode is %q", c.Render.Mode)
		}
	}

	if d.Repository == "" {
		if d.Path != "" {
			fail("deploy.path: only used with deploy.repository")
		}
		if len(d.Keep) > 0 {
			fail("deploy.keep: only used with deploy.repository")
		}
		return
	}
	if d.Provider != "github-pages" {
		fail("deploy.repository: only used with provider = \"github-pages\"")
	}
	if d.Branch == "" {
		fail("deploy.branch: required with deploy.repository; its contents are replaced by the site")
	}
	if d.Path != "" && !isInside(d.Path) {
		fail("deploy.path: %q must be a directory inside the branch", d.Path)
	}
	for _, keep := range d.Keep {
		if !isInside(keep) {
			fail("deploy.keep: %q must be a path inside the branch", keep)
		}
	}
}

func (c *Config) validatePython(fail failer) {
	p := c.Python
	if len(p.Packages) == 0 {
		return
	}
	if p.IndexPath == "" || !isIndexPath(p.IndexPath) {
		fail("python.index_path: %q must be a relative path such as \"simple\", without \"..\"; an empty one would overwrite the home page", p.IndexPath)
	}
	for i, pkg := range p.Packages {
		if pkg.Name == "" {
			fail("python.packages[%d].name: required", i)
		}
		if (pkg.Src == "") == (len(pkg.Prebuilt) == 0) {
			fail("python.packages[%d]: set exactly one of src or prebuilt", i)
		}
		if !isIndexPath(pkg.IndexPath) {
			fail("python.packages[%d].index_path: %q must be a relative path without \"..\"", i, pkg.IndexPath)
		}
		for j, artifact := range pkg.Prebuilt {
			if !sha256Hex.MatchString(artifact.SHA256) {
				fail("python.packages[%d].prebuilt[%d].sha256: must be 64 hexadecimal characters, the form pip compares (not a \"sha256-...\" string)", i, j)
			}
		}
	}
}

// isIndexPath accepts a relative path that cannot leave its parent. Empty is
// accepted and means the parent itself.
func isIndexPath(p string) bool {
	return !strings.HasPrefix(p, "/") && !strings.HasSuffix(p, "/") &&
		!strings.HasPrefix(p, "~") && !strings.ContainsAny(p, `\:`) &&
		p != "." && !slices.Contains(strings.Split(p, "/"), "..")
}

// isInside accepts a relative path naming something strictly below its parent.
func isInside(p string) bool {
	trimmed := strings.TrimSuffix(p, "/")
	return trimmed != "" && isIndexPath(trimmed) && path.Clean(trimmed) != "."
}

// contains reports whether child is parent or lies below it.
func contains(parent, child string) bool {
	parent, child = path.Clean(parent), path.Clean(child)
	return parent == child || strings.HasPrefix(child, parent+"/")
}
