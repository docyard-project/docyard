package typescript

import (
	"slices"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// item builds a minimal item under parent; id is parent.name.
func item(parent, name, kind, signature string) schema.Item {
	id := name
	if parent != "" {
		id = parent + "." + name
	}
	return schema.Item{ID: id, Name: name, Parent: parent, Kind: kind, Signature: signature}
}

func refText(refs []schema.Ref) []string {
	var out []string
	for _, r := range refs {
		target := r.ID
		if target == "" {
			target = r.URL
		}
		out = append(out, r.Text+"="+target)
	}
	return out
}

func TestResolveRefs(t *testing.T) {
	ext := map[string]string{"Promise": "https://example.com/promise", "Map": "https://example.com/map"}
	lib := item("", "lib", schema.KindModule, "")
	widget := item("lib", "Widget", schema.KindInterface, "interface Widget")
	kind := item("lib", "Kind", schema.KindTypeAlias, "type Kind = 'a' | 'b'")
	ns := item("lib", "Names", schema.KindNamespace, "namespace Names")
	opts := item("lib.Names", "Options", schema.KindInterface, "interface Options")
	// Inside the namespace, Widget is the namespace's own and shadows the root's.
	inner := item("lib.Names", "Widget", schema.KindInterface, "interface Widget")
	alias := item("lib", "Gadget", schema.KindInterface, "export { Widget as Gadget }")
	alias.AliasOf = "lib.Widget"
	// A const and a type of one name: a reference means the type.
	val := item("lib", "Mode", schema.KindConstant, "const Mode: number")
	typ := item("lib", "Mode~typealias", schema.KindTypeAlias, "type Mode = number")
	typ.Name = "Mode"

	cases := []struct {
		name string
		it   schema.Item
		want []string
	}{
		{
			name: "plain names, nested members, and an external type",
			it:   item("lib", "f", schema.KindFunction, "function f(a: Widget, b: Names.Options): Promise<Kind>"),
			want: []string{"Widget=lib.Widget", "Names.Options=lib.Names.Options", "Promise=https://example.com/promise", "Kind=lib.Kind"},
		},
		{
			name: "an alias resolves to its canonical item",
			it:   item("lib", "g", schema.KindFunction, "function g(a: Gadget): void"),
			want: []string{"Gadget=lib.Widget"},
		},
		{
			name: "the longest resolvable prefix wins",
			it:   item("lib", "h", schema.KindFunction, "function h(a: Names.Options.Missing): Names.Nope"),
			want: []string{"Names.Options=lib.Names.Options", "Names=lib.Names"},
		},
		{
			name: "a namespace member sees the namespace first, then the root",
			it:   item("lib.Names", "n", schema.KindFunction, "function n(a: Widget, b: Kind, c: Options): void"),
			want: []string{"Widget=lib.Names.Widget", "Kind=lib.Kind", "Options=lib.Names.Options"},
		},
		{
			name: "type parameters of the item are not references",
			it: func() schema.Item {
				i := item("lib", "p", schema.KindFunction, "function p<Widget>(a: Widget): Kind")
				i.TypeParams = []schema.TypeParam{{Name: "Widget"}}
				return i
			}(),
			want: []string{"Kind=lib.Kind"},
		},
		{
			name: "type parameters of an enclosing type are not references",
			it:   item("lib.Box", "get", schema.KindMethod, "get(): Widget"),
			want: []string{},
		},
		{
			name: "property and parameter names, calls, and member access are not references",
			it:   item("lib", "q", schema.KindFunction, "function q(Widget: Kind, opts?: { Kind: number }): Widget.x"),
			want: []string{"Kind=lib.Kind", "Widget=lib.Widget"},
		},
		{
			name: "string literals are skipped",
			it:   item("lib", "s", schema.KindTypeAlias, `type s = "Widget" | 'Kind' | `+"`Widget`"),
			want: []string{},
		},
		{
			name: "infer and mapped type bindings are not references",
			it:   item("lib", "m", schema.KindTypeAlias, "type m<T> = T extends (infer Widget)[] ? Widget : { [Kind in keyof T]: Kind }"),
			want: []string{},
		},
		{
			name: "an item does not link to itself",
			it:   item("lib", "Widget2", schema.KindInterface, "interface Widget2 extends Widget2, Widget"),
			want: []string{"Widget=lib.Widget"},
		},
		{
			name: "a type wins over a value of the same name",
			it:   item("lib", "r", schema.KindFunction, "function r(a: Mode): void"),
			want: []string{"Mode=lib.Mode~typealias"},
		},
		{
			name: "an unknown name resolves to nothing",
			it:   item("lib", "u", schema.KindFunction, "function u(a: Nothing, m: Map<string, Widget>)"),
			want: []string{"Map=https://example.com/map", "Widget=lib.Widget"},
		},
	}
	box := item("lib", "Box", schema.KindClass, "class Box<Widget>")
	box.TypeParams = []schema.TypeParam{{Name: "Widget"}}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &schema.File{Items: []schema.Item{lib, widget, kind, ns, opts, inner, alias, val, typ, box, tc.it}}
			resolveRefs(f, ext)
			var got []string
			for _, it := range f.Items {
				if it.ID == tc.it.ID {
					got = refText(it.Refs)
				}
			}
			if got == nil {
				got = []string{}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("Refs of %q: got %v, want %v", tc.it.Signature, got, tc.want)
			}
		})
	}
}

