package python_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/python"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

var update = flag.Bool("update", false, "rewrite the golden file")

// demoRoot is the demo site in this repository.
const demoRoot = "../../../../demo"

// requirePython skips the test unless a python with griffe is on the PATH, and
// keeps the interpreter from writing bytecode next to the sources.
func requirePython(t *testing.T) {
	t.Helper()
	t.Setenv("PYTHONDONTWRITEBYTECODE", "1")
	py := "python3"
	if _, err := exec.LookPath(py); err != nil {
		py = "python"
		if _, err2 := exec.LookPath(py); err2 != nil {
			t.Skip("python3/python not found in PATH")
		}
	}
	if err := exec.Command(py, "-c", "import griffe").Run(); err != nil {
		t.Skip("griffe not installed (install the griffe package)")
	}
}

// extract runs the extractor and checks that the result conforms to the schema.
func extract(t *testing.T, opts python.Options) *schema.File {
	t.Helper()
	requirePython(t)
	opts.TmpDir = t.TempDir()
	f, err := python.Extract(opts)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if err := schema.ValidateFile(*f); err != nil {
		t.Fatalf("output does not conform to the schema:\n%v", err)
	}
	return f
}

func byID(f *schema.File) map[string]schema.Item {
	m := make(map[string]schema.Item, len(f.Items))
	for _, it := range f.Items {
		m[it.ID] = it
	}
	return m
}

func mustItem(t *testing.T, items map[string]schema.Item, id string) schema.Item {
	t.Helper()
	it, ok := items[id]
	if !ok {
		t.Fatalf("item %q is missing", id)
	}
	return it
}

func paramNames(it schema.Item) []string {
	var names []string
	for _, p := range it.Params {
		names = append(names, p.Name)
	}
	return names
}

func TestExtract(t *testing.T) {
	f := extract(t, python.Options{Name: "mypkg", Src: "testdata", Entry: "mypkg"})
	items := byID(f)
	add := mustItem(t, items, "mypkg.core.add")
	if add.Kind != schema.KindFunction {
		t.Errorf("add.Kind: got %q, want %q", add.Kind, schema.KindFunction)
	}
	if got := paramNames(add); !slices.Equal(got, []string{"x", "y"}) {
		t.Errorf("add params: got %v, want [x y]", got)
	}
	if add.Returns == nil || add.Returns.Type != "int" || add.Returns.Doc != "Sum of x and y." {
		t.Errorf("add.Returns: got %+v", add.Returns)
	}
	if want := "def add(x: int, y: int) -> int"; add.Signature != want {
		t.Errorf("add.Signature: got %q, want %q", add.Signature, want)
	}
	if f.Root != "mypkg" {
		t.Errorf("Root: got %q, want mypkg", f.Root)
	}
}

// TestExtractPackageDir verifies that passing the package directory itself
// (rather than its parent) also works; this is the form the documentation and
// templates use (src = "src/mylib").
func TestExtractPackageDir(t *testing.T) {
	f := extract(t, python.Options{Name: "mypkg", Src: "testdata/mypkg"})
	if _, ok := byID(f)["mypkg.core.add"]; !ok {
		t.Error("mypkg.core.add is missing")
	}
}

// TestExtractReExports checks the export rules: __all__ decides what a module
// exposes, a name defined in a public module keeps its canonical entry there,
// and a name defined in a private module is documented at its first public
// export, with every other export an alias.
func TestExtractReExports(t *testing.T) {
	f := extract(t, python.Options{Name: "aliaspkg", Src: "testdata", Entry: "aliaspkg"})
	items := byID(f)

	widget := mustItem(t, items, "aliaspkg.core.Widget")
	if widget.AliasOf != "" || widget.Kind != schema.KindClass {
		t.Errorf("core.Widget: got kind %q aliasOf %q, want a canonical class", widget.Kind, widget.AliasOf)
	}
	mustItem(t, items, "aliaspkg.core.Widget.spin")
	alias := mustItem(t, items, "aliaspkg.Widget")
	if alias.AliasOf != "aliaspkg.core.Widget" {
		t.Errorf("Widget re-export: aliasOf %q, want aliaspkg.core.Widget", alias.AliasOf)
	}
	if _, ok := items["aliaspkg.Widget.spin"]; ok {
		t.Error("an alias must not have children")
	}
	if alias.Summary != widget.Summary || alias.Signature != widget.Signature {
		t.Errorf("alias should carry the target's summary and signature, got %q and %q", alias.Summary, alias.Signature)
	}

	hidden := mustItem(t, items, "aliaspkg.Hidden")
	if hidden.AliasOf != "" {
		t.Errorf("Hidden is defined in a private module, so the first export is canonical; got aliasOf %q", hidden.AliasOf)
	}
	mustItem(t, items, "aliaspkg.Hidden.reveal")
	if a := mustItem(t, items, "aliaspkg.api.Hidden"); a.AliasOf != "aliaspkg.Hidden" {
		t.Errorf("api.Hidden: aliasOf %q, want aliaspkg.Hidden", a.AliasOf)
	}
	if a := mustItem(t, items, "aliaspkg.make"); a.AliasOf != "aliaspkg.core.make" {
		t.Errorf("make re-export: aliasOf %q, want aliaspkg.core.make", a.AliasOf)
	}

	for _, id := range []string{"aliaspkg.LIMIT", "aliaspkg.not_exported", "aliaspkg.secret", "aliaspkg._impl", "aliaspkg._impl.Hidden"} {
		if _, ok := items[id]; ok {
			t.Errorf("%s is not exported and must not be documented", id)
		}
	}
	mustItem(t, items, "aliaspkg.core.LIMIT")

	// Names in a signature link to the canonical entry, not to an alias.
	call := mustItem(t, items, "aliaspkg.api.call")
	found := false
	for _, r := range call.Refs {
		if r.Text == "Hidden" && r.ID == "aliaspkg.Hidden" {
			found = true
		}
	}
	if !found {
		t.Errorf("api.call refs should link Hidden to aliaspkg.Hidden, got %+v", call.Refs)
	}
}

