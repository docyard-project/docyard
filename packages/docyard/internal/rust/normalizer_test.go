package rust

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// fixtureFile normalizes the checked-in rustdoc JSON of the fixture crate
// (built with its extra feature) and returns the decoded docs file.
func fixtureFile(t *testing.T) (schema.File, map[string]*schema.Item) {
	t.Helper()
	f, err := schema.Decode(normalizeFixture(t, readTestdata(t, "fixture.rustdoc.json")))
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]*schema.Item{}
	for i := range f.Items {
		byID[f.Items[i].ID] = &f.Items[i]
	}
	return f, byID
}

func item(t *testing.T, byID map[string]*schema.Item, id string) *schema.Item {
	t.Helper()
	full := "docyard_rust_fixture"
	if id != "" {
		full += "." + id
	}
	it := byID[full]
	if it == nil {
		t.Fatalf("no item %q", id)
	}
	return it
}

// The output matches the checked-in file byte for byte, conforms to the
// schema, and is the same on every run.
func TestFixtureGolden(t *testing.T) {
	input := readTestdata(t, "fixture.rustdoc.json")
	got := normalizeFixture(t, input)
	if want := readTestdata(t, "fixture.docs.json"); !bytes.Equal(got, want) {
		t.Errorf("output differs from testdata/fixture.docs.json; regenerate it with TestUpdateTestdata if the change is intended")
	}
	if err := schema.Validate(got); err != nil {
		t.Errorf("output does not conform to the schema:\n%v", err)
	}
	for i := 0; i < 10; i++ {
		if again := normalizeFixture(t, input); !bytes.Equal(got, again) {
			t.Fatalf("run %d produced different bytes", i)
		}
	}
}

// Signatures are decoded from rustdoc's types: generics, lifetimes, where
// clauses, const generics with defaults, and every function qualifier. No
// placeholder reaches the output.
func TestSignatures(t *testing.T) {
	f, byID := fixtureFile(t)
	for id, want := range map[string]string{
		"add":                   "pub fn add(left: u64, right: u64) -> u64",
		"checked_div":           "pub fn checked_div(dividend: u32, divisor: u32) -> Res<u32>",
		"longest":               "pub fn longest<'a>(a: &'a str, b: &'a str) -> &'a str",
		"total":                 "pub fn total<I>(items: I) -> u32 where I: IntoIterator<Item = u32>",
		"twice":                 "pub fn twice<F>(x: u32, f: F) -> u32 where F: Fn(u32) -> u32",
		"square":                "pub const fn square(x: u32) -> u32",
		"fetch":                 "pub async fn fetch(url: impl AsRef<str>) -> Res<String>",
		"read":                  "pub unsafe fn read(ptr: *const u8) -> u8",
		"c_add":                 `pub extern "C" fn c_add(a: i32, b: i32) -> i32`,
		"Res":                   "pub type Res<T, E = MathError> = Result<T, E>",
		"geometry.Grid":         "pub struct Grid<T, const N: usize = 4> where T: Copy",
		"geometry.Window":       "pub struct Window<'a>",
		"geometry.Bits":         "pub union Bits",
		"geometry.Zeroable":     "pub unsafe trait Zeroable",
		"Scalar":                "pub trait Scalar: Copy + PartialOrd",
		"geometry.Shape.bounds": "fn bounds(&self) -> Self::Bounds",
		"geometry.Shape.Bounds": "type Bounds: Copy",
		"geometry.Point.shift":  "pub fn shift(&mut self, dx: f64, dy: f64)",
		"geometry.Kind.Line":    "Line = 2",
		"MathError.Overflow":    "Overflow(u32, u32)",
		"MathError.OutOfRange":  "OutOfRange { value: u32, max: u32 }",
		"geometry.Meters.0":     "pub 0: f64",
		"MAX":                   "pub const MAX: u32",
		"COUNTER":               "pub static COUNTER: AtomicU32",
		"pair":                  "macro_rules! pair",
		"unit":                  "macro_rules! unit { () => { ... } }",
	} {
		if got := item(t, byID, id).Signature; got != want {
			t.Errorf("%s: signature %q, want %q", id, got, want)
		}
	}
	for _, it := range f.Items {
		if strings.Contains(it.Signature, "(_") || strings.Contains(it.Signature, ", _") || strings.Contains(it.Signature, "(...)") {
			t.Errorf("%s: placeholder in signature %q", it.ID, it.Signature)
		}
		for _, p := range it.Params {
			if p.Name == "_" || p.Type == "" && p.Kind != "var-positional" {
				t.Errorf("%s: parameter %+v is a placeholder", it.ID, p)
			}
		}
	}
}

