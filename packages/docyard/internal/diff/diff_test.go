package diff_test

import (
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/diff"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// findChange returns the first Change in r with the given kind and id, or the
// zero value plus false when not found.
func findChange(r diff.Result, kind diff.ChangeKind, id string) (diff.Change, bool) {
	for _, c := range r.Changes {
		if c.Kind == kind && c.ID == id {
			return c, true
		}
	}
	return diff.Change{}, false
}

func item(id, kind string, path ...string) schema.Item {
	return schema.Item{ID: id, Kind: kind, Path: path}
}

func TestFiles_NoChanges(t *testing.T) {
	f := schema.File{
		Name:  "mylib",
		Items: []schema.Item{item("mylib.func", "function", "mylib", "func")},
	}
	r := diff.Files(f, f)
	if len(r.Changes) != 0 {
		t.Errorf("expected 0 changes, got %d: %v", len(r.Changes), r.Changes)
	}
	if r.HasBreaking() {
		t.Error("expected no breaking changes")
	}
}

func TestFiles_ItemRemoved(t *testing.T) {
	before := schema.File{Items: []schema.Item{item("mylib.func", "function", "mylib", "func")}}
	after := schema.File{}

	r := diff.Files(before, after)

	c, ok := findChange(r, diff.KindRemoved, "mylib.func")
	if !ok {
		t.Fatal("expected a removed change for mylib.func")
	}
	if c.Path != "mylib.func" {
		t.Errorf("path = %q, want %q", c.Path, "mylib.func")
	}
	if !r.HasBreaking() {
		t.Error("expected HasBreaking() = true")
	}
}

func TestFiles_ItemAdded(t *testing.T) {
	before := schema.File{}
	after := schema.File{Items: []schema.Item{item("mylib.func", "function", "mylib", "func")}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindAdded, "mylib.func"); !ok {
		t.Fatal("expected an added change for mylib.func")
	}
	if r.HasBreaking() {
		t.Error("additions alone should not be breaking")
	}
}

func TestFiles_SignatureChanged(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Signature: "f(x: int) -> str"},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Signature: "f(x: int, y: int) -> str"},
	}}

	r := diff.Files(before, after)

	c, ok := findChange(r, diff.KindBreaking, "mylib.f")
	if !ok {
		t.Fatal("expected a breaking change for mylib.f")
	}
	if c.Path != "mylib.f" {
		t.Errorf("path = %q, want %q", c.Path, "mylib.f")
	}
}

func TestFiles_SignatureUnchanged_NoChange(t *testing.T) {
	f := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Signature: "f(x: int) -> str"},
	}}
	r := diff.Files(f, f)
	if len(r.Changes) != 0 {
		t.Errorf("identical signatures should produce no changes, got %v", r.Changes)
	}
}

func TestFiles_PathChanged(t *testing.T) {
	// Same ID, different path = rename/move; breaking for importers.
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.F", Kind: "function", Path: []string{"mylib", "F"}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.F", Kind: "function", Path: []string{"mylib", "utils", "F"}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.F"); !ok {
		t.Fatal("changing an item's path should be a breaking change")
	}
}

func TestFiles_SymbolKindChanged(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.F", Kind: "function", Path: []string{"mylib", "F"}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.F", Kind: "class", Path: []string{"mylib", "F"}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.F"); !ok {
		t.Fatal("changing a symbol kind (function → class) should be a breaking change")
	}
}

func TestFiles_NewlyDeprecated(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"}, Deprecated: &schema.Deprecation{}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindDeprecated, "mylib.f"); !ok {
		t.Fatal("expected a deprecated change for mylib.f")
	}
	if r.HasBreaking() {
		t.Error("deprecation alone should not be breaking")
	}
}

func TestFiles_AlreadyDeprecated_NoChange(t *testing.T) {
	f := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"}, Deprecated: &schema.Deprecation{}},
	}}
	r := diff.Files(f, f)
	if len(r.Changes) != 0 {
		t.Errorf("already-deprecated item should produce no changes, got %v", r.Changes)
	}
}

func TestFiles_RequiredParamRemoved(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Type: "int", Kind: "positional"}}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); !ok {
		t.Fatal("expected a breaking change for mylib.f")
	}
}

func TestFiles_VariadicParamRemoved_NotBreaking(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "args", Kind: "var-positional"}}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); ok {
		t.Error("removal of *args should not produce a breaking change")
	}
}

func TestFiles_ParamTypeChanged(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Type: "int", Kind: "positional"}}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Type: "str", Kind: "positional"}}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); !ok {
		t.Fatal("expected a breaking change for mylib.f")
	}
}

func TestFiles_ReturnTypeChanged(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Returns: &schema.Returns{Type: "str"}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Returns: &schema.Returns{Type: "int"}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); !ok {
		t.Fatal("expected a breaking change for mylib.f")
	}
}

func TestFiles_ReturnAddedFromNil(t *testing.T) {
	// Declaring a return type where there was none narrows nothing for
	// callers, so it is not breaking.
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Returns: &schema.Returns{Type: "str"}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); ok {
		t.Error("adding return type from nil should not be breaking")
	}
}

