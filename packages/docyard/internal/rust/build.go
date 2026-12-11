package rust

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

var (
	featureRE  = regexp.MustCompile(`name: "feature", value: Some\("([^"]+)"\)`)
	codeSpanRE = regexp.MustCompile("`([^`]+)`")
)

// build makes the schema item of one node. Ids are assigned by now, so names
// resolve to their final targets.
func (n *normalizer) build(nd *node, order int) schema.Item {
	names, _ := schema.Names(nd.id)
	it := schema.Item{ID: nd.id, Kind: nd.kind, Name: nd.name, Path: names, Order: order}
	if nd.parent != nil {
		it.Parent = nd.parent.id
	}
	if nd.alias != nil {
		n.buildAlias(nd, &it)
		return it
	}

	item := nd.item
	r := &renderer{n: n, refs: newRefSet()}
	r.refs.reserve(nd.name, nd.id)
	mods := map[string]bool{}

	parts := splitDocs(rewriteLinks(item.Docs, n.linkResolver(item)))
	it.Summary, it.Description, it.Examples, it.Sections = parts.Summary, parts.Description, parts.Examples, parts.Sections
	it.Source = n.source(item.Span)
	it.Deprecated = n.deprecation(nd)
	it.Features = n.gates(nd)
	n.applyAttributes(nd, &it, mods)

	switch item.kind {
	case "module":
		if nd.parent == nil {
			it.Subkind = "crate"
		}
	case "struct":
		n.buildStruct(nd, &it, r)
	case "union":
		n.buildUnion(nd, &it, r)
	case "enum":
		n.buildEnum(nd, &it, r)
	case "trait":
		n.buildTrait(nd, &it, r, mods)
	case "type_alias":
		n.buildTypeAlias(nd, &it, r)
	case "function":
		n.buildFunction(nd, &it, r, mods, parts)
	case "constant":
		n.buildConstant(nd, &it, r)
	case "static":
		n.buildStatic(nd, &it, r)
	case "assoc_const":
		n.buildAssocConst(nd, &it, r, mods)
	case "assoc_type":
		n.buildAssocType(nd, &it, r, mods)
	case "macro", "proc_macro":
		n.buildMacro(nd, &it)
	case "struct_field":
		n.buildField(nd, &it, r)
	case "variant":
		n.buildVariant(nd, &it, r)
	}

	if nd.via != nil {
		mods["override"] = true
	}
	for m := range mods {
		it.Modifiers = append(it.Modifiers, m)
	}
	sort.Strings(it.Modifiers)
	it.Refs = r.refs.sorted()
	return it
}

func (n *normalizer) source(sp *rdSpan) *schema.Source {
	if sp == nil {
		return nil
	}
	file := sp.Filename
	if n.opts.ProjectPath != nil {
		file = n.opts.ProjectPath(file)
	}
	if file == "" {
		return nil
	}
	return &schema.Source{File: file, Line: max(sp.Begin[0], 1)}
}

func vis(it *rdItem) string {
	if it.isPublic() {
		return "pub "
	}
	return ""
}

// buildAlias fills an entry that is another public path to a canonical item.
func (n *normalizer) buildAlias(nd *node, it *schema.Item) {
	canon := nd.alias
	it.AliasOf = canon.id
	if nd.use != nil {
		it.Source = n.source(nd.use.Span)
	}
	it.Summary = splitDocs(rewriteLinks(canon.item.Docs, n.linkResolver(canon.item))).Summary
	it.Deprecated = n.deprecation(canon)
	it.Features = n.gates(nd)
	sig := "pub use " + rustPath(canon)
	if nd.name != canon.name {
		sig += " as " + nd.name
	}
	it.Signature = sig
	it.Refs = []schema.Ref{{Text: canon.name, ID: canon.id}}
}

// rustPath writes the crate-relative path of a node, "crate::shapes::Point".
func rustPath(nd *node) string {
	var segs []string
	for c := nd; c != nil && c.parent != nil; c = c.parent {
		segs = append([]string{c.name}, segs...)
	}
	return strings.Join(append([]string{"crate"}, segs...), "::")
}

// Attributes.

