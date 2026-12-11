package typescript_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
	"github.com/docyard-project/docyard/packages/docyard/internal/typescript"
)

// find returns the item with the given id, failing the test when there is none.
func find(t *testing.T, f *schema.File, id string) *schema.Item {
	t.Helper()
	for i := range f.Items {
		if f.Items[i].ID == id {
			return &f.Items[i]
		}
	}
	t.Fatalf("no item %q (ids: %s)", id, strings.Join(ids(f), ", "))
	return nil
}

func has(f *schema.File, id string) bool {
	for i := range f.Items {
		if f.Items[i].ID == id {
			return true
		}
	}
	return false
}

func ids(f *schema.File) []string {
	out := make([]string, len(f.Items))
	for i, it := range f.Items {
		out[i] = it.ID
	}
	return out
}

func param(it *schema.Item, name string) *schema.Param {
	for i := range it.Params {
		if it.Params[i].Name == name {
			return &it.Params[i]
		}
	}
	return nil
}

func ref(it *schema.Item, text string) *schema.Ref {
	for i := range it.Refs {
		if it.Refs[i].Text == text {
			return &it.Refs[i]
		}
	}
	return nil
}

func conforms(t *testing.T, f *schema.File) {
	t.Helper()
	if err := schema.ValidateFile(*f); err != nil {
		t.Errorf("output does not conform to the schema:\n%v", err)
	}
}

// write materializes a project file below dir.
func write(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestExtract(t *testing.T) {
	f := extract(t, typescript.Options{Name: "mylib", Src: "testdata/mylib"})
	if f.Version != "1.2.3" {
		t.Errorf("version: got %q, want %q", f.Version, "1.2.3")
	}
	if f.Generator.Tool != "typescript" || f.Generator.ToolVersion == "" {
		t.Errorf("generator: got %+v, want the typescript tool and its version", f.Generator)
	}
	conforms(t, f)

	add := find(t, f, "mylib.add")
	if add.Kind != "function" {
		t.Errorf("add.Kind: got %q, want function", add.Kind)
	}
	if len(add.Params) != 2 || add.Params[0].Doc == "" {
		t.Errorf("add.Params: got %+v, want two documented parameters", add.Params)
	}
	if add.Returns == nil || add.Returns.Type != "number" {
		t.Errorf("add.Returns: got %+v, want type number", add.Returns)
	}
	if len(add.Examples) != 1 || add.Examples[0].Code != "add(1, 2); // 3" || add.Examples[0].Language != "typescript" {
		t.Errorf("add.Examples: got %+v, want one typescript example", add.Examples)
	}
	// Source paths are relative to the closest package.json.
	if add.Source == nil || add.Source.File != "index.ts" || add.Source.Line != 12 {
		t.Errorf("add.Source: got %+v, want index.ts:12", add.Source)
	}

	greet := find(t, f, "mylib.Greeter.greet")
	if greet.Parent != "mylib.Greeter" || greet.Kind != "method" {
		t.Errorf("Greeter.greet: got parent=%q kind=%q", greet.Parent, greet.Kind)
	}
	if has(f, "mylib.Greeter.secret") {
		t.Error("private method Greeter.secret should not be extracted")
	}
	ctor := find(t, f, "mylib.Greeter.constructor")
	if ctor.Kind != "constructor" || ctor.Signature != `constructor(word: string = "Hello")` {
		t.Errorf("Greeter.constructor: got kind=%q signature=%q", ctor.Kind, ctor.Signature)
	}
	if w := param(ctor, "word"); w == nil || !w.Optional || w.Default != `"Hello"` || w.Type != "string" {
		t.Errorf("constructor word parameter: got %+v, want optional string with default", w)
	}
	word := find(t, f, "mylib.Greeter.word")
	if word.Kind != "field" || !slices.Contains(word.Modifiers, "readonly") {
		t.Errorf("Greeter.word: got kind=%q modifiers=%v, want a readonly field", word.Kind, word.Modifiers)
	}

	find(t, f, "mylib.Config")
	if pair := find(t, f, "mylib.Pair"); pair.Kind != "typealias" || pair.Signature != "type Pair = [number, number]" {
		t.Errorf("Pair: got kind=%q signature=%q", pair.Kind, pair.Signature)
	}
	scale := find(t, f, "mylib.scale")
	if len(scale.Params) != 2 {
		t.Fatalf("scale.Params: got %d, want 2", len(scale.Params))
	}
	if scale.Params[0].Doc == "" {
		t.Error("scale value param: expected doc from typed @param {number} value")
	}
	if scale.Params[1].Doc == "" || !scale.Params[1].Optional {
		t.Errorf("scale factor param: want doc from bracketed @param [factor=2] and optional, got %+v", scale.Params[1])
	}
	if has(f, "mylib.hidden") {
		t.Error("@internal export hidden should not be extracted")
	}

	ver := find(t, f, "mylib.VERSION")
	if ver.Deprecated == nil || ver.Deprecated.Message != "Use package metadata instead." {
		t.Errorf("VERSION.Deprecated: got %+v, want the deprecation message", ver.Deprecated)
	}

	// {@link add} in the Config doc resolves to the documented item.
	config := find(t, f, "mylib.Config")
	if !strings.Contains(config.Summary, "(docyard:mylib.add)") {
		t.Errorf("Config.Summary: got %q, want a docyard link to mylib.add", config.Summary)
	}
}

func TestExtractComponents(t *testing.T) {
	f := extract(t, typescript.Options{Name: "components", Src: "testdata/components"})
	conforms(t, f)

	// React FC<Props> variable.
	button := find(t, f, "components.Button")
	if button.Kind != "component" {
		t.Errorf("Button.Kind: got %q, want component", button.Kind)
	}
	label := param(button, "label")
	if label == nil {
		t.Fatal("Button prop label not found")
	}
	if label.Kind != "prop" || label.Type != "string" || label.Optional || label.Doc == "" {
		t.Errorf("Button.label: got %+v, want a required documented string prop", label)
	}
	disabled := param(button, "disabled")
	if disabled == nil || !disabled.Optional {
		t.Errorf("Button.disabled: an optional prop is not required (%+v)", disabled)
	}
	// The redundant top-level `| undefined` of an optional prop is stripped.
	if disabled != nil && disabled.Type != "boolean" {
		t.Errorf("Button.disabled.Type: got %q, want boolean", disabled.Type)
	}
	// The signature prints the props, not an empty element.
	if want := "Button(props: { label: string; disabled?: boolean })"; button.Signature != want {
		t.Errorf("Button.Signature: got %q, want %q", button.Signature, want)
	}

	// React function declaration returning JSX.Element.
	badge := find(t, f, "components.Badge")
	if badge.Kind != "component" {
		t.Fatalf("Badge.Kind: got %q, want component", badge.Kind)
	}
	if c := param(badge, "count"); c == nil || c.Type != "number" {
		t.Errorf("Badge.count: got %+v, want type number", c)
	}

	// Function component with an inferred (unannotated) JSX return type.
	spinner := find(t, f, "components.Spinner")
	if spinner.Kind != "component" {
		t.Fatalf("Spinner.Kind: got %q, want component (inferred return type)", spinner.Kind)
	}
	if size := param(spinner, "size"); size == nil || size.Type != "number" || size.Optional {
		t.Errorf("Spinner.size: got %+v, want required number", size)
	}

	// Default-exported function component with destructured defaults.
	card := find(t, f, "components.Card")
	if card.Kind != "component" {
		t.Fatalf("Card.Kind: got %q, want component", card.Kind)
	}
	collapsed := param(card, "collapsed")
	if collapsed == nil || collapsed.Default != "false" || !collapsed.Optional {
		t.Errorf("Card.collapsed: got %+v, want default=false and optional", collapsed)
	}
	if title := param(card, "title"); title == nil || title.Optional {
		t.Errorf("Card.title: got %+v, want required", title)
	}
	if !strings.HasPrefix(card.Signature, "export default Card(") {
		t.Errorf("Card.Signature: got %q, want it to start with export default", card.Signature)
	}

	// Vue defineProps<T>() inside setup.
	avatar := find(t, f, "components.Avatar")
	if avatar.Kind != "component" || avatar.Subkind != "vue" {
		t.Fatalf("Avatar: got kind=%q subkind=%q, want a vue component", avatar.Kind, avatar.Subkind)
	}
	if src := param(avatar, "src"); src == nil || src.Type != "string" || src.Optional {
		t.Errorf("Avatar.src: got %+v, want required string", src)
	}

	// Vue Options-API props object.
	tag := find(t, f, "components.Tag")
	if tag.Kind != "component" {
		t.Fatalf("Tag.Kind: got %q, want component", tag.Kind)
	}
	tagLabel := param(tag, "label")
	if tagLabel == nil || tagLabel.Type != "string" || tagLabel.Optional || tagLabel.Doc == "" {
		t.Errorf("Tag.label: got %+v, want required string with doc", tagLabel)
	}
	if color := param(tag, "color"); color == nil || color.Default != `"gray"` {
		t.Errorf("Tag.color: got %+v, want default \"gray\"", color)
	}
	if count := param(tag, "count"); count == nil || count.Type != "number" {
		t.Errorf("Tag.count: got %+v, want type number", count)
	}
	// Method-style default `default() { return [] }`.
	if classes := param(tag, "classes"); classes == nil || classes.Default == "" {
		t.Errorf("Tag.classes: got %+v, want a captured method-style default", classes)
	}

	// Arrow component wrapped in an `as` assertion.
	chip := find(t, f, "components.Chip")
	if chip.Kind != "component" {
		t.Fatalf("Chip.Kind: got %q, want component (as-wrapped arrow)", chip.Kind)
	}
	if text := param(chip, "text"); text == nil || text.Type != "string" || text.Optional {
		t.Errorf("Chip.text: got %+v, want required string", text)
	}

	// Props documented via `@param props.<name>` on the component JSDoc.
	alert := find(t, f, "components.Alert")
	if alert.Kind != "component" {
		t.Fatalf("Alert.Kind: got %q, want component", alert.Kind)
	}
	if msg := param(alert, "message"); msg == nil || msg.Doc == "" {
		t.Errorf("Alert.message: got %+v, want doc resolved from @param props.message", msg)
	}
}

// Props inherited from a base interface declared in node_modules (for example
// a component extending React.HTMLAttributes) must not pollute the prop table.
// The fixture is materialized at runtime because node_modules is gitignored.
func TestExtractComponentInheritedPropsFiltered(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "package.json", `{ "name": "iconlib", "version": "1.0.0" }`)
	write(t, dir, "node_modules/fake-react/package.json",
		`{ "name": "fake-react", "version": "1.0.0", "types": "index.d.ts" }`)
	write(t, dir, "node_modules/fake-react/index.d.ts", `export interface HTMLAttributes {
  /** Standard DOM class name. */
  className?: string;
  id?: string;
}
`)
	write(t, dir, "index.ts", `import type { HTMLAttributes } from "fake-react";
declare namespace JSX { interface Element {} }
declare function jsx(): JSX.Element;

interface IconProps extends HTMLAttributes {
  /** The icon name. */
  name: string;
}

export function Icon(props: IconProps): JSX.Element {
  return jsx();
}
`)

	f := extract(t, typescript.Options{Name: "iconlib", Src: dir})
	icon := find(t, f, "iconlib.Icon")
	if icon.Kind != "component" {
		t.Fatalf("Icon.Kind: got %q, want component", icon.Kind)
	}
	if param(icon, "name") == nil {
		t.Error("Icon.props: expected own prop name")
	}
	if param(icon, "className") != nil || param(icon, "id") != nil {
		t.Errorf("Icon.props: inherited node_modules attributes should be filtered, got %+v", icon.Params)
	}
}

