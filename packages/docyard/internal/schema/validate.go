package schema

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"
)

//go:embed docs.schema.json
var docsSchema []byte

// JSONSchema returns the JSON Schema (draft 2020-12) of a version 2 docs file,
// for editors and other tools.
func JSONSchema() []byte { return docsSchema }

// maxProblems caps the problems one validation reports.
const maxProblems = 40

// Validate reports whether data is a conforming version 2 docs file. It
// checks the JSON Schema, then the rules JSON Schema cannot state (see Check).
// The error lists every problem found, up to a limit.
func Validate(data []byte) error {
	var doc any
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("not JSON: %w", err)
	}
	if m, ok := doc.(map[string]any); ok {
		if v, _ := m["docyard"].(string); v != Version {
			return fmt.Errorf("unsupported docs file version %q (this docyard reads %q); extract again with this version", v, Version)
		}
	}
	var root map[string]any
	if err := json.Unmarshal(docsSchema, &root); err != nil {
		return fmt.Errorf("embedded schema: %w", err)
	}
	v := &schemaValidator{root: root, patterns: map[string]*regexp.Regexp{}}
	v.validate("", root, doc)
	if len(v.problems) > 0 {
		return joinProblems(v.problems)
	}
	f, err := Decode(data)
	if err != nil {
		return err
	}
	return Check(f)
}

// ValidateFile validates the canonical encoding of f.
func ValidateFile(f File) error {
	b, err := Marshal(f)
	if err != nil {
		return err
	}
	return Validate(b)
}

func joinProblems(problems []string) error {
	var errs []error
	for i, p := range problems {
		if i == maxProblems {
			errs = append(errs, fmt.Errorf("... and %d more", len(problems)-maxProblems))
			break
		}
		errs = append(errs, errors.New(p))
	}
	return errors.Join(errs...)
}

// schemaValidator checks a decoded JSON value against the subset of JSON
// Schema that docs.schema.json uses: type, properties, required,
// additionalProperties (false), items, enum, const, pattern, minLength,
// minimum, minItems, uniqueItems, and local $ref into $defs.
type schemaValidator struct {
	root     map[string]any
	patterns map[string]*regexp.Regexp
	problems []string
}

func (v *schemaValidator) fail(at, format string, args ...any) {
	if at == "" {
		at = "/"
	}
	v.problems = append(v.problems, at+": "+fmt.Sprintf(format, args...))
}

func (v *schemaValidator) validate(at string, schema map[string]any, value any) {
	if ref, ok := schema["$ref"].(string); ok {
		name, found := strings.CutPrefix(ref, "#/$defs/")
		defs, _ := v.root["$defs"].(map[string]any)
		target, _ := defs[name].(map[string]any)
		if !found || target == nil {
			v.fail(at, "schema bug: unresolvable $ref %q", ref)
			return
		}
		v.validate(at, target, value)
		return
	}
	if want, ok := schema["type"].(string); ok && !v.typeMatches(want, value) {
		v.fail(at, "want %s, got %s", want, jsonType(value))
		return
	}
	if c, ok := schema["const"]; ok && c != value {
		v.fail(at, "must be %v", c)
	}
	if list, ok := schema["enum"].([]any); ok && !slices.Contains(list, value) {
		v.fail(at, "%v is not one of %s", value, enumList(list))
	}
	switch x := value.(type) {
	case string:
		if n, ok := schema["minLength"].(float64); ok && float64(len([]rune(x))) < n {
			v.fail(at, "must not be empty")
		}
		if p, ok := schema["pattern"].(string); ok {
			re := v.patterns[p]
			if re == nil {
				var err error
				if re, err = regexp.Compile(p); err != nil {
					v.fail(at, "schema bug: pattern %q: %v", p, err)
					return
				}
				v.patterns[p] = re
			}
			if !re.MatchString(x) {
				v.fail(at, "%q does not match %s", x, p)
			}
		}
	case float64:
		if n, ok := schema["minimum"].(float64); ok && x < n {
			v.fail(at, "%v is below the minimum %v", x, n)
		}
	case []any:
		if n, ok := schema["minItems"].(float64); ok && float64(len(x)) < n {
			v.fail(at, "needs at least %v items", n)
		}
		if u, _ := schema["uniqueItems"].(bool); u {
			seen := map[string]bool{}
			for _, e := range x {
				k := fmt.Sprint(e)
				if seen[k] {
					v.fail(at, "duplicate item %q", k)
				}
				seen[k] = true
			}
		}
		if items, ok := schema["items"].(map[string]any); ok {
			for i, e := range x {
				v.validate(fmt.Sprintf("%s/%d", at, i), items, e)
			}
		}
	case map[string]any:
		props, _ := schema["properties"].(map[string]any)
		if req, ok := schema["required"].([]any); ok {
			for _, r := range req {
				if _, present := x[r.(string)]; !present {
					v.fail(at, "missing required field %q", r)
				}
			}
		}
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			sub, known := props[k].(map[string]any)
			if !known {
				if ap, ok := schema["additionalProperties"].(bool); ok && !ap {
					v.fail(at, "unknown field %q", k)
				}
				continue
			}
			v.validate(at+"/"+k, sub, x[k])
		}
	}
}