func TestParamsAndReturns(t *testing.T) {
	_, byID := fixtureFile(t)
	div := item(t, byID, "checked_div")
	if len(div.Params) != 2 || div.Params[0].Name != "dividend" || div.Params[0].Type != "u32" || div.Params[0].Kind != "positional" {
		t.Errorf("checked_div params: %+v", div.Params)
	}
	if div.Returns == nil || div.Returns.Type != "Res<u32>" {
		t.Errorf("checked_div returns: %+v", div.Returns)
	}
	// The receiver is in the signature and not in the parameters.
	if p := item(t, byID, "geometry.Point.shifted"); len(p.Params) != 2 || p.Params[0].Name != "dx" {
		t.Errorf("shifted params: %+v", p.Params)
	}
	if shift := item(t, byID, "geometry.Point.shift"); shift.Returns != nil {
		t.Errorf("a function returning () has returns %+v", shift.Returns)
	}
	tp := item(t, byID, "geometry.Grid").TypeParams
	if len(tp) != 2 || tp[0].Name != "T" || tp[0].Bound != "Copy" ||
		tp[1].Name != "N" || tp[1].Kind != "const" || tp[1].Bound != "usize" || tp[1].Default != "4" {
		t.Errorf("Grid type params: %+v", tp)
	}
	if lt := item(t, byID, "longest").TypeParams; len(lt) != 1 || lt[0].Kind != "lifetime" || lt[0].Name != "'a" {
		t.Errorf("longest type params: %+v", lt)
	}
	// A bound written in the where clause is also the parameter's bound.
	if tt := item(t, byID, "total").TypeParams; len(tt) != 1 || tt[0].Bound != "IntoIterator<Item = u32>" {
		t.Errorf("total type params: %+v", tt)
	}
}

func TestModifiersAndDecorators(t *testing.T) {
	_, byID := fixtureFile(t)
	want := map[string][]string{
		"square":                  {"const"},
		"fetch":                   {"async"},
		"read":                    {"unsafe"},
		"c_add":                   {"extern"},
		"MathError":               {"non-exhaustive"},
		"geometry.Zeroable":       {"unsafe"},
		"geometry.Point.new":      {"const", "static"},
		"geometry.Shape.area":     {"abstract"},
		"geometry.Shape.is_empty": {"default"},
		"geometry.Point.from_str": {"override", "static"},
	}
	for id, mods := range want {
		if got := item(t, byID, id).Modifiers; strings.Join(got, ",") != strings.Join(mods, ",") {
			t.Errorf("%s: modifiers %v, want %v", id, got, mods)
		}
	}
	kind := item(t, byID, "geometry.Kind")
	if len(kind.Decorators) != 2 || kind.Decorators[1].Text != "#[repr(u8)]" || kind.Decorators[0].Text != "#[derive(Debug, Clone, Copy, PartialEq)]" {
		t.Errorf("Kind decorators: %+v", kind.Decorators)
	}
	if v := item(t, byID, "geometry.Kind.Point"); v.Value != "1" {
		t.Errorf("Kind::Point value %q, want 1", v.Value)
	}
	if bits := item(t, byID, "geometry.Bits"); bits.Subkind != "union" || bits.Kind != schema.KindStruct {
		t.Errorf("union: kind %q subkind %q", bits.Kind, bits.Subkind)
	}
	if sq := item(t, byID, "square"); len(sq.Decorators) != 1 || sq.Decorators[0].Text != "#[must_use]" {
		t.Errorf("square decorators: %+v", sq.Decorators)
	}
}