// A Vue component exported directly as `export default defineComponent(...)`
// (an ExportAssignment) is detected and named from its `name` option.
func TestExtractDefaultExportedDefineComponent(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "package.json", `{ "name": "vuelib", "version": "1.0.0" }`)
	write(t, dir, "index.ts", `declare function defineComponent<T = unknown>(options: T): unknown;

export default defineComponent({
  "name": "Banner",
  "props": {
    /** Banner headline. */
    title: { "type": String, "required": true },
    /** Dismissible flag. */
    dismissible: { type: Boolean, default: false },
  },
});
`)

	f := extract(t, typescript.Options{Name: "vuelib", Src: dir})
	banner := find(t, f, "vuelib.Banner")
	if banner.Kind != "component" {
		t.Errorf("Banner.Kind: got %q, want component", banner.Kind)
	}
	// Exercises quoted keys: "props", "type", and "required" must still match.
	if title := param(banner, "title"); title == nil || title.Type != "string" || title.Optional {
		t.Errorf("Banner.props: expected required string title (quoted keys), got %+v", banner.Params)
	}
	if d := param(banner, "dismissible"); d == nil || !d.Optional || d.Default != "false" {
		t.Errorf("Banner.dismissible: got %+v, want optional with default false", d)
	}
}

// Every call signature becomes an overload with its own doc; the item itself
// shows the first.
func TestOverloads(t *testing.T) {
	f := demo(t)
	pk := find(t, f, "docyard-demo-ts.parseKind")
	if len(pk.Overloads) != 3 {
		t.Fatalf("parseKind.Overloads: got %d, want 3", len(pk.Overloads))
	}
	wantSigs := []string{
		`function parseKind(input: string): "generic" | "numeric"`,
		`function parseKind(input: number): "generic" | "numeric"`,
		`function parseKind(input: string | number | null | undefined): "generic" | "numeric"`,
	}
	for i, o := range pk.Overloads {
		if o.Signature != wantSigs[i] {
			t.Errorf("parseKind.Overloads[%d].Signature: got %q, want %q", i, o.Signature, wantSigs[i])
		}
		if o.Doc == "" || len(o.Params) != 1 || o.Params[0].Doc == "" || o.Returns == nil || o.Returns.Doc == "" {
			t.Errorf("parseKind.Overloads[%d]: want own doc, parameter doc, and return doc, got %+v", i, o)
		}
	}
	if !strings.Contains(pk.Overloads[1].Doc, "a number") || strings.Contains(pk.Overloads[0].Doc, "a number") {
		t.Errorf("overload docs bleed into each other: %q / %q", pk.Overloads[0].Doc, pk.Overloads[1].Doc)
	}
	if pk.Signature != wantSigs[0] {
		t.Errorf("parseKind.Signature: got %q, want the first overload", pk.Signature)
	}
	// The @throws of the second overload is listed on the item.
	if len(pk.Raises) != 1 || pk.Raises[0].Type != "RangeError" {
		t.Errorf("parseKind.Raises: got %+v, want RangeError", pk.Raises)
	}
	if ref(pk, "RangeError") != nil {
		t.Error("parseKind.Refs: RangeError appears in no signature and needs no ref")
	}
}

