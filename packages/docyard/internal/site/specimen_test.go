package site

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

func TestUnpackSpecimenWritesAProject(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "specimen")
	// What an earlier run left behind is replaced, not merged.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(dir, "content", "gone.md")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := UnpackSpecimen(dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"docyard.toml", "content/index.md", "content/components.md", "public/image.svg", "api/widgets.docs.json"} {
		if !exists(filepath.Join(dir, name)) {
			t.Errorf("missing %s", name)
		}
	}
	if exists(stale) {
		t.Error("a file of an earlier run is still there")
	}
}

func TestMaterializeLeavesTheSpecimenOut(t *testing.T) {
	p := project(t, "", "docs/index.md", "# Hi")
	ws, err := Materialize(p, "")
	if err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(ws, "specimen")) {
		t.Error("the design specimen was written into a project's application")
	}
}

func TestSpecimenRoutesFollowTheContent(t *testing.T) {
	routes, err := SpecimenRoutes()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/", "/components", "/blog", "/blog/quarto-tips", "/notebook", "/quarto", "/legal/privacy", "/api/widgets", "/api/docyard_demo_py"} {
		if !slices.Contains(routes, want) {
			t.Errorf("no route %s in %v", want, routes)
		}
	}
	if slices.Contains(routes, "/index") {
		t.Error("the home page is /, not /index")
	}
}

// The theme leaves out an API file of another schema version, with a warning
// that is easy to miss, so the specimen's pages for it would vanish when the
// schema changes. This fails first.
func TestSpecimenAPIFilesHaveTheCurrentSchema(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "specimen")
	if err := UnpackSpecimen(dir); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "api", "*.docs.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no API files: %v", err)
	}
	for _, file := range files {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := schema.Decode(b); err != nil {
			t.Errorf("%s: %v; extract the demo fixtures again with `docyard extract all` in demo/ and copy them to templates/specimen/api", filepath.Base(file), err)
		}
	}
}