// TestExtractImplicitExports checks a package whose __init__ imports its
// public names without declaring __all__: those imports are exports, so the
// names stay reachable.
func TestExtractImplicitExports(t *testing.T) {
	f := extract(t, python.Options{Name: "implicitpkg", Src: "testdata", Entry: "implicitpkg"})
	items := byID(f)
	if hidden := mustItem(t, items, "implicitpkg.Hidden"); hidden.AliasOf != "" || hidden.Summary != "Defined in a private module." {
		t.Errorf("Hidden is documented at the package: got aliasOf %q, summary %q", hidden.AliasOf, hidden.Summary)
	}
	if w := mustItem(t, items, "implicitpkg.Widget"); w.AliasOf != "implicitpkg.core.Widget" {
		t.Errorf("Widget: aliasOf %q, want implicitpkg.core.Widget", w.AliasOf)
	}
	if b := mustItem(t, items, "implicitpkg.build"); b.AliasOf != "implicitpkg.core.make" || b.Kind != schema.KindFunction {
		t.Errorf("an export under another name is an alias of the same kind, got kind %q aliasOf %q", b.Kind, b.AliasOf)
	}
	if _, ok := items["implicitpkg.os"]; ok {
		t.Error("an imported module is not an export")
	}
}

// TestExtractBrokenPackageRoot checks that a package whose __init__ cannot be
// parsed fails with a message that names the file: nothing of the package can
// be documented without its root.
func TestExtractBrokenPackageRoot(t *testing.T) {
	requirePython(t)
	dir := writePackage(t, map[string]string{
		"bkr/__init__.py": "def f(:\n",
		"bkr/good.py":     "def ok():\n    \"\"\"Fine.\"\"\"\n",
	})
	_, err := python.Extract(python.Options{Name: "bkr", Src: dir, Entry: "bkr", TmpDir: t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "__init__.py") {
		t.Errorf("want an error that names __init__.py, got %v", err)
	}
}

// writePackage writes a package of the given files under a new temporary
// project directory and returns the directory.
func writePackage(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestExtractBrokenModule checks that a module that cannot be parsed is
// reported as an error diagnostic while the other modules still extract, and
// that the version comes from the project metadata when the package has no
// __version__.
func TestExtractBrokenModule(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"pyproject.toml":            "[project]\nname = \"brokenpkg\"\nversion = \"1.4.2\"\n",
		"src/brokenpkg/__init__.py": "\"\"\"A package with one broken module.\"\"\"\n",
		"src/brokenpkg/good.py":     "def fine():\n    \"\"\"Works.\"\"\"\n",
		"src/brokenpkg/bad.py":      "def broken(:\n    pass\n",
	})
	f := extract(t, python.Options{Name: "brokenpkg", Src: filepath.Join(dir, "src", "brokenpkg"), Root: dir})
	items := byID(f)
	mustItem(t, items, "brokenpkg.good.fine")
	if _, ok := items["brokenpkg.bad"]; ok {
		t.Error("the broken module must not appear as an item")
	}
	if f.Version != "1.4.2" {
		t.Errorf("Version: got %q, want 1.4.2 from pyproject.toml", f.Version)
	}
	var errs []schema.Diagnostic
	for _, d := range f.Diagnostics {
		if d.Level == schema.LevelError {
			errs = append(errs, d)
		}
	}
	if len(errs) != 1 || errs[0].File != "src/brokenpkg/bad.py" || errs[0].Line != 1 {
		t.Fatalf("want one error diagnostic at src/brokenpkg/bad.py line 1, got %+v", f.Diagnostics)
	}
	if !strings.Contains(errs[0].Message, "bad.py") {
		t.Errorf("the diagnostic should name the module, got %q", errs[0].Message)
	}
}