func TestFiles_ReturnTypeRemoved(t *testing.T) {
	// When before documents a concrete return type and after has none, the
	// removal is a breaking change for callers that relied on the type.
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Returns: &schema.Returns{Type: "str"}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); !ok {
		t.Fatal("removing a documented return type should be a breaking change")
	}
}

func TestFiles_ReturnNilVsEmptyType_NotBreaking(t *testing.T) {
	// nil Returns and Returns{Type: ""} must be treated as equivalent —
	// adding only doc text to the return annotation is not a breaking change.
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Returns: &schema.Returns{Doc: "the result"}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); ok {
		t.Error("adding only return doc text should not be a breaking change")
	}
}

func TestFiles_RequiredParamAdded(t *testing.T) {
	// before already has a param baseline; adding a new required param is breaking.
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Type: "int", Kind: "positional"}}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{
				{Name: "x", Type: "int", Kind: "positional"},
				{Name: "y", Type: "str", Kind: "positional"},
			}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); !ok {
		t.Fatal("adding a required parameter to an existing param list should be a breaking change")
	}
}

func TestFiles_ParamDefaultRemoved(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Type: "int", Default: "0", Kind: "positional"}}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Type: "int", Kind: "positional"}}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); !ok {
		t.Fatal("removing a parameter's default value (making it required) should be a breaking change")
	}
}

func TestFiles_ParamTypeWidened_NotBreaking(t *testing.T) {
	// Removing a type annotation widens the accepted types — backward-compatible.
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Type: "int", Kind: "positional"}}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Kind: "positional"}}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); ok {
		t.Error("removing a type annotation (widening) should not be a breaking change")
	}
}

func TestFiles_OptionalParamAdded_NotBreaking(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Type: "int", Default: "0", Kind: "positional"}}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); ok {
		t.Error("adding a parameter with a default should not be a breaking change")
	}
}

func TestFiles_ParamReordered(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{
				{Name: "a", Type: "int", Kind: "positional"},
				{Name: "b", Type: "str", Kind: "positional"},
			}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{
				{Name: "b", Type: "str", Kind: "positional"},
				{Name: "a", Type: "int", Kind: "positional"},
			}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); !ok {
		t.Fatal("parameter reordering should be a breaking change")
	}
}

func TestFiles_ParamKindChangedFromEmpty(t *testing.T) {
	// A param with Kind="" is treated as positional; changing it to keyword-only
	// is breaking even though "" is not a literal "positional" string.
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Type: "int", Kind: ""}}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Type: "int", Kind: "keyword-only"}}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); !ok {
		t.Fatal("changing param kind from empty (positional) to keyword-only should be breaking")
	}
}

func TestFiles_KeywordOnlyParamReordered_NotBreaking(t *testing.T) {
	// Keyword-only params can be passed in any order by name; reordering them
	// is never breaking.
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{
				{Name: "a", Type: "int", Kind: "keyword-only"},
				{Name: "b", Type: "str", Kind: "keyword-only"},
			}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{
				{Name: "b", Type: "str", Kind: "keyword-only"},
				{Name: "a", Type: "int", Kind: "keyword-only"},
			}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); ok {
		t.Error("reordering keyword-only params should not be a breaking change")
	}
}

func TestFiles_ParamKindChanged(t *testing.T) {
	// Changing a param from positional to keyword-only breaks callers that
	// pass it by position.
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Type: "int", Kind: "positional"}}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Type: "int", Kind: "keyword-only"}}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); !ok {
		t.Fatal("changing a param kind from positional to keyword-only should be breaking")
	}
}

func TestFiles_ParamUnchangedOrder_NotBreaking(t *testing.T) {
	f := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{
				{Name: "a", Type: "int", Kind: "positional"},
				{Name: "b", Type: "str", Kind: "positional"},
			}},
	}}
	r := diff.Files(f, f)
	if len(r.Changes) != 0 {
		t.Errorf("identical param order should produce no changes, got %v", r.Changes)
	}
}

func TestFiles_RequiredParamAddedToParameterlessFunction(t *testing.T) {
	// before has no params (a nil list means none); after requires one.
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Signature: "f() -> None"},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Signature: "f(x: int) -> int",
			Params:    []schema.Param{{Name: "x", Type: "int", Kind: "positional"}},
			Returns:   &schema.Returns{Type: "int"}},
	}}

	r := diff.Files(before, after)

	if !r.HasBreaking() {
		t.Error("expected a breaking change for the added required parameter")
	}
	c, ok := findChange(r, diff.KindBreaking, "mylib.f")
	if !ok {
		t.Fatal("expected a breaking change for mylib.f")
	}
	if !strings.Contains(c.Detail, `parameter "x" added without default`) {
		t.Errorf("detail %q does not name the added parameter", c.Detail)
	}
}