func TestTypeParametersAndBases(t *testing.T) {
	f := demo(t)

	result := find(t, f, "docyard-demo-ts.Result")
	wantTP := []schema.TypeParam{
		{Name: "T", Doc: "The success value type."},
		{Name: "E", Default: "Error", Doc: "The error type; defaults to `Error`."},
	}
	if !slices.Equal(result.TypeParams, wantTP) {
		t.Errorf("Result.TypeParams: got %+v, want %+v", result.TypeParams, wantTP)
	}
	if want := "type Result<T, E = Error> = { ok: true; value: T } | { ok: false; error: E }"; result.Signature != want {
		t.Errorf("Result.Signature: got %q, want %q", result.Signature, want)
	}

	pick := find(t, f, "docyard-demo-ts.pick")
	if len(pick.TypeParams) != 2 || pick.TypeParams[0].Bound != "object" || pick.TypeParams[1].Bound != "keyof T" {
		t.Errorf("pick.TypeParams: got %+v, want bounds object and keyof T", pick.TypeParams)
	}
	groupBy := find(t, f, "docyard-demo-ts.groupBy")
	if len(groupBy.TypeParams) != 2 || groupBy.TypeParams[1].Bound != "string | number" || groupBy.TypeParams[1].Default != "string" {
		t.Errorf("groupBy.TypeParams: got %+v, want a bound and a default on K", groupBy.TypeParams)
	}

	renderer := find(t, f, "docyard-demo-ts.BaseRenderer")
	if len(renderer.TypeParams) != 1 || renderer.TypeParams[0].Default != "string" || renderer.TypeParams[0].Doc == "" {
		t.Errorf("BaseRenderer.TypeParams: got %+v", renderer.TypeParams)
	}
	if !slices.Contains(renderer.Modifiers, "abstract") {
		t.Errorf("BaseRenderer.Modifiers: got %v, want abstract", renderer.Modifiers)
	}

	store := find(t, f, "docyard-demo-ts.WidgetStore")
	wantBases := []schema.Base{
		{Text: "WidgetRegistry", ID: "docyard-demo-ts.WidgetRegistry", Relation: "extends"},
		{Text: "Timestamps", ID: "docyard-demo-ts.Timestamps", Relation: "implements"},
	}
	if !slices.Equal(store.Bases, wantBases) {
		t.Errorf("WidgetStore.Bases: got %+v, want %+v", store.Bases, wantBases)
	}
	text := find(t, f, "docyard-demo-ts.TextRenderer")
	if len(text.Bases) != 1 || text.Bases[0].Text != "BaseRenderer<string>" || text.Bases[0].ID != "docyard-demo-ts.BaseRenderer" {
		t.Errorf("TextRenderer.Bases: got %+v, want BaseRenderer<string> resolved", text.Bases)
	}
	numeric := find(t, f, "docyard-demo-ts.NumericWidget")
	if len(numeric.Bases) != 1 || numeric.Bases[0].Relation != "extends" || numeric.Bases[0].ID != "docyard-demo-ts.Widget" {
		t.Errorf("NumericWidget.Bases: got %+v", numeric.Bases)
	}
	// An error class extends a standard library class: no id, text kept.
	werr := find(t, f, "docyard-demo-ts.WidgetError")
	if len(werr.Bases) != 1 || werr.Bases[0].Text != "Error" || werr.Bases[0].ID != "" {
		t.Errorf("WidgetError.Bases: got %+v", werr.Bases)
	}
}

func TestEnumsAndMembers(t *testing.T) {
	f := demo(t)

	status := find(t, f, "docyard-demo-ts.WidgetStatus")
	if status.Kind != "enum" || status.Signature != "enum WidgetStatus" {
		t.Errorf("WidgetStatus: got kind=%q signature=%q", status.Kind, status.Signature)
	}
	var members []string
	for _, it := range f.Items {
		if it.Parent == status.ID {
			if it.Kind != "variant" {
				t.Errorf("%s.Kind: got %q, want variant", it.ID, it.Kind)
			}
			members = append(members, it.Name+"="+it.Value)
		}
	}
	if want := []string{`Draft="draft"`, `Active="active"`, `Archived="archived"`, `Retired="retired"`}; !slices.Equal(members, want) {
		t.Errorf("WidgetStatus members: got %v, want %v (in source order)", members, want)
	}
	archived := find(t, f, "docyard-demo-ts.WidgetStatus.Archived")
	if d := archived.Deprecated; d == nil || d.Replacement != "docyard-demo-ts.WidgetStatus.Retired" ||
		!strings.Contains(d.Message, "(docyard:docyard-demo-ts.WidgetStatus.Retired)") {
		t.Errorf("Archived.Deprecated: got %+v, want a message linking Retired and Retired as replacement", d)
	}
	if v := find(t, f, "docyard-demo-ts.Priority.Low"); v.Value != "0" || v.Signature != "Low = 0" {
		t.Errorf("Priority.Low: got value=%q signature=%q", v.Value, v.Signature)
	}
	if v := find(t, f, "docyard-demo-ts.Priority"); v.Since != "0.2.0" {
		t.Errorf("Priority.Since: got %q, want 0.2.0", v.Since)
	}
	perm := find(t, f, "docyard-demo-ts.Permission")
	if !slices.Contains(perm.Modifiers, "const") || perm.Signature != "const enum Permission" {
		t.Errorf("Permission: got modifiers=%v signature=%q, want a const enum", perm.Modifiers, perm.Signature)
	}
	if v := find(t, f, "docyard-demo-ts.Permission.ReadWrite"); v.Value != "Read | Write" {
		t.Errorf("Permission.ReadWrite.Value: got %q, want the initializer as written", v.Value)
	}
	if find(t, f, "docyard-demo-ts.Permission.Read").Order != 1 {
		t.Error("Permission.Read.Order: want source order 1")
	}

	// Classes: constructors, statics, accessors, optional and readonly members.
	reg := "docyard-demo-ts.WidgetRegistry"
	if c := find(t, f, reg+".constructor"); c.Kind != "constructor" || c.Signature != "constructor(label?: string)" {
		t.Errorf("WidgetRegistry.constructor: got kind=%q signature=%q", c.Kind, c.Signature)
	}
	if s := find(t, f, reg+".instances"); !slices.Contains(s.Modifiers, "static") || s.Value != "0" || s.Type != "number" {
		t.Errorf("WidgetRegistry.instances: got modifiers=%v value=%q type=%q", s.Modifiers, s.Value, s.Type)
	}
	if s := find(t, f, reg+".from"); s.Kind != "method" || !slices.Contains(s.Modifiers, "static") {
		t.Errorf("WidgetRegistry.from: got kind=%q modifiers=%v, want a static method", s.Kind, s.Modifiers)
	}
	if l := find(t, f, reg+".label"); !slices.Contains(l.Modifiers, "optional") || l.Signature != "label?: string" {
		t.Errorf("WidgetRegistry.label: got modifiers=%v signature=%q", l.Modifiers, l.Signature)
	}
	if n := find(t, f, reg+".nextIndex"); n.Visibility != "protected" {
		t.Errorf("WidgetRegistry.nextIndex.Visibility: got %q, want protected", n.Visibility)
	}
	if has(f, reg+".byName") {
		t.Error("private member byName should not be extracted")
	}
	size := find(t, f, reg+".size")
	if size.Kind != "property" || !slices.Contains(size.Modifiers, "readonly") || size.Signature != "get size(): number" || size.Type != "number" {
		t.Errorf("WidgetRegistry.size: got kind=%q modifiers=%v signature=%q", size.Kind, size.Modifiers, size.Signature)
	}
	if id := find(t, f, "docyard-demo-ts.Widget.id"); !slices.Equal(id.Modifiers, []string{"optional", "readonly"}) || id.Signature != "readonly id?: string" {
		t.Errorf("Widget.id: got modifiers=%v signature=%q", id.Modifiers, id.Signature)
	}
	if o := find(t, f, "docyard-demo-ts.WidgetStore.register"); !slices.Contains(o.Modifiers, "override") {
		t.Errorf("WidgetStore.register.Modifiers: got %v, want override", o.Modifiers)
	}
	if a := find(t, f, "docyard-demo-ts.BaseRenderer.render"); !slices.Contains(a.Modifiers, "abstract") {
		t.Errorf("BaseRenderer.render.Modifiers: got %v, want abstract", a.Modifiers)
	}
	if idx := find(t, f, "docyard-demo-ts.JsonObject.%5Bkey%3A%20string%5D"); idx.Kind != "field" || idx.Signature != "[key: string]: JsonValue" || idx.Name != "[key: string]" {
		t.Errorf("JsonObject index signature: got kind=%q name=%q signature=%q", idx.Kind, idx.Name, idx.Signature)
	}

	// Inherited members are not repeated under the subclass.
	for _, inherited := range []string{"widgets", "size", "reset", "label"} {
		if has(f, "docyard-demo-ts.WidgetStore."+inherited) {
			t.Errorf("WidgetStore.%s is inherited and must not be listed", inherited)
		}
	}
	if has(f, "docyard-demo-ts.SampleRenderer.renderAll") {
		t.Error("SampleRenderer.renderAll is inherited and must not be listed")
	}
	// Members come in source order, not alphabetically.
	var order []string
	for _, it := range f.Items {
		if it.Parent == reg {
			order = append(order, it.Name)
		}
	}
	wantOrder := []string{"widgets", "instances", "label", "nextIndex", "constructor", "from", "size", "isEmpty", "register", "require", "filter", "clear", "reset"}
	if !slices.Equal(order, wantOrder) {
		t.Errorf("WidgetRegistry members: got %v, want source order %v", order, wantOrder)
	}
}