func (n *normalizer) applyAttributes(nd *node, it *schema.Item, mods map[string]bool) {
	for _, a := range nd.item.attributes() {
		switch a.Name {
		case "non_exhaustive":
			mods["non-exhaustive"] = true
		case "must_use":
			var m struct {
				Reason *string `json:"reason"`
			}
			_ = json.Unmarshal(a.Raw, &m)
			text := "#[must_use]"
			if m.Reason != nil {
				text = fmt.Sprintf("#[must_use = %q]", *m.Reason)
			}
			it.Decorators = append(it.Decorators, schema.Decorator{Name: "must_use", Text: text})
		case "repr":
			var rp struct {
				Kind   string `json:"kind"`
				Align  *int   `json:"align"`
				Packed *int   `json:"packed"`
				Int    string `json:"int"`
			}
			if json.Unmarshal(a.Raw, &rp) != nil {
				continue
			}
			var args []string
			switch rp.Kind {
			case "c":
				args = append(args, "C")
			case "transparent", "simd":
				args = append(args, rp.Kind)
			}
			if rp.Int != "" {
				args = append(args, rp.Int)
			}
			if rp.Packed != nil {
				args = append(args, fmt.Sprintf("packed(%d)", *rp.Packed))
			}
			if rp.Align != nil {
				args = append(args, fmt.Sprintf("align(%d)", *rp.Align))
			}
			if len(args) > 0 {
				it.Decorators = append(it.Decorators, schema.Decorator{Name: "repr", Text: "#[repr(" + strings.Join(args, ", ") + ")]"})
			}
		case "macro_export", "no_mangle":
			it.Decorators = append(it.Decorators, schema.Decorator{Name: a.Name, Text: "#[" + a.Name + "]"})
		case "export_name", "link_section":
			var s string
			if json.Unmarshal(a.Raw, &s) == nil {
				it.Decorators = append(it.Decorators, schema.Decorator{Name: a.Name, Text: fmt.Sprintf("#[%s = %q]", a.Name, s)})
			}
		case "other":
			var s string
			if json.Unmarshal(a.Raw, &s) != nil {
				continue
			}
			n.otherAttribute(it, s)
		}
	}
}

// otherAttribute handles the attributes rustdoc passes through as text. The
// "#[attr = ...]" forms are the compiler's debug output for attributes it has
// parsed; only the few that matter to a reader are recognized.
func (n *normalizer) otherAttribute(it *schema.Item, s string) {
	switch {
	case s == "#[default]":
		it.Decorators = append(it.Decorators, schema.Decorator{Name: "default", Text: s})
	case s == "#[attr = TrackCaller]":
		it.Decorators = append(it.Decorators, schema.Decorator{Name: "track_caller", Text: "#[track_caller]"})
	case s == "#[attr = Inline(Always)]":
		it.Decorators = append(it.Decorators, schema.Decorator{Name: "inline", Text: "#[inline(always)]"})
	case s == "#[attr = Inline(Never)]":
		it.Decorators = append(it.Decorators, schema.Decorator{Name: "inline", Text: "#[inline(never)]"})
	case s == "#[attr = Inline(Hint)]":
		it.Decorators = append(it.Decorators, schema.Decorator{Name: "inline", Text: "#[inline]"})
	}
}