func (v *schemaValidator) typeMatches(want string, value any) bool {
	switch want {
	case "string":
		_, ok := value.(string)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "array":
		_, ok := value.([]any)
		return ok
	case "object":
		_, ok := value.(map[string]any)
		return ok
	case "integer":
		n, ok := value.(float64)
		return ok && n == math.Trunc(n)
	case "number":
		_, ok := value.(float64)
		return ok
	}
	return false
}

func jsonType(value any) string {
	switch value.(type) {
	case nil:
		return "null"
	case string:
		return "string"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case []any:
		return "array"
	default:
		return "object"
	}
}

func enumList(list []any) string {
	parts := make([]string, len(list))
	for i, e := range list {
		parts[i] = fmt.Sprint(e)
	}
	return strings.Join(parts, ", ")
}

// Check reports the violations of the rules JSON Schema cannot state. Beyond
// the structure of each field, a file conforms when
//
//   - the version, language, and format are the supported ones, and the root is
//     the single item without a parent, of kind module;
//   - ids are well formed and unique, Name, Path, and Parent agree with the id,
//     every parent exists and precedes its children, and Order is unique among
//     siblings;
//   - every id mentioned anywhere (bases, raises, refs, see, aliasOf,
//     inheritedFrom, deprecated.replacement, docyard: links in prose) names an
//     item of the file, and Ref texts are unique within an item;
//   - parameters are in language order, a default implies optional, variadics
//     are not optional, and In appears exactly on operation parameters;
//   - every kind except module and namespace has a signature, operations and
//     only operations carry HTTP, variants sit in enums, and aliases have no
//     children;
//   - prose is Markdown as specified: no raw HTML, no heading above level 4,
//     every code fence has a language;
//   - source files are relative, forward-slashed paths.
func Check(f File) error {
	c := &checker{f: f, ids: make(map[string]*Item, len(f.Items)), index: make(map[string]int, len(f.Items))}
	c.run()
	return joinProblems(c.problems)
}

type checker struct {
	f        File
	ids      map[string]*Item
	index    map[string]int
	problems []string
	at       string
}

func (c *checker) fail(format string, args ...any) {
	where := c.at
	if where == "" {
		where = "file"
	}
	c.problems = append(c.problems, where+": "+fmt.Sprintf(format, args...))
}