func TestTagsAndDocs(t *testing.T) {
	f := demo(t)

	// @throws {Type} gives the type and its id.
	vw := find(t, f, "docyard-demo-ts.validateWidget")
	if len(vw.Raises) != 1 || vw.Raises[0].Type != "ValidationError" || vw.Raises[0].ID != "docyard-demo-ts.ValidationError" {
		t.Errorf("validateWidget.Raises: got %+v, want ValidationError resolved", vw.Raises)
	}
	if !strings.HasPrefix(vw.Raises[0].Doc, "When the name is empty") {
		t.Errorf("validateWidget.Raises[0].Doc: got %q", vw.Raises[0].Doc)
	}
	if vw.Returns == nil || !strings.Contains(vw.Returns.Doc, "(docyard:docyard-demo-ts.Widget)") {
		t.Errorf("validateWidget.Returns: got %+v, want a {@link Widget} turned into a docyard link", vw.Returns)
	}
	if got := find(t, f, "docyard-demo-ts.WidgetRegistry.require").Raises; len(got) != 1 || got[0].ID != "docyard-demo-ts.WidgetNotFoundError" {
		t.Errorf("WidgetRegistry.require.Raises: got %+v", got)
	}

	// @example: structured, fences stripped, prose separated.
	if len(vw.Examples) != 2 {
		t.Fatalf("validateWidget.Examples: got %d, want 2", len(vw.Examples))
	}
	ex := vw.Examples[0]
	if ex.Language != "typescript" || ex.Text != "Validate input from a form." || strings.Contains(ex.Code, "```") ||
		ex.Code != `const w = validateWidget({ name: "gauge", kind: "numeric" });` {
		t.Errorf("validateWidget.Examples[0]: got %+v", ex)
	}
	if card := find(t, f, "docyard-demo-ts.WidgetCard"); len(card.Examples) != 1 || card.Examples[0].Language != "tsx" {
		t.Errorf("WidgetCard.Examples: got %+v, want one tsx example", card.Examples)
	}
	if got := find(t, f, "docyard-demo-ts.Result").Examples; len(got) != 1 || got[0].Text != "" {
		t.Errorf("Result.Examples: got %+v, want one example without prose", got)
	}

	// @remarks, @see, @since.
	reg := find(t, f, "docyard-demo-ts.WidgetRegistry")
	if reg.Summary != "Manages a collection of widgets." || !strings.HasPrefix(reg.Description, "The registry keeps widgets in insertion order.") {
		t.Errorf("WidgetRegistry: got summary=%q description=%q, want @remarks as the description", reg.Summary, reg.Description)
	}
	if reg.Since != "0.1.0" {
		t.Errorf("WidgetRegistry.Since: got %q, want 0.1.0", reg.Since)
	}
	if len(reg.Sections) != 1 || reg.Sections[0].Kind != "see-also" ||
		!strings.Contains(reg.Sections[0].Markdown, "(docyard:docyard-demo-ts.WidgetStore) for the persistent variant") {
		t.Errorf("WidgetRegistry.Sections: got %+v, want a see-also with a link", reg.Sections)
	}
	if got := find(t, f, "docyard-demo-ts.ValidationError").See; len(got) != 1 || got[0].ID != "docyard-demo-ts.validateWidget" || got[0].Text != "validateWidget" {
		t.Errorf("ValidationError.See: got %+v, want a link to validateWidget", got)
	}

	// @deprecated: message and replacement; without a link, message only.
	clear := find(t, f, "docyard-demo-ts.WidgetRegistry.clear")
	if d := clear.Deprecated; d == nil || d.Replacement != "docyard-demo-ts.WidgetRegistry.reset" || !strings.HasPrefix(d.Message, "Use [`WidgetRegistry.reset`]") {
		t.Errorf("clear.Deprecated: got %+v", d)
	}
	sleep := find(t, f, "docyard-demo-ts.sleep")
	if d := sleep.Deprecated; d == nil || d.Replacement != "" || !strings.Contains(d.Message, "will be removed in 1.0") {
		t.Errorf("sleep.Deprecated: got %+v, want a message and no replacement", d)
	}
	if d := find(t, f, "docyard-demo-ts.SampleRenderer").Deprecated; d == nil || d.Replacement != "docyard-demo-ts.TextRenderer" {
		t.Errorf("SampleRenderer.Deprecated: got %+v, want TextRenderer as replacement", d)
	}
	if find(t, f, "docyard-demo-ts.compute").Deprecated != nil {
		t.Error("compute is not deprecated")
	}

	// Class docs do not repeat in members, and links in the description resolve.
	renderer := find(t, f, "docyard-demo-ts.BaseRenderer")
	if !strings.Contains(renderer.Description, "(docyard:docyard-demo-ts.BaseRenderer.render)") {
		t.Errorf("BaseRenderer.Description: got %q, want a link to the generic class's method", renderer.Description)
	}

	// @defaultValue is recorded as a constant's value; types print fully.
	if c := find(t, f, "docyard-demo-ts.DEFAULT_PAGE_SIZE"); c.Kind != "constant" || c.Value != "50" || c.Signature != "const DEFAULT_PAGE_SIZE: number = 50" {
		t.Errorf("DEFAULT_PAGE_SIZE: got kind=%q value=%q signature=%q", c.Kind, c.Value, c.Signature)
	}
	for id, want := range map[string]string{
		"DeepPartial":  "type DeepPartial<T> = { [K in keyof T]?: T[K] extends object ? DeepPartial<T[K]> : T[K] }",
		"ElementOf":    "type ElementOf<T> = T extends readonly (infer U)[] ? U : T",
		"StoredWidget": "type StoredWidget = Widget & Timestamps & { readonly revision: number }",
		"SemVer":       "type SemVer = `${number}.${number}.${number}`",
		"JsonValue":    "type JsonValue = string | number | boolean | null | JsonValue[] | JsonObject",
		"Predicate":    "type Predicate<T> = (value: T, index: number) => boolean",
	} {
		if got := find(t, f, "docyard-demo-ts."+id); got.Signature != want || got.Kind != "typealias" || got.Type == "" {
			t.Errorf("%s: got kind=%q signature=%q, want %q", id, got.Kind, got.Signature, want)
		}
	}
}