func TestMembersAndOrder(t *testing.T) {
	f, byID := fixtureFile(t)
	// Fields, associated constants, and methods come from the item graph.
	for _, id := range []string{
		"geometry.Point.x", "geometry.Point.ORIGIN", "geometry.Point.new",
		"geometry.Grid.LEN", "geometry.Shape.DIMENSIONS", "geometry.Shape.Bounds",
		"MathError.OutOfRange.value", "MathError.Overflow.0", "Scalar.ZERO", "Limits.contains",
	} {
		item(t, byID, id)
	}
	if it := item(t, byID, "geometry.Point.x"); it.Kind != schema.KindField || it.Type != "f64" {
		t.Errorf("field: %+v", it)
	}
	if it := item(t, byID, "geometry.Shape.Bounds"); it.Kind != schema.KindTypeAlias {
		t.Errorf("associated type kind %q", it.Kind)
	}
	// Members keep source order, not alphabetical order.
	var members []string
	for _, it := range f.Items {
		if it.Parent == "docyard_rust_fixture.geometry.Kind" {
			members = append(members, it.Name)
		}
	}
	if strings.Join(members, ",") != "Point,Line" {
		t.Errorf("Kind variants %v, want source order", members)
	}
	// Private items and #[doc(hidden)] items are absent.
	for _, id := range []string{"private_helper", "hidden", "internal"} {
		if byID["docyard_rust_fixture."+id] != nil {
			t.Errorf("%s leaked into the output", id)
		}
	}
	// Trait impls other than documented members are not items.
	if byID["docyard_rust_fixture.geometry.Point.fmt"] != nil || byID["docyard_rust_fixture.geometry.Point.area"] != nil {
		t.Error("undocumented trait impl members became items")
	}
}

// A type defined in a private module and re-exported is filed at the first
// public path; a type with a public home gets an alias entry elsewhere.
func TestReexports(t *testing.T) {
	_, byID := fixtureFile(t)
	if it := item(t, byID, "Limits"); it.AliasOf != "" || it.Kind != schema.KindStruct {
		t.Errorf("Limits should be canonical at the crate root: %+v", it)
	}
	if byID["docyard_rust_fixture.internal.Limits"] != nil {
		t.Error("Limits is also filed under the private module")
	}
	alias := item(t, byID, "prelude.Point")
	if alias.AliasOf != "docyard_rust_fixture.geometry.Point" || alias.Kind != schema.KindStruct {
		t.Errorf("prelude.Point: %+v", alias)
	}
	if alias.Signature != "pub use crate::geometry::Point" || alias.Summary == "" {
		t.Errorf("prelude.Point: signature %q, summary %q", alias.Signature, alias.Summary)
	}
	// A glob of a module re-exports each of its items.
	for _, id := range []string{"prelude.Kind", "prelude.Shape", "prelude.add"} {
		if item(t, byID, id).AliasOf == "" {
			t.Errorf("%s is not an alias", id)
		}
	}
	for _, it := range byID {
		if it.AliasOf != "" && len(it.Examples) > 0 {
			t.Errorf("alias %s carries examples", it.ID)
		}
	}
}

func TestBases(t *testing.T) {
	_, byID := fixtureFile(t)
	point := item(t, byID, "geometry.Point")
	var texts []string
	for _, b := range point.Bases {
		texts = append(texts, b.Text)
		if b.Relation != "implements" {
			t.Errorf("Point base %+v is not implements", b)
		}
		if b.Text == "Shape" && b.ID != "docyard_rust_fixture.geometry.Shape" {
			t.Errorf("Shape base is not resolved: %+v", b)
		}
	}
	if got := strings.Join(texts, ","); got != "FromStr,Shape,Zeroable" {
		t.Errorf("Point bases %q", got)
	}
	// Derives are one decorator, not bases.
	if d := point.Decorators; len(d) != 1 || d[0].Text != "#[derive(Debug, Clone, Copy, PartialEq, Default)]" {
		t.Errorf("Point decorators: %+v", d)
	}
	scalar := item(t, byID, "Scalar")
	if len(scalar.Bases) != 2 || scalar.Bases[0].Relation != "extends" || scalar.Bases[1].Text != "PartialOrd" {
		t.Errorf("Scalar bases: %+v", scalar.Bases)
	}
	// Implementors that no documented type carries (primitives, blanket impls)
	// are listed on the trait.
	for id, want := range map[string]string{
		"Scalar":            "- `impl Scalar for u32`\n- `impl Scalar for u8`",
		"geometry.Describe": "- `impl<T: Shape + ?Sized> Describe for T`",
	} {
		s := item(t, byID, id).Sections
		if len(s) != 1 || s[0].Kind != "other" || s[0].Title != "Other implementors" || s[0].Markdown != want {
			t.Errorf("%s sections: %+v", id, s)
		}
	}
}

