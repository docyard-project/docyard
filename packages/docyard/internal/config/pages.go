package config

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/legal"
)

// pageExtensions are the files the theme's content collection reads as pages
// (the include glob of templates/site/content.config.ts).
var pageExtensions = map[string]bool{".md": true, ".qmd": true, ".ipynb": true, ".mdoc": true, ".markdoc": true}

var (
	// A version-like name keeps its numbers: "1.2.x", "2024".
	versionLikeName = regexp.MustCompile(`^\d+(?:\.\d+)*(?:\.x)?$`)
	numberPrefix    = regexp.MustCompile(`^\d+\.`)
	indexName       = regexp.MustCompile(`^index(\.draft)?$`)
	draftSuffix     = regexp.MustCompile(`\.draft$`)
	unslugged       = regexp.MustCompile(`[^\w\s$*_+~.()'"!\-:@]+`)
	whitespace      = regexp.MustCompile(`\s+`)
)

// slugReplacements are the characters the slug of a path segment spells out
// before it drops the ones a slug does not keep.
var slugReplacements = map[rune]string{
	'$': "dollar", '%': "percent", '&': "and", '<': "less", '>': "greater", '|': "or",
	'ß': "ss", 'Æ': "AE", 'æ': "ae", 'Ð': "D", 'ð': "d", 'Þ': "TH", 'þ': "th", 'Œ': "OE", 'œ': "oe",
}

func init() {
	for letters, plain := range map[string]string{
		"ÀÁÂÃÄÅĀĂĄ": "A", "àáâãäåāăą": "a", "ÇĆČ": "C", "çćč": "c", "ĎĐ": "D", "ďđ": "d",
		"ÈÉÊËĒĖĘĚ": "E", "èéêëēėęě": "e", "ĞĢ": "G", "ğģ": "g", "ÌÍÎÏĨĪĮİ": "I", "ìíîïĩīįı": "i",
		"ĶĻĽŁ": "L", "ķļľł": "l", "ÑŃŅŇ": "N", "ñńņň": "n", "ÒÓÔÕÖØŌŐ": "O", "òóôõöøōő": "o",
		"ŔŘ": "R", "ŕř": "r", "ŚŞŠ": "S", "śşš": "s", "ŢŤ": "T", "ţť": "t", "ÙÚÛÜŨŪŮŰŲ": "U", "ùúûüũūůűų": "u",
		"ÝŶŸ": "Y", "ýÿŷ": "y", "ŹŻŽ": "Z", "źżž": "z",
	} {
		for _, r := range letters {
			slugReplacements[r] = plain
		}
	}
}

// slugify spells a path segment the way the content collection does: lower
// case, with spaces and hyphens as hyphens, and without the characters a slug
// does not keep. Only the Latin letters have their plain spelling here; any
// other character that the collection spells out is dropped.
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

// refineSegment drops the ordering number of a path segment ("2.docs" is
// "docs") and turns an index file into the directory itself.
func refineSegment(name string) string {
	if versionLikeName.MatchString(name) {
		return name
	}
	name = numberPrefix.ReplaceAllString(name, "")
	name = indexName.ReplaceAllString(name, "")
	return draftSuffix.ReplaceAllString(name, "")
}

