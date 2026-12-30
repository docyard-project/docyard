package rust

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// requireRustdocJSON skips a test that needs cargo to emit rustdoc JSON, which
// takes a nightly toolchain or a stable one with RUSTC_BOOTSTRAP=1.
func requireRustdocJSON(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("cargo"); err != nil {
		t.Skip("cargo not found in PATH")
	}
	out, err := exec.Command("rustc", "--version").Output()
	if err != nil {
		t.Skip("rustc not found in PATH")
	}
	if !strings.Contains(string(out), "nightly") && os.Getenv("RUSTC_BOOTSTRAP") != "1" {
		t.Skip("rustdoc JSON needs a nightly toolchain or RUSTC_BOOTSTRAP=1")
	}
}

func fixtureOptions(t *testing.T) Options {
	return Options{
		Name:     "docyard-rust-fixture",
		Crate:    filepath.Join("testdata", "fixture"),
		Root:     filepath.Join("testdata"),
		CacheDir: t.TempDir(),
		TmpDir:   t.TempDir(),
	}
}

// End-to-end extraction against real rustdoc JSON: the checked-in snippets
// cannot catch rustdoc changing its unstable output under the decoder.
func TestExtract(t *testing.T) {
	requireRustdocJSON(t)
	opts := fixtureOptions(t)

	start := time.Now()
	f, err := Extract(opts)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	cold := time.Since(start)

	if f.Version != "0.4.2" {
		t.Errorf("version: got %q, want %q (crate_version must be decoded)", f.Version, "0.4.2")
	}
	if f.Root != "docyard_rust_fixture" || f.Name != "docyard-rust-fixture" {
		t.Errorf("root %q, name %q", f.Root, f.Name)
	}
	if f.Generator.Tool != "rustdoc-json" || !slices.Contains([]string{"61", "62"}, f.Generator.ToolVersion) {
		t.Errorf("generator: %+v", f.Generator)
	}
	if err := schema.ValidateFile(*f); err != nil {
		t.Errorf("output does not conform to the schema:\n%v", err)
	}
	byID := map[string]*schema.Item{}
	for i := range f.Items {
		byID[f.Items[i].ID] = &f.Items[i]
	}
	for _, want := range []string{"docyard_rust_fixture.add", "docyard_rust_fixture.geometry.Point"} {
		if byID[want] == nil {
			t.Errorf("missing item %q", want)
		}
	}
	if byID["docyard_rust_fixture.private_helper"] != nil {
		t.Error("private_helper leaked into the public API surface")
	}
	if byID["docyard_rust_fixture.extra"] != nil {
		t.Error("the extra module is present without its feature")
	}
	// Source paths are relative to the project root (testdata here).
	if s := byID["docyard_rust_fixture.add"].Source; s == nil || s.File != "fixture/src/lib.rs" {
		t.Errorf("add source: %+v", s)
	}
	// The source is read for what rustdoc omits.
	if v := byID["docyard_rust_fixture.DOUBLE_MAX"].Value; v != "MAX * 2" {
		t.Errorf("DOUBLE_MAX value %q", v)
	}

	// The second run reuses the persistent target directory.
	start = time.Now()
	again, err := Extract(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("cold run %v, warm run %v", cold, time.Since(start))
	a, _ := schema.Marshal(*f)
	b, _ := schema.Marshal(*again)
	if string(a) != string(b) {
		t.Error("two runs produced different output")
	}
	if _, err := os.Stat(TargetDir(opts.CacheDir, opts.Crate, opts.Name)); err != nil {
		t.Errorf("the persistent target directory was not created: %v", err)
	}
}

func TestExtractFeatures(t *testing.T) {
	requireRustdocJSON(t)
	opts := fixtureOptions(t)
	opts.Features = []string{"extra"}
	f, err := Extract(opts)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if err := schema.ValidateFile(*f); err != nil {
		t.Errorf("output does not conform to the schema:\n%v", err)
	}
	var extra *schema.Item
	for i := range f.Items {
		if f.Items[i].ID == "docyard_rust_fixture.extra" {
			extra = &f.Items[i]
		}
	}
	if extra == nil || len(extra.Features) != 1 || extra.Features[0] != "extra" {
		t.Errorf("extra module: %+v", extra)
	}

	opts.Features, opts.AllFeatures = nil, true
	if f, err = Extract(opts); err != nil {
		t.Fatalf("Extract with all features: %v", err)
	}
	found := false
	for _, it := range f.Items {
		found = found || it.ID == "docyard_rust_fixture.extra.bonus"
	}
	if !found {
		t.Error("all_features did not enable the extra feature")
	}
}

func TestExtractFeatureOptionsAreExclusive(t *testing.T) {
	opts := fixtureOptions(t)
	opts.Features, opts.AllFeatures = []string{"extra"}, true
	if _, err := Extract(opts); err == nil || !strings.Contains(err.Error(), "exclusive") {
		t.Errorf("got %v", err)
	}
}

// Without nightly or RUSTC_BOOTSTRAP the script stops with a message that names
// both ways out.
func TestScriptNeedsNightlyOrBootstrap(t *testing.T) {
	if _, err := exec.LookPath("cargo"); err != nil {
		t.Skip("cargo not found in PATH")
	}
	out, err := exec.Command("rustc", "--version").Output()
	if err != nil || strings.Contains(string(out), "nightly") {
		t.Skip("needs a stable rustc")
	}
	script := filepath.Join(t.TempDir(), "extract-rust.sh")
	if err := os.WriteFile(script, extractScript, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, "--crate-dir", filepath.Join("testdata", "fixture"), "--package", "docyard-rust-fixture",
		"--lib-name", "docyard_rust_fixture", "--target-dir", t.TempDir(), "--out", filepath.Join(t.TempDir(), "out.json"))
	cmd.Env = append(os.Environ(), "RUSTC_BOOTSTRAP=")
	msg, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("the script ran on a stable toolchain without RUSTC_BOOTSTRAP")
	}
	for _, want := range []string{"nightly", "RUSTC_BOOTSTRAP=1"} {
		if !strings.Contains(string(msg), want) {
			t.Errorf("message lacks %q:\n%s", want, msg)
		}
	}
}

