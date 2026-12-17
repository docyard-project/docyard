package site

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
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
	if err := UnpackSpecimen(FullSpecimen, dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"docyard.toml", "content/index.md", "content/1.guide/1.elements/components.md", "public/image.svg", "api/widgets.docs.json"} {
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
	routes, err := SpecimenRoutes(FullSpecimen)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/", "/guide", "/guide/elements/components", "/api", "/blog", "/blog/quarto-tips", "/guide/authoring/notebook", "/guide/authoring/quarto", "/legal/privacy", "/api/widgets", "/api/docyard_demo_py"} {
		if !slices.Contains(routes, want) {
			t.Errorf("no route %s in %v", want, routes)
		}
	}
	for _, route := range routes {
		// A numeric prefix only orders a page's file, and is not part of its address.
		if numbered.MatchString(route) {
			t.Errorf("%s: a numeric prefix of a file name is no part of its address", route)
		}
		if route == "/index" || strings.HasSuffix(route, "/index") {
			t.Errorf("%s: the index page of a directory is the directory's address", route)
		}
	}
}

// A realistic site has two or three top-level sections, so the specimen
// groups the demo's flat pages into the guide, the API reference, and the
// blog, whatever the demo adds.
func TestSpecimenHasThreeTopLevelSections(t *testing.T) {
	routes, err := SpecimenRoutes(FullSpecimen)
	if err != nil {
		t.Fatal(err)
	}
	sections := map[string]bool{}
	for _, route := range routes {
		parts := strings.Split(strings.TrimPrefix(route, "/"), "/")
		// The legal pages sit in the footer, not in the navigation.
		if parts[0] != "" && parts[0] != "legal" {
			sections[parts[0]] = true
		}
	}
	var got []string
	for section := range sections {
		got = append(got, section)
	}
	slices.Sort(got)
	if want := []string{"api", "blog", "guide"}; !slices.Equal(got, want) {
		t.Errorf("top-level sections %v, want %v", got, want)
	}
}

// numbered finds a path segment that still holds the prefix ordering its file.
var numbered = regexp.MustCompile(`/\\d+\\.`)

// internalLink finds the address of a Markdown link or a `to:` field.
var internalLink = regexp.MustCompile(`(?:\]\(|\bto:\s*"?)(/[^)"\s#?]*)`)

// Moving the demo's pages leaves links to their old places behind; this
// fails on any link in either specimen that leads nowhere.
func TestSpecimenLinksLeadToPages(t *testing.T) {
	for _, kind := range []SpecimenKind{FullSpecimen, SampleSpecimen} {
		t.Run(string(kind), func(t *testing.T) { linksLeadToPages(t, kind) })
	}
}

func linksLeadToPages(t *testing.T, kind SpecimenKind) {
	dir := filepath.Join(t.TempDir(), "specimen")
	if err := UnpackSpecimen(kind, dir); err != nil {
		t.Fatal(err)
	}
	routes, err := SpecimenRoutes(kind)
	if err != nil {
		t.Fatal(err)
	}
	// The demo's Markdoc page needs the demo's own application.
	omitted := []string{"/markdoc"}
	err = filepath.WalkDir(filepath.Join(dir, "content"), func(file string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		for _, m := range internalLink.FindAllStringSubmatch(string(body), -1) {
			target := strings.TrimSuffix(m[1], "/")
			if target == "" {
				target = "/"
			}
			if slices.Contains(routes, target) || slices.Contains(omitted, target) || exists(filepath.Join(dir, "public", filepath.FromSlash(target))) {
				continue
			}
			rel, _ := filepath.Rel(dir, file)
			t.Errorf("%s links to %s, which is no page of the specimen", rel, m[1])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The theme leaves out an API file of another schema version, with a warning
// that is easy to miss, so the specimen's pages for it would vanish when the
// schema changes. This fails first.
func TestSpecimenAPIFilesHaveTheCurrentSchema(t *testing.T) {
	for _, kind := range []SpecimenKind{FullSpecimen, SampleSpecimen} {
		t.Run(string(kind), func(t *testing.T) { apiFilesHaveTheCurrentSchema(t, kind) })
	}
}

func apiFilesHaveTheCurrentSchema(t *testing.T, kind SpecimenKind) {
	dir := filepath.Join(t.TempDir(), "specimen")
	if err := UnpackSpecimen(kind, dir); err != nil {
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
			t.Errorf("%s: %v; %s", filepath.Base(file), err, regenerate[kind])
		}
	}
}

// regenerate says how to extract a specimen's API files again.
var regenerate = map[SpecimenKind]string{
	FullSpecimen:   "extract the demo fixtures again with `docyard extract all` in demo/ and copy them to templates/specimen/api",
	SampleSpecimen: "extract the sample's API again with `docyard extract python --src source/sample_queue --out api --docstring-style google` in templates/sample",
}

func TestUnpackSampleWritesAProject(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sample")
	if err := UnpackSpecimen(SampleSpecimen, dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"docyard.toml", "content/index.md", "content/1.guide/2.elements.md", "public/image.svg", "public/references.bib", "api/sample_queue.docs.json"} {
		if !exists(filepath.Join(dir, name)) {
			t.Errorf("missing %s", name)
		}
	}
	// The sample is a project of its own, not a part of the full specimen.
	if exists(filepath.Join(dir, "content", "1.guide", "1.elements", "components.md")) {
		t.Error("the sample holds a page of the full specimen")
	}
	// The source the API file is extracted from is no part of the project.
	if exists(filepath.Join(dir, "source")) {
		t.Error("the sample's API source was unpacked")
	}
}

// The sample is the one page a theme is judged by, with just enough of a site
// around it for the navigation and the API layout to show.
func TestSampleRoutes(t *testing.T) {
	routes, err := SpecimenRoutes(SampleSpecimen)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/", "/api", "/api/sample_queue", "/guide", "/guide/configuration", "/guide/elements"}
	if !slices.Equal(routes, want) {
		t.Errorf("sample routes %v, want %v", routes, want)
	}
}

func TestMaterializeLeavesTheSampleOut(t *testing.T) {
	p := project(t, "", "docs/index.md", "# Hi")
	ws, err := Materialize(p, "")
	if err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(ws, "sample")) {
		t.Error("the sample specimen was written into a project's application")
	}
}

// Both specimens are samples, not sites of their own, wherever they are
// served.
func TestSpecimensAreUnlisted(t *testing.T) {
	for _, kind := range []SpecimenKind{FullSpecimen, SampleSpecimen} {
		dir := filepath.Join(t.TempDir(), string(kind))
		if err := UnpackSpecimen(kind, dir); err != nil {
			t.Fatal(err)
		}
		c, err := config.Load(filepath.Join(dir, "docyard.toml"))
		if err != nil {
			t.Fatal(err)
		}
		if !c.Site.Unlisted {
			t.Errorf("%s: site.unlisted is not set", kind)
		}
	}
}