func TestStructure(t *testing.T) {
	f := demo(t)

	if f.Root != "docyard-demo-ts" || f.Version != "0.2.0" {
		t.Errorf("file: got root=%q version=%q", f.Root, f.Version)
	}
	root := find(t, f, f.Root)
	if root.Kind != "module" || root.Subkind != "library" || !strings.Contains(root.Summary, "widget toolkit") {
		t.Errorf("root: got kind=%q subkind=%q summary=%q", root.Kind, root.Subkind, root.Summary)
	}

	// Namespaces hold their exports, and names inside resolve relative to it.
	ns := find(t, f, "docyard-demo-ts.WidgetNames")
	if ns.Kind != "namespace" {
		t.Errorf("WidgetNames.Kind: got %q, want namespace", ns.Kind)
	}
	norm := find(t, f, "docyard-demo-ts.WidgetNames.normalize")
	if norm.Parent != ns.ID || norm.Kind != "function" {
		t.Errorf("WidgetNames.normalize: got parent=%q kind=%q", norm.Parent, norm.Kind)
	}
	if r := ref(norm, "NormalizeOptions"); r == nil || r.ID != "docyard-demo-ts.WidgetNames.NormalizeOptions" {
		t.Errorf("normalize.Refs: got %+v, want NormalizeOptions resolved inside the namespace", norm.Refs)
	}
	find(t, f, "docyard-demo-ts.WidgetNames.NormalizeOptions.separator")
	if c := find(t, f, "docyard-demo-ts.WidgetNames.MAX_LENGTH"); c.Kind != "constant" {
		t.Errorf("WidgetNames.MAX_LENGTH.Kind: got %q", c.Kind)
	}

	// The default export is named after its declaration and says so.
	reg := find(t, f, "docyard-demo-ts.createRegistry")
	if reg.Kind != "function" || !strings.HasPrefix(reg.Signature, "export default function createRegistry(") {
		t.Errorf("createRegistry: got kind=%q signature=%q", reg.Kind, reg.Signature)
	}
	if has(f, "docyard-demo-ts.default") {
		t.Error("the default export of a named function must not also appear as default")
	}

	// Components print their props.
	list := find(t, f, "docyard-demo-ts.WidgetList")
	if want := "WidgetList(props: { widgets: readonly Widget[]; emptyMessage?: string })"; list.Signature != want {
		t.Errorf("WidgetList.Signature: got %q, want %q", list.Signature, want)
	}
	if p := param(list, "emptyMessage"); p == nil || p.Kind != "prop" || !p.Optional || p.Default != `"No widgets"` {
		t.Errorf("WidgetList.emptyMessage: got %+v", p)
	}

	// Async functions, rest parameters, optional-by-default parameters.
	if s := find(t, f, "docyard-demo-ts.sleep"); !slices.Contains(s.Modifiers, "async") || s.Signature != "async function sleep(ms: number): Promise<void>" {
		t.Errorf("sleep: got modifiers=%v signature=%q", s.Modifiers, s.Signature)
	}
	attempt := find(t, f, "docyard-demo-ts.attempt")
	if want := "function attempt<A extends unknown[], R>(fn: (...args: A) => R): (...args: A) => Result<R>"; attempt.Signature != want {
		t.Errorf("attempt.Signature: got %q, want %q", attempt.Signature, want)
	}
	if order := find(t, f, "docyard-demo-ts.sortWidgets"); param(order, "order") == nil || !param(order, "order").Optional || param(order, "order").Default != "SortOrder.Ascending" {
		t.Errorf("sortWidgets.order: got %+v, want optional with its default", param(order, "order"))
	}

	// The entry file's export order is the root's source order.
	var top []string
	for _, it := range f.Items {
		if it.Parent == f.Root {
			top = append(top, it.Name)
		}
	}
	if len(top) < 6 || !slices.Equal(top[:6], []string{"compute", "validateWidget", "WidgetRegistry", "WidgetStore", "BaseRenderer", "TextRenderer"}) {
		t.Errorf("root members: got %v, want the entry's export order", top)
	}
}

func TestRefs(t *testing.T) {
	f := demo(t)

	sw := find(t, f, "docyard-demo-ts.sortWidgets")
	for text, id := range map[string]string{
		"Widget":              "docyard-demo-ts.Widget",
		"SortOrder":           "docyard-demo-ts.SortOrder",
		"SortOrder.Ascending": "docyard-demo-ts.SortOrder.Ascending",
	} {
		if r := ref(sw, text); r == nil || r.ID != id {
			t.Errorf("sortWidgets.Refs[%q]: got %+v, want id %s", text, r, id)
		}
	}
	// A library type resolves to its documentation.
	sleep := find(t, f, "docyard-demo-ts.sleep")
	if r := ref(sleep, "Promise"); r == nil || !strings.HasPrefix(r.URL, "https://") || r.ID != "" {
		t.Errorf("sleep.Refs[Promise]: got %+v, want an external URL", r)
	}
	// Type parameters are not references, even when a documented name matches.
	attempt := find(t, f, "docyard-demo-ts.attempt")
	if ref(attempt, "A") != nil || ref(attempt, "R") != nil {
		t.Errorf("attempt.Refs: got %+v, type parameters must not resolve", attempt.Refs)
	}
	if r := ref(attempt, "Result"); r == nil || r.ID != "docyard-demo-ts.Result" {
		t.Errorf("attempt.Refs[Result]: got %+v", r)
	}
	// A member's signature links the types of its owner's file.
	if r := ref(find(t, f, "docyard-demo-ts.WidgetRegistry.filter"), "Predicate"); r == nil || r.ID != "docyard-demo-ts.Predicate" {
		t.Errorf("WidgetRegistry.filter.Refs[Predicate]: got %+v", r)
	}
	// An item does not link to itself.
	if ref(find(t, f, "docyard-demo-ts.DeepPartial"), "DeepPartial") != nil {
		t.Error("DeepPartial.Refs: a recursive name must not link to the item itself")
	}
	// Property names are not references.
	if got := find(t, f, "docyard-demo-ts.Widget.kind").Refs; len(got) != 1 || got[0].Text != "WidgetKind" {
		t.Errorf("Widget.kind.Refs: got %+v, want only WidgetKind", got)
	}
}

