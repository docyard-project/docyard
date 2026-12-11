package typescript

import (
	"regexp"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// Refs: the names in an item's signature and type strings, resolved to the
// documented items (or external documentation) they stand for.
//
// A name is a chain of identifiers joined by dots ("Widget",
// "WidgetNames.NormalizeOptions"). It resolves lexically: first among the
// children of the enclosing namespaces and the library root, nearest first,
// then down the rest of the chain. A name that is a type parameter of the item
// or of an enclosing type, or a name in a key position (`name: T`), is never a
// reference.

var chainRE = regexp.MustCompile(`[A-Za-z_$][A-Za-z0-9_$]*(?:\.[A-Za-z_$][A-Za-z0-9_$]*)*`)

// localBindingRE finds names a type expression binds itself: infer U, and the
// K of a mapped type [K in ...].
var localBindingRE = regexp.MustCompile(`\binfer\s+([A-Za-z_$][A-Za-z0-9_$]*)|\[\s*([A-Za-z_$][A-Za-z0-9_$]*)\s+in\s`)

type refResolver struct {
	byID      map[string]*schema.Item
	children  map[string][]*schema.Item
	externals map[string]string
}

func resolveRefs(f *schema.File, externals map[string]string) {
	r := &refResolver{
		byID:      make(map[string]*schema.Item, len(f.Items)),
		children:  map[string][]*schema.Item{},
		externals: externals,
	}
	for i := range f.Items {
		it := &f.Items[i]
		r.byID[it.ID] = it
		r.children[it.Parent] = append(r.children[it.Parent], it)
	}
	for i := range f.Items {
		it := &f.Items[i]
		it.Refs = r.refsOf(it)
	}
}

// typeParamNames lists the type parameters in scope for it: its own, those of
// its call forms, and those of every enclosing item.
func (r *refResolver) typeParamNames(it *schema.Item) map[string]bool {
	names := map[string]bool{}
	for cur := it; cur != nil; cur = r.byID[cur.Parent] {
		for _, tp := range cur.TypeParams {
			names[tp.Name] = true
		}
		for _, o := range cur.Overloads {
			for _, tp := range o.TypeParams {
				names[tp.Name] = true
			}
		}
	}
	return names
}

// texts returns the strings of it in which names are references.
func texts(it *schema.Item) []string {
	out := []string{it.Signature, it.Type}
	for _, b := range it.Bases {
		out = append(out, b.Text)
	}
	for _, d := range it.Decorators {
		out = append(out, d.Text)
	}
	for _, o := range it.Overloads {
		out = append(out, o.Signature)
	}
	for _, p := range it.Params {
		out = append(out, p.Type)
	}
	if it.Returns != nil {
		out = append(out, it.Returns.Type)
	}
	return out
}

func (r *refResolver) refsOf(it *schema.Item) []schema.Ref {
	if it.AliasOf != "" {
		return nil
	}
	excluded := r.typeParamNames(it)
	scopes := r.scopes(it)
	var refs []schema.Ref
	seen := map[string]bool{}
	add := func(ref schema.Ref) {
		if !seen[ref.Text] {
			seen[ref.Text] = true
			refs = append(refs, ref)
		}
	}
	for _, text := range texts(it) {
		if text == "" {
			continue
		}
		local := map[string]bool{}
		for _, m := range localBindingRE.FindAllStringSubmatch(text, -1) {
			local[m[1]+m[2]] = true
		}
		for _, loc := range chainRE.FindAllStringIndex(text, -1) {
			if !isReference(text, loc[0], loc[1]) {
				continue
			}
			parts := strings.Split(text[loc[0]:loc[1]], ".")
			if excluded[parts[0]] || local[parts[0]] {
				continue
			}
			if ref, ok := r.resolve(parts, scopes, it); ok {
				add(ref)
			}
		}
	}
	return refs
}

// isReference reports whether the identifier chain at text[start:end] can be a
// reference: it does not continue a member access, and does not name a
// property, a parameter, or a callee.
func isReference(text string, start, end int) bool {
	if start > 0 {
		switch text[start-1] {
		case '.', '"', '\'', '`':
			return false
		}
	}
	rest := text[end:]
	switch {
	case strings.HasPrefix(rest, ":"), strings.HasPrefix(rest, "?:"):
		return false
	case strings.HasPrefix(rest, "(") && (start == 0 || text[start-1] != '@'):
		// A call, or a method's own name; a decorator's name is a reference.
		return false
	}
	return !insideString(text, start)
}

// insideString reports whether position at lies in a string or template
// literal of text.
func insideString(text string, at int) bool {
	var quote byte
	for i := 0; i < at; i++ {
		c := text[i]
		switch {
		case quote != 0:
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'' || c == '`':
			quote = c
		}
	}
	return quote != 0
}

// scopes lists the items whose children are visible by plain name from it,
// nearest first: the enclosing namespaces and the library root.
func (r *refResolver) scopes(it *schema.Item) []*schema.Item {
	var out []*schema.Item
	for cur := r.byID[it.Parent]; cur != nil; cur = r.byID[cur.Parent] {
		if cur.Kind == schema.KindModule || cur.Kind == schema.KindNamespace {
			out = append(out, cur)
		}
	}
	return out
}

func (r *refResolver) resolve(parts []string, scopes []*schema.Item, from *schema.Item) (schema.Ref, bool) {
	for n := len(parts); n >= 1; n-- {
		if target := r.lookup(parts[:n], scopes); target != nil && target.ID != from.ID {
			return schema.Ref{Text: strings.Join(parts[:n], "."), ID: target.ID}, true
		}
	}
	if url, ok := r.externals[parts[0]]; ok {
		return schema.Ref{Text: parts[0], URL: url}, true
	}
	return schema.Ref{}, false
}

func (r *refResolver) lookup(parts []string, scopes []*schema.Item) *schema.Item {
	for _, scope := range scopes {
		cur := r.child(scope.ID, parts[0])
		for _, p := range parts[1:] {
			if cur == nil {
				break
			}
			cur = r.child(cur.ID, p)
		}
		if cur != nil {
			return cur
		}
	}
	return nil
}

// child returns the item called name under parent, with an alias replaced by
// its target. Where a name is shared by a type and a value, the type wins.
func (r *refResolver) child(parent, name string) *schema.Item {
	var found *schema.Item
	for _, c := range r.children[parent] {
		if c.Name != name {
			continue
		}
		if c.AliasOf != "" {
			c = r.byID[c.AliasOf]
		}
		if c == nil {
			continue
		}
		if found == nil || (!isTypeKind(found.Kind) && isTypeKind(c.Kind)) {
			found = c
		}
	}
	return found
}

func isTypeKind(kind string) bool {
	switch kind {
	case schema.KindClass, schema.KindInterface, schema.KindEnum, schema.KindTypeAlias, schema.KindNamespace:
		return true
	}
	return false
}
