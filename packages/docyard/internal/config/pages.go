package config

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/contentfile"
	"github.com/docyard-project/docyard/packages/docyard/internal/legal"
)

// PageExtensions lists the file extensions of pages.
func PageExtensions() []string {
	return contentfile.Extensions()
}

var (
	// A version-like name keeps its numbers: "1.2.x", "2024".
	versionLikeName = regexp.MustCompile(`^\d+(?:\.\d+)*(?:\.x)?$`)
	indexName       = regexp.MustCompile(`^index(\.draft)?$`)
	draftSuffix     = regexp.MustCompile(`\.draft$`)
	unslugged       = regexp.MustCompile(`[^\w\s$*_+~.()'"!\-:@]+`)
	whitespace      = regexp.MustCompile(`\s+`)
)

// slugReplacements are the ASCII characters the slug of a path segment spells
// out before it drops the ones a slug does not keep.
var slugReplacements = map[rune]string{
	'$': "dollar", '%': "percent", '&': "and", '<': "less", '>': "greater", '|': "or",
}

// slugify spells an ASCII path segment the way the content collection does:
// lower case, with spaces and hyphens as hyphens, and without the characters a
// slug does not keep.
func slugify(s string) string {
	var b strings.Builder
	for _, r := range s {
		spelled := string(r)
		if plain, ok := slugReplacements[r]; ok {
			spelled = plain
		}
		if spelled == "-" {
			spelled = " "
		}
		b.WriteString(unslugged.ReplaceAllString(spelled, ""))
	}
	slug := whitespace.ReplaceAllString(strings.TrimSpace(b.String()), "-")
	return strings.ToLower(slug)
}

// unknownSegment stands for a path segment whose address the command cannot
// compute: one with a character beyond printable ASCII, which the collection
// spells with a table of some 640 characters (and with its own idea of white
// space), or a colon, which splits the path. It matches any pattern segment,
// so a rule that might match the page is rejected rather than missed. It is
// not a character an address can hold. It stands for any number of segments,
// none included, because the collection may spell the name as nothing or as
// several segments.
const unknownSegment = "?"

// spellable reports whether the address of a path segment can be computed.
func spellable(segment string) bool {
	for _, r := range segment {
		if r < 0x20 || r > 0x7e || r == ':' {
			return false
		}
	}
	return true
}

// refineSegment drops the ordering number of a path segment ("2.docs" is
// "docs") and turns an index file into the directory itself.
func refineSegment(name string) string {
	if versionLikeName.MatchString(name) {
		return name
	}
	name = contentfile.WithoutOrder(name)
	name = indexName.ReplaceAllString(name, "")
	return draftSuffix.ReplaceAllString(name, "")
}

// ContentAddress is the address the content collection gives the page in the
// file rel, a slash-separated path below the content directory, or false when
// the collection does not read the file. A segment that cannot be computed
// (see unknownSegment) is "?".
func ContentAddress(rel string) (string, bool) {
	ext := path.Ext(rel)
	if !contentfile.IsPage(ext) || ext == rel {
		return "", false
	}
	segments := strings.Split(strings.TrimSuffix(rel, ext), "/")
	for i, segment := range segments {
		if spellable(segment) {
			segments[i] = slugify(refineSegment(segment))
		} else {
			segments[i] = unknownSegment
		}
	}
	address := strings.TrimSuffix(strings.Join(segments, "/"), "/")
	return "/" + strings.TrimPrefix(address, "/"), true
}

// ContentExclude lists the directories below the content directory, as globs,
// that the content collection leaves out: the output, the static files, and
// the components.
func (s Site) ContentExclude() []string {
	var exclude []string
	content := path.Clean(s.Content)
	for _, dir := range []string{s.Output, s.Assets, s.Components} {
		if dir == "" {
			continue
		}
		if rel, ok := strings.CutPrefix(path.Clean(dir), content+"/"); ok {
			exclude = append(exclude, rel+"/**")
		}
	}
	return exclude
}