// cfgFeatures returns the cargo features a cfg condition requires. Only plain
// feature gates are understood: a condition with not(...) or any(...) does not
// say which features are required, and rustdoc gives conditions only as the
// compiler's debug text.
func cfgFeatures(attribute string) []string {
	if !strings.HasPrefix(attribute, "#[attr = CfgTrace(") || strings.Contains(attribute, "Not(") || strings.Contains(attribute, "Any(") {
		return nil
	}
	var out []string
	for _, m := range featureRE.FindAllStringSubmatch(attribute, -1) {
		if !contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	return out
}

// gates returns the features an item needs: its own cfg gates, those of every
// module and type that contains it, and for an alias those of the item it
// re-exports.
func (n *normalizer) gates(nd *node) []string {
	var out []string
	var walk func(c *node)
	walk = func(c *node) {
		for ; c != nil; c = c.parent {
			for _, a := range c.item.attributes() {
				if a.Name != "other" {
					continue
				}
				var s string
				if json.Unmarshal(a.Raw, &s) == nil {
					for _, f := range cfgFeatures(s) {
						if !contains(out, f) {
							out = append(out, f)
						}
					}
				}
			}
			if c.alias != nil {
				walk(c.alias)
			}
		}
	}
	walk(nd)
	sort.Strings(out)
	return out
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}

// Deprecation.

func (n *normalizer) deprecation(nd *node) *schema.Deprecation {
	d := nd.item.Deprecation
	if d == nil {
		return nil
	}
	out := &schema.Deprecation{Since: d.Since}
	msg := d.Note
	msg = codeSpanRE.ReplaceAllStringFunc(msg, func(span string) string {
		name := strings.TrimSuffix(strings.Trim(span, "`"), "()")
		id := n.resolveName(nd, name)
		if id == "" || id == nd.id {
			return span
		}
		if out.Replacement == "" {
			out.Replacement = id
		}
		return "[" + span + "](docyard:" + id + ")"
	})
	out.Message = schema.CleanMarkdown(msg)
	return out
}

// resolveName finds the item a path in prose names, looking from the scope of
// nd outward: its own members, its siblings, and so on up to the crate root.
func (n *normalizer) resolveName(nd *node, path string) string {
	segs := strings.Split(path, "::")
	for _, s := range segs {
		if s == "" || strings.ContainsAny(s, " .,;()<>&*") {
			return ""
		}
	}
	scopes := []*node{}
	switch segs[0] {
	case "crate":
		scopes, segs = []*node{n.root}, segs[1:]
	case "self", "Self":
		if nd.parent != nil {
			scopes, segs = []*node{nd.parent}, segs[1:]
		}
	default:
		for s := nd.parent; s != nil; s = s.parent {
			scopes = append(scopes, s)
		}
	}
	if len(segs) == 0 {
		return ""
	}
	for _, scope := range scopes {
		cur := scope
		for _, seg := range segs {
			cur = childNamed(cur, seg)
			if cur == nil {
				break
			}
		}
		if cur != nil {
			if cur.alias != nil {
				cur = cur.alias
			}
			return cur.id
		}
	}
	return ""
}

func childNamed(nd *node, name string) *node {
	if nd.alias != nil {
		nd = nd.alias
	}
	for _, c := range nd.children {
		if c.name == name {
			return c
		}
	}
	return nil
}

// Types.

func (n *normalizer) buildStruct(nd *node, it *schema.Item, r *renderer) {
	var s rdStruct
	if nd.item.decode(&s) != nil {
		return
	}
	it.Signature = vis(nd.item) + "struct " + nd.name + r.genericParams(&s.Generics) + r.whereClause(&s.Generics)
	it.TypeParams = r.typeParams(&s.Generics)
	switch s.Kind.Kind {
	case "tuple":
		it.Subkind = "tuple"
	case "unit":
		it.Subkind = "unit"
	}
	n.typeBases(nd, it, r)
}

func (n *normalizer) buildUnion(nd *node, it *schema.Item, r *renderer) {
	var u rdUnion
	if nd.item.decode(&u) != nil {
		return
	}
	it.Subkind = "union"
	it.Signature = vis(nd.item) + "union " + nd.name + r.genericParams(&u.Generics) + r.whereClause(&u.Generics)
	it.TypeParams = r.typeParams(&u.Generics)
	n.typeBases(nd, it, r)
}

func (n *normalizer) buildEnum(nd *node, it *schema.Item, r *renderer) {
	var e rdEnum
	if nd.item.decode(&e) != nil {
		return
	}
	it.Signature = vis(nd.item) + "enum " + nd.name + r.genericParams(&e.Generics) + r.whereClause(&e.Generics)
	it.TypeParams = r.typeParams(&e.Generics)
	n.typeBases(nd, it, r)
}

// typeBases records the traits a type implements as bases, and its derives as
// one decorator. Derived impls are listed there instead of as bases so each
// fact appears once.
func (n *normalizer) typeBases(nd *node, it *schema.Item, r *renderer) {
	impls := append([]*rdItem(nil), nd.impls...)
	sort.SliceStable(impls, func(i, j int) bool {
		a, b := spanPosition(impls[i], impls[i].ID), spanPosition(impls[j], impls[j].ID)
		if derivedImpl(impls[i]) != derivedImpl(impls[j]) {
			return derivedImpl(impls[i])
		}
		if derivedImpl(impls[i]) {
			return impls[i].ID < impls[j].ID
		}
		return a.less(b)
	})
	var derives []string
	for _, im := range impls {
		var impl rdImpl
		if im.decode(&impl) != nil || impl.Trait == nil {
			continue
		}
		name := lastSegment(impl.Trait.Path)
		if derivedImpl(im) {
			if !strings.HasPrefix(name, "Structural") && !contains(derives, name) {
				derives = append(derives, name)
			}
			continue
		}
		text := r.pathText(impl.Trait)
		if !plainSelf(&impl) {
			text += " for " + r.typ(&impl.For)
		}
		base := schema.Base{Text: text, Relation: "implements"}
		if impl.Trait.ID != nil {
			if t := n.refTarget(*impl.Trait.ID); strings.HasPrefix(t, "id:") {
				base.ID = strings.TrimPrefix(t, "id:")
			}
		}
		it.Bases = append(it.Bases, base)
	}
	if len(derives) > 0 {
		d := schema.Decorator{Name: "derive", Text: "#[derive(" + strings.Join(derives, ", ") + ")]"}
		it.Decorators = append([]schema.Decorator{d}, it.Decorators...)
	}
}

func derivedImpl(im *rdItem) bool {
	for _, a := range im.attributes() {
		if a.Name == "automatically_derived" {
			return true
		}
	}
	return false
}

func lastSegment(path string) string {
	if i := strings.LastIndex(path, "::"); i >= 0 {
		return path[i+2:]
	}
	return path
}

// plainSelf reports whether an impl is for its type in general: every generic
// argument of the type is a parameter of the impl. Otherwise it is for a
// specific instantiation, which the base text then says.
func plainSelf(impl *rdImpl) bool {
	if impl.For.Tag != "resolved_path" || impl.For.Path.Args == nil || impl.For.Path.Args.Angle == nil {
		return true
	}
	params := map[string]bool{}
	for _, p := range impl.Generics.Params {
		params[p.Name] = true
	}
	for _, a := range impl.For.Path.Args.Angle.Args {
		switch {
		case a.Lifetime != nil:
			if !params[*a.Lifetime] {
				return false
			}
		case a.Type != nil:
			if a.Type.Tag != "generic" || !params[a.Type.Name] {
				return false
			}
		case a.Const != nil:
			if !params[a.Const.Expr] {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func (n *normalizer) buildTrait(nd *node, it *schema.Item, r *renderer, mods map[string]bool) {
	var t rdTrait
	if nd.item.decode(&t) != nil {
		return
	}
	sig := vis(nd.item)
	if t.IsUnsafe {
		sig += "unsafe "
		mods["unsafe"] = true
	}
	if t.IsAuto {
		sig += "auto "
		it.Subkind = "auto"
	}
	sig += "trait " + nd.name + r.genericParams(&t.Generics)
	if b := r.bounds(t.Bounds); b != "" {
		sig += ": " + b
	}
	it.Signature = sig + r.whereClause(&t.Generics)
	it.TypeParams = r.typeParams(&t.Generics)
	for _, b := range t.Bounds {
		if b.TraitBound == nil {
			continue
		}
		base := schema.Base{Text: r.bound(b), Relation: "extends"}
		if b.TraitBound.Trait.ID != nil {
			if tg := n.refTarget(*b.TraitBound.Trait.ID); strings.HasPrefix(tg, "id:") {
				base.ID = strings.TrimPrefix(tg, "id:")
			}
		}
		it.Bases = append(it.Bases, base)
	}
	if md := n.otherImplementors(t.Implementations); md != "" {
		it.Sections = append(it.Sections, schema.Section{Kind: "other", Title: "Other implementors", Markdown: md})
	}
}

// otherImplementors lists the implementations of a trait that no documented
// type carries as a base: those for foreign types, primitives, and blanket
// impls over a type parameter.
func (n *normalizer) otherImplementors(ids []int) string {
	var lines []string
	seen := map[string]bool{}
	for _, id := range ids {
		im := n.doc.item(id)
		if im == nil || im.kind != "impl" {
			continue
		}
		var impl rdImpl
		if im.decode(&impl) != nil || impl.IsNegative || impl.IsSynthetic || impl.Trait == nil {
			continue
		}
		if impl.For.Tag == "resolved_path" && impl.For.Path.ID != nil && impl.BlanketImpl == nil {
			// A documented struct, enum, or union lists the trait among its
			// bases; an alias to one does not, so it is listed here.
			if nd := n.nodes[*impl.For.Path.ID]; nd != nil && (nd.kind == schema.KindStruct || nd.kind == schema.KindEnum) {
				continue
			}
		}
		r := &renderer{n: n, refs: newRefSet()}
		head := "impl"
		if impl.IsUnsafe {
			head = "unsafe impl"
		}
		if g := r.genericParams(&impl.Generics); g != "" {
			head += g
		}
		head += " " + r.pathText(impl.Trait) + " for " + r.typ(&impl.For) + r.whereClause(&impl.Generics)
		if !seen[head] {
			seen[head] = true
			lines = append(lines, "- `"+head+"`")
		}
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

func (n *normalizer) buildTypeAlias(nd *node, it *schema.Item, r *renderer) {
	var a rdTypeAlias
	if nd.item.decode(&a) != nil {
		return
	}
	it.Type = r.typ(&a.Type)
	it.Signature = vis(nd.item) + "type " + nd.name + r.genericParams(&a.Generics) + " = " + it.Type + r.whereClause(&a.Generics)
	it.TypeParams = r.typeParams(&a.Generics)
}

// Values.

func (n *normalizer) buildConstant(nd *node, it *schema.Item, r *renderer) {
	var c rdConstant
	if nd.item.decode(&c) != nil {
		return
	}
	it.Type = r.typ(&c.Type)
	it.Signature = vis(nd.item) + "const " + nd.name + ": " + it.Type
	evaluated := ""
	if c.Const.Value != nil {
		evaluated = *c.Const.Value
	}
	it.Value = n.valueOf(nd.item, c.Const.Expr, evaluated)
}

func (n *normalizer) buildStatic(nd *node, it *schema.Item, r *renderer) {
	var s rdStatic
	if nd.item.decode(&s) != nil {
		return
	}
	it.Type = r.typ(&s.Type)
	sig := vis(nd.item)
	if s.IsUnsafe {
		sig += "unsafe "
	}
	sig += "static "
	if s.IsMutable {
		sig += "mut "
	}
	it.Signature = sig + nd.name + ": " + it.Type
	it.Value = n.valueOf(nd.item, s.Expr, "")
}

// valueOf returns the initializer of a constant or static: the expression
// rustdoc prints, else the one read from the source when rustdoc printed "_"
// for an expression it does not render, else the value the compiler computed.
func (n *normalizer) valueOf(it *rdItem, expr, evaluated string) string {
	if expr != "" && expr != "_" {
		return expr
	}
	if src := n.initializer(it.Span); src != "" {
		return src
	}
	return evaluated
}

func (n *normalizer) buildAssocConst(nd *node, it *schema.Item, r *renderer, mods map[string]bool) {
	var c rdAssocConst
	if nd.item.decode(&c) != nil {
		return
	}
	it.Type = r.typ(&c.Type)
	it.Signature = vis(nd.item) + "const " + nd.name + ": " + it.Type
	expr := ""
	if c.Value != nil {
		expr = *c.Value
	}
	it.Value = n.valueOf(nd.item, expr, "")
	if nd.parent != nil && nd.parent.item.kind == "trait" {
		if c.Value == nil {
			mods["abstract"] = true
		} else {
			mods["default"] = true
		}
	}
}

func (n *normalizer) buildAssocType(nd *node, it *schema.Item, r *renderer, mods map[string]bool) {
	var a rdAssocType
	if nd.item.decode(&a) != nil {
		return
	}
	it.Subkind = "associated"
	sig := "type " + nd.name + r.genericParams(&a.Generics)
	if b := r.bounds(a.Bounds); b != "" {
		sig += ": " + b
	}
	if a.Type != nil {
		it.Type = r.typ(a.Type)
		sig += " = " + it.Type
		mods["default"] = true
	} else {
		mods["abstract"] = true
	}
	it.Signature = sig + r.whereClause(&a.Generics)
	it.TypeParams = r.typeParams(&a.Generics)
}

func (n *normalizer) buildField(nd *node, it *schema.Item, r *renderer) {
	var t rdType
	if nd.item.decode(&t) != nil {
		return
	}
	it.Type = r.typ(&t)
	it.Signature = vis(nd.item) + nd.name + ": " + it.Type
}

func (n *normalizer) buildVariant(nd *node, it *schema.Item, r *renderer) {
	var v rdVariant
	if nd.item.decode(&v) != nil {
		return
	}
	sig := nd.name
	var fields []string
	for _, id := range v.Kind.Fields {
		f := n.doc.item(id)
		if f == nil {
			continue
		}
		var t rdType
		if f.decode(&t) != nil {
			continue
		}
		if v.Kind.Kind == "tuple" {
			fields = append(fields, r.typ(&t))
		} else {
			fields = append(fields, f.Name+": "+r.typ(&t))
		}
	}
	switch v.Kind.Kind {
	case "tuple":
		sig += "(" + strings.Join(fields, ", ") + ")"
	case "plain":
		sig += " { " + strings.Join(fields, ", ") + " }"
	}
	if v.Discriminant != nil {
		expr := v.Discriminant.Expr
		if expr == "" || expr == "_" {
			expr = v.Discriminant.Value
		}
		it.Value = expr
		sig += " = " + expr
	}
	it.Signature = sig
}

// Functions.

func (n *normalizer) buildFunction(nd *node, it *schema.Item, r *renderer, mods map[string]bool, docs docParts) {
	var f rdFunction
	if nd.item.decode(&f) != nil {
		return
	}
	hasReceiver := len(f.Sig.Inputs) > 0 && f.Sig.Inputs[0].Name == "self"
	inTrait := nd.parent != nil && nd.parent.item.kind == "trait"

	sig := ""
	if nd.parent == nil || nd.parent.item.kind != "trait" {
		sig += vis(nd.item)
	}
	if f.Header.IsConst {
		sig += "const "
		mods["const"] = true
	}
	if f.Header.IsAsync {
		sig += "async "
		mods["async"] = true
	}
	if f.Header.IsUnsafe {
		sig += "unsafe "
		mods["unsafe"] = true
	}
	if f.Header.ABI != "" {
		sig += `extern "` + string(f.Header.ABI) + `" `
		mods["extern"] = true
	}
	var params []string
	for i, in := range f.Sig.Inputs {
		if i == 0 && hasReceiver {
			params = append(params, receiverText(r, in))
			continue
		}
		typ := r.typ(&in.Type)
		params = append(params, in.Name+": "+typ)
		it.Params = append(it.Params, schema.Param{Name: in.Name, Kind: "positional", Type: typ})
	}
	if f.Sig.CVariadic {
		params = append(params, "...")
		it.Params = append(it.Params, schema.Param{Name: "...", Kind: "var-positional"})
	}
	sig += "fn " + nd.name + r.genericParams(&f.Generics) + "(" + strings.Join(params, ", ") + ")"
	if f.Sig.Output != nil && !isUnit(f.Sig.Output) {
		ret := r.typ(f.Sig.Output)
		sig += " -> " + ret
		it.Returns = &schema.Returns{Type: ret}
	}
	it.Signature = sig + r.whereClause(&f.Generics)
	it.TypeParams = r.typeParams(&f.Generics)

	if nd.kind == schema.KindMethod && !hasReceiver {
		mods["static"] = true
	}
	if inTrait {
		if f.HasBody {
			mods["default"] = true
		} else {
			mods["abstract"] = true
		}
	}
	it.Raises = n.raises(&f, it, docs)
}

func receiverText(r *renderer, in rdInput) string {
	t := in.Type
	switch {
	case t.Tag == "generic" && t.Name == "Self":
		return "self"
	case t.Tag == "borrowed_ref" && t.Elem.Tag == "generic" && t.Elem.Name == "Self":
		out := "&"
		if t.Lifetime != "" {
			out += t.Lifetime + " "
		}
		if t.Mutable {
			out += "mut "
		}
		return out + "self"
	}
	return "self: " + r.typ(&t)
}

// raises lists the errors a function documents: the error types its Errors
// section links to (not other items it mentions), or the error type of its
// Result when the section links no type.
func (n *normalizer) raises(f *rdFunction, it *schema.Item, docs docParts) []schema.Raise {
	var out []schema.Raise
	have := false
	for _, s := range docs.Sections {
		if s.Kind != "errors" {
			continue
		}
		have = true
		for _, l := range docLinks(s.Markdown) {
			target := n.byID[l.ID]
			if target == nil {
				continue
			}
			var name string
			switch target.kind {
			case schema.KindStruct, schema.KindEnum, schema.KindTypeAlias:
				name = target.name
			case schema.KindVariant:
				name = target.parent.name + "::" + target.name
			default:
				continue
			}
			if !hasRaise(out, l.ID) {
				out = append(out, schema.Raise{Type: name, ID: l.ID})
			}
		}
	}
	if !have || len(out) > 0 || f.Sig.Output == nil {
		return out
	}
	typ, id := n.errorType(f.Sig.Output)
	if typ == "" {
		return nil
	}
	return []schema.Raise{{Type: typ, ID: id}}
}

func hasRaise(list []schema.Raise, id string) bool {
	for _, r := range list {
		if r.ID == id {
			return true
		}
	}
	return false
}

// errorType returns the E of a "Result<T, E>" output, resolving a crate alias
// whose second parameter has a default.
func (n *normalizer) errorType(out *rdType) (string, string) {
	if out.Tag != "resolved_path" || lastSegment(out.Path.Path) != "Result" || out.Path.Args == nil || out.Path.Args.Angle == nil {
		return "", ""
	}
	var types []*rdType
	for _, a := range out.Path.Args.Angle.Args {
		if a.Type != nil {
			types = append(types, a.Type)
		}
	}
	var e *rdType
	switch {
	case len(types) >= 2:
		e = types[1]
	case len(types) == 1 && out.Path.ID != nil:
		if alias := n.doc.item(*out.Path.ID); alias != nil && alias.kind == "type_alias" {
			var a rdTypeAlias
			if alias.decode(&a) == nil && len(a.Generics.Params) >= 2 {
				if p := a.Generics.Params[1]; p.Kind.Type != nil {
					e = p.Kind.Type.Default
				}
			}
		}
	}
	if e == nil {
		return "", ""
	}
	r := &renderer{n: n, refs: newRefSet()}
	id := ""
	if e.Tag == "resolved_path" && e.Path.ID != nil {
		if t := n.refTarget(*e.Path.ID); strings.HasPrefix(t, "id:") {
			id = strings.TrimPrefix(t, "id:")
		}
	}
	return r.typ(e), id
}

// Macros.

func (n *normalizer) buildMacro(nd *node, it *schema.Item) {
	if nd.item.kind == "proc_macro" {
		var p rdProcMacro
		if nd.item.decode(&p) != nil {
			return
		}
		switch p.Kind {
		case "derive":
			it.Subkind = "derive"
			it.Signature = "#[derive(" + nd.name + ")]"
		case "attr":
			it.Subkind = "attribute"
			it.Signature = "#[" + nd.name + "]"
		default:
			it.Subkind = "function-like"
			it.Signature = nd.name + "!(..)"
		}
		return
	}
	var text string
	if nd.item.decode(&text) != nil {
		return
	}
	it.Subkind = "declarative"
	it.Signature = "macro_rules! " + nd.name
	arms := macroArms(text)
	switch {
	case len(arms) == 1:
		it.Signature += " { " + arms[0] + " => { ... } }"
	case len(arms) > 1:
		for _, a := range arms {
			it.Overloads = append(it.Overloads, schema.Overload{Signature: nd.name + "!" + a})
		}
	}
}

// macroArms returns the matcher of every arm of a macro_rules definition as
// written, delimiters included, on one line.
func macroArms(text string) []string {
	start := strings.Index(text, "{")
	if start < 0 {
		return nil
	}
	var arms []string
	pos := start + 1
	skip := func() {
		for pos < len(text) && (text[pos] == ' ' || text[pos] == '\n' || text[pos] == '\t' || text[pos] == '\r' || text[pos] == ';') {
			pos++
		}
	}
	for {
		skip()
		if pos >= len(text) || text[pos] == '}' {
			return arms
		}
		end := balanced(text, pos)
		if end < 0 {
			return arms
		}
		arms = append(arms, strings.Join(strings.Fields(text[pos:end]), " "))
		pos = end
		skip()
		if !strings.HasPrefix(text[pos:], "=>") {
			return arms
		}
		pos += 2
		skip()
		if end = balanced(text, pos); end < 0 {
			return arms
		}
		pos = end
	}
}

// balanced returns the end of the delimited group that starts at text[i], or
// -1 when text[i] does not open one.
func balanced(text string, i int) int {
	if i >= len(text) || !strings.ContainsRune("([{", rune(text[i])) {
		return -1
	}
	var stack []byte
	for j := i; j < len(text); j++ {
		switch c := text[j]; c {
		case '(', '[', '{':
			stack = append(stack, c)
		case ')', ']', '}':
			if len(stack) == 0 {
				return -1
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				return j + 1
			}
		}
	}
	return -1
}