// TestExtractNamesFromOtherPackages covers what published packages do and a
// package of the project's own rarely does: a __version__ taken from another
// top-level package that is not loaded, and a class whose base names a
// function. Both extract, with the version read from the project metadata.
func TestExtractNamesFromOtherPackages(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"pyproject.toml":   "[project]\nname = \"twin\"\nversion = \"2.3.0\"\n",
		"twin/__init__.py": "\"\"\"The public name of another package.\"\"\"\nfrom other import __version__\nfrom twin.odd import Odd\n\n__all__ = [\"Odd\", \"__version__\"]\n",
		"twin/odd.py":      "def make():\n    \"\"\"Make a base.\"\"\"\n\n\nclass Odd(make):\n    \"\"\"A class whose base is a function.\"\"\"\n",
	})
	f := extract(t, python.Options{Name: "twin", Src: dir, Entry: "twin", Root: dir})
	items := byID(f)
	odd := mustItem(t, items, "twin.odd.Odd")
	if odd.Kind != "class" {
		t.Errorf("Odd: kind %q, want class", odd.Kind)
	}
	if f.Version != "2.3.0" {
		t.Errorf("Version: got %q, want 2.3.0 from pyproject.toml", f.Version)
	}
}

func TestExtractDocstringStyles(t *testing.T) {
	f := extract(t, python.Options{Name: "stylespkg", Src: "testdata", Entry: "stylespkg"})
	items := byID(f)
	if f.Version != "3.1.4" {
		t.Errorf("Version: got %q, want 3.1.4 from __version__", f.Version)
	}

	scale := mustItem(t, items, "stylespkg.google.scale")
	if got := paramNames(scale); !slices.Equal(got, []string{"value", "factor"}) {
		t.Fatalf("scale params: got %v, want [value factor]; a docstring entry without a parameter is dropped", got)
	}
	factor := scale.Params[1]
	if factor.Kind != "keyword-only" || factor.Type != "float" || factor.Default != "2.0" || !factor.Optional {
		t.Errorf("factor: the signature decides kind, type, and default; got %+v", factor)
	}
	if !strings.HasPrefix(factor.Doc, "Multiplier.") {
		t.Errorf("factor doc should come from the docstring, got %q", factor.Doc)
	}
	if scale.Returns == nil || scale.Returns.Type != "float" || scale.Returns.Doc != "The scaled number." {
		t.Errorf("scale.Returns: got %+v", scale.Returns)
	}
	if len(scale.Raises) != 1 || scale.Raises[0].Type != "ValueError" || scale.Raises[0].Doc != "If `factor` is zero." {
		t.Errorf("scale.Raises: got %+v", scale.Raises)
	}
	if len(scale.Sections) != 1 || scale.Sections[0].Kind != "notes" {
		t.Errorf("scale.Sections: got %+v", scale.Sections)
	}
	ghost := false
	for _, d := range f.Diagnostics {
		if d.Level == schema.LevelWarning && strings.Contains(d.Message, "ghost") && d.File == "stylespkg/google.py" {
			ghost = true
		}
	}
	if !ghost {
		t.Errorf("a diagnostic should report the dropped docstring entry, got %+v", f.Diagnostics)
	}

	clamp := mustItem(t, items, "stylespkg.numpydoc.clamp")
	if clamp.Params[0].Type != "float" || clamp.Params[1].Default != "0" || clamp.Params[1].Doc != "Lower bound." {
		t.Errorf("clamp params should take types from the docstring when there is no annotation, got %+v", clamp.Params)
	}
	if len(clamp.Sections) != 1 || clamp.Sections[0].Kind != "warnings" {
		t.Errorf("clamp.Sections: got %+v", clamp.Sections)
	}

	split := mustItem(t, items, "stylespkg.numpydoc.split")
	if split.Returns == nil || split.Returns.Type != "tuple[str, str]" ||
		split.Returns.Doc != "- `head` (`str`): The first part.\n- `tail` (`str`): The rest." {
		t.Errorf("several returned values form one list, got %+v", split.Returns)
	}

	shift := mustItem(t, items, "stylespkg.sphinx.shift")
	if shift.Since != "1.2" || shift.Params[1].Doc != "The offset." || shift.Returns == nil || shift.Returns.Doc != "The shifted number." {
		t.Errorf("shift: got since %q, params %+v, returns %+v", shift.Since, shift.Params, shift.Returns)
	}
	if len(shift.Raises) != 1 || shift.Raises[0].Type != "ValueError" {
		t.Errorf("shift.Raises: got %+v", shift.Raises)
	}
}