// Sources are relative to the project root, and point at the declaration.
func TestSources(t *testing.T) {
	f := demo(t)
	dir, err := filepath.Abs("testdata/demo")
	if err != nil {
		t.Fatal(err)
	}
	lines := map[string][]string{}
	for _, it := range f.Items {
		if it.Source == nil {
			continue
		}
		file := it.Source.File
		if filepath.IsAbs(file) || strings.Contains(file, "..") || strings.Contains(file, "\\") {
			t.Errorf("%s: source file %q must be relative to the project root", it.ID, file)
			continue
		}
		if _, ok := lines[file]; !ok {
			b, err := os.ReadFile(filepath.Join(dir, file))
			if err != nil {
				t.Errorf("%s: source file %q does not exist: %v", it.ID, file, err)
				continue
			}
			lines[file] = strings.Split(string(b), "\n")
		}
		text := lines[file]
		if it.ID == f.Root || it.AliasOf != "" || it.Source.Line > len(text) {
			continue
		}
		// The declaration's own line mentions its name (index signatures
		// and constructors are named by syntax, not by a word).
		name := it.Name
		if it.Kind == "constructor" || strings.HasPrefix(name, "[") {
			continue
		}
		if !strings.Contains(text[it.Source.Line-1], name) {
			t.Errorf("%s: source line %d of %s is %q, want it to mention %q", it.ID, it.Source.Line, file, text[it.Source.Line-1], name)
		}
	}
	if s := find(t, f, "docyard-demo-ts.parseKind").Source; s == nil || s.File != "util.ts" {
		t.Errorf("parseKind.Source: got %+v, want util.ts", s)
	}
}

