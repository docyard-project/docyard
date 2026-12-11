package openapi

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// prop is one property of an object schema, collected across allOf members.
type prop struct {
	name  string
	keyN  *yaml.Node
	value *yaml.Node
}

// shape is what an object-like schema contributes: its properties and
// required names, and the component schemas it extends through allOf.
type shape struct {
	props    []prop
	required map[string]bool
	bases    []string
	extends  bool // has allOf members at all
}

// collectShape gathers properties and bases from n and, recursively, from the
// inline members of its allOf. A member that is a $ref to a component schema
// is a base; any other $ref is followed and merged like an inline member.
func (d *doc) collectShape(n *yaml.Node, s *shape, depth int) {
	n = deref(n)
	if !isMapping(n) || depth > maxRefHops {
		return
	}
	have := map[string]bool{}
	for _, p := range s.props {
		have[p.name] = true
	}
	for _, p := range pairs(get(n, "properties")) {
		if !have[p.key] {
			have[p.key] = true
			s.props = append(s.props, prop{p.key, p.keyN, p.value})
		}
	}
	for _, r := range strList(get(n, "required")) {
		s.required[r] = true
	}
	for _, m := range seq(get(n, "allOf")) {
		s.extends = true
		m = deref(m)
		if ref := field(m, "$ref"); ref != "" {
			if name, ok := schemaName(ref); ok {
				if _, known := d.schemaIDs[name]; known {
					s.bases = append(s.bases, name)
					continue
				}
			}
			target, err := pointer(d.root, ref)
			if err != nil {
				d.warn(m, "%v", err)
				continue
			}
			m = target
		}
		d.collectShape(m, s, depth+1)
	}
}

// constMember reports whether n is a schema that allows exactly one value (a
// const, or a one-element enum), and returns that value node and its docs.
func constMember(n *yaml.Node) (value *yaml.Node, ok bool) {
	n = deref(n)
	if !isMapping(n) || has(n, "$ref") {
		return nil, false
	}
	if p, found := getPair(n, "const"); found {
		return p.value, true
	}
	if vals := seq(get(n, "enum")); len(vals) == 1 {
		return vals[0], true
	}
	return nil, false
}

// enumMember is one allowed value of an enum schema.
type enumMember struct {
	value *yaml.Node
	doc   string
}

// enumMembers returns the values of an enum schema: the enum list (with
// descriptions from x-enum-descriptions) or a oneOf/anyOf whose members are
// all constants (with their descriptions or titles). ok is false for any
// other schema.
func enumMembers(n *yaml.Node) (members []enumMember, ok bool) {
	if has(n, "enum") {
		descs := strList(firstOf(n, "x-enum-descriptions", "x-enumDescriptions"))
		for i, v := range seq(get(n, "enum")) {
			m := enumMember{value: deref(v)}
			if i < len(descs) {
				m.doc = descs[i]
			}
			members = append(members, m)
		}
		return members, true
	}
	for _, key := range []string{"oneOf", "anyOf"} {
		list := seq(get(n, key))
		if len(list) == 0 {
			continue
		}
		for _, m := range list {
			v, isConst := constMember(m)
			if !isConst {
				return nil, false
			}
			doc := field(m, "description")
			if doc == "" {
				doc = field(m, "title")
			}
			members = append(members, enumMember{value: v, doc: doc})
		}
		return members, true
	}
	return nil, false
}

func firstOf(n *yaml.Node, keys ...string) *yaml.Node {
	for _, k := range keys {
		if v := get(n, k); v != nil {
			return v
		}
	}
	return nil
}

// enumBaseType names the type of an enum's values: the schema's type, else the
// common JSON type of the values, else "".
func enumBaseType(n *yaml.Node, members []enumMember) string {
	if ts := schemaTypes(n); len(ts) > 0 {
		for _, t := range ts {
			if t != "null" {
				return t
			}
		}
	}
	common := ""
	for _, m := range members {
		var ty string
		switch m.value.ShortTag() {
		case "!!str":
			ty = "string"
		case "!!int":
			ty = "integer"
		case "!!float":
			ty = "number"
		case "!!bool":
			ty = "boolean"
		default:
			continue
		}
		if common != "" && common != ty {
			return ""
		}
		common = ty
	}
	return common
}

