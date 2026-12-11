package openapi

import (
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// doc is the state of one extraction: the spec tree, the ids allocated so far,
// and the diagnostics collected.
type doc struct {
	root *yaml.Node
	ids  *schema.IDAllocator
	// file is the spec's project-relative path, "" when the project root is
	// unknown; it locates diagnostics and sources.
	file string

	rootID        string
	schemaIDs     map[string]string // component schema name -> item id
	opIDs         map[string]string // operationId -> item id
	securityNames map[string]bool

	diags []schema.Diagnostic
	seen  map[string]bool
}

// warn records a warning, once per message and line.
func (d *doc) warn(at *yaml.Node, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	line := 0
	if at != nil {
		line = at.Line
	}
	key := fmt.Sprintf("%d:%s", line, msg)
	if d.seen == nil {
		d.seen = map[string]bool{}
	}
	if d.seen[key] {
		return
	}
	d.seen[key] = true
	diag := schema.Diagnostic{Level: schema.LevelWarning, Message: msg}
	if d.file != "" {
		diag.File, diag.Line = d.file, line
	}
	d.diags = append(d.diags, diag)
}

func (d *doc) source(line int) *schema.Source {
	if d.file == "" || line <= 0 {
		return nil
	}
	return &schema.Source{File: d.file, Line: line}
}

// follow resolves a node that may be a {"$ref": ...} object (a parameter,
// response, request body, header, example, path item, or security scheme) to
// its target. It returns nil, after recording a diagnostic, when the target
// cannot be found.
func (d *doc) follow(n *yaml.Node) *yaml.Node {
	n = deref(n)
	for hops := 0; n != nil; hops++ {
		ref := field(n, "$ref")
		if ref == "" || !isMapping(n) {
			return n
		}
		if hops >= 16 {
			d.warn(n, "reference %q loops", ref)
			return nil
		}
		target, err := pointer(d.root, ref)
		if err != nil {
			d.warn(n, "%v", err)
			return nil
		}
		n = target
	}
	return nil
}

// text reads a documentation key (description, summary) that a referencing
// object may override on its target.
func text(origin, target *yaml.Node, key string) string {
	if has(origin, key) {
		return field(origin, key)
	}
	return field(target, key)
}

var abbreviations = map[string]bool{"e.g": true, "i.e": true, "etc": true, "vs": true, "cf": true}

// firstSentence splits a paragraph after its first sentence. The sentence ends
// at ".", "!", or "?" followed by whitespace, outside code spans and not after
// a common abbreviation. rest is "" when the paragraph is one sentence.
func firstSentence(p string) (sentence, rest string) {
	ticks := 0
	for i := 0; i < len(p); i++ {
		switch p[i] {
		case '`':
			ticks++
		case '.', '!', '?':
			if ticks%2 != 0 || (i+1 < len(p) && p[i+1] != ' ' && p[i+1] != '\n') {
				continue
			}
			if p[i] == '.' {
				j := i
				for j > 0 && p[j-1] != ' ' && p[j-1] != '\n' {
					j--
				}
				if abbreviations[strings.ToLower(p[j:i])] {
					continue
				}
			}
			return strings.TrimSpace(p[:i+1]), strings.TrimSpace(p[i+1:])
		}
	}
	return strings.TrimSpace(p), ""
}

var plainParagraphRE = regexp.MustCompile("^[A-Za-z0-9\"'`*_(\\[]")

// splitDoc turns an explicit summary and a description into the item's Summary
// (inline Markdown) and Description (block Markdown) without repeating text.
// Without an explicit summary the first sentence of a plain first paragraph is
// the summary and is removed from the description.
func splitDoc(summary, description string) (string, string) {
	description = schema.CleanMarkdown(description)
	if s := schema.CleanInline(summary); s != "" {
		return s, description
	}
	if description == "" {
		return "", ""
	}
	first, others, _ := strings.Cut(description, "\n\n")
	if !plainParagraphRE.MatchString(first) || strings.HasPrefix(first, "```") || strings.HasPrefix(first, "* ") {
		return "", description
	}
	sentence, rest := firstSentence(first)
	summary = schema.CleanInline(sentence)
	switch {
	case rest == "":
		return summary, strings.TrimSpace(others)
	default:
		return summary, strings.TrimSpace(rest + "\n\n" + others)
	}
}

// joinParagraphs joins non-empty Markdown blocks with blank lines.
func joinParagraphs(parts ...string) string {
	var keep []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			keep = append(keep, p)
		}
	}
	return strings.Join(keep, "\n\n")
}