func TestEdgeCases(t *testing.T) {
	f := edge(t)
	conforms(t, f)
	if len(f.Diagnostics) != 0 {
		t.Errorf("Diagnostics: got %+v, want none", f.Diagnostics)
	}
	if f.Version != "3.0.0" {
		t.Errorf("Version: got %q, want 3.0.0", f.Version)
	}
	root := find(t, f, "edgelib")
	if root.Summary != "Declarations that stress the extractor." {
		t.Errorf("root.Summary: got %q, want the @packageDocumentation summary", root.Summary)
	}

	// `export *` brings in every export of a module, in source order.
	for _, id := range []string{"edgelib.Original", "edgelib.starFn", "edgelib.starConst"} {
		find(t, f, id)
	}
	// A second name for one declaration is an alias of the first.
	renamed := find(t, f, "edgelib.Renamed")
	if renamed.AliasOf != "edgelib.Original" || renamed.Kind != "class" || renamed.Signature != "export { Original as Renamed }" {
		t.Errorf("Renamed: got aliasOf=%q kind=%q signature=%q", renamed.AliasOf, renamed.Kind, renamed.Signature)
	}
	if children(f, renamed.ID) != 0 {
		t.Error("an alias has no children")
	}
	// `export * as ns` is a namespace; what the root exports itself stays
	// canonical at the root and is an alias inside.
	ns := find(t, f, "edgelib.geometry")
	if ns.Kind != "namespace" {
		t.Errorf("geometry.Kind: got %q, want namespace", ns.Kind)
	}
	if a := find(t, f, "edgelib.geometry.Shape"); a.AliasOf != "edgelib.Shape" {
		t.Errorf("geometry.Shape.AliasOf: got %q, want edgelib.Shape", a.AliasOf)
	}
	if c := find(t, f, "edgelib.geometry.Callable"); c.Kind != "interface" || c.AliasOf != "" {
		t.Errorf("geometry.Callable: got kind=%q aliasOf=%q, want a canonical interface", c.Kind, c.AliasOf)
	}
	// Names resolve through aliases to the canonical item.
	if r := ref(find(t, f, "edgelib.geometry.area"), "Shape"); r == nil || r.ID != "edgelib.Shape" {
		t.Errorf("geometry.area.Refs[Shape]: got %+v, want the canonical edgelib.Shape", r)
	}

	// A const and a type of one name, a function and a namespace of one name.
	if m := find(t, f, "edgelib.Mode"); m.Kind != "constant" {
		t.Errorf("Mode.Kind: got %q, want constant", m.Kind)
	}
	if m := find(t, f, "edgelib.Mode~typealias"); m.Kind != "typealias" || m.Name != "Mode" {
		t.Errorf("Mode~typealias: got kind=%q name=%q", m.Kind, m.Name)
	}
	if n := find(t, f, "edgelib.convert~namespace"); n.Kind != "namespace" || n.Name != "convert" {
		t.Errorf("convert~namespace: got kind=%q name=%q", n.Kind, n.Name)
	}
	find(t, f, "edgelib.convert~namespace.precision")
	if c := find(t, f, "edgelib.convert"); len(c.Overloads) != 2 {
		t.Errorf("convert.Overloads: got %d, want 2", len(c.Overloads))
	}

	// Names bound by destructuring are documented by their own type.
	if b := find(t, f, "edgelib.second"); b.Kind != "constant" || b.Signature != "const second: string" || b.Summary != "Exported by destructuring." {
		t.Errorf("second: got kind=%q signature=%q summary=%q", b.Kind, b.Signature, b.Summary)
	}

	// A default-exported expression is a constant named default.
	def := find(t, f, "edgelib.default")
	if def.Kind != "constant" || def.Signature != "export default { retries: 3, verbose: false } as const" {
		t.Errorf("default: got kind=%q signature=%q", def.Kind, def.Signature)
	}

	// @internal symbols and their re-exports are left out, and so are
	// private members, #private members, and members named with a leading _.
	for _, id := range []string{"edgelib.hiddenHelper", "edgelib.Circle.secret", "edgelib.Circle._internalByConvention"} {
		if has(f, id) {
			t.Errorf("%s must not be extracted", id)
		}
	}
	for _, it := range f.Items {
		if strings.Contains(it.ID, "hidden") {
			t.Errorf("%s: a hidden or #private member leaked", it.ID)
		}
	}

	circle := find(t, f, "edgelib.Circle")
	if len(circle.Decorators) != 1 || circle.Decorators[0].Name != "sealed" || circle.Decorators[0].Text != "@sealed" {
		t.Errorf("Circle.Decorators: got %+v", circle.Decorators)
	}
	if circle.Signature != `class Circle<U extends string = "m"> implements Shape` {
		t.Errorf("Circle.Signature: got %q", circle.Signature)
	}
	if len(circle.TypeParams) != 1 || circle.TypeParams[0].Doc != "Unit of the radius." {
		t.Errorf("Circle.TypeParams: got %+v", circle.TypeParams)
	}
	if inc := find(t, f, "edgelib.Counter.increment"); len(inc.Decorators) != 1 || inc.Decorators[0].Name != "bump" {
		t.Errorf("Counter.increment.Decorators: got %+v", inc.Decorators)
	}
	if c := find(t, f, "edgelib.Counter"); !slices.Contains(c.Modifiers, "sealed") {
		t.Errorf("Counter.Modifiers: got %v, want sealed from the @sealed tag", c.Modifiers)
	}

	// Constructor parameter properties are fields; the constructor lists them
	// as parameters, and public is implied.
	ctor := find(t, f, "edgelib.Circle.constructor")
	if ctor.Signature != "constructor(readonly radius: number, protected id: number = 1)" {
		t.Errorf("Circle.constructor.Signature: got %q", ctor.Signature)
	}
	if r := find(t, f, "edgelib.Circle.radius"); r.Kind != "field" || !slices.Contains(r.Modifiers, "readonly") || r.Summary != "The radius." {
		t.Errorf("Circle.radius: got kind=%q modifiers=%v summary=%q", r.Kind, r.Modifiers, r.Summary)
	}
	if r := find(t, f, "edgelib.Circle.id"); r.Visibility != "protected" {
		t.Errorf("Circle.id.Visibility: got %q, want protected", r.Visibility)
	}

	// A getter and a setter are one property; a getter alone is read only.
	diameter := find(t, f, "edgelib.Circle.diameter")
	if diameter.Kind != "property" || slices.Contains(diameter.Modifiers, "readonly") ||
		diameter.Signature != "get diameter(): number; set diameter(value: number)" {
		t.Errorf("Circle.diameter: got kind=%q modifiers=%v signature=%q", diameter.Kind, diameter.Modifiers, diameter.Signature)
	}
	if u := find(t, f, "edgelib.Circle.unit"); !slices.Contains(u.Modifiers, "readonly") || u.Type != "U" {
		t.Errorf("Circle.unit: got modifiers=%v type=%q", u.Modifiers, u.Type)
	}
	// Overloaded methods, generators, and computed names.
	if s := find(t, f, "edgelib.Circle.scale"); len(s.Overloads) != 2 || s.Overloads[1].Doc == "" || len(s.Overloads[1].Params) != 2 {
		t.Errorf("Circle.scale.Overloads: got %+v", s.Overloads)
	}
	it := find(t, f, "edgelib.Circle.%5BSymbol%2Eiterator%5D")
	if it.Name != "[Symbol.iterator]" || !slices.Contains(it.Modifiers, "generator") {
		t.Errorf("Circle[Symbol.iterator]: got name=%q modifiers=%v", it.Name, it.Modifiers)
	}
	// Call and construct signatures of an interface.
	call := find(t, f, "edgelib.geometry.Callable.%28%29")
	if call.Kind != "method" || call.Signature != "(value: string): number" || call.Summary != "Call it." {
		t.Errorf("Callable call signature: got kind=%q signature=%q summary=%q", call.Kind, call.Signature, call.Summary)
	}
	if n := find(t, f, "edgelib.geometry.Callable.new%28%29"); n.Signature != "new (value: string): Callable" {
		t.Errorf("Callable construct signature: got %q", n.Signature)
	}
	if idx := find(t, f, "edgelib.Shape.%5Bkey%3A%20string%5D"); !slices.Contains(idx.Modifiers, "readonly") || idx.Signature != "readonly [key: string]: unknown" {
		t.Errorf("Shape index signature: got modifiers=%v signature=%q", idx.Modifiers, idx.Signature)
	}

	// "@deprecated since X, use {@link Y}" gives the version, the message, and
	// the replacement; a bare @deprecated is deprecated with no details.
	if d := find(t, f, "edgelib.oldFn").Deprecated; d == nil || d.Since != "2.1.0" || d.Replacement != "edgelib.starFn" ||
		!strings.HasPrefix(d.Message, "use [`starFn`](docyard:edgelib.starFn)") {
		t.Errorf("oldFn.Deprecated: got %+v", d)
	}
	if d := find(t, f, "edgelib.oldBare").Deprecated; d == nil || *d != (schema.Deprecation{}) {
		t.Errorf("oldBare.Deprecated: got %+v, want present and empty", d)
	}

	// @see with an external URL, and a link.
	sc := find(t, f, "edgelib.starConst")
	var urls, targets int
	for _, s := range sc.See {
		if s.URL == "https://example.com/spec" {
			urls++
		}
		if s.ID == "edgelib.Original" {
			targets++
		}
	}
	if urls != 1 || targets != 1 {
		t.Errorf("starConst.See: got %+v, want a URL and a link to Original", sc.See)
	}
	// Mapped types with template literal keys print fully.
	if m := find(t, f, "edgelib.Matrix"); m.Signature != "type Matrix<Rows extends number, Cols extends number> = { [K in `${Rows}x${Cols}`]: number[][] }" {
		t.Errorf("Matrix.Signature: got %q", m.Signature)
	}
	if r := ref(find(t, f, "edgelib.Matrix"), "K"); r != nil {
		t.Errorf("Matrix.Refs: the mapped type's own parameter K must not resolve, got %+v", r)
	}
}

func children(f *schema.File, id string) int {
	n := 0
	for _, it := range f.Items {
		if it.Parent == id {
			n++
		}
	}
	return n
}

// An entry written in JavaScript with JSDoc types is documented too.
func TestJavaScriptEntry(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "package.json", `{ "name": "jslib", "version": "0.0.1" }`)
	write(t, dir, "index.js", `/**
 * Add one.
 *
 * @param {number} n - The input.
 * @returns {number} The input plus one.
 */
export function inc(n) {
  return n + 1;
}
`)
	f := extract(t, typescript.Options{Name: "jslib", Src: dir})
	conforms(t, f)
	inc := find(t, f, "jslib.inc")
	if p := param(inc, "n"); p == nil || p.Type != "number" || p.Doc != "The input." {
		t.Errorf("inc.n: got %+v, want a number parameter with its doc", p)
	}
	if inc.Source == nil || inc.Source.File != "index.js" {
		t.Errorf("inc.Source: got %+v, want index.js", inc.Source)
	}
}

// The tsconfig option selects the compiler options: here a path alias that
// only that config defines. A tsconfig that is not at the default location is
// ignored unless named.
func TestTsconfigOption(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "package.json", `{ "name": "paths", "version": "1.0.0" }`)
	write(t, dir, "lib/thing.ts", "export interface Thing { id: number }\n")
	write(t, dir, "cfg/tsconfig.custom.json", `{ "compilerOptions": {
  "baseUrl": "..", "paths": { "@lib/*": ["lib/*"] },
  "module": "esnext", "moduleResolution": "bundler", "target": "es2022" } }`)
	write(t, dir, "src/index.ts", `import type { Thing } from "@lib/thing";

/** Make a thing. */
export function make(): Thing {
  return { id: 1 };
}
`)
	entry := filepath.Join(dir, "src", "index.ts")

	with := extract(t, typescript.Options{Name: "paths", Src: entry, Tsconfig: filepath.Join(dir, "cfg", "tsconfig.custom.json")})
	if len(with.Diagnostics) != 0 {
		t.Errorf("with the tsconfig: got diagnostics %+v, want none", with.Diagnostics)
	}
	conforms(t, with)

	without := extract(t, typescript.Options{Name: "paths", Src: entry})
	var unresolved bool
	for _, d := range without.Diagnostics {
		if d.Level == schema.LevelWarning && strings.Contains(d.Message, "Cannot find module '@lib/thing'") && d.File == "src/index.ts" && d.Line == 1 {
			unresolved = true
		}
	}
	if !unresolved {
		t.Errorf("without the tsconfig: got diagnostics %+v, want a warning for the unresolved @lib/thing at src/index.ts:1", without.Diagnostics)
	}
	conforms(t, without)
}