// page is a page of the site: its address and, for a content file, the file
// that gives it, as a path from the project's root.
type page struct {
	address, file string
}

// siteAddresses are the addresses of what a build writes.
type siteAddresses struct {
	// pages are single pages.
	pages []page
	// subtrees are addresses whose page and every page below are written.
	subtrees []string
	// files are the addresses of files that are not pages.
	files []string
	// markdown is set when each page, and the index of each API, is also
	// written as Markdown at its address plus ".md".
	markdown bool
}

// markdownAddress is the address of the Markdown of the page at address, as
// the theme's markdownAddress gives it.
func markdownAddress(address string) string {
	if address == "/" {
		return "/index.md"
	}
	return address + ".md"
}

// addresses lists what a static build of the project writes: the content
// files (as the content collection maps them), the home page, the blog and
// papers listings, the pages the command generates, the API pages, the
// Markdown of each page, and the generated files that are not pages. A
// page's front matter can turn its Markdown off or on, and the LLM files on;
// these follow the site's settings, which is what most pages do. It reports
// false when the project has pages it cannot know from its files: an
// application of its own, or the content of other versions.
func (p *Project) addresses() (siteAddresses, bool, error) {
	c := p.Config
	if c.Site.NuxtProject != "" || c.Versions != nil {
		return siteAddresses{}, false, nil
	}
	set := siteAddresses{
		pages:    []page{{address: "/"}, {address: "/blog"}, {address: "/papers"}},
		files:    slices.Clone(c.Render.Prerender),
		markdown: c.Site.WantsMarkdownPages(),
	}
	if c.Site.WantsLLMs() {
		set.files = append(set.files, "/llms.txt", "/llms-full.txt")
	}
	set.files = append(set.files, "/blog/rss.xml")
	// The sitemap needs the site URL, and robots.txt, which names it, the
	// root of a host; a project's own robots.txt is copied as it is.
	if c.Site.WantsSitemap() && c.Site.URL != "" {
		set.files = append(set.files, "/sitemap.xml")
		// A family root's sitemap.xml is the family's index, and this file
		// lists the root's own pages.
		if c.Family.IsRoot() {
			set.files = append(set.files, "/sitemap_pages.xml")
		}
		if c.Site.BasePath() == "/" {
			set.files = append(set.files, "/robots.txt")
		}
	}
	if c.Family.IsRoot() {
		set.files = append(set.files, "/sites.json")
	}
	if c.Site.Assets != "" {
		if _, err := os.Stat(filepath.Join(p.Root, c.Site.Assets, "robots.txt")); err == nil {
			set.files = append(set.files, "/robots.txt")
		}
	}
	// The license page has a card for each license the project declares or
	// keeps a file for.
	licenses, _ := legal.Licenses(p.Root)
	if l := c.Legal.License; l.Page && (l.Software != "" || l.Documentation != "" || len(licenses) > 0) {
		set.pages = append(set.pages, page{address: "/legal/license"})
	}
	if c.Legal.Cookies.Policy {
		set.pages = append(set.pages, page{address: "/legal/cookies"})
	}
	for _, api := range c.APIs {
		set.subtrees = append(set.subtrees, "/api/"+api.EffectiveName())
	}

	content, err := p.contentPages()
	if err != nil {
		return siteAddresses{}, false, err
	}
	set.pages = append(set.pages, content...)
	sortPages(set.pages)
	return set, true, nil
}

// contentPages lists the pages of the content files in site.content, at the
// addresses the content collection gives them.
func (p *Project) contentPages() ([]page, error) {
	c := p.Config
	content := filepath.Join(p.Root, c.Site.Content)
	skip := map[string]bool{}
	for _, glob := range c.Site.ContentExclude() {
		skip[strings.TrimSuffix(glob, "/**")] = true
	}
	var pages []page
	err := walkContent(content, "", skip, nil, func(rel string) {
		if address, ok := ContentAddress(rel); ok {
			pages = append(pages, page{address, path.Join(c.Site.Content, rel)})
		}
	})
	if err != nil {
		return nil, fmt.Errorf("reading the pages in %s: %w", content, err)
	}
	sortPages(pages)
	return pages, nil
}