// TestExtractMarkdownDocstring checks that Markdown written in a docstring
// reaches the output in the schema's Markdown subset.
func TestExtractMarkdownDocstring(t *testing.T) {
	f := extract(t, python.Options{Name: "stylespkg", Src: "testdata", Entry: "stylespkg"})
	render := mustItem(t, byID(f), "stylespkg.markdown.render")
	for _, want := range []string{"#### Usage", "`render(\"x\")`", "A generic \\<T> is escaped", "\\*args", "```text\nrender(\"a\")\n```"} {
		if !strings.Contains(render.Description, want) {
			t.Errorf("description lacks %q:\n%s", want, render.Description)
		}
	}
	if len(render.Params) != 1 || render.Params[0].Doc != "The input." {
		t.Errorf("render params: got %+v", render.Params)
	}
}

// TestExtractBareDeprecation checks that an item marked deprecated without a
// message or version is still deprecated.
func TestExtractBareDeprecation(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"depr/__init__.py": "from typing_extensions import deprecated\n\n\n@deprecated(\"\")\ndef old():\n    \"\"\"Old.\"\"\"\n",
	})
	f := extract(t, python.Options{Name: "depr", Src: dir, Entry: "depr", Root: dir})
	old := mustItem(t, byID(f), "depr.old")
	if old.Deprecated == nil {
		t.Fatal("old should be marked deprecated")
	}
	if old.Deprecated.Message != "" || old.Deprecated.Since != "" {
		t.Errorf("nothing to say about the deprecation, got %+v", old.Deprecated)
	}
	if len(old.Decorators) != 0 {
		t.Errorf("the deprecation decorator is carried by the deprecated field, got %+v", old.Decorators)
	}
}

// TestExtractNewAsConstructor checks a class built through __new__, such as a
// subclass of str: its __new__ is the constructor, and takes the parameters the
// class docstring documents. An __init__ comes first, and the __new__ of an
// enum builds its members, not a value a reader constructs.
func TestExtractNewAsConstructor(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"made/__init__.py": `from enum import Enum


class Ref(str):
    """A key.

    Parameters
    ----------
    target
        The key to point at.
    """

    def __new__(cls, target: str) -> "Ref":
        return super().__new__(cls, target)


class Both:
    def __new__(cls, *args, **kwargs):
        return super().__new__(cls)

    def __init__(self, width: int):
        self.width = width


class One:
    def __new__(cls):
        return super().__new__(cls)


class Color(Enum):
    RED = 1, "red"

    def __new__(cls, value, label):
        obj = object.__new__(cls)
        obj._value_ = value
        return obj
`,
	})
	items := byID(extract(t, python.Options{Name: "made", Src: dir, Entry: "made", Root: dir}))

	ctor := mustItem(t, items, "made.Ref.__new__")
	if ctor.Kind != schema.KindConstructor {
		t.Errorf("Ref.__new__: kind %q, want a constructor", ctor.Kind)
	}
	if want := "def __new__(cls, target: str) -> Ref"; ctor.Signature != want {
		t.Errorf("Ref.__new__: signature %q, want %q", ctor.Signature, want)
	}
	if len(ctor.Params) != 1 || ctor.Params[0].Name != "target" || !strings.Contains(ctor.Params[0].Doc, "point at") {
		t.Errorf("Ref.__new__: parameters %+v, want target with its documentation", ctor.Params)
	}

	if _, ok := items["made.Both.__init__"]; !ok {
		t.Error("Both: __init__ should be the constructor")
	}
	if it := items["made.Both.__new__"]; it.Kind == schema.KindConstructor {
		t.Error("Both: __new__ should stay a method beside __init__")
	}
	// Without parameters or documentation there is no constructor to show,
	// and the method stays listed.
	if it, ok := items["made.One.__new__"]; !ok || it.Kind == schema.KindConstructor {
		t.Errorf("One.__new__ should stay a method, got %+v", it.Kind)
	}
	if it, ok := items["made.Color.__new__"]; !ok || it.Kind == schema.KindConstructor {
		t.Errorf("Color.__new__ should stay a method, got %+v", it.Kind)
	}
}