// The closest tsconfig.json above the entry is used when none is named.
func TestTsconfigDiscovered(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "package.json", `{ "name": "found", "version": "1.0.0" }`)
	write(t, dir, "lib/thing.ts", "export interface Thing { id: number }\n")
	write(t, dir, "tsconfig.json", `{ "compilerOptions": {
  "baseUrl": ".", "paths": { "@lib/*": ["lib/*"] },
  "module": "esnext", "moduleResolution": "bundler", "target": "es2022" } }`)
	write(t, dir, "src/index.ts", "import type { Thing } from \"@lib/thing\";\nexport const thing: Thing = { id: 1 };\n")
	f := extract(t, typescript.Options{Name: "found", Src: filepath.Join(dir, "src", "index.ts")})
	if len(f.Diagnostics) != 0 {
		t.Errorf("got diagnostics %+v, want none with the discovered tsconfig", f.Diagnostics)
	}
}

func TestTsconfigMissing(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "index.ts", "export const x = 1;\n")
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not found in PATH")
	}
	_, err := typescript.Extract(typescript.Options{
		Name: "x", Src: dir, Tsconfig: filepath.Join(dir, "nope.json"), TmpDir: t.TempDir(),
	})
	if err == nil || errors.Is(err, typescript.ErrNoCompiler) || !strings.Contains(err.Error(), "tsconfig not found") {
		t.Errorf("got %v, want an error saying the tsconfig was not found", err)
	}
}

// Files that fail to parse are reported with their location, relative to the
// project root, and the rest of the API is still documented.
func TestDiagnostics(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "package.json", `{ "name": "broken", "version": "1.0.0" }`)
	write(t, dir, "src/index.ts", `import { nothing } from "./does-not-exist";
export { fine } from "./fine";
export { bad } from "./bad";
`)
	write(t, dir, "src/fine.ts", "/** Fine. */\nexport function fine(): number {\n  return 1;\n}\n")
	write(t, dir, "src/bad.ts", "/** Broken. */\nexport function bad( {\n")
	f := extract(t, typescript.Options{Name: "broken", Src: filepath.Join(dir, "src", "index.ts")})
	conforms(t, f)
	find(t, f, "broken.fine")

	var syntax, missing bool
	for _, d := range f.Diagnostics {
		switch {
		case d.Level == schema.LevelError && d.File == "src/bad.ts" && d.Line > 0 && strings.HasPrefix(d.Message, "TS1005"):
			syntax = true
		case d.Level == schema.LevelWarning && d.File == "src/index.ts" && d.Line == 1 && strings.Contains(d.Message, "./does-not-exist"):
			missing = true
		}
	}
	if !syntax || !missing {
		t.Errorf("Diagnostics: got %+v, want a syntax error at src/bad.ts and an unresolved import warning at src/index.ts:1", f.Diagnostics)
	}
}

// Without a TypeScript compiler the error says what to install.
func TestNoCompiler(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found in PATH")
	}
	bin := t.TempDir()
	if err := os.Symlink(node, filepath.Join(bin, "node")); err != nil {
		t.Skipf("cannot link node: %v", err)
	}
	dir := t.TempDir()
	write(t, dir, "index.ts", "export const x = 1;\n")
	// No tsc on PATH, no NODE_PATH, and a working directory with no
	// node_modules above it.
	t.Setenv("PATH", bin)
	t.Setenv("NODE_PATH", "")
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	_, err = typescript.Extract(typescript.Options{Name: "x", Src: dir, TmpDir: t.TempDir()})
	if !errors.Is(err, typescript.ErrNoCompiler) {
		t.Fatalf("got %v, want ErrNoCompiler", err)
	}
	for _, want := range []string{"TypeScript 5", "npm install", "PATH"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "rejected") {
		t.Errorf("error %q must not claim a package was rejected when none was found", err)
	}
}

func TestMissingEntry(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not found in PATH")
	}
	_, err := typescript.Extract(typescript.Options{Name: "x", Src: t.TempDir(), TmpDir: t.TempDir()})
	if err == nil || errors.Is(err, typescript.ErrNoCompiler) || !strings.Contains(err.Error(), "no entry point") {
		t.Errorf("got %v, want an error saying no entry point was found", err)
	}
}

// A failure with empty stderr must not produce an error ending in a dangling
// ": ". Tested directly because the end-to-end paths all happen to write a
// diagnostic, so they cannot exercise the empty case.
func TestWithDetail(t *testing.T) {
	base := errors.New("typescript extractor: exit status 1")

	for _, tc := range []struct {
		name, stderr, want string
	}{
		{"empty", "", "typescript extractor: exit status 1"},
		{"whitespace only", "  \n\t ", "typescript extractor: exit status 1"},
		{"diagnostic", "TypeError: boom", "typescript extractor: exit status 1: TypeError: boom"},
		{"trims surrounding blank lines", "\n boom \n", "typescript extractor: exit status 1: boom"},
		{"drops the script prefix", "extract-typescript: boom\n", "typescript extractor: exit status 1: boom"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := typescript.WithDetail(base, tc.stderr)
			if got.Error() != tc.want {
				t.Errorf("WithDetail: got %q, want %q", got, tc.want)
			}
			if !errors.Is(got, base) {
				t.Error("WithDetail: must wrap the original error")
			}
		})
	}
}

// A published package ships declaration files only, so a .d.ts file is an
// entry, named directly or found as the index of a directory.
func TestDeclarationEntry(t *testing.T) {
	for _, tc := range []struct{ name, src, entry string }{
		{"file", "testdata/dtslib/dist/index.d.ts", ""},
		{"directory", "testdata/dtslib/dist", ""},
		{"entry", "testdata/dtslib", "dist/index.d.ts"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := extract(t, typescript.Options{Name: "dtslib", Src: tc.src, Entry: tc.entry})
			conforms(t, f)
			greet := find(t, f, "dtslib.greet")
			if p := param(greet, "name"); p == nil || p.Type != "string" || p.Doc != "Who to greet." {
				t.Errorf("greet.name: got %+v, want a string parameter with its doc", p)
			}
			if greet.Source == nil || greet.Source.File != "dist/index.d.ts" {
				t.Errorf("greet.Source: got %+v, want dist/index.d.ts", greet.Source)
			}
			find(t, f, "dtslib.GreetOptions")
			find(t, f, "dtslib.Counter.increment")
			find(t, f, "dtslib.DEFAULT")
		})
	}
}
