package pypi

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
)

func hasUV() bool {
	_, err := exec.LookPath("uv")
	return err == nil
}

// hexDigest builds a syntactically valid 64-character hex SHA-256 out of a
// short marker, so prebuilt fixtures stay readable while satisfying the
// format hostPrebuilt requires.
func hexDigest(marker string) string {
	return marker + strings.Repeat("0", 64-len(marker))
}

func TestNormalizeName(t *testing.T) {
	cases := map[string]string{
		"Foo.Bar_baz":     "foo-bar-baz",
		"my-lib":          "my-lib",
		"My_Cool.Package": "my-cool-package",
		"a__b--c..d":      "a-b-c-d",
		"UPPER":           "upper",
	}
	for in, want := range cases {
		if got := NormalizeName(in); got != want {
			t.Errorf("NormalizeName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWriteIndex(t *testing.T) {
	dir := t.TempDir()
	projects := []Project{
		{
			Name:       "My.Lib",
			Normalized: NormalizeName("My.Lib"),
			Artifacts: []Artifact{
				{Filename: "my_lib-1.0.0-py3-none-any.whl", SHA256: "abc123"},
				{Filename: "my_lib-1.0.0.tar.gz", SHA256: "def456"},
			},
		},
		{
			Name:       "other",
			Normalized: NormalizeName("other"),
			Artifacts:  []Artifact{{Filename: "other-2.0.tar.gz", SHA256: "beef"}},
		},
	}

	if err := WriteIndex(dir, projects); err != nil {
		t.Fatalf("WriteIndex: %v", err)
	}

	// Root index lists each project with a trailing-slash relative link.
	root := readFile(t, filepath.Join(dir, "index.html"))
	for _, href := range []string{`href="my-lib/"`, `href="other/"`} {
		if !strings.Contains(root, href) {
			t.Errorf("root index missing %s\n%s", href, root)
		}
	}

	// Per-project index exists at the normalized dir and links files with hashes.
	proj := readFile(t, filepath.Join(dir, "my-lib", "index.html"))
	wantLinks := []string{
		`href="my_lib-1.0.0-py3-none-any.whl#sha256=abc123"`,
		`href="my_lib-1.0.0.tar.gz#sha256=def456"`,
	}
	for _, l := range wantLinks {
		if !strings.Contains(proj, l) {
			t.Errorf("project index missing %s\n%s", l, proj)
		}
	}

	// The second project's index must exist too.
	if _, err := os.Stat(filepath.Join(dir, "other", "index.html")); err != nil {
		t.Errorf("expected other/index.html: %v", err)
	}
}

func TestBuildProjectAndHash(t *testing.T) {
	if !hasUV() {
		t.Skip("uv not on PATH; skipping build integration test")
	}

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "pyproject.toml"), `[project]
name = "docyard-fixture"
version = "0.1.0"

[build-system]
requires = ["hatchling"]
build-backend = "hatchling.build"
`)
	writeFile(t, filepath.Join(root, "docyard_fixture", "__init__.py"), "VALUE = 1\n")

	outDir := t.TempDir()
	arts, err := BuildProject("docyard-fixture", root, outDir)
	if err != nil {
		t.Fatalf("BuildProject: %v", err)
	}
	if len(arts) < 2 {
		t.Fatalf("expected sdist + wheel, got %d: %+v", len(arts), arts)
	}
	// Files landed under the normalized dir.
	for _, a := range arts {
		p := filepath.Join(outDir, "docyard-fixture", a.Filename)
		if _, err := os.Stat(p); err != nil {
			t.Errorf("artifact not copied to %s: %v", p, err)
		}
		if len(a.SHA256) != 64 {
			t.Errorf("expected 64-hex-char sha256, got %q", a.SHA256)
		}
	}
}

func TestMergeArtifacts(t *testing.T) {
	a := []Artifact{{Filename: "x.whl", SHA256: "1"}}
	b := []Artifact{{Filename: "x.whl", SHA256: "1"}, {Filename: "y.tar.gz", SHA256: "2"}}
	got := mergeArtifacts(a, b)
	if len(got) != 2 {
		t.Fatalf("expected 2 merged artifacts (x.whl deduped), got %d: %+v", len(got), got)
	}
	names := map[string]bool{}
	for _, art := range got {
		names[art.Filename] = true
	}
	if !names["x.whl"] || !names["y.tar.gz"] {
		t.Errorf("merged set missing expected files: %+v", got)
	}
}

// Two configured names that normalize to the same PEP 503 name must collapse to
// a single project with merged artifacts (not overwrite each other's index).
func TestBuildAllMergesNormalizedCollisions(t *testing.T) {
	if !hasUV() {
		t.Skip("uv not on PATH; skipping build integration test")
	}
	// Distinct versions so the two builds produce different filenames and
	// exercise the merge (rather than a same-filename hash-conflict error).
	mk := func(name, version string) string {
		root := filepath.Join(t.TempDir(), "proj")
		writeFile(t, filepath.Join(root, "pyproject.toml"),
			"[project]\nname = \""+name+"\"\nversion = \""+version+"\"\n\n[build-system]\nrequires = [\"hatchling\"]\nbuild-backend = \"hatchling.build\"\n")
		// hatchling auto-detects the module from the project name (foo-bar → foo_bar).
		module := strings.ReplaceAll(NormalizeName(name), "-", "_")
		writeFile(t, filepath.Join(root, module, "__init__.py"), "V = 1\n")
		return root
	}
	// "foo-bar" and "foo_bar" both normalize to "foo-bar".
	packages := []config.Package{
		{Name: "foo-bar", Src: mk("foo-bar", "0.1.0")},
		{Name: "foo_bar", Src: mk("foo_bar", "0.2.0")},
	}
	projects, err := BuildAll(packages, "", t.TempDir())
	if err != nil {
		t.Fatalf("BuildAll: %v", err)
	}
	if len(projects) != 1 {
		t.Fatalf("expected 1 merged project, got %d: %+v", len(projects), projects)
	}
	if projects[0].Normalized != "foo-bar" {
		t.Errorf("expected normalized name foo-bar, got %q", projects[0].Normalized)
	}
	// Merged: sdist + wheel from each of the two versions.
	if len(projects[0].Artifacts) != 4 {
		t.Errorf("expected 4 merged artifacts (2 versions × sdist+wheel), got %d: %+v",
			len(projects[0].Artifacts), projects[0].Artifacts)
	}
}

func TestBuildAllHostsPrebuiltArtifacts(t *testing.T) {
	packages := []config.Package{
		{
			Name: "mylib",
			Prebuilt: []config.PrebuiltArtifact{
				{Filename: "mylib-1.0.0-py3-none-any.whl", URL: "https://example.com/mylib.whl", SHA256: hexDigest("abc")},
			},
		},
	}
	projects, err := BuildAll(packages, "", t.TempDir())
	if err != nil {
		t.Fatalf("BuildAll: %v", err)
	}
	if len(projects) != 1 {
		t.Fatalf("expected 1 project, got %d: %+v", len(projects), projects)
	}
	if got := projects[0].Artifacts[0].URL; got != "https://example.com/mylib.whl" {
		t.Errorf("expected the prebuilt artifact's URL to survive, got %q", got)
	}
}

func TestBuildAllRejectsSrcAndPrebuiltTogether(t *testing.T) {
	packages := []config.Package{
		{
			Name: "mylib",
			Src:  ".",
			Prebuilt: []config.PrebuiltArtifact{
				{Filename: "mylib-1.0.0-py3-none-any.whl", URL: "https://example.com/mylib.whl", SHA256: hexDigest("abc")},
			},
		},
	}
	if _, err := BuildAll(packages, "", t.TempDir()); err == nil {
		t.Error("expected an error when both src and prebuilt are set")
	}
}

func TestBuildAllRejectsNeitherSrcNorPrebuilt(t *testing.T) {
	packages := []config.Package{{Name: "mylib"}}
	if _, err := BuildAll(packages, "", t.TempDir()); err == nil {
		t.Error("expected an error when neither src nor prebuilt is set")
	}
}

func TestBuildAllRejectsAnIncompletePrebuiltArtifact(t *testing.T) {
	packages := []config.Package{
		{
			Name:     "mylib",
			Prebuilt: []config.PrebuiltArtifact{{Filename: "mylib.whl", URL: "https://example.com/mylib.whl"}}, // no sha256
		},
	}
	if _, err := BuildAll(packages, "", t.TempDir()); err == nil {
		t.Error("expected an error for a prebuilt artifact missing sha256")
	}
}

// Same project name, different IndexPath: pip cannot distinguish accelerator
// variants within one index, so each variant must get its own index tree
// rather than being merged into a single project.
func TestBuildAllKeepsIndexPathVariantsSeparate(t *testing.T) {
	packages := []config.Package{
		{
			Name:      "mylib",
			IndexPath: "cu128",
			Prebuilt: []config.PrebuiltArtifact{
				{Filename: "mylib-1.0+cu128.whl", URL: "https://example.com/cu128.whl", SHA256: hexDigest("aaa")},
			},
		},
		{
			Name:      "mylib",
			IndexPath: "cu126",
			Prebuilt: []config.PrebuiltArtifact{
				{Filename: "mylib-1.0+cu126.whl", URL: "https://example.com/cu126.whl", SHA256: hexDigest("bbb")},
			},
		},
	}
	projects, err := BuildAll(packages, "", t.TempDir())
	if err != nil {
		t.Fatalf("BuildAll: %v", err)
	}
	if len(projects) != 2 {
		t.Fatalf("expected 2 separate variant projects, got %d: %+v", len(projects), projects)
	}
}

func TestWriteIndexGroupsByIndexPath(t *testing.T) {
	dir := t.TempDir()
	projects := []Project{
		{
			Name: "mylib", Normalized: "mylib", IndexPath: "cu128",
			Artifacts: []Artifact{{Filename: "mylib+cu128.whl", URL: "https://example.com/a.whl", SHA256: "aaa"}},
		},
		{
			Name: "mylib", Normalized: "mylib", IndexPath: "cu126",
			Artifacts: []Artifact{{Filename: "mylib+cu126.whl", URL: "https://example.com/b.whl", SHA256: "bbb"}},
		},
		{
			Name: "otherlib", Normalized: "otherlib",
			Artifacts: []Artifact{{Filename: "otherlib-1.0.tar.gz", SHA256: "ccc"}},
		},
	}
	if err := WriteIndex(dir, projects); err != nil {
		t.Fatalf("WriteIndex: %v", err)
	}

	// Each variant gets its own root and project index, at outDir/<indexPath>/.
	cu128 := readFile(t, filepath.Join(dir, "cu128", "mylib", "index.html"))
	if !strings.Contains(cu128, `href="https://example.com/a.whl#sha256=aaa"`) {
		t.Errorf("cu128 index missing external href\n%s", cu128)
	}
	cu126 := readFile(t, filepath.Join(dir, "cu126", "mylib", "index.html"))
	if !strings.Contains(cu126, `href="https://example.com/b.whl#sha256=bbb"`) {
		t.Errorf("cu126 index missing external href\n%s", cu126)
	}
	// A cu128 install must not see the cu126 root index or vice versa.
	cu128Root := readFile(t, filepath.Join(dir, "cu128", "index.html"))
	if strings.Contains(cu128Root, "cu126") {
		t.Errorf("cu128 root index must not reference cu126:\n%s", cu128Root)
	}

	// A package with no IndexPath still writes to outDir directly, unchanged
	// from the single-index layout.
	root := readFile(t, filepath.Join(dir, "index.html"))
	if !strings.Contains(root, `href="otherlib/"`) {
		t.Errorf("root index missing otherlib\n%s", root)
	}
	if _, err := os.Stat(filepath.Join(dir, "cu128", "index.html")); err != nil {
		t.Errorf("expected cu128/index.html: %v", err)
	}
}

func TestEnsureNoHashConflict(t *testing.T) {
	proj := &Project{Name: "a", Artifacts: []Artifact{{Filename: "x.whl", SHA256: "111"}}}
	// Same filename, same hash → fine (identical rebuild).
	if err := ensureNoHashConflict(proj, "b", []Artifact{{Filename: "x.whl", SHA256: "111"}}); err != nil {
		t.Errorf("identical file should not conflict: %v", err)
	}
	// Same filename, different hash → error.
	if err := ensureNoHashConflict(proj, "b", []Artifact{{Filename: "x.whl", SHA256: "222"}}); err == nil {
		t.Error("expected conflict error for same filename with different hash")
	}
}

// Every package declaring an indexPath used to leave outDir/index.html
// unwritten, so the index root the docs point pip at was a 404 — the exact
// two-variant layout the feature is for.
func TestWriteIndexAlwaysWritesTheRootIndex(t *testing.T) {
	dir := t.TempDir()
	projects := []Project{
		{
			Name: "mylib", Normalized: "mylib", IndexPath: "cu128",
			Artifacts: []Artifact{{Filename: "mylib+cu128.whl", URL: "https://example.com/a.whl", SHA256: hexDigest("aaa")}},
		},
		{
			Name: "mylib", Normalized: "mylib", IndexPath: "cu126",
			Artifacts: []Artifact{{Filename: "mylib+cu126.whl", URL: "https://example.com/b.whl", SHA256: hexDigest("bbb")}},
		},
	}
	if err := WriteIndex(dir, projects); err != nil {
		t.Fatalf("WriteIndex: %v", err)
	}

	root := readFile(t, filepath.Join(dir, "index.html"))
	// It names the subtrees a consumer has to pick between...
	for _, want := range []string{"cu126/", "cu128/"} {
		if !strings.Contains(root, want) {
			t.Errorf("root index does not mention %s\n%s", want, root)
		}
	}
	// ...but does not link them: a PEP 503 root page has one anchor per
	// project, and an anchor here would read as a project named "cu128".
	if strings.Contains(root, `href="cu128/"`) {
		t.Errorf("variant subtrees must not be anchors on the root page\n%s", root)
	}
}

// An indexPath equal to another project's normalized name maps onto that
// project's directory, and one of the two index.html files silently wins.
func TestWriteIndexRejectsIndexPathShadowingAProject(t *testing.T) {
	projects := []Project{
		{Name: "cu128", Normalized: "cu128", Artifacts: []Artifact{{Filename: "cu128-1.0.whl", SHA256: hexDigest("aaa")}}},
		{Name: "mylib", Normalized: "mylib", IndexPath: "cu128", Artifacts: []Artifact{{Filename: "mylib.whl", SHA256: hexDigest("bbb")}}},
	}
	if err := WriteIndex(t.TempDir(), projects); err == nil {
		t.Error("expected an error when an indexPath shadows a project directory")
	}
}

func TestBuildAllRejectsIndexPathShadowingAProject(t *testing.T) {
	packages := []config.Package{
		{
			Name: "cu128",
			Prebuilt: []config.PrebuiltArtifact{
				{Filename: "cu128-1.0.whl", URL: "https://example.com/cu128-1.0.whl", SHA256: hexDigest("aaa")},
			},
		},
		{
			Name: "mylib", IndexPath: "cu128",
			Prebuilt: []config.PrebuiltArtifact{
				{Filename: "mylib.whl", URL: "https://example.com/mylib.whl", SHA256: hexDigest("bbb")},
			},
		},
	}
	if _, err := BuildAll(packages, "", t.TempDir()); err == nil {
		t.Error("expected an error when an indexPath shadows a project directory")
	}
}

// indexPath is joined onto the output directory by both BuildProject and
// WriteIndex, so a traversing value writes outside the generated site.
func TestIndexPathMustStayInsideTheIndexRoot(t *testing.T) {
	for _, bad := range []string{"../../etc", "cu128/../../etc", "/etc", "~/evil"} {
		if err := validateIndexPath(bad); err == nil {
			t.Errorf("validateIndexPath(%q) = nil, want an error", bad)
		}
	}
	for _, ok := range []string{"", "cu128", "nightly/cu128"} {
		if err := validateIndexPath(ok); err != nil {
			t.Errorf("validateIndexPath(%q) = %v, want nil", ok, err)
		}
	}

	packages := []config.Package{
		{
			Name: "mylib", IndexPath: "../../etc",
			Prebuilt: []config.PrebuiltArtifact{
				{Filename: "mylib.whl", URL: "https://example.com/mylib.whl", SHA256: hexDigest("aaa")},
			},
		},
	}
	out := t.TempDir()
	if _, err := BuildAll(packages, "", out); err == nil {
		t.Error("BuildAll accepted an escaping indexPath")
	}
	if err := WriteIndex(out, []Project{{Name: "mylib", Normalized: "mylib", IndexPath: "../../etc"}}); err == nil {
		t.Error("WriteIndex accepted an escaping indexPath")
	}
}

// A hash in the wrong encoding is a build-time mistake; leaving it to pip
// turns it into an opaque "hashes do not match" for the consumer instead.
func TestNormalizeSHA256(t *testing.T) {
	valid := hexDigest("abc")
	if got, err := normalizeSHA256(valid); err != nil || got != valid {
		t.Errorf("normalizeSHA256(%q) = %q, %v; want it unchanged", valid, got, err)
	}
	// Uppercase hex is the same digest in a form pip's own comparison would
	// reject, so it is accepted and lowered rather than refused.
	upper := strings.ToUpper(valid)
	if got, err := normalizeSHA256(upper); err != nil || got != valid {
		t.Errorf("normalizeSHA256(%q) = %q, %v; want %q", upper, got, err, valid)
	}
	for _, bad := range []string{
		"abc",
		"sha256-47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU=", // Nix SRI
		hexDigest("abc") + "0",
		strings.Repeat("z", 64),
	} {
		if _, err := normalizeSHA256(bad); err == nil {
			t.Errorf("normalizeSHA256(%q) = nil error, want a rejection", bad)
		}
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