func TestFiles_ParamGainsType(t *testing.T) {
	// Going from untyped to typed is a breaking change.
	before := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Kind: "positional"}}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "mylib.f", Kind: "function", Path: []string{"mylib", "f"},
			Params: []schema.Param{{Name: "x", Type: "int", Kind: "positional"}}},
	}}

	r := diff.Files(before, after)

	if _, ok := findChange(r, diff.KindBreaking, "mylib.f"); !ok {
		t.Fatal("adding a type constraint should be a breaking change")
	}
}

func TestFiles_ChangesAreSorted(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		item("mylib.z", "function", "mylib", "z"),
		item("mylib.a", "function", "mylib", "a"),
	}}
	after := schema.File{}

	r := diff.Files(before, after)

	if len(r.Changes) != 2 {
		t.Fatalf("expected 2 changes, got %d", len(r.Changes))
	}
	if r.Changes[0].Path > r.Changes[1].Path {
		t.Errorf("changes not sorted: %q before %q", r.Changes[0].Path, r.Changes[1].Path)
	}
}

func TestResult_FileSummaries(t *testing.T) {
	before := schema.File{Name: "mylib", Language: "python", Version: "1.0.0",
		Items: []schema.Item{item("mylib.f", "function", "mylib", "f")}}
	after := schema.File{Name: "mylib", Language: "python", Version: "2.0.0"}

	r := diff.Files(before, after)

	if r.Before.Version != "1.0.0" {
		t.Errorf("Before.Version = %q, want %q", r.Before.Version, "1.0.0")
	}
	if r.After.Version != "2.0.0" {
		t.Errorf("After.Version = %q, want %q", r.After.Version, "2.0.0")
	}
	if r.Before.Items != 1 {
		t.Errorf("Before.Items = %d, want 1", r.Before.Items)
	}
	if r.After.Items != 0 {
		t.Errorf("After.Items = %d, want 0", r.After.Items)
	}
}

func TestFiles_AddedOptionalParamIsNotBreaking(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "p.f", Kind: "function", Path: []string{"p", "f"},
			Params: []schema.Param{{Name: "x", Kind: "positional"}}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "p.f", Kind: "function", Path: []string{"p", "f"},
			Params: []schema.Param{{Name: "x", Kind: "positional"}, {Name: "y", Kind: "keyword-only", Optional: true}}},
	}}
	if r := diff.Files(before, after); r.HasBreaking() {
		t.Error("an optional parameter without a literal default should not be breaking")
	}
	after.Items[0].Params[1].Optional = false
	if r := diff.Files(before, after); !r.HasBreaking() {
		t.Error("a required keyword-only parameter is breaking")
	}
}

func TestFiles_PositionalOnlyIndexAndWidening(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "p.f", Kind: "function", Path: []string{"p", "f"},
			Params: []schema.Param{{Name: "a", Kind: "positional-only"}, {Name: "b", Kind: "positional"}}},
	}}
	widened := schema.File{Items: []schema.Item{
		{ID: "p.f", Kind: "function", Path: []string{"p", "f"},
			Params: []schema.Param{{Name: "a", Kind: "positional"}, {Name: "b", Kind: "positional"}}},
	}}
	if r := diff.Files(before, widened); r.HasBreaking() {
		t.Error("positional-only to positional widens the call and is not breaking")
	}
	swapped := schema.File{Items: []schema.Item{
		{ID: "p.f", Kind: "function", Path: []string{"p", "f"},
			Params: []schema.Param{{Name: "b", Kind: "positional"}, {Name: "a", Kind: "positional-only"}}},
	}}
	if r := diff.Files(before, swapped); !r.HasBreaking() {
		t.Error("reordering positional parameters is breaking")
	}
}

func TestFiles_OptionalBecomesRequired(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "p.f", Kind: "function", Path: []string{"p", "f"},
			Params: []schema.Param{{Name: "x", Kind: "positional", Optional: true}}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "p.f", Kind: "function", Path: []string{"p", "f"},
			Params: []schema.Param{{Name: "x", Kind: "positional"}}},
	}}
	if r := diff.Files(before, after); !r.HasBreaking() {
		t.Error("an optional parameter becoming required is breaking")
	}
}

func TestFiles_BaseRemoved(t *testing.T) {
	before := schema.File{Items: []schema.Item{
		{ID: "p.C", Kind: "class", Path: []string{"p", "C"}, Bases: []schema.Base{{Text: "Base", Relation: "extends"}}},
	}}
	after := schema.File{Items: []schema.Item{
		{ID: "p.C", Kind: "class", Path: []string{"p", "C"}},
	}}
	if r := diff.Files(before, after); !r.HasBreaking() {
		t.Error("removing a base class is breaking")
	}
}

func TestFiles_RustPathsUseDoubleColons(t *testing.T) {
	f := schema.File{Language: "rust", Items: []schema.Item{
		{ID: "c.m.f", Kind: "function", Path: []string{"c", "m", "f"}},
	}}
	r := diff.Files(f, schema.File{Language: "rust"})
	if len(r.Changes) != 1 || r.Changes[0].Path != "c::m::f" {
		t.Errorf("changes: %+v", r.Changes)
	}
}