func (c *checker) run() {
	f := c.f
	if f.Docyard != Version {
		c.fail("docyard is %q, want %q", f.Docyard, Version)
	}
	if !slices.Contains(Languages, f.Language) {
		c.fail("language %q is not one of %s", f.Language, strings.Join(Languages, ", "))
	}
	if f.Format != Format {
		c.fail("format is %q, want %q", f.Format, Format)
	}
	if f.Language != LangOpenAPI {
		if f.Spec != "" || len(f.Servers) > 0 || len(f.SecuritySchemes) > 0 {
			c.fail("spec, servers, and securitySchemes are for openapi files only")
		}
	}
	for i, d := range f.Diagnostics {
		c.at = fmt.Sprintf("diagnostics[%d]", i)
		if d.File != "" {
			c.checkFilePath(d.File)
		}
	}
	c.at = ""

	// Ids, parents, order.
	roots := 0
	for i := range f.Items {
		it := &f.Items[i]
		c.at = "item " + it.ID
		if !ValidID(it.ID) {
			c.fail("id is not well formed")
			continue
		}
		if c.ids[it.ID] != nil {
			c.fail("duplicate id")
			continue
		}
		c.ids[it.ID] = it
		c.index[it.ID] = i
	}
	siblings := map[string]map[int]string{}
	for i := range f.Items {
		it := &f.Items[i]
		if c.ids[it.ID] != it {
			continue
		}
		c.at = "item " + it.ID
		names, _ := Names(it.ID)
		if !slices.Equal(names, it.Path) {
			c.fail("path %q does not match the id (want %q)", it.Path, names)
		}
		if len(names) > 0 && it.Name != names[len(names)-1] {
			c.fail("name %q does not match the id (want %q)", it.Name, names[len(names)-1])
		}
		if want := ParentID(it.ID); it.Parent != want {
			c.fail("parent %q does not match the id (want %q)", it.Parent, want)
		}
		if it.Parent == "" {
			roots++
			if it.ID != f.Root {
				c.fail("is a root but File.Root is %q", f.Root)
			}
			if it.Kind != KindModule {
				c.fail("the root must be a module, not %q", it.Kind)
			}
		} else {
			parent := c.ids[it.Parent]
			if parent == nil {
				c.fail("parent %q is not in the file", it.Parent)
			} else if c.index[parent.ID] > c.index[it.ID] {
				c.fail("appears before its parent %q", it.Parent)
			}
		}
		if prev, dup := siblings[it.Parent][it.Order]; dup {
			c.fail("order %d is also used by sibling %s", it.Order, prev)
		} else {
			if siblings[it.Parent] == nil {
				siblings[it.Parent] = map[int]string{}
			}
			siblings[it.Parent][it.Order] = it.ID
		}
	}
	c.at = ""
	if roots != 1 {
		c.fail("needs exactly one root item (without a parent), found %d", roots)
	}
	if c.ids[f.Root] == nil {
		c.fail("root %q is not an item of the file", f.Root)
	}
	if _, ok := c.ids[f.Root]; ok && strings.Contains(f.Root, ".") {
		c.fail("root %q must be a single id segment", f.Root)
	}

	for i := range f.Items {
		it := &f.Items[i]
		if c.ids[it.ID] != it {
			continue
		}
		c.at = "item " + it.ID
		c.checkItem(it)
	}
	c.at = ""
	for i, s := range f.SecuritySchemes {
		c.at = fmt.Sprintf("securitySchemes[%d]", i)
		c.lint("description", s.Description, false)
	}
	for i, s := range f.Servers {
		c.at = fmt.Sprintf("servers[%d]", i)
		c.lint("description", s.Description, false)
	}
}

func (c *checker) checkFilePath(p string) {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") ||
		slices.Contains(strings.Split(p, "/"), "..") || (len(p) > 1 && p[1] == ':') {
		c.fail("file %q must be a relative path with forward slashes and no \"..\"", p)
	}
}

func (c *checker) known(what, id string) {
	if id != "" && c.ids[id] == nil {
		c.fail("%s %q is not an item of the file", what, id)
	}
}

