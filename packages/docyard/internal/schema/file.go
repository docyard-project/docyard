package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/version"
)

// NewFile returns an empty file for language and API name with the fixed
// file-level fields (schema version, format, generator) set. Every extractor
// starts from it, so those fields are set in one place.
func NewFile(language, name string) File {
	return File{
		Docyard:   Version,
		Language:  language,
		Name:      name,
		Format:    Format,
		Generator: Generator{Name: "docyard-" + language, Version: version.Version},
		Items:     []Item{},
	}
}

// Marshal returns the canonical bytes of a file: two-space indentation, fields
// in struct order, no HTML escaping (generic signatures stay readable), and a
// trailing newline. The same file always produces the same bytes.
func Marshal(f File) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(f); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Decode parses a docs file strictly: the schema version must be Version and
// no field may be unknown. It does not run the semantic checks; see Validate.
func Decode(data []byte) (File, error) {
	var head struct {
		Docyard string `json:"docyard"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return File{}, fmt.Errorf("not a docs file: %w", err)
	}
	if head.Docyard != Version {
		return File{}, fmt.Errorf("unsupported docs file version %q (this docyard reads %q); extract again with this version", head.Docyard, Version)
	}
	var f File
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return File{}, fmt.Errorf("not a docs file: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return File{}, fmt.Errorf("not a docs file: trailing data after the JSON value")
	}
	return f, nil
}

// Normalize puts a file into canonical form. Extractors call it last, and
// need not get these details right themselves.
//
//   - Name, Path, and Parent of every item are derived from its ID.
//   - Missing ancestors, and the root item if absent, are added as synthesized
//     modules. File.Root defaults to the first id segment. The synthesized root
//     has subkind "package"; extractors emit their own root with the right
//     subkind ("crate", "library", "api").
//   - Items are sorted parents first, depth first; siblings sort by Order,
//     ties broken by their position in the input, and Order is renumbered
//     0..n-1. An extractor that sets no Order gets input order.
//   - Items is never nil.
//
// Normalize does not drop or merge items, so duplicate ids remain for Check to
// report.
func Normalize(f *File) {
	if f.Items == nil {
		f.Items = []Item{}
	}
	for i := range f.Items {
		it := &f.Items[i]
		if names, err := Names(it.ID); err == nil {
			it.Name = names[len(names)-1]
			it.Path = names
			it.Parent = ParentID(it.ID)
		}
	}
	if f.Root == "" && len(f.Items) > 0 {
		f.Root = strings.SplitN(f.Items[0].ID, ".", 2)[0]
	}

	have := make(map[string]bool, len(f.Items))
	for _, it := range f.Items {
		have[it.ID] = true
	}
	type entry struct {
		item Item
		idx  int
	}
	// A synthesized ancestor sorts just before the first item that needed it.
	var added []entry
	for i := 0; i < len(f.Items); i++ {
		for id := f.Items[i].Parent; id != ""; id = ParentID(id) {
			if have[id] {
				break
			}
			have[id] = true
			added = append(added, entry{synthesizedModule(id), i * 2})
		}
	}
	if f.Root != "" && !have[f.Root] {
		added = append(added, entry{synthesizedModule(f.Root), -1})
	}

	var entries []entry
	for i, it := range f.Items {
		entries = append(entries, entry{it, i*2 + 1})
	}
	entries = append(entries, added...)
	children := map[string][]entry{}
	var roots []entry
	for _, e := range entries {
		if e.item.Parent == "" {
			roots = append(roots, e)
		} else {
			children[e.item.Parent] = append(children[e.item.Parent], e)
		}
	}
	less := func(s []entry) func(i, j int) bool {
		return func(i, j int) bool {
			if s[i].item.Order != s[j].item.Order {
				return s[i].item.Order < s[j].item.Order
			}
			return s[i].idx < s[j].idx
		}
	}
	out := make([]Item, 0, len(entries))
	var walk func(level []entry)
	walk = func(level []entry) {
		sort.SliceStable(level, less(level))
		for n, e := range level {
			e.item.Order = n
			out = append(out, e.item)
			walk(children[e.item.ID])
		}
	}
	walk(roots)
	f.Items = out
}

func synthesizedModule(id string) Item {
	names, _ := Names(id)
	it := Item{ID: id, Kind: KindModule, Synthesized: true}
	if len(names) > 0 {
		it.Name = names[len(names)-1]
		it.Path = names
		it.Parent = ParentID(id)
	}
	if it.Parent == "" {
		it.Subkind = "package"
	}
	return it
}

// ProjectPath returns file, relative to base (or absolute), as a path relative
// to the project root with forward slashes, the form Source.File takes. With an
// empty root the path is only slash-normalized; a file outside the root gives
// "".
func ProjectPath(root, base, file string) string {
	if root == "" {
		return filepath.ToSlash(file)
	}
	abs := file
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(base, abs)
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	return filepath.ToSlash(rel)
}

// SourceURLPlaceholders lists the placeholders a source URL template may use.
var SourceURLPlaceholders = []string{"{path}", "{line}", "{rev}"}

// CheckSourceURLTemplate reports why tmpl is not a usable source URL template:
// an http or https URL that contains {path} and no placeholder other than
// {path}, {line}, and {rev}.
func CheckSourceURLTemplate(tmpl string) error {
	stripped := tmpl
	for _, p := range SourceURLPlaceholders {
		stripped = strings.ReplaceAll(stripped, p, "x")
	}
	if strings.ContainsAny(stripped, "{}") {
		return fmt.Errorf("%q has a placeholder other than %s", tmpl, strings.Join(SourceURLPlaceholders, ", "))
	}
	if !strings.Contains(tmpl, "{path}") {
		return fmt.Errorf("%q does not contain {path}", tmpl)
	}
	u, err := url.Parse(stripped)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("%q is not an http or https URL", tmpl)
	}
	return nil
}

// ExpandSourceURL fills a source URL template. The path keeps its slashes and
// has every other reserved character escaped.
func ExpandSourceURL(tmpl, path string, line int, rev string) string {
	segs := strings.Split(path, "/")
	for i, s := range segs {
		segs[i] = url.PathEscape(s)
	}
	r := strings.NewReplacer(
		"{path}", strings.Join(segs, "/"),
		"{line}", strconv.Itoa(line),
		"{rev}", url.PathEscape(rev),
	)
	return r.Replace(tmpl)
}

// ApplySourceURLs sets Source.URL on every item from the file's Repository
// template. A template that needs {rev} while Rev is empty is reported once as
// a warning in Diagnostics and leaves the URLs empty.
func ApplySourceURLs(f *File) {
	repo := f.Repository
	if repo == nil || repo.URL == "" {
		return
	}
	if strings.Contains(repo.URL, "{rev}") && repo.Rev == "" {
		f.Diagnostics = append(f.Diagnostics, Diagnostic{
			Level:   LevelWarning,
			Message: "source links need a revision, and none could be determined; source URLs are left out",
		})
		return
	}
	for i := range f.Items {
		if s := f.Items[i].Source; s != nil {
			s.URL = ExpandSourceURL(repo.URL, s.File, s.Line, repo.Rev)
		}
	}
}