// Refs read an item's overloads, bases, decorators, and types too.
func TestResolveRefsSources(t *testing.T) {
	lib := item("", "lib", schema.KindModule, "")
	a := item("lib", "A", schema.KindClass, "class A")
	b := item("lib", "B", schema.KindClass, "class B")
	c := item("lib", "C", schema.KindClass, "class C")
	d := item("lib", "D", schema.KindFunction, "function D()")
	target := item("lib", "x", schema.KindFunction, "function x(): void")
	target.Overloads = []schema.Overload{{Signature: "function x(a: A): void"}}
	target.Bases = []schema.Base{{Text: "B", Relation: "extends"}}
	target.Decorators = []schema.Decorator{{Name: "D", Text: "@D(C)"}}
	target.Type = "A"
	f := &schema.File{Items: []schema.Item{lib, a, b, c, d, target}}
	resolveRefs(f, nil)
	var got []string
	for _, it := range f.Items {
		if it.ID == "lib.x" {
			got = refText(it.Refs)
		}
	}
	slices.Sort(got)
	if want := []string{"A=lib.A", "B=lib.B", "C=lib.C", "D=lib.D"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// An alias entry carries no refs: it stands for its target.
func TestAliasHasNoRefs(t *testing.T) {
	lib := item("", "lib", schema.KindModule, "")
	a := item("lib", "A", schema.KindClass, "class A")
	al := item("lib", "B", schema.KindClass, "export { A as B }")
	al.AliasOf = "lib.A"
	f := &schema.File{Items: []schema.Item{lib, a, al}}
	resolveRefs(f, nil)
	if f.Items[2].Refs != nil {
		t.Errorf("alias Refs: got %v, want none", f.Items[2].Refs)
	}
}

func TestIsReference(t *testing.T) {
	for _, tc := range []struct {
		text string
		name string
		want bool
	}{
		{"a: Foo", "Foo", true},
		{"Foo: string", "Foo", false},
		{"Foo?: string", "Foo", false},
		{"x.Foo", "Foo", false},
		{"Foo(", "Foo", false},
		{`"a Foo b"`, "Foo", false},
		{"`${Foo}`", "Foo", false},
		{"A ? Foo : Bar", "Foo", true},
		{"@Foo(1)", "Foo", true},
	} {
		i := strings.Index(tc.text, tc.name)
		if got := isReference(tc.text, i, i+len(tc.name)); got != tc.want {
			t.Errorf("isReference(%q, %q): got %v, want %v", tc.text, tc.name, got, tc.want)
		}
	}
}