func (c *checker) checkItem(it *Item) {
	if it.Kind != KindModule && it.Kind != KindNamespace && it.Signature == "" {
		c.fail("a %s needs a signature", it.Kind)
	}
	if (it.Kind == KindOperation) != (it.HTTP != nil) {
		c.fail("kind %q and the http field go together (operations only)", it.Kind)
	}
	if (it.Kind == KindOperation || it.Kind == KindSchema) && c.f.Language != LangOpenAPI {
		c.fail("kind %q is for openapi files only", it.Kind)
	}
	if parent := c.ids[it.Parent]; parent != nil {
		if it.Kind == KindVariant && parent.Kind != KindEnum {
			c.fail("a variant must sit in an enum, not a %s", parent.Kind)
		}
		if parent.AliasOf != "" {
			c.fail("sits under the alias %q; aliases have no children", parent.ID)
		}
	}
	if it.AliasOf != "" {
		switch target := c.ids[it.AliasOf]; {
		case target == nil:
			c.fail("aliasOf %q is not an item of the file", it.AliasOf)
		case target.ID == it.ID:
			c.fail("aliasOf points at itself")
		case target.Kind != it.Kind:
			c.fail("alias is a %s but %q is a %s", it.Kind, target.ID, target.Kind)
		}
	}
	c.known("inheritedFrom", it.InheritedFrom)

	c.checkParams(it, it.Params, it.Kind == KindComponent, it.HTTP != nil)
	for i, o := range it.Overloads {
		c.checkParams(it, o.Params, false, false)
		c.lint(fmt.Sprintf("overloads[%d].doc", i), o.Doc, false)
		for _, p := range o.Params {
			c.lint("overloads param "+p.Name, p.Doc, false)
		}
	}
	if len(it.Overloads) == 1 {
		c.fail("overloads needs two or more call forms, found one")
	}
	for _, b := range it.Bases {
		c.known("base", b.ID)
	}
	for _, r := range it.Raises {
		c.known("raises", r.ID)
		c.lint("raises "+r.Type, r.Doc, false)
	}
	for _, tp := range it.TypeParams {
		c.lint("typeParam "+tp.Name, tp.Doc, false)
	}
	if d := it.Deprecated; d != nil {
		c.known("deprecated.replacement", d.Replacement)
		c.lint("deprecated.message", d.Message, false)
	}
	for _, r := range it.See {
		c.checkRefTarget("see", r)
	}
	seen := map[string]bool{}
	for _, r := range it.Refs {
		if seen[r.Text] {
			c.fail("refs lists %q twice; one name resolves to one target", r.Text)
		}
		seen[r.Text] = true
		c.checkRefTarget("refs", r)
	}
	if s := it.Source; s != nil {
		c.checkFilePath(s.File)
		if s.URL != "" && !strings.HasPrefix(s.URL, "http://") && !strings.HasPrefix(s.URL, "https://") {
			c.fail("source.url %q is not an http or https URL", s.URL)
		}
	}
	for i, ex := range it.Examples {
		c.lint(fmt.Sprintf("examples[%d].text", i), ex.Text, false)
	}
	for i, s := range it.Sections {
		c.lint(fmt.Sprintf("sections[%d]", i), s.Markdown, false)
		if s.Kind != "other" && s.Title != "" {
			c.fail("sections[%d]: only kind \"other\" has a title", i)
		}
	}
	if strings.Contains(it.Summary, "\n") {
		c.fail("summary must be one line")
	}
	c.lint("summary", it.Summary, true)
	c.lint("description", it.Description, false)
	for _, p := range it.Params {
		c.lint("param "+p.Name, p.Doc, false)
	}
	for _, r := range []*Returns{it.Returns, it.Yields} {
		if r != nil {
			c.lint("returns", r.Doc, false)
		}
	}
	if h := it.HTTP; h != nil {
		c.checkHTTP(it, h)
	}
}

func (c *checker) checkRefTarget(field string, r Ref) {
	if (r.ID == "") == (r.URL == "") {
		c.fail("%s %q needs exactly one of id and url", field, r.Text)
	}
	c.known(field, r.ID)
}

func paramRank(kind string) int {
	switch kind {
	case "positional-only":
		return 0
	case "positional":
		return 1
	case "var-positional":
		return 2
	case "keyword-only":
		return 3
	case "var-keyword":
		return 4
	}
	return -1
}