// TestExtractInheritedConstructors checks the parameters a class docstring
// documents when the class itself does not spell them out: they are those of
// an inherited constructor, of the fields of a pydantic model, or of a parent
// that *args and **kwargs forward to.
func TestExtractInheritedConstructors(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"heirs/__init__.py": `from typing import ClassVar, Generic, TypeVar

from pydantic import BaseModel, Field

T = TypeVar("T")


class _Base(Generic[T]):
    def __init__(self, size: int, unit: str = "px"):
        pass


class Child(_Base[int]):
    """A child.

    Parameters
    ----------
    size
        The size of it.
    """


class Quiet(_Base[int]):
    """A child that documents no parameter."""


class _Model(BaseModel):
    name: str


class Spec(_Model):
    """A model.

    Parameters
    ----------
    name
        The name of it.
    count
        How many.
    """

    count: int = 3
    tags: list[str] = Field(default_factory=list)
    limit: int = Field(..., gt=0)
    kind: ClassVar[str] = "spec"
    registry: ClassVar[dict]
    model_config = {"frozen": True}
    _cache: int = 0


class Assign:
    def __init__(self, threshold: float = 1.0):
        pass


class Solver(Assign):
    """A solver.

    Parameters
    ----------
    threshold
        Cost limit.
    missing
        A parameter that no class takes.
    """

    def __init__(self, *args, backend: str = "a", **kwargs):
        super().__init__(*args, **kwargs)


class Outside(Exception):
    """Its parent is not part of the package.

    Parameters
    ----------
    code
        A code.
    """
`,
	})
	f := extract(t, python.Options{Name: "heirs", Src: dir, Entry: "heirs", Root: dir})
	items := byID(f)

	child := mustItem(t, items, "heirs.Child.__init__")
	if want := `def __init__(self, size: int, unit: str = 'px') -> None`; child.Signature != want {
		t.Errorf("Child: signature %q, want %q", child.Signature, want)
	}
	if len(child.Params) != 2 || !strings.Contains(child.Params[0].Doc, "size of it") {
		t.Errorf("Child: parameters %+v", child.Params)
	}
	if _, ok := items["heirs.Quiet.__init__"]; ok {
		t.Error("Quiet documents no parameter, so it repeats no constructor")
	}

	spec := mustItem(t, items, "heirs.Spec.__init__")
	if want := `def __init__(self, *, name: str, count: int = 3, tags: list[str] = <factory: list>, limit: int) -> None`; spec.Signature != want {
		t.Errorf("Spec: signature %q, want %q", spec.Signature, want)
	}
	if len(spec.Params) != 4 || !strings.Contains(spec.Params[0].Doc, "name of it") || !strings.Contains(spec.Params[1].Doc, "How many") {
		t.Errorf("Spec: parameters %+v", spec.Params)
	}

	solver := mustItem(t, items, "heirs.Solver.__init__")
	if want := `def __init__(self, *args, backend: str = 'a', threshold: float = 1.0, **kwargs) -> None`; solver.Signature != want {
		t.Errorf("Solver: signature %q, want %q", solver.Signature, want)
	}
	if got := paramNames(solver); strings.Join(got, ",") != "args,backend,threshold,kwargs" {
		t.Errorf("Solver: parameters %v", got)
	}

	var warned []string
	for _, d := range f.Diagnostics {
		if strings.Contains(d.Message, "documents") {
			warned = append(warned, d.Message)
		}
	}
	if len(warned) != 2 {
		t.Errorf("want warnings for Solver's missing parameter and for Outside, got %q", warned)
	}
}

