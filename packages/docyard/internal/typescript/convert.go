package typescript

import (
	"path/filepath"
	"regexp"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// payload is the JSON the script writes. Fields mirror schema.Item where the
// shapes agree; keys stand in for ids, which are allocated here.
type payload struct {
	Version     string              `json:"version"`
	ToolVersion string              `json:"toolVersion"`
	PackageDir  string              `json:"packageDir"`
	Externals   map[string]string   `json:"externals"`
	Diagnostics []schema.Diagnostic `json:"diagnostics"`
	Items       []rawItem           `json:"items"`
}

type rawItem struct {
	Key         string             `json:"key"`
	ParentKey   string             `json:"parentKey"`
	Kind        string             `json:"kind"`
	Subkind     string             `json:"subkind"`
	Name        string             `json:"name"`
	Visibility  string             `json:"visibility"`
	Modifiers   []string           `json:"modifiers"`
	Signature   string             `json:"signature"`
	Type        string             `json:"type"`
	Value       string             `json:"value"`
	TypeParams  []schema.TypeParam `json:"typeParams"`
	Params      []schema.Param     `json:"params"`
	Returns     *schema.Returns    `json:"returns"`
	Raises      []rawRaise         `json:"raises"`
	Overloads   []schema.Overload  `json:"overloads"`
	Decorators  []schema.Decorator `json:"decorators"`
	Bases       []rawBase          `json:"bases"`
	AliasOfKey  string             `json:"aliasOfKey"`
	Deprecated  *rawDeprecation    `json:"deprecated"`
	Since       string             `json:"since"`
	See         []rawRef           `json:"see"`
	Summary     string             `json:"summary"`
	Description string             `json:"description"`
	Examples    []schema.Example   `json:"examples"`
	Sections    []schema.Section   `json:"sections"`
	Source      *rawSource         `json:"source"`
}

type rawRaise struct {
	Type string `json:"type"`
	Key  string `json:"key"`
	Doc  string `json:"doc"`
}

type rawBase struct {
	Text     string `json:"text"`
	Key      string `json:"key"`
	Relation string `json:"relation"`
}

type rawDeprecation struct {
	Since          string `json:"since"`
	Message        string `json:"message"`
	ReplacementKey string `json:"replacementKey"`
}

type rawRef struct {
	Text string `json:"text"`
	Key  string `json:"key"`
	URL  string `json:"url"`
}

type rawSource struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

// keyLinkRE matches the link targets the script writes for documented
// symbols; the digits are an item key.
var keyLinkRE = regexp.MustCompile(`\]\(docyard-key:(\d+)\)`)

func convert(opts Options, p *payload) (*schema.File, error) {
	root := opts.Root
	if root == "" {
		root = p.PackageDir
	}

	f := schema.NewFile(schema.LangTypeScript, opts.Name)
	f.Generator.Tool = "typescript"
	f.Generator.ToolVersion = p.ToolVersion
	f.Version = p.Version
	f.Root = schema.EscapeSegment(opts.Name)

	// Ids are claimed in source order, which is the script's emission order.
	alloc := schema.NewIDAllocator()
	ids := make(map[string]string, len(p.Items))
	for _, r := range p.Items {
		parent := ids[r.ParentKey]
		name := r.Name
		if r.ParentKey == "" {
			name = opts.Name
		}
		ids[r.Key] = alloc.Child(parent, name, r.Kind)
	}

	link := func(text string) string {
		return keyLinkRE.ReplaceAllStringFunc(text, func(m string) string {
			key := keyLinkRE.FindStringSubmatch(m)[1]
			return "](docyard:" + ids[key] + ")"
		})
	}
	prose := func(text string) string { return schema.CleanMarkdown(link(text)) }

	orders := map[string]int{}
	for _, r := range p.Items {
		it := schema.Item{
			ID:         ids[r.Key],
			Kind:       r.Kind,
			Subkind:    r.Subkind,
			Visibility: r.Visibility,
			Modifiers:  r.Modifiers,
			Signature:  r.Signature,
			Type:       r.Type,
			Value:      r.Value,
			TypeParams: r.TypeParams,
			Params:     r.Params,
			Returns:    r.Returns,
			Overloads:  r.Overloads,
			Decorators: r.Decorators,
			Since:      r.Since,
			Summary:    schema.CleanInline(link(r.Summary)),
			Examples:   r.Examples,
			Sections:   r.Sections,
		}
		if r.ParentKey != "" {
			it.Order = orders[ids[r.ParentKey]]
			orders[ids[r.ParentKey]]++
		}
		it.Description = prose(r.Description)
		if r.AliasOfKey != "" {
			it.AliasOf = ids[r.AliasOfKey]
		}
		for _, x := range r.Raises {
			it.Raises = append(it.Raises, schema.Raise{Type: x.Type, ID: ids[x.Key], Doc: prose(x.Doc)})
		}
		for _, b := range r.Bases {
			it.Bases = append(it.Bases, schema.Base{Text: b.Text, ID: ids[b.Key], Relation: b.Relation})
		}
		if d := r.Deprecated; d != nil {
			it.Deprecated = &schema.Deprecation{Since: d.Since, Message: prose(d.Message), Replacement: ids[d.ReplacementKey]}
		}
		for _, s := range r.See {
			it.See = append(it.See, schema.Ref{Text: s.Text, ID: ids[s.Key], URL: s.URL})
		}
		if s := r.Source; s != nil {
			if file := schema.ProjectPath(root, "", filepath.Clean(s.File)); file != "" {
				it.Source = &schema.Source{File: file, Line: max(s.Line, 1)}
			}
		}
		cleanProse(&it, prose)
		f.Items = append(f.Items, it)
	}

	for _, d := range p.Diagnostics {
		if d.File != "" {
			d.File = schema.ProjectPath(root, "", filepath.Clean(d.File))
		}
		f.Diagnostics = append(f.Diagnostics, d)
	}

	schema.Normalize(&f)
	resolveRefs(&f, p.Externals)
	return &f, nil
}

// cleanProse rewrites every Markdown field of an item that is not set from a
// raw field above.
func cleanProse(it *schema.Item, prose func(string) string) {
	typeParams := func(tps []schema.TypeParam) {
		for i := range tps {
			tps[i].Doc = prose(tps[i].Doc)
		}
	}
	params := func(ps []schema.Param) {
		for i := range ps {
			ps[i].Doc = prose(ps[i].Doc)
		}
	}
	returns := func(r *schema.Returns) {
		if r != nil {
			r.Doc = prose(r.Doc)
		}
	}
	typeParams(it.TypeParams)
	params(it.Params)
	returns(it.Returns)
	for i := range it.Overloads {
		o := &it.Overloads[i]
		typeParams(o.TypeParams)
		params(o.Params)
		returns(o.Returns)
		o.Doc = prose(o.Doc)
	}
	for i := range it.Examples {
		it.Examples[i].Text = prose(it.Examples[i].Text)
	}
	for i := range it.Sections {
		it.Sections[i].Markdown = prose(it.Sections[i].Markdown)
	}
}