func (c *checker) checkParams(it *Item, params []Param, component, operation bool) {
	names := map[string]bool{}
	last := -1
	for _, p := range params {
		if names[p.Name] {
			c.fail("parameter %q appears twice", p.Name)
		}
		names[p.Name] = true
		if component != (p.Kind == "prop") {
			c.fail("parameter %q: kind %q does not fit a %s (props belong to components, and only to them)", p.Name, p.Kind, it.Kind)
		}
		if operation != (p.In != "") {
			c.fail("parameter %q: in is set on operation parameters, and only on them", p.Name)
		}
		variadic := p.Kind == "var-positional" || p.Kind == "var-keyword"
		if variadic && p.Optional {
			c.fail("parameter %q: variadic parameters carry no optional flag", p.Name)
		}
		if p.Default != "" && !p.Optional && !variadic {
			c.fail("parameter %q has a default, so it is optional", p.Name)
		}
		if rank := paramRank(p.Kind); rank >= 0 {
			if rank < last || (rank == last && (rank == 2 || rank == 4)) {
				c.fail("parameter %q (%s) is out of order: the order is %s", p.Name, p.Kind, strings.Join(ParamKinds[:5], ", "))
			}
			last = max(last, rank)
		}
	}
}

func (c *checker) checkHTTP(it *Item, h *HTTP) {
	if !slices.Contains(HTTPMethods, h.Method) {
		c.fail("http.method %q is not one of %s", h.Method, strings.Join(HTTPMethods, ", "))
	}
	schemes := map[string]bool{}
	for _, s := range c.f.SecuritySchemes {
		schemes[s.Name] = true
	}
	for _, req := range h.Security {
		for _, use := range req.Schemes {
			if !schemes[use.Name] {
				c.fail("http.security names %q, which is not in securitySchemes", use.Name)
			}
		}
	}
	if h.Request != nil {
		c.lint("http.request.description", h.Request.Description, false)
		c.lintContent("http.request", h.Request.Content)
	}
	for _, r := range h.Responses {
		c.lint("http.responses "+r.Status, r.Description, false)
		c.lintContent("http.responses "+r.Status, r.Content)
		for _, hd := range r.Headers {
			if hd.In != "header" {
				c.fail("http.responses %s: header %q needs in \"header\"", r.Status, hd.Name)
			}
		}
	}
}

func (c *checker) lintContent(field string, content []Content) {
	for _, ct := range content {
		for _, ex := range ct.Examples {
			c.lint(field+" example", ex.Text, false)
		}
	}
}

// lint checks one Markdown field. Inline fields (the summary) skip the block
// rules.
func (c *checker) lint(field, text string, inline bool) {
	if text == "" {
		return
	}
	lines := strings.Split(text, "\n")
	var info []lineInfo
	if !inline {
		info = classify(lines)
	}
	for n, line := range lines {
		if !inline {
			switch l := info[n]; l.kind {
			case lineFenceOpen:
				if l.info == "" {
					c.fail("%s line %d: code fence without a language", field, n+1)
				}
				continue
			case lineFenceBody, lineFenceClose, lineBlank:
				continue
			case lineIndented:
				c.fail("%s line %d: indented code blocks are not allowed; use a fence with a language", field, n+1)
				continue
			case lineATX:
				if l.level < 4 {
					c.fail("%s line %d: headings must be level 4 or deeper", field, n+1)
				}
			case lineSetext:
				if n == 0 || info[n-1].kind != lineSetext {
					c.fail("%s line %d: underlined headings are level 1 or 2; use a heading of level 4 or deeper", field, n+1)
				}
			}
		}
		stripped := strings.ReplaceAll(stripCodeSpans(line), `\<`, "")
		if htmlRE.MatchString(stripped) {
			c.fail("%s line %d: raw HTML is not allowed", field, n+1)
		}
		for _, m := range docLinkRE.FindAllStringSubmatch(stripped, -1) {
			id := m[1] + m[2]
			if c.ids[id] == nil {
				c.fail("%s line %d: link to docyard:%s does not name an item of the file", field, n+1, id)
			}
		}
	}
}