func sortPages(pages []page) {
	sort.Slice(pages, func(i, j int) bool {
		a, b := pages[i], pages[j]
		return a.address < b.address || a.address == b.address && a.file < b.file
	})
}

// walkContent calls visit with the slash-separated path, below root, of every
// file under root/rel. It follows symbolic links, as the content collection's
// file search does, but not into a directory it is already inside. A missing
// root has no files.
func walkContent(root, rel string, skip map[string]bool, inside []string, visit func(rel string)) error {
	dir := filepath.Join(root, filepath.FromSlash(rel))
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if slices.Contains(inside, real) {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	inside = append(inside, real)
	for _, entry := range entries {
		child := path.Join(rel, entry.Name())
		info, err := os.Stat(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue // a link to nothing
		}
		switch {
		case info.IsDir():
			if child == ".git" || child == WorkspaceDir || entry.Name() == "node_modules" || skip[child] {
				continue
			}
			if err := walkContent(root, child, skip, inside, visit); err != nil {
				return err
			}
		default:
			visit(child)
		}
	}
	return nil
}

// segments splits an address or a route rule pattern into path segments; the
// home page has one, empty, segment.
func segments(route string) []string {
	return strings.Split(strings.Trim(route, "/"), "/")
}

// patternMatches reports whether a route rule pattern matches the address
// with the given segments, as Nitro's route matcher does: * is one segment,
// ** is any number of segments (none included), and :name is one segment.
func patternMatches(pattern string, address []string) bool {
	return matchSegments(segments(pattern), address, false)
}

// patternReaches reports whether a route rule pattern matches the page at the
// address with the given segments or a page below it.
func patternReaches(pattern string, address []string) bool {
	return matchSegments(segments(pattern), address, true)
}

// matchSegments matches pattern segments against address segments. With
// descendants, a pattern that goes on past the address matches a page below
// it. An unknown segment stands for any number of segments, none included:
// a name the collection spells as nothing (an emoji) is no segment, and one
// with a colon is more than one.
func matchSegments(pattern, address []string, descendants bool) bool {
	// Every state is a pair of positions, so the answers are kept: several
	// unknown segments would otherwise try the same pair over and over.
	known := map[[2]int]bool{}
	var match func(i, j int) bool
	match = func(i, j int) bool {
		if i == len(pattern) {
			return !slices.ContainsFunc(address[j:], func(s string) bool { return s != unknownSegment })
		}
		if strings.HasPrefix(pattern[i], "**") {
			return true
		}
		if j == len(address) {
			return descendants
		}
		key := [2]int{i, j}
		if answer, ok := known[key]; ok {
			return answer
		}
		var answer bool
		if address[j] == unknownSegment {
			answer = match(i, j+1) || match(i+1, j)
		} else {
			answer = segmentMatches(pattern[i], address[j]) && match(i+1, j+1)
		}
		known[key] = answer
		return answer
	}
	return match(0, 0)
}

func segmentMatches(pattern, segment string) bool {
	return pattern == "*" || strings.HasPrefix(pattern, ":") || pattern == segment
}

// firstMatch describes a page or file that a route rule pattern matches: a
// page itself, its payload (the _payload.json file beside it), or its
// Markdown, the pages below an API, or a generated file.
func (s siteAddresses) firstMatch(pattern string) (string, bool) {
	for _, p := range s.pages {
		address, payload := segments(p.address), []string{"_payload.json"}
		if p.address != "/" {
			payload = append(slices.Clone(address), "_payload.json")
		}
		if s.markdown && !patternMatches(pattern, address) && !patternMatches(pattern, payload) &&
			patternMatches(pattern, segments(markdownAddress(p.address))) {
			if p.file != "" && strings.Contains(p.address, unknownSegment) {
				return fmt.Sprintf("may match the Markdown of the page from %s, whose address the command cannot work out", p.file), true
			}
			return fmt.Sprintf("matches the Markdown of the page %q", p.address), true
		}
		if patternMatches(pattern, address) || patternMatches(pattern, payload) {
			switch {
			case strings.Contains(p.address, unknownSegment):
				return fmt.Sprintf("may match the page from %s, whose address the command cannot work out", p.file), true
			case p.file != "":
				return fmt.Sprintf("matches the page %q (from %s)", p.address, p.file), true
			}
			return fmt.Sprintf("matches the page %q", p.address), true
		}
	}
	for _, subtree := range s.subtrees {
		if patternReaches(pattern, segments(subtree)) {
			return fmt.Sprintf("matches the page %q", subtree), true
		}
		// The index's Markdown sits beside the API's folder; the Markdown
		// of the pages below it is inside, which patternReaches covers.
		if s.markdown && patternMatches(pattern, segments(markdownAddress(subtree))) {
			return fmt.Sprintf("matches the Markdown of the page %q", subtree), true
		}
	}
	for _, file := range s.files {
		if patternMatches(pattern, segments(file)) {
			return fmt.Sprintf("matches the file %q", file), true
		}
	}
	return "", false
}

// RouteRulesError lists the route rules of a static build that keep a page or
// a generated file from being written.
type RouteRulesError struct {
	Problems []string
}

func (e *RouteRulesError) Error() string { return strings.Join(e.Problems, "\n") }

// ValidateRoutes reports the route rules that keep a page from being
// prerendered where nothing serves a page that was not, which needs the
// project's files: a static build, and a hybrid site on Cloudflare without D1.
// Config.validate already rejects the hybrid site's rules for any route but
// Nuxt's own (see mayMatchContentPage); a content file can have an address
// below a segment starting with "_" as well, so those rules are checked here
// against the content pages. The error is a *RouteRulesError.
func (p *Project) ValidateRoutes() error {
	r := p.Config.Render
	if !r.PrerendersEveryContentPage() {
		return nil
	}
	static := r.Mode == "static"
	var patterns []string
	for _, pattern := range sortedKeys(r.RouteRules) {
		if r.RouteRules[pattern]["prerender"] == false {
			patterns = append(patterns, pattern)
		}
	}
	if len(patterns) == 0 {
		return nil
	}
	var set siteAddresses
	known := false
	reason := "a hybrid site on Cloudflare renders the pages it does not prerender only with render.content_runtime = \"d1\""
	if static {
		var err error
		if set, known, err = p.addresses(); err != nil {
			return err
		}
		reason = "a static build serves only what it prerenders; render.mode = \"hybrid\" renders the others on request (with render.content_runtime = \"d1\" on Cloudflare)"
	}
	// Without every page of the project, a rule counts as a page's unless it
	// is for a route of Nuxt's own; such a rule counts when a content page
	// has its address all the same.
	var content *siteAddresses
	var problems []string
	for _, pattern := range patterns {
		switch {
		case known:
			if what, ok := set.firstMatch(pattern); ok {
				problems = append(problems, fmt.Sprintf("render.route_rules: %q sets prerender = false, but it %s, and %s", pattern, what, reason))
			}
		case mayMatchContentPage(pattern):
			// Config.validate reports the hybrid site's rule.
			if static {
				problems = append(problems, fmt.Sprintf("render.route_rules: %q sets prerender = false, but %s", pattern, reason))
			}
		default:
			if content == nil {
				pages, err := p.contentPages()
				if err != nil {
					return err
				}
				content = &siteAddresses{pages: pages}
			}
			if what, ok := content.firstMatch(pattern); ok {
				problems = append(problems, fmt.Sprintf("render.route_rules: %q sets prerender = false, but it %s, and %s", pattern, what, reason))
			}
		}
	}
	if len(problems) > 0 {
		return &RouteRulesError{Problems: problems}
	}
	return nil
}