// Prose becomes Markdown: intra-doc links point at items, hidden example lines
// are gone, flags survive, and the standard sections are split off.
func TestDocs(t *testing.T) {
	_, byID := fixtureFile(t)
	root := item(t, byID, "")
	if !strings.Contains(root.Description, "[`geometry`](docyard:docyard_rust_fixture.geometry)") {
		t.Errorf("shortcut link not rewritten: %q", root.Description)
	}
	if !strings.Contains(root.Description, "#### Feature flags") || !strings.Contains(root.Description, "| `extra` |") {
		t.Errorf("heading or table lost: %q", root.Description)
	}
	if len(root.Examples) != 1 || strings.Contains(root.Examples[0].Code, "_hidden") || strings.Contains(root.Description, "# Examples") {
		t.Errorf("root examples: %+v", root.Examples)
	}

	point := item(t, byID, "geometry.Point")
	for _, want := range []string{
		"[`Point::new`](docyard:docyard_rust_fixture.geometry.Point.new)",
		"[the unit](docyard:docyard_rust_fixture.geometry.Meters)",
		"[reference link](docyard:docyard_rust_fixture.geometry.Point)",
	} {
		if !strings.Contains(point.Description, want) {
			t.Errorf("Point description lacks %q:\n%s", want, point.Description)
		}
	}
	if strings.Contains(point.Description, "[pt]:") {
		t.Errorf("link definition kept: %q", point.Description)
	}

	div := item(t, byID, "checked_div")
	if len(div.Examples) != 3 {
		t.Fatalf("checked_div examples: %+v", div.Examples)
	}
	if ex := div.Examples[0]; ex.Text != "Divides evenly:" || strings.Contains(ex.Code, "# ") || strings.Contains(ex.Code, "fn main") || ex.Language != "rust" {
		t.Errorf("first example: %+v", ex)
	}
	if ex := div.Examples[1]; ex.Title != "Division by zero" || len(ex.Flags) != 1 || ex.Flags[0] != "should-panic" {
		t.Errorf("second example: %+v", ex)
	}
	if ex := div.Examples[2]; ex.Language != "text" || ex.Code != "not rust" {
		t.Errorf("third example: %+v", ex)
	}
	if strings.Contains(div.Description, "Examples") || strings.Contains(div.Description, "Errors") || strings.Contains(div.Description, "Panics") {
		t.Errorf("sections left in the description: %q", div.Description)
	}
	kinds := map[string]string{}
	for _, s := range div.Sections {
		kinds[s.Kind] = s.Markdown
	}
	if !strings.Contains(kinds["errors"], "docyard:docyard_rust_fixture.MathError.DivideByZero") || !strings.HasPrefix(kinds["panics"], "Never panics") {
		t.Errorf("checked_div sections: %+v", div.Sections)
	}
	if len(div.Raises) != 2 || div.Raises[0].Type != "MathError::DivideByZero" || div.Raises[0].ID != "docyard_rust_fixture.MathError.DivideByZero" {
		t.Errorf("checked_div raises: %+v", div.Raises)
	}
	// The error types are the linked types, named by the type and not by the
	// link text, and other linked items are not errors.
	if r := item(t, byID, "parse").Raises; len(r) != 1 || r[0].Type != "MathError" || r[0].ID != "docyard_rust_fixture.MathError" {
		t.Errorf("parse raises: %+v", r)
	}
	if s := item(t, byID, "read").Sections; len(s) != 1 || s[0].Kind != "safety" {
		t.Errorf("read sections: %+v", s)
	}
	if r := item(t, byID, "geometry.Point.from_str").Raises; len(r) != 1 || r[0].Type != "MathError::DivideByZero" {
		t.Errorf("from_str raises: %+v", r)
	}
}

func TestRefs(t *testing.T) {
	_, byID := fixtureFile(t)
	div := item(t, byID, "checked_div")
	if len(div.Refs) != 1 || div.Refs[0].Text != "Res" || div.Refs[0].ID != "docyard_rust_fixture.Res" {
		t.Errorf("checked_div refs: %+v", div.Refs)
	}
	// A type of another crate links to its documentation.
	fetch := item(t, byID, "fetch")
	var asRef, str bool
	for _, r := range fetch.Refs {
		asRef = asRef || (r.Text == "AsRef" && strings.HasSuffix(r.URL, "/trait.AsRef.html"))
		str = str || r.Text == "String" && strings.HasSuffix(r.URL, "/struct.String.html")
	}
	if !asRef || !str {
		t.Errorf("fetch refs: %+v", fetch.Refs)
	}
}

