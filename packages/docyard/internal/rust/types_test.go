package rust

import (
	"encoding/json"
	"strings"
	"testing"
)

func render(t *testing.T, typeJSON string) (string, []string) {
	t.Helper()
	var ty rdType
	if err := json.Unmarshal([]byte(typeJSON), &ty); err != nil {
		t.Fatalf("%s: %v", typeJSON, err)
	}
	r := &renderer{n: &normalizer{doc: &RustdocFile{}, nodes: map[int]*node{}}, refs: newRefSet()}
	text := r.typ(&ty)
	var refs []string
	for _, ref := range r.refs.refs {
		refs = append(refs, ref.Text)
	}
	return text, refs
}

func TestRenderTypes(t *testing.T) {
	path := func(name string, id int, args string) string {
		if args == "" {
			args = "null"
		}
		return `{"resolved_path": {"path": "` + name + `", "id": ` + itoa(id) + `, "args": ` + args + `}}`
	}
	angle := func(args ...string) string {
		return `{"angle_bracketed": {"args": [` + strings.Join(args, ",") + `], "constraints": []}}`
	}
	typ := func(t string) string { return `{"type": ` + t + `}` }
	prim := func(p string) string { return `{"primitive": "` + p + `"}` }

	for _, tc := range []struct{ name, in, want string }{
		{"primitive", prim("f64"), "f64"},
		{"generic", `{"generic": "T"}`, "T"},
		{"unit", `{"tuple": []}`, "()"},
		{"tuple", `{"tuple": [` + prim("u8") + `,` + prim("i8") + `]}`, "(u8, i8)"},
		{"one tuple", `{"tuple": [` + prim("u8") + `]}`, "(u8,)"},
		{"slice", `{"slice": ` + prim("u8") + `}`, "[u8]"},
		{"array", `{"array": {"type": ` + prim("f64") + `, "len": "N"}}`, "[f64; N]"},
		{"shared ref", `{"borrowed_ref": {"lifetime": null, "is_mutable": false, "type": ` + prim("str") + `}}`, "&str"},
		{"mutable ref with lifetime", `{"borrowed_ref": {"lifetime": "'a", "is_mutable": true, "type": ` + prim("str") + `}}`, "&'a mut str"},
		{"const pointer", `{"raw_pointer": {"is_mutable": false, "type": ` + prim("u8") + `}}`, "*const u8"},
		{"mut pointer", `{"raw_pointer": {"is_mutable": true, "type": ` + prim("u8") + `}}`, "*mut u8"},
		{"infer", `"infer"`, "_"},
		{"generic args", path("Vec", 1, angle(typ(prim("u8")))), "Vec<u8>"},
		{"qualified path", path("crate::a::Thing", 1, ""), "Thing"},
		{"const argument", path("Matrix", 1, angle(`{"const": {"expr": "3", "value": null, "is_literal": true}}`, typ(prim("f64")))), "Matrix<3, f64>"},
		{"lifetime argument", path("Edges", 1, angle(`{"lifetime": "'a"}`)), "Edges<'a>"},
		{"associated type constraint", path("Iterator", 1, `{"angle_bracketed": {"args": [], "constraints": [{"name": "Item", "args": null, "binding": {"equality": {"type": `+prim("u8")+`}}}]}}`), "Iterator<Item = u8>"},
		{"closure bound", path("Fn", 1, `{"parenthesized": {"inputs": [`+prim("u8")+`], "output": `+prim("bool")+`}}`), "Fn(u8) -> bool"},
		{"closure without output", path("FnMut", 1, `{"parenthesized": {"inputs": [], "output": null}}`), "FnMut()"},
		{"impl trait", `{"impl_trait": [{"trait_bound": {"trait": {"path": "Iterator", "id": 1, "args": null}, "generic_params": [], "modifier": "none"}}, {"outlives": "'a"}]}`, "impl Iterator + 'a"},
		{"dyn trait", `{"dyn_trait": {"traits": [{"trait": {"path": "Area", "id": 1, "args": null}, "generic_params": []}], "lifetime": "'a"}}`, "dyn Area + 'a"},
		{"higher ranked dyn", `{"dyn_trait": {"traits": [{"trait": {"path": "Fn", "id": 1, "args": {"parenthesized": {"inputs": [{"borrowed_ref": {"lifetime": "'a", "is_mutable": false, "type": ` + prim("u8") + `}}], "output": null}}}, "generic_params": [{"name": "'a", "kind": {"lifetime": {"outlives": []}}}]}], "lifetime": null}}`, "dyn for<'a> Fn(&'a u8)"},
		{"fn pointer", `{"function_pointer": {"sig": {"inputs": [["x", ` + prim("u8") + `]], "output": ` + prim("u8") + `, "is_c_variadic": false}, "generic_params": [], "header": {"is_const": false, "is_unsafe": true, "is_async": false, "abi": {"C": {"unwind": false}}}}}`, `unsafe extern "C" fn(u8) -> u8`},
		{"associated type of a parameter", `{"qualified_path": {"name": "Err", "args": null, "self_type": {"generic": "Self"}, "trait": {"path": "", "id": 2, "args": null}}}`, "Self::Err"},
		{"qualified with trait", `{"qualified_path": {"name": "Output", "args": null, "self_type": ` + path("Vec", 1, "") + `, "trait": {"path": "Add", "id": 2, "args": null}}}`, "<Vec as Add>::Output"},
	} {
		got, _ := render(t, tc.in)
		if got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// Two different documented types with one short name in one signature cannot
// both be linked by that name, so the second is written qualified.
func TestRefNameCollision(t *testing.T) {
	text, refs := render(t, `{"tuple": [
		{"resolved_path": {"path": "a::Result", "id": 1, "args": null}},
		{"resolved_path": {"path": "b::Result", "id": 2, "args": null}}]}`)
	if text != "(Result, Result)" {
		t.Errorf("got %q", text)
	}
	if len(refs) != 0 {
		t.Errorf("refs %v for items that are not documented", refs)
	}

	n := &normalizer{doc: &RustdocFile{}, nodes: map[int]*node{1: {id: "pkg.A"}, 2: {id: "pkg.B"}}}
	r := &renderer{n: n, refs: newRefSet()}
	var ty rdType
	_ = json.Unmarshal([]byte(`{"tuple": [{"resolved_path": {"path": "a::Result", "id": 1, "args": null}}, {"resolved_path": {"path": "b::Result", "id": 2, "args": null}}]}`), &ty)
	if got := r.typ(&ty); got != "(Result, b::Result)" {
		t.Errorf("documented collision: %q", got)
	}
	if len(r.refs.refs) != 2 || r.refs.refs[0].Text != "Result" || r.refs.refs[1].Text != "b::Result" {
		t.Errorf("refs: %+v", r.refs.refs)
	}
}

func TestCfgFeatures(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []string
	}{
		{`#[attr = CfgTrace([NameValue { name: "feature", value: Some("wkt"), span: src/lib.rs:46:7: 46:22 (#0) }])]`, []string{"wkt"}},
		{`#[attr = CfgTrace([NameValue { name: "feature", value: Some("a"), span: x }, NameValue { name: "feature", value: Some("b"), span: y }])]`, []string{"a", "b"}},
		{`#[attr = CfgTrace([Not(NameValue { name: "feature", value: Some("a"), span: x })])]`, nil},
		{`#[attr = CfgTrace([Word(unix)])]`, nil},
		{`#[attr = Inline(Hint)]`, nil},
	} {
		if got := cfgFeatures(tc.in); strings.Join(got, ",") != strings.Join(tc.want, ",") {
			t.Errorf("%s: features %v, want %v", tc.in, got, tc.want)
		}
	}
}