// TestDocstringStyleOption checks that a configured style replaces detection:
// a NumPy docstring read as Google yields no structured parameters.
func TestDocstringStyleOption(t *testing.T) {
	f := extract(t, python.Options{Name: "stylespkg", Src: "testdata", Entry: "stylespkg", DocstringStyle: "google"})
	clamp := mustItem(t, byID(f), "stylespkg.numpydoc.clamp")
	for _, p := range clamp.Params {
		if p.Doc != "" {
			t.Errorf("param %s has doc %q although the docstring is not Google style", p.Name, p.Doc)
		}
	}

	requirePython(t)
	_, err := python.Extract(python.Options{Name: "stylespkg", Src: "testdata", Entry: "stylespkg", DocstringStyle: "rst", TmpDir: t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "docstring style") {
		t.Errorf("an unknown style should be rejected, got %v", err)
	}
}

func marshal(t *testing.T, f *schema.File) []byte {
	t.Helper()
	b, err := schema.Marshal(*f)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestExtractDeterministic(t *testing.T) {
	opts := python.Options{Name: "aliaspkg", Src: "testdata", Entry: "aliaspkg"}
	a := marshal(t, extract(t, opts))
	b := marshal(t, extract(t, opts))
	if !bytes.Equal(a, b) {
		t.Error("two extractions of the same package differ")
	}
}

// demo extracts the demo site's Python fixture.
func demo(t *testing.T) *schema.File {
	t.Helper()
	src := filepath.Join(demoRoot, "fixtures", "python", "docyard_demo_py")
	root, err := filepath.Abs(demoRoot)
	if err != nil {
		t.Fatal(err)
	}
	return extract(t, python.Options{Name: "docyard_demo_py", Src: src, Root: root})
}

// TestDemoGolden compares the extraction of the demo fixture with the checked
// in file. Run with -update after a deliberate change; the formatter may lay
// the file out differently afterwards, which does not matter because the
// comparison reads both sides as docs files.
func TestDemoGolden(t *testing.T) {
	f := demo(t)
	// The release and parser versions change without the content changing.
	f.Generator.Version = ""
	f.Generator.ToolVersion = ""
	golden := filepath.Join("testdata", "demo.golden.json")
	if *update {
		if err := os.WriteFile(golden, marshal(t, f), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	data, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read golden file (run with -update to create it): %v", err)
	}
	want, err := schema.Decode(data)
	if err != nil {
		t.Fatalf("decode %s: %v", golden, err)
	}
	if !reflect.DeepEqual(f.Items, want.Items) {
		t.Errorf("the items differ from %s (run the test with -update to accept a deliberate change):\n%s", golden, firstItemDiff(f.Items, want.Items))
	}
	f.Items, want.Items = nil, nil
	if !reflect.DeepEqual(*f, want) {
		t.Errorf("the file-level fields differ from %s:\ngot  %+v\nwant %+v", golden, *f, want)
	}
}

// firstItemDiff describes the first item that differs between two item lists.
func firstItemDiff(got, want []schema.Item) string {
	for i := 0; i < max(len(got), len(want)); i++ {
		switch {
		case i >= len(got):
			return fmt.Sprintf("item %d (%s) is missing", i, want[i].ID)
		case i >= len(want):
			return fmt.Sprintf("item %d (%s) is new", i, got[i].ID)
		case !reflect.DeepEqual(got[i], want[i]):
			g, _ := json.Marshal(got[i])
			w, _ := json.Marshal(want[i])
			return fmt.Sprintf("item %d (%s)\ngot  %s\nwant %s", i, got[i].ID, g, w)
		}
	}
	return "no difference found"
}

// TestDemoFacts pins the behaviors the review of the generated Python pages
// asked for, independent of the exact golden bytes.
func TestDemoFacts(t *testing.T) {
	f := demo(t)
	items := byID(f)
	if f.Version != "0.2.0" {
		t.Errorf("Version: got %q, want 0.2.0 from __version__", f.Version)
	}
	if len(f.Diagnostics) != 0 {
		t.Errorf("the fixture should extract without diagnostics, got %+v", f.Diagnostics)
	}

	// Google docstrings are structured (C6).
	schedule := mustItem(t, items, "docyard_demo_py.workers.scheduling.schedule")
	if got := paramNames(schedule); !slices.Equal(got, []string{"queue", "name", "tags", "delay", "priority", "payload"}) {
		t.Errorf("schedule params: got %v", got)
	}
	kinds := []string{"positional-only", "positional-only", "var-positional", "keyword-only", "keyword-only", "var-keyword"}
	for i, p := range schedule.Params {
		if p.Kind != kinds[i] {
			t.Errorf("schedule param %s: kind %q, want %q", p.Name, p.Kind, kinds[i])
		}
		if p.Doc == "" {
			t.Errorf("schedule param %s has no doc", p.Name)
		}
	}
	if schedule.Returns == nil || len(schedule.Raises) != 2 || strings.Contains(schedule.Description, "Args:") {
		t.Errorf("schedule: returns %+v raises %+v description %q", schedule.Returns, schedule.Raises, schedule.Description)
	}
	if schedule.Raises[1].ID != "docyard_demo_py.errors.QueueFullError" {
		t.Errorf("a documented error type resolves to its item, got %+v", schedule.Raises[1])
	}

	// The signature, not the docstring, decides the type and kind (C7).
	enqueue := mustItem(t, items, "docyard_demo_py.queue.JobQueue.enqueue")
	timeout := enqueue.Params[3]
	if timeout.Name != "timeout" || timeout.Type != "float | None" || timeout.Kind != "keyword-only" {
		t.Errorf("enqueue timeout: got %+v", timeout)
	}
	if enqueue.Params[0].Kind != "positional-only" {
		t.Errorf("enqueue name should be positional-only, got %+v", enqueue.Params[0])
	}

	// A See Also entry that has a description keeps it as prose (C8).
	if len(queue0(items).See) != 1 {
		t.Errorf("JobQueue see: got %+v", queue0(items).See)
	}
	if sec := queue0(items).Sections; len(sec) != 2 || sec[1].Kind != "see-also" ||
		sec[1].Markdown != "- [`WorkerPool`](docyard:docyard_demo_py.workers.pool.WorkerPool): Runs the jobs of a queue." {
		t.Errorf("JobQueue sections: got %+v", sec)
	}

	// Sections, yields, overloads, decorators, and type parameters (C8).
	queue := mustItem(t, items, "docyard_demo_py.queue.JobQueue")
	if len(queue.TypeParams) != 1 || queue.TypeParams[0].Name != "T" || queue.Signature != "class JobQueue[T]" {
		t.Errorf("JobQueue type parameters: got %+v, signature %q", queue.TypeParams, queue.Signature)
	}
	if len(queue.Examples) != 2 || queue.Examples[0].Language != "pycon" || queue.Examples[0].Text == "" ||
		strings.Contains(queue.Examples[0].Text, ">>>") {
		t.Errorf("JobQueue examples keep the caption apart from the pycon code, got %+v", queue.Examples)
	}
	if get := mustItem(t, items, "docyard_demo_py.queue.JobQueue.get"); len(get.Overloads) != 2 {
		t.Errorf("JobQueue.get overloads: got %d, want 2", len(get.Overloads))
	}
	if coerce := mustItem(t, items, "docyard_demo_py.workers.scheduling.coerce_priority"); len(coerce.Overloads) != 3 {
		t.Errorf("coerce_priority overloads: got %d, want 3", len(coerce.Overloads))
	}
	drain := mustItem(t, items, "docyard_demo_py.queue.JobQueue.drain")
	if drain.Yields == nil || drain.Yields.Type != "Job[T]" || !slices.Contains(drain.Modifiers, "generator") {
		t.Errorf("drain yields: got %+v, modifiers %v", drain.Yields, drain.Modifiers)
	}
	job := mustItem(t, items, "docyard_demo_py.jobs.Job")
	if len(job.Decorators) != 1 || job.Decorators[0].Text != "@dataclass(frozen=True, slots=True)" || job.Subkind != "dataclass" {
		t.Errorf("Job decorators: got %+v, subkind %q", job.Decorators, job.Subkind)
	}
	if run := mustItem(t, items, "docyard_demo_py.workers.pool.run_job"); len(run.TypeParams) != 1 || !slices.Contains(run.Modifiers, "async") {
		t.Errorf("run_job: type parameters %+v, modifiers %v", run.TypeParams, run.Modifiers)
	}

	// Dataclass defaults, kinds, and instance attributes (C9).
	ctor := mustItem(t, items, "docyard_demo_py.jobs.Job.__init__")
	if ctor.Kind != schema.KindConstructor || !ctor.Synthesized {
		t.Errorf("Job.__init__ should be a synthesized constructor, got kind %q synthesized %v", ctor.Kind, ctor.Synthesized)
	}
	defaults := map[string]string{}
	for _, p := range ctor.Params {
		defaults[p.Name] = p.Default
	}
	if defaults["payload"] != "<factory: dict>" || defaults["id"] != "<factory: Job.new_id>" || defaults["created_at"] != "<factory: time.time>" {
		t.Errorf("default factories should read <factory: ...>, got %v", defaults)
	}
	if strings.Contains(ctor.Signature, "dict()") || strings.Contains(ctor.Signature, "time.time()") {
		t.Errorf("signature shows a factory as an import-time call: %s", ctor.Signature)
	}
	if ctor.Source == nil || ctor.Source.Line != job.Source.Line {
		t.Errorf("a synthesized constructor is located at its class, got %+v", ctor.Source)
	}
	name := mustItem(t, items, "docyard_demo_py.queue.JobQueue.name")
	if name.Kind != schema.KindField || name.Type != "str" || strings.Contains(name.Signature, "= name") {
		t.Errorf("an instance attribute takes its type from __init__: got kind %q type %q signature %q", name.Kind, name.Type, name.Signature)
	}
	if handler := mustItem(t, items, "docyard_demo_py.jobs.HandlerFn"); handler.Kind != schema.KindTypeAlias || len(handler.TypeParams) != 1 {
		t.Errorf("HandlerFn: got kind %q type parameters %+v", handler.Kind, handler.TypeParams)
	}
	if payload := mustItem(t, items, "docyard_demo_py.jobs.Payload"); payload.Kind != schema.KindTypeAlias || payload.Type != "Mapping[str, Any]" {
		t.Errorf("Payload: got kind %q type %q", payload.Kind, payload.Type)
	}
	if tv := mustItem(t, items, "docyard_demo_py.jobs.T"); tv.Kind != schema.KindTypeAlias || tv.Subkind != "typevar" {
		t.Errorf("T: got kind %q subkind %q", tv.Kind, tv.Subkind)
	}
	if v := mustItem(t, items, "docyard_demo_py.jobs.Priority.NORMAL"); v.Kind != schema.KindVariant || v.Value != "10" {
		t.Errorf("Priority.NORMAL: got kind %q value %q", v.Kind, v.Value)
	}

	// One rule for dunders, __all__, and re-exports (C10).
	for _, id := range []string{
		"docyard_demo_py.queue.JobQueue.__len__",
		"docyard_demo_py.queue.JobQueue.__iter__",
		"docyard_demo_py.workers.pool.WorkerPool.__aenter__",
		"docyard_demo_py.workers.pool.WorkerPool.__aexit__",
	} {
		mustItem(t, items, id)
	}
	for _, id := range []string{
		"docyard_demo_py.RetryPolicy", "docyard_demo_py.RetryPolicy.should_retry",
		"docyard_demo_py.exponential_backoff", "docyard_demo_py.DEFAULT_QUEUE_NAME",
	} {
		if it := mustItem(t, items, id); it.AliasOf != "" {
			t.Errorf("%s is documented at its public location, not as an alias", id)
		}
	}
	if _, ok := items["docyard_demo_py._backoff"]; ok {
		t.Error("the private module must not be documented")
	}

	// Deprecation, reST roles, and examples (R1, R2, R5).
	dumps := mustItem(t, items, "docyard_demo_py.serialization.dumps")
	if dumps.Deprecated == nil || dumps.Deprecated.Since != "0.2.0" || dumps.Deprecated.Replacement != "docyard_demo_py.serialization.JobCodec.encode" {
		t.Errorf("dumps.Deprecated: got %+v", dumps.Deprecated)
	}
	if strings.Contains(dumps.Description, "deprecated::") || strings.Contains(dumps.Deprecated.Message, ":meth:") {
		t.Errorf("deprecation markup must be converted, got %+v", dumps)
	}
	if dumps.Deprecated.Message != "Use [`JobCodec.encode()`](docyard:docyard_demo_py.serialization.JobCodec.encode), which accepts formatting options." {
		t.Errorf("dumps deprecation message: got %q", dumps.Deprecated.Message)
	}
	codec := mustItem(t, items, "docyard_demo_py.serialization.JobCodec")
	if codec.Since != "0.2.0" {
		t.Errorf("JobCodec.Since: got %q, want 0.2.0 from versionadded", codec.Since)
	}
	for _, it := range f.Items {
		for _, text := range proseOf(it) {
			for _, bad := range []string{":class:", ":meth:", ":func:", ":attr:", ":exc:", ":data:", "``", ".. "} {
				if strings.Contains(withoutFences(text), bad) {
					t.Errorf("%s: reST markup %q left in prose %q", it.ID, bad, text)
				}
			}
		}
	}

	// References on signatures and bases (U1, U4).
	if !slices.ContainsFunc(enqueue.Refs, func(r schema.Ref) bool {
		return r.Text == "Priority" && r.ID == "docyard_demo_py.jobs.Priority"
	}) {
		t.Errorf("enqueue refs should link Priority, got %+v", enqueue.Refs)
	}
	nf := mustItem(t, items, "docyard_demo_py.errors.JobNotFoundError")
	if len(nf.Bases) != 2 || nf.Bases[0].ID != "docyard_demo_py.errors.QueueError" || nf.Bases[1].ID != "" {
		t.Errorf("JobNotFoundError bases: got %+v", nf.Bases)
	}
	for _, it := range f.Items {
		if it.Source != nil && (strings.HasPrefix(it.Source.File, "/") || !strings.HasPrefix(it.Source.File, "fixtures/python/")) {
			t.Errorf("%s: source %q is not relative to the project root", it.ID, it.Source.File)
		}
	}
}

// proseOf lists every Markdown field of an item.
func proseOf(it schema.Item) []string {
	out := []string{it.Summary, it.Description}
	for _, p := range it.Params {
		out = append(out, p.Doc)
	}
	for _, tp := range it.TypeParams {
		out = append(out, tp.Doc)
	}
	for _, r := range []*schema.Returns{it.Returns, it.Yields} {
		if r != nil {
			out = append(out, r.Doc)
		}
	}
	for _, r := range it.Raises {
		out = append(out, r.Doc)
	}
	for _, o := range it.Overloads {
		out = append(out, o.Doc)
	}
	if it.Deprecated != nil {
		out = append(out, it.Deprecated.Message)
	}
	for _, e := range it.Examples {
		out = append(out, e.Text)
	}
	for _, s := range it.Sections {
		out = append(out, s.Markdown)
	}
	return out
}

func queue0(items map[string]schema.Item) schema.Item {
	return items["docyard_demo_py.queue.JobQueue"]
}

// withoutFences removes the fenced code blocks of a Markdown text.
func withoutFences(text string) string {
	var out []string
	in := false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "```") {
			in = !in
			continue
		}
		if !in {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// TestPythonUnits runs the unit tests of the docstring and reST modules.
func TestPythonUnits(t *testing.T) {
	requirePython(t)
	py := "python3"
	if _, err := exec.LookPath(py); err != nil {
		py = "python"
	}
	cmd := exec.Command(py, "-m", "unittest", "discover", "-s", ".", "-p", "test_*.py")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Errorf("python unit tests failed:\n%s", out)
	}
}