func TestDeprecationAndFeatures(t *testing.T) {
	_, byID := fixtureFile(t)
	d := item(t, byID, "old_add").Deprecated
	if d == nil || d.Since != "0.2.0" || d.Replacement != "docyard_rust_fixture.add" ||
		d.Message != "use [`add`](docyard:docyard_rust_fixture.add) instead" {
		t.Errorf("old_add deprecation: %+v", d)
	}
	if item(t, byID, "add").Deprecated != nil {
		t.Error("add is not deprecated")
	}
	// A gate on a module applies to everything in it, and to an alias of it.
	for _, id := range []string{"extra", "extra.bonus"} {
		if got := item(t, byID, id).Features; len(got) != 1 || got[0] != "extra" {
			t.Errorf("%s features: %v", id, got)
		}
	}
	if got := item(t, byID, "add").Features; len(got) != 0 {
		t.Errorf("add features: %v", got)
	}
}

func TestMacros(t *testing.T) {
	_, byID := fixtureFile(t)
	pair := item(t, byID, "pair")
	if pair.Kind != schema.KindMacro || len(pair.Overloads) != 2 ||
		pair.Overloads[0].Signature != "pair!()" || pair.Overloads[1].Signature != "pair!($a:expr, $b:expr)" {
		t.Errorf("pair: %+v", pair)
	}
	if len(pair.Decorators) != 1 || pair.Decorators[0].Text != "#[macro_export]" {
		t.Errorf("pair decorators: %+v", pair.Decorators)
	}
	if len(item(t, byID, "unit").Overloads) != 0 {
		t.Error("a macro with one arm has no overloads")
	}
}