// schemaItems builds the item of a component schema and the items under it:
// properties as fields, enum values as variants.
func (d *doc) schemaItems(name string, key pair) []schema.Item {
	id := d.schemaIDs[name]
	n := deref(key.value)
	if !isMapping(n) {
		// A boolean schema: anything (true) or nothing (false).
		sig := "any"
		if n != nil && n.Value == "false" {
			sig = "never"
		}
		return []schema.Item{{ID: id, Kind: schema.KindSchema, Subkind: "any", Signature: sig, Source: d.source(key.keyN.Line)}}
	}

	t := d.newTyper()
	it := schema.Item{ID: id, Kind: schema.KindSchema, Source: d.source(key.keyN.Line)}
	dep, description := d.deprecation(flag(n, "deprecated"), field(n, "description"))
	it.Deprecated = dep
	it.See = seeLinks(n)
	it.Examples = d.examplesOf(n, "")
	value := defaultOf(n)

	var children []schema.Item
	var extra []string // paragraphs that follow the description

	sh := &shape{required: map[string]bool{}}
	d.collectShape(n, sh, 0)
	members, isEnum := enumMembers(n)

	switch {
	case has(n, "$ref"):
		it.Subkind = "alias"
		it.Signature = t.render(n, 0)
	case isEnum:
		it.Kind = schema.KindEnum
		base := enumBaseType(n, members)
		it.Subkind = base
		it.Signature = strings.TrimSpace(base + " enum")
		nullable := flag(n, "nullable")
		for _, m := range members {
			if m.value.ShortTag() == "!!null" {
				nullable = true
			}
		}
		if nullable {
			it.Signature += " | null"
		}
		it.Value = value
		for _, m := range members {
			if m.value.ShortTag() == "!!null" {
				continue
			}
			lit := jsonOf(m.value, false)
			name := lit
			if m.value.ShortTag() == "!!str" && m.value.Value != "" {
				name = m.value.Value
			}
			summary, desc := splitDoc("", m.doc)
			vid := d.ids.Child(id, name, "variant")
			children = append(children, schema.Item{
				ID: vid, Kind: schema.KindVariant, Name: name,
				Signature: lit, Value: lit, Summary: summary, Description: desc,
			})
		}
	case has(n, "oneOf") || has(n, "anyOf"):
		it.Subkind = "one-of"
		if !has(n, "oneOf") {
			it.Subkind = "any-of"
		}
		it.Signature = t.render(n, 0)
		if has(n, "properties") {
			// Shared properties next to a union still describe the object.
			d.addFields(id, sh, &children)
		}
	case len(sh.props) > 0 || sh.extends || contains(schemaTypes(n), "object") || has(n, "properties"):
		it.Subkind = "object"
		it.Signature = "object"
		if len(sh.props) == 0 && !sh.extends && !has(n, "properties") {
			// Only additionalProperties: a map.
			if s := t.render(n, 0); s != "object" {
				it.Signature, it.Subkind = s, "map"
			}
		}
		for _, b := range sh.bases {
			t.note(b)
			it.Bases = append(it.Bases, schema.Base{Text: b, ID: d.schemaIDs[b], Relation: "extends"})
		}
		d.addFields(id, sh, &children)
		if ap := get(n, "additionalProperties"); len(sh.props) > 0 && ap != nil && ap.Kind == yaml.MappingNode {
			extra = append(extra, "Properties that are not listed have the type `"+t.render(ap, 1)+"`.")
		}
	default:
		it.Signature = t.render(n, 0)
		it.Subkind = primarySubkind(n)
		it.Value = value
		extra = append(extra, constraints(n))
	}
	if it.Kind == schema.KindSchema && it.Value == "" && it.Subkind != "object" {
		it.Value = value
	}

	if disc := d.discriminator(n, t); disc != "" {
		it.Sections = append(it.Sections, schema.Section{Kind: "notes", Markdown: disc})
	}
	if flag(n, "writeOnly") {
		extra = append(extra, "Write-only.")
	}
	title := field(n, "title")
	summary, description := splitDoc("", description)
	if summary == "" && title != "" {
		summary = schema.CleanInline(title)
	}
	it.Summary = summary
	it.Description = joinParagraphs(append([]string{description}, extra...)...)
	it.Refs = t.refs()
	return append([]schema.Item{it}, children...)
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}

// primarySubkind names a schema by its first non-null type, as a kebab word.
func primarySubkind(n *yaml.Node) string {
	for _, t := range schemaTypes(n) {
		if t != "null" {
			return t
		}
	}
	if has(n, "const") {
		return "const"
	}
	return "any"
}

// addFields appends one field item per property of sh under parent.
func (d *doc) addFields(parent string, sh *shape, out *[]schema.Item) {
	for _, p := range sh.props {
		*out = append(*out, d.fieldItem(parent, p, sh.required[p.name]))
	}
}

// fieldItem builds the item of one schema property.
func (d *doc) fieldItem(parent string, p prop, required bool) schema.Item {
	t := d.newTyper()
	n := deref(p.value)
	typ := t.render(n, 0)
	sig := p.name
	if !required {
		sig += "?"
	}
	it := schema.Item{
		ID:        d.ids.Child(parent, p.name, "field"),
		Kind:      schema.KindField,
		Signature: sig + ": " + typ,
		Type:      typ,
		Source:    d.source(p.keyN.Line),
	}
	var mods []string
	if !required {
		mods = append(mods, "optional")
	}
	if flag(n, "readOnly") {
		mods = append(mods, "readonly")
	}
	it.Modifiers = mods
	if !isMapping(n) {
		it.Refs = t.refs()
		return it
	}
	if !has(n, "$ref") {
		it.Value = defaultOf(n)
	}
	dep, description := d.deprecation(flag(n, "deprecated"), field(n, "description"))
	it.Deprecated = dep
	summary, description := splitDoc("", description)
	var extra []string
	if !has(n, "$ref") {
		extra = append(extra, constraints(n))
	}
	if flag(n, "writeOnly") {
		extra = append(extra, "Write-only.")
	}
	it.Summary = summary
	it.Description = joinParagraphs(append([]string{description}, extra...)...)
	it.Examples = d.examplesOf(n, "")
	it.Refs = t.refs()
	return it
}

// discriminator describes a schema's discriminator as a note: the property and
// the value-to-schema mapping, with links to the schemas of this file.
func (d *doc) discriminator(n *yaml.Node, t *typer) string {
	disc := get(n, "discriminator")
	prop := field(disc, "propertyName")
	if prop == "" {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Discriminated by the `%s` property.", prop)
	mapping := pairs(get(disc, "mapping"))
	if len(mapping) == 0 {
		b.WriteString(" Its value names the matching schema.")
		return b.String()
	}
	b.WriteString(" Its value selects the schema.\n")
	for _, m := range mapping {
		target := str(m.value)
		name := target
		if s, ok := schemaName(target); ok {
			name = s
		}
		link := "`" + name + "`"
		if id, ok := d.schemaIDs[name]; ok {
			link = "[" + name + "](docyard:" + id + ")"
		}
		fmt.Fprintf(&b, "\n- `%s`: %s", m.key, link)
	}
	return b.String()
}
