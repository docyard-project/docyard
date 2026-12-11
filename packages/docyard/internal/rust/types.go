package rust

import (
	"sort"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// refSet collects the Refs of one item. A name that two different targets
// would share is qualified for the second one, so each Text resolves to one
// target and a reader linking every occurrence never links the wrong thing.
type refSet struct {
	// target maps a rendered name to what it stands for: "id:<id>",
	// "url:<url>", or "" for a name that is deliberately not linked.
	target map[string]string
	refs   []schema.Ref
}

func newRefSet() *refSet { return &refSet{target: map[string]string{}} }

// reserve makes name stand for the item that declares it, so a different type
// with the same short name (the std Result behind the crate's Result alias) is
// written qualified.
func (s *refSet) reserve(name, id string) {
	if name != "" {
		s.target[name] = "id:" + id
	}
}

// claim records that text stands for target ("id:..", "url:..", or "" for an
// unresolved name) and reports false when text already stands for another.
func (s *refSet) claim(text, target string) bool {
	if have, ok := s.target[text]; ok {
		return have == target
	}
	s.target[text] = target
	switch {
	case strings.HasPrefix(target, "id:"):
		s.refs = append(s.refs, schema.Ref{Text: text, ID: strings.TrimPrefix(target, "id:")})
	case strings.HasPrefix(target, "url:"):
		s.refs = append(s.refs, schema.Ref{Text: text, URL: strings.TrimPrefix(target, "url:")})
	}
	return true
}

// sorted returns the refs ordered by text so output does not depend on the
// order types happened to be rendered in.
func (s *refSet) sorted() []schema.Ref {
	out := append([]schema.Ref(nil), s.refs...)
	sort.Slice(out, func(i, j int) bool { return out[i].Text < out[j].Text })
	return out
}

// renderer turns rustdoc types and generics into Rust source text, recording
// the names it writes in refs.
type renderer struct {
	n    *normalizer
	refs *refSet
}

// pathText writes a path with its generic arguments.
func (r *renderer) pathText(p *rdPath) string {
	name := p.Path
	if i := strings.LastIndex(name, "::"); i >= 0 {
		name = name[i+2:]
	}
	if name == "" {
		return ""
	}
	target := ""
	if p.ID != nil {
		target = r.n.refTarget(*p.ID)
	}
	text := name
	if !r.refs.claim(text, target) {
		text = p.Path
		r.refs.claim(text, target)
	}
	return text + r.args(p.Args)
}

func (r *renderer) args(a *rdArgs) string {
	if a == nil {
		return ""
	}
	if a.Paren != nil {
		in := make([]string, len(a.Paren.Inputs))
		for i := range a.Paren.Inputs {
			in[i] = r.typ(&a.Paren.Inputs[i])
		}
		out := "(" + strings.Join(in, ", ") + ")"
		if a.Paren.Output != nil && !isUnit(a.Paren.Output) {
			out += " -> " + r.typ(a.Paren.Output)
		}
		return out
	}
	if a.Angle == nil {
		return ""
	}
	var parts []string
	for _, arg := range a.Angle.Args {
		switch {
		case arg.Lifetime != nil:
			parts = append(parts, *arg.Lifetime)
		case arg.Type != nil:
			parts = append(parts, r.typ(arg.Type))
		case arg.Const != nil:
			parts = append(parts, constText(arg.Const))
		default:
			parts = append(parts, "_")
		}
	}
	for _, c := range a.Angle.Constraints {
		text := c.Name + r.args(c.Args)
		switch {
		case c.Binding.Equality != nil:
			text += " = " + r.term(c.Binding.Equality)
		default:
			text += ": " + r.bounds(c.Binding.Constraint)
		}
		parts = append(parts, text)
	}
	if len(parts) == 0 {
		return ""
	}
	return "<" + strings.Join(parts, ", ") + ">"
}

func (r *renderer) term(t *rdTerm) string {
	if t.Type != nil {
		return r.typ(t.Type)
	}
	if t.Constant != nil {
		return constText(t.Constant)
	}
	return "_"
}

func constText(c *rdConst) string {
	if c.Expr != "" && c.Expr != "_" {
		return c.Expr
	}
	if c.Value != nil {
		return *c.Value
	}
	return "_"
}

func isUnit(t *rdType) bool { return t.Tag == "tuple" && len(t.Elems) == 0 }

// typ writes a type.
func (r *renderer) typ(t *rdType) string {
	switch t.Tag {
	case "resolved_path":
		return r.pathText(t.Path)
	case "generic", "primitive":
		return t.Name
	case "tuple":
		parts := make([]string, len(t.Elems))
		for i := range t.Elems {
			parts[i] = r.typ(&t.Elems[i])
		}
		if len(parts) == 1 {
			return "(" + parts[0] + ",)"
		}
		return "(" + strings.Join(parts, ", ") + ")"
	case "slice":
		return "[" + r.typ(t.Elem) + "]"
	case "array":
		return "[" + r.typ(t.Elem) + "; " + t.Len + "]"
	case "pat":
		return r.typ(t.Elem)
	case "borrowed_ref":
		out := "&"
		if t.Lifetime != "" {
			out += t.Lifetime + " "
		}
		if t.Mutable {
			out += "mut "
		}
		return out + r.typ(t.Elem)
	case "raw_pointer":
		if t.Mutable {
			return "*mut " + r.typ(t.Elem)
		}
		return "*const " + r.typ(t.Elem)
	case "impl_trait":
		return "impl " + r.bounds(t.Bounds)
	case "dyn_trait":
		var parts []string
		for _, pt := range t.Dyn.Traits {
			parts = append(parts, r.forLifetimes(pt.GenericParams)+r.pathText(&pt.Trait))
		}
		if t.Dyn.Lifetime != nil {
			parts = append(parts, *t.Dyn.Lifetime)
		}
		return "dyn " + strings.Join(parts, " + ")
	case "function_pointer":
		return r.fnPointer(t.Fn)
	case "qualified_path":
		return r.qualified(t.Qualified)
	case "infer":
		return "_"
	}
	return "_"
}

func (r *renderer) qualified(q *rdQualified) string {
	self := r.typ(&q.SelfType)
	if q.Trait == nil || q.Trait.Path == "" || q.SelfType.Tag == "generic" {
		return self + "::" + q.Name + r.args(q.Args)
	}
	return "<" + self + " as " + r.pathText(q.Trait) + ">::" + q.Name + r.args(q.Args)
}

func (r *renderer) fnPointer(f *rdFnPtr) string {
	out := r.forLifetimes(f.GenericParams)
	if f.Header.IsUnsafe {
		out += "unsafe "
	}
	if f.Header.ABI != "" {
		out += `extern "` + string(f.Header.ABI) + `" `
	}
	out += "fn(" + r.inputs(f.Sig) + ")"
	if f.Sig.Output != nil && !isUnit(f.Sig.Output) {
		out += " -> " + r.typ(f.Sig.Output)
	}
	return out
}

func (r *renderer) inputs(sig rdFnSig) string {
	parts := make([]string, 0, len(sig.Inputs)+1)
	for i := range sig.Inputs {
		parts = append(parts, r.typ(&sig.Inputs[i].Type))
	}
	if sig.CVariadic {
		parts = append(parts, "...")
	}
	return strings.Join(parts, ", ")
}

// forLifetimes writes the "for<'a> " prefix of a higher-ranked bound.
func (r *renderer) forLifetimes(params []rdGenericParam) string {
	var names []string
	for _, p := range params {
		names = append(names, p.Name)
	}
	if len(names) == 0 {
		return ""
	}
	return "for<" + strings.Join(names, ", ") + "> "
}

// bound writes one bound of a type parameter, trait, or impl Trait.
func (r *renderer) bound(b rdBound) string {
	switch {
	case b.TraitBound != nil:
		t := b.TraitBound
		prefix := ""
		switch t.Modifier {
		case "maybe":
			prefix = "?"
		case "maybe_const":
			prefix = "~const "
		}
		return r.forLifetimes(t.GenericParams) + prefix + r.pathText(&t.Trait)
	case b.Outlives != nil:
		return *b.Outlives
	}
	return ""
}

func (r *renderer) bounds(bs []rdBound) string {
	var parts []string
	for _, b := range bs {
		if s := r.bound(b); s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, " + ")
}

// genericParams writes "<'a, T: Bound = Default, const N: usize = 8>", without
// the parameters rustdoc synthesizes for impl Trait arguments. It returns ""
// when nothing remains.
func (r *renderer) genericParams(gs *rdGenerics) string {
	var parts []string
	for _, p := range gs.Params {
		if p.synthetic() {
			continue
		}
		parts = append(parts, r.genericParam(p))
	}
	if len(parts) == 0 {
		return ""
	}
	return "<" + strings.Join(parts, ", ") + ">"
}

func (r *renderer) genericParam(p rdGenericParam) string {
	switch {
	case p.Kind.Lifetime != nil:
		out := p.Name
		if len(p.Kind.Lifetime.Outlives) > 0 {
			out += ": " + strings.Join(p.Kind.Lifetime.Outlives, " + ")
		}
		return out
	case p.Kind.Const != nil:
		out := "const " + p.Name + ": " + r.typ(&p.Kind.Const.Type)
		if p.Kind.Const.Default != nil {
			out += " = " + *p.Kind.Const.Default
		}
		return out
	case p.Kind.Type != nil:
		out := p.Name
		if b := r.bounds(p.Kind.Type.Bounds); b != "" {
			out += ": " + b
		}
		if p.Kind.Type.Default != nil {
			out += " = " + r.typ(p.Kind.Type.Default)
		}
		return out
	}
	return p.Name
}

// whereClause writes " where A: B, C: D", or "" when there are no predicates.
func (r *renderer) whereClause(gs *rdGenerics) string {
	var parts []string
	for _, w := range gs.Where {
		switch {
		case w.Bound != nil:
			parts = append(parts, r.forLifetimes(w.Bound.GenericParams)+r.typ(&w.Bound.Type)+": "+r.bounds(w.Bound.Bounds))
		case w.Lifetime != nil:
			text := w.Lifetime.Lifetime
			if len(w.Lifetime.Outlives) > 0 {
				text += ": " + strings.Join(w.Lifetime.Outlives, " + ")
			}
			parts = append(parts, text)
		case w.Eq != nil:
			parts = append(parts, r.typ(&w.Eq.Lhs)+" == "+r.term(&w.Eq.Rhs))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return " where " + strings.Join(parts, ", ")
}

// typeParams converts generics to schema type parameters. A predicate in the
// where clause that bounds a bare parameter is folded into that parameter's
// bound, so "I: IntoIterator" reads the same wherever it was written.
func (r *renderer) typeParams(gs *rdGenerics) []schema.TypeParam {
	var out []schema.TypeParam
	for _, p := range gs.Params {
		if p.synthetic() {
			continue
		}
		tp := schema.TypeParam{Name: p.Name}
		switch {
		case p.Kind.Lifetime != nil:
			tp.Kind = "lifetime"
			tp.Bound = strings.Join(p.Kind.Lifetime.Outlives, " + ")
		case p.Kind.Const != nil:
			tp.Kind = "const"
			tp.Bound = r.typ(&p.Kind.Const.Type)
			if p.Kind.Const.Default != nil {
				tp.Default = *p.Kind.Const.Default
			}
		case p.Kind.Type != nil:
			bounds := []string{}
			if b := r.bounds(p.Kind.Type.Bounds); b != "" {
				bounds = append(bounds, b)
			}
			for _, w := range gs.Where {
				if w.Bound != nil && len(w.Bound.GenericParams) == 0 &&
					w.Bound.Type.Tag == "generic" && w.Bound.Type.Name == p.Name {
					if b := r.bounds(w.Bound.Bounds); b != "" {
						bounds = append(bounds, b)
					}
				}
			}
			tp.Bound = strings.Join(bounds, " + ")
			if p.Kind.Type.Default != nil {
				tp.Default = r.typ(p.Kind.Type.Default)
			}
		}
		out = append(out, tp)
	}
	return out
}