var (
	deprecatedParaRE = regexp.MustCompile(`(?is)^[*_]*deprecated[*_]*[.:!]?[*_]*\s*(.*)$`)
	replacementRE    = regexp.MustCompile("(?i)\\b(?:use|replaced by|replace with|prefer|see|instead)\\s+(?:the\\s+)?`([^`\\s]+)`")
)

// deprecation builds the Deprecation of an item flagged deprecated and returns
// the description without the paragraph that announces it ("**Deprecated.**
// Use `x` instead."), which becomes the structured message. A backticked name
// that follows "use", "replaced by", and the like, and that is an operation id
// or schema name of the file, becomes the message's link and the replacement.
// An item that is not flagged keeps its description as it is.
func (d *doc) deprecation(deprecated bool, description string) (*schema.Deprecation, string) {
	if !deprecated {
		return nil, description
	}
	dep := &schema.Deprecation{}
	paras := strings.Split(description, "\n\n")
	for i, p := range paras {
		m := deprecatedParaRE.FindStringSubmatch(strings.TrimSpace(p))
		if m == nil {
			continue
		}
		dep.Message = strings.TrimSpace(m[1])
		if r := replacementRE.FindStringSubmatch(dep.Message); r != nil {
			id, ok := d.opIDs[r[1]]
			if !ok {
				id, ok = d.schemaIDs[r[1]]
			}
			if ok {
				dep.Replacement = id
				dep.Message = strings.Replace(dep.Message, "`"+r[1]+"`", "[`"+r[1]+"`](docyard:"+id+")", 1)
			}
		}
		paras = append(paras[:i:i], paras[i+1:]...)
		break
	}
	return dep, strings.Join(paras, "\n\n")
}

// seeLinks turns an externalDocs object into See entries; a URL that is not
// http or https is dropped.
func seeLinks(n *yaml.Node) []schema.Ref {
	ed := get(n, "externalDocs")
	u := field(ed, "url")
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		return nil
	}
	label := schema.CleanInline(field(ed, "description"))
	if label == "" {
		label = "External documentation"
	}
	return []schema.Ref{{Text: label, URL: u}}
}

// examplesOf builds Examples from the example and examples keys of a media
// type or schema node. mediaType picks the code language; "" means JSON.
func (d *doc) examplesOf(n *yaml.Node, mediaType string) []schema.Example {
	var out []schema.Example
	add := func(title, desc string, value *yaml.Node) {
		if code, lang := exampleCode(value, mediaType); code != "" {
			out = append(out, schema.Example{Title: schema.CleanInline(title), Text: schema.CleanMarkdown(desc), Code: code, Language: lang})
		}
	}
	if exs := get(n, "examples"); isMapping(exs) {
		for _, p := range pairs(exs) {
			ex := d.follow(p.value)
			if ex == nil {
				continue
			}
			title := field(ex, "summary")
			if title == "" {
				title = p.key
			}
			if v, ok := getPair(ex, "value"); ok {
				add(title, field(ex, "description"), v.value)
			}
		}
	} else if isSeq(exs) {
		for _, v := range seq(exs) {
			add("", "", v)
		}
	}
	if len(out) == 0 {
		if v, ok := getPair(n, "example"); ok {
			add("", "", v.value)
		}
	}
	return out
}

// exampleCode renders an example value as code and names its language.
func exampleCode(v *yaml.Node, mediaType string) (code, lang string) {
	v = deref(v)
	if v == nil {
		return "", ""
	}
	base := strings.ToLower(strings.TrimSpace(strings.SplitN(mediaType, ";", 2)[0]))
	isJSON := base == "" || base == "application/json" || strings.HasSuffix(base, "+json") || strings.HasSuffix(base, "/json")
	if v.Kind == yaml.ScalarNode && v.ShortTag() == "!!str" && !isJSON {
		switch {
		case strings.Contains(base, "xml"):
			lang = "xml"
		case strings.Contains(base, "yaml"):
			lang = "yaml"
		case strings.Contains(base, "html"):
			lang = "html"
		default:
			lang = "text"
		}
		return strings.TrimRight(v.Value, "\n"), lang
	}
	return jsonOf(v, true), "json"
}

// defaultOf returns the default of a schema node as a JSON literal, "" if it
// has none.
func defaultOf(n *yaml.Node) string {
	if p, ok := getPair(n, "default"); ok {
		return jsonOf(p.value, false)
	}
	return ""
}

// sanitizeID turns a path template into a name: "/pets/{id}" -> "pets_id".
var nonAlnum = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func sanitizePath(path string) string {
	return strings.Trim(nonAlnum.ReplaceAllString(path, "_"), "_")
}