// The source files are read for what rustdoc leaves out: the initializer of a
// constant and the position of an out-of-line module.
func TestSourceBackedFields(t *testing.T) {
	doc, err := ParseRustdoc(readTestdata(t, "fixture.rustdoc.json"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := Normalize(doc, NormalizeOptions{ReadSource: func(file string) ([]byte, bool) {
		data, err := os.ReadFile(filepath.Join("testdata", "fixture", filepath.FromSlash(file)))
		return data, err == nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	var double *schema.Item
	var rootChildren []string
	for i, it := range res.Items {
		if it.ID == "docyard_rust_fixture.DOUBLE_MAX" {
			double = &res.Items[i]
		}
		if it.Parent == res.Root {
			rootChildren = append(rootChildren, it.Name)
		}
	}
	if double == nil || double.Value != "MAX * 2" {
		t.Errorf("DOUBLE_MAX: %+v", double)
	}
	// "mod geometry;" and "mod extra;" come before the re-exports and items
	// that follow them in lib.rs, and in declaration order.
	if got := strings.Join(rootChildren[:2], ","); got != "geometry,extra" {
		t.Errorf("root children start %q (all %v)", got, rootChildren)
	}
}

func TestNormalizeRejectsUnparsedDocument(t *testing.T) {
	if _, err := Normalize(&RustdocFile{}, NormalizeOptions{}); err == nil {
		t.Error("Normalize accepted a document that ParseRustdoc did not produce")
	}
}

// A re-export that cannot be documented is reported, not dropped silently.
func TestReexportDiagnostics(t *testing.T) {
	const doc = `{
	  "format_version": 61, "root": 0, "crate_version": "1.0.0",
	  "index": {
	    "0": {"id": 0, "crate_id": 0, "name": "c", "visibility": "public", "inner": {"module": {"is_crate": true, "items": [1, 2, 3]}}},
	    "1": {"id": 1, "crate_id": 0, "span": {"filename": "src/lib.rs", "begin": [3, 1], "end": [3, 20]}, "visibility": "public",
	          "inner": {"use": {"source": "std::fmt::Debug", "name": "Debug", "id": 9, "is_glob": false}}},
	    "2": {"id": 2, "crate_id": 0, "span": {"filename": "src/lib.rs", "begin": [4, 1], "end": [4, 20]}, "visibility": "public",
	          "inner": {"use": {"source": "E::*", "name": "E", "id": 4, "is_glob": true}}},
	    "3": {"id": 3, "crate_id": 0, "span": {"filename": "src/lib.rs", "begin": [5, 1], "end": [5, 20]}, "visibility": "public",
	          "inner": {"use": {"source": "gone::Thing", "name": "Thing", "id": null, "is_glob": false}}},
	    "4": {"id": 4, "crate_id": 0, "name": "E", "visibility": "public", "inner": {"enum": {"generics": {"params": [], "where_predicates": []}, "variants": [], "impls": []}}}
	  },
	  "paths": {}, "external_crates": {}
	}`
	parsed, err := ParseRustdoc([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	res, err := Normalize(parsed, NormalizeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 1 || res.Items[0].ID != "c" {
		t.Errorf("items: %+v", res.Items)
	}
	var got []string
	for _, d := range res.Diagnostics {
		got = append(got, d.Level+":"+d.File+":"+itoa(d.Line))
		if d.Message == "" {
			t.Error("empty diagnostic message")
		}
	}
	want := "info:src/lib.rs:3,warning:src/lib.rs:4,info:src/lib.rs:5"
	if strings.Join(got, ",") != want {
		t.Errorf("diagnostics %v, want %s", got, want)
	}
}

// The items of an extern block, as each format version writes them: a foreign
// type is no item of the reference, and must not keep the rest from being read.
func TestForeignItems(t *testing.T) {
	for version, inner := range map[int][2]string{
		61: {`"extern_type"`, `"expr": ""`},
		62: {`{"extern_type": {"extern_abi": {"C": {"unwind": false}}}}`,
			`"expr": null, "extern_abi": {"C": {"unwind": false}}`},
	} {
		doc := fmt.Sprintf(`{
		  "format_version": %d, "root": 0, "crate_version": "1.0.0",
		  "index": {
		    "0": {"id": 0, "crate_id": 0, "name": "c", "visibility": "public", "inner": {"module": {"is_crate": true, "items": [1, 2]}}},
		    "1": {"id": 1, "crate_id": 0, "name": "Opaque", "visibility": "public", "inner": %s},
		    "2": {"id": 2, "crate_id": 0, "name": "COUNT", "visibility": "public",
		          "inner": {"static": {"type": {"primitive": "u64"}, "is_mutable": true, "is_unsafe": true, %s}}}
		  },
		  "paths": {}, "external_crates": {}
		}`, version, inner[0], inner[1])
		parsed, err := ParseRustdoc([]byte(doc))
		if err != nil {
			t.Errorf("format version %d: %v", version, err)
			continue
		}
		res, err := Normalize(parsed, NormalizeOptions{})
		if err != nil {
			t.Errorf("format version %d: %v", version, err)
			continue
		}
		if len(res.Items) != 2 || res.Items[1].ID != "c.COUNT" {
			t.Errorf("format version %d: items %+v", version, res.Items)
			continue
		}
		if got := res.Items[1].Signature; got != "pub unsafe static mut COUNT: u64" {
			t.Errorf("format version %d: signature %q", version, got)
		}
		if got := res.Items[1].Value; got != "" {
			t.Errorf("format version %d: value %q", version, got)
		}
	}
}

func TestExternalURL(t *testing.T) {
	n := &normalizer{doc: &RustdocFile{
		Paths: map[string]rdPathInfo{
			"1": {CrateID: 1, Path: []string{"core", "option", "Option"}, Kind: "enum"},
			"2": {CrateID: 2, Path: []string{"serde", "ser", "Serialize"}, Kind: "trait"},
			"3": {CrateID: 1, Path: []string{"core", "option", "Option", "Some"}, Kind: "variant"},
			"4": {CrateID: 1, Path: []string{"core", "fmt"}, Kind: "module"},
			"5": {CrateID: 0, Path: []string{"c", "Local"}, Kind: "struct"},
		},
		ExternalCrates: map[string]rdExternalCrate{
			"1": {Name: "core", HTMLRootURL: "https://doc.rust-lang.org/1.99.0/"},
			"2": {Name: "serde"},
		},
	}}
	for id, want := range map[int]string{
		1: "https://doc.rust-lang.org/1.99.0/core/option/enum.Option.html",
		2: "https://docs.rs/serde/latest/serde/ser/trait.Serialize.html",
		3: "https://doc.rust-lang.org/1.99.0/core/option/enum.Option.html#variant.Some",
		4: "https://doc.rust-lang.org/1.99.0/core/fmt/index.html",
		5: "",
		6: "",
	} {
		if got := n.externalURL(id); got != want {
			t.Errorf("item %d: %q, want %q", id, got, want)
		}
	}
}