func TestReadManifest(t *testing.T) {
	m, err := ReadManifest(filepath.Join("testdata", "fixture"), "ignored")
	if err != nil || m.Package != "docyard-rust-fixture" || m.Lib != "docyard_rust_fixture" {
		t.Errorf("fixture manifest: %+v, %v", m, err)
	}
	write := func(body string) string {
		dir := filepath.Join(t.TempDir(), "unrelated-dir-name")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	// The package comes from the manifest, not from the directory or the API name.
	if m, err := ReadManifest(write("[package]\nname = \"a-b\"\n[lib]\nname = \"renamed\"\n"), "api"); err != nil || m.Package != "a-b" || m.Lib != "renamed" {
		t.Errorf("[lib] name: %+v, %v", m, err)
	}
	if m, err := ReadManifest(write("[workspace]\nmembers = [\"x\"]\n"), "member-crate"); err != nil || m.Package != "member-crate" || m.Lib != "member_crate" {
		t.Errorf("workspace root: %+v, %v", m, err)
	}
	if _, err := ReadManifest(write("[dependencies]\n"), "x"); err == nil || !strings.Contains(err.Error(), "no [package]") {
		t.Errorf("manifest without a package: %v", err)
	}
	if _, err := ReadManifest(t.TempDir(), "x"); err == nil {
		t.Error("a directory without Cargo.toml was accepted")
	}
}

// The package documented is the one the manifest declares, whatever the API is
// called and whatever the directory is called.
func TestExtractUsesManifestPackage(t *testing.T) {
	requireRustdocJSON(t)
	opts := fixtureOptions(t)
	opts.Name = "api-name-is-not-the-package"
	f, err := Extract(opts)
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "api-name-is-not-the-package" || f.Root != "docyard_rust_fixture" {
		t.Errorf("name %q, root %q", f.Name, f.Root)
	}
}

// What the script says about a missing toolchain reaches the caller in the
// error, not only the terminal.
func TestExtractErrorCarriesScriptMessage(t *testing.T) {
	if _, err := exec.LookPath("cargo"); err != nil {
		t.Skip("cargo not found in PATH")
	}
	out, err := exec.Command("rustc", "--version").Output()
	if err != nil || strings.Contains(string(out), "nightly") {
		t.Skip("needs a stable rustc")
	}
	t.Setenv("RUSTC_BOOTSTRAP", "")
	_, err = Extract(fixtureOptions(t))
	if err == nil {
		t.Fatal("Extract ran on a stable toolchain without RUSTC_BOOTSTRAP")
	}
	for _, want := range []string{"needs a nightly Rust toolchain", "RUSTC_BOOTSTRAP=1"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q: %v", want, err)
		}
	}
}

func TestTailBuffer(t *testing.T) {
	var tb tailBuffer
	tb.Write([]byte(strings.Repeat("x", 3*tailLimit)))
	tb.Write([]byte("\nlast line\n"))
	got := tb.String()
	if len(got) > tailLimit || !strings.HasSuffix(got, "last line") {
		t.Errorf("tail of %d bytes ends %q", len(got), got[max(0, len(got)-20):])
	}
}

func TestTargetDir(t *testing.T) {
	a, b := TargetDir("/cache", "/work/one", "x"), TargetDir("/cache", "/work/two", "x")
	if a == b || !strings.HasPrefix(a, filepath.Join("/cache", "rust")) {
		t.Errorf("target dirs %q and %q", a, b)
	}
	if again := TargetDir("/cache", "/work/one", "x"); again != a {
		t.Errorf("the target dir is not stable: %q vs %q", a, again)
	}
}