// ContentAddress is the address the content collection gives the page in the
// file rel, a slash-separated path below the content directory, or false when
// the collection does not read the file.
func ContentAddress(rel string) (string, bool) {
	ext := path.Ext(rel)
	if !pageExtensions[ext] || ext == rel {
		return "", false
	}
	segments := strings.Split(strings.TrimSuffix(rel, ext), "/")
	for i, segment := range segments {
		segments[i] = slugify(refineSegment(segment))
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

// siteAddresses are the addresses of the pages a build writes.
type siteAddresses struct {
	// pages are the addresses of single pages.
	pages []string
	// subtrees are addresses whose page and every page below are written.
	subtrees []string
}

// addresses lists the pages a build of the project writes: the content files
// (as the content collection maps them), the home page, the blog and papers
// listings, the pages the command generates, and the API pages. It reports
// false when the project has pages it cannot know from its files: an
// application of its own, or the content of other versions.
func (p *Project) addresses() (siteAddresses, bool, error) {
	c := p.Config
	if c.Site.NuxtProject != "" || c.Versions != nil {
		return siteAddresses{}, false, nil
	}
	set := siteAddresses{pages: []string{"/", "/blog", "/papers"}}
	// The license page has a card for each license the project declares or
	// keeps a file for.
	licenses, _ := legal.Licenses(p.Root)
	if l := c.Legal.License; l.Page && (l.Software != "" || l.Documentation != "" || len(licenses) > 0) {
		set.pages = append(set.pages, "/legal/license")
	}
	if c.Legal.Cookies.Policy {
		set.pages = append(set.pages, "/legal/cookies")
	}
	for _, api := range c.APIs {
		set.subtrees = append(set.subtrees, "/api/"+api.EffectiveName())
	}

	content := filepath.Join(p.Root, c.Site.Content)
	skip := map[string]bool{}
	for _, glob := range c.Site.ContentExclude() {
		skip[strings.TrimSuffix(glob, "/**")] = true
	}
	err := filepath.WalkDir(content, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) && file == content {
				return nil
			}
			return err
		}
		rel, err := filepath.Rel(content, file)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == ".git" || rel == WorkspaceDir || d.Name() == "node_modules" || skip[rel] {
				return filepath.SkipDir
			}
			return nil
		}
		if address, ok := ContentAddress(rel); ok {
			set.pages = append(set.pages, address)
		}
		return nil
	})
	if err != nil {
		return siteAddresses{}, false, fmt.Errorf("reading the pages in %s: %w", content, err)
	}
	sort.Strings(set.pages)
	return set, true, nil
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
	parts := segments(pattern)
	for i, segment := range parts {
		if strings.HasPrefix(segment, "**") {
			return true
		}
		if i >= len(address) || !segmentMatches(segment, address[i]) {
			return false
		}
	}
	return len(parts) == len(address)
}

func segmentMatches(pattern, segment string) bool {
	return pattern == "*" || strings.HasPrefix(pattern, ":") || pattern == segment
}

// patternReaches reports whether a route rule pattern matches the page at the
// address with the given segments or a page below it.
func patternReaches(pattern string, address []string) bool {
	parts := segments(pattern)
	for i, segment := range parts {
		if strings.HasPrefix(segment, "**") || i >= len(address) {
			return true
		}
		if !segmentMatches(segment, address[i]) {
			return false
		}
	}
	return len(parts) == len(address)
}

// firstPage returns the address of a page a route rule pattern matches, the
// page itself or its payload (the _payload.json file beside it).
func (s siteAddresses) firstPage(pattern string) (string, bool) {
	for _, page := range s.pages {
		address, payload := segments(page), []string{"_payload.json"}
		if page != "/" {
			payload = append(slices.Clone(address), "_payload.json")
		}
		if patternMatches(pattern, address) || patternMatches(pattern, payload) {
			return page, true
		}
	}
	for _, subtree := range s.subtrees {
		if patternReaches(pattern, segments(subtree)) {
			return subtree, true
		}
	}
	return "", false
}

// ValidateRoutes reports the route rules of a static build that keep a page
// from being prerendered, which needs the project's files; a static build
// serves only the pages it prerenders.
func (p *Project) ValidateRoutes() error {
	r := p.Config.Render
	if r.Mode != "static" {
		return nil
	}
	set, known, err := p.addresses()
	if err != nil {
		return err
	}
	const reason = "a static build serves only the pages it prerenders; render.mode = \"hybrid\" renders the others on request (with render.content_runtime = \"d1\" on Cloudflare)"
	var problems []string
	for _, pattern := range sortedKeys(r.RouteRules) {
		if r.RouteRules[pattern]["prerender"] != false {
			continue
		}
		if known {
			if page, ok := set.firstPage(pattern); ok {
				problems = append(problems, fmt.Sprintf("render.route_rules: %q sets prerender = false, but it matches the page %q, and %s", pattern, page, reason))
			}
		} else if mayMatchContentPage(pattern) {
			problems = append(problems, fmt.Sprintf("render.route_rules: %q sets prerender = false, but %s", pattern, reason))
		}
	}
	sort.Strings(problems)
	if len(problems) > 0 {
		return fmt.Errorf("%s:\n%s", p.ConfigPath, strings.Join(problems, "\n"))
	}
	return nil
}
