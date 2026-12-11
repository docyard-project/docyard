package run

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

const petsSpec = `openapi: "3.0.0"
info: { title: Pets, version: "1.0.0" }
paths:
  /pets:
    get: { summary: List pets, responses: { "200": { description: ok } } }
`

func write(t *testing.T, root, name, body string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func petsAPI(name string) config.API {
	return config.API{Language: "openapi", Name: name, Src: name + ".yaml"}
}

func TestOneFailingAPIDoesNotStopTheOthers(t *testing.T) {
	root := t.TempDir()
	write(t, root, "good.yaml", petsSpec)
	apis := []config.API{
		{Language: "openapi", Name: "missing", Src: "missing.yaml"},
		petsAPI("good"),
	}
	report := ExtractAPIs(apis, root, Options{})

	if got := len(report.Files()); got != 1 {
		t.Fatalf("files: got %d, want the one API that works", got)
	}
	if report.Files()[0].Name != "good" {
		t.Errorf("file name: got %q", report.Files()[0].Name)
	}
	err := report.Err()
	if err == nil {
		t.Fatal("Err: expected the failure of the missing spec")
	}
	if !strings.Contains(err.Error(), `api "missing" (openapi)`) {
		t.Errorf("failure does not name the API and language: %v", err)
	}

	var summary bytes.Buffer
	report.WriteSummary(&summary)
	for _, want := range []string{"2 APIs", "1 failed", "missing: FAILED"} {
		if !strings.Contains(summary.String(), want) {
			t.Errorf("summary lacks %q:\n%s", want, summary.String())
		}
	}
}

func TestExtractAllAttemptsEveryAPIAndStillFails(t *testing.T) {
	root := t.TempDir()
	write(t, root, "good.yaml", petsSpec)
	cfg := write(t, root, "docyard.toml", `
[site]
title = "t"
content = "content"

[[api]]
language = "openapi"
name = "missing"
src = "missing.yaml"

[[api]]
language = "openapi"
name = "good"
src = "good.yaml"
`)
	files, err := ExtractAll(cfg)
	if err == nil || !strings.Contains(err.Error(), `api "missing"`) {
		t.Fatalf("ExtractAll error: got %v, want one naming the missing API", err)
	}
	if len(files) != 1 || files[0].Name != "good" {
		t.Errorf("ExtractAll files: got %d, want the good API's file", len(files))
	}
}

// A source link template that needs a revision, outside a git repository,
// leaves a warning in the file; it is a failure only in strict mode.
func TestStrictTurnsWarningsIntoFailures(t *testing.T) {
	root := t.TempDir()
	write(t, root, "pets.yaml", petsSpec)
	api := petsAPI("pets")
	api.SourceURL = "https://example.com/blob/{rev}/{path}#L{line}"

	lenient := ExtractAPIs([]config.API{api}, root, Options{})
	if err := lenient.Err(); err != nil {
		t.Fatalf("a warning must not fail without strict: %v", err)
	}
	res := lenient.Results[0]
	if res.Count(schema.LevelWarning) != 1 {
		t.Fatalf("expected one warning in the file's diagnostics, got %+v", res.File.Diagnostics)
	}
	var summary bytes.Buffer
	lenient.WriteSummary(&summary)
	if !strings.Contains(summary.String(), "pets: warning: source links need a revision") {
		t.Errorf("summary does not list the warning:\n%s", summary.String())
	}

	strict := ExtractAPIs([]config.API{api}, root, Options{Strict: true})
	err := strict.Err()
	if err == nil || !strings.Contains(err.Error(), `api "pets" (openapi)`) || !strings.Contains(err.Error(), "strict mode") {
		t.Fatalf("strict Err: got %v", err)
	}
	if !strings.Contains(err.Error(), "source links need a revision") {
		t.Errorf("the strict failure does not carry the warning it failed on: %v", err)
	}
	if len(strict.Files()) != 1 {
		t.Error("the file of an API that failed on its diagnostics is kept, with the diagnostics that explain it")
	}
}

func TestErrorDiagnosticsFailTheAPIWithoutStrict(t *testing.T) {
	f := schema.NewFile(schema.LangPython, "lib")
	f.Diagnostics = []schema.Diagnostic{
		{Level: schema.LevelInfo, Message: "just so you know"},
		{Level: schema.LevelWarning, Message: "a warning"},
		{Level: schema.LevelError, Message: "cannot parse module", File: "src/lib/broken.py", Line: 3},
	}
	res := Result{Name: "lib", Language: "python", File: &f}

	cause := diagnosticFailure(res, false)
	for _, want := range []string{"1 error reported", "error (src/lib/broken.py:3): cannot parse module"} {
		if !strings.Contains(cause, want) {
			t.Errorf("without strict: %q lacks %q", cause, want)
		}
	}
	if strings.Contains(cause, "a warning") {
		t.Errorf("a warning must not fail an API without strict: %q", cause)
	}
	strict := diagnosticFailure(res, true)
	if !strings.Contains(strict, "1 error and 1 warning (strict mode)") || !strings.Contains(strict, "warning: a warning") {
		t.Errorf("with strict: %q", strict)
	}

	f.Diagnostics = f.Diagnostics[:2]
	if got := diagnosticFailure(res, false); got != "" {
		t.Errorf("warnings and notes alone must not fail: %q", got)
	}
	if got := diagnosticFailure(Result{File: &schema.File{}}, true); got != "" {
		t.Errorf("a clean file failed: %q", got)
	}
}

func TestLongDiagnosticListsAreAbbreviatedInTheError(t *testing.T) {
	f := schema.NewFile(schema.LangPython, "lib")
	for i := 0; i < 5; i++ {
		f.Diagnostics = append(f.Diagnostics, schema.Diagnostic{Level: schema.LevelError, Message: "bad"})
	}
	cause := diagnosticFailure(Result{File: &f}, false)
	if !strings.Contains(cause, "5 errors reported") || !strings.Contains(cause, "and 2 more") {
		t.Errorf("got %q", cause)
	}
}

// A module that does not parse is reported by the Python extractor as an error
// diagnostic and the rest is extracted; the API must fail instead of passing
// with the module missing, and the failure must not be cached.
func TestPythonSyntaxErrorFailsTheAPI(t *testing.T) {
	requireToolchain(t, config.API{Language: config.LangPython})
	root := t.TempDir()
	write(t, root, "src/lib/__init__.py", "\"\"\"A library.\"\"\"\n\ndef ok() -> int:\n    \"\"\"Fine.\"\"\"\n    return 1\n")
	write(t, root, "src/lib/broken.py", "def broken(:\n    pass\n")
	api := config.API{Language: config.LangPython, Name: "lib", Src: "src/lib"}

	for i := 0; i < 2; i++ {
		report := ExtractAPIs([]config.API{api}, root, Options{CacheDir: CacheDir(root)})
		res := report.Results[0]
		if !res.Failed() {
			t.Fatalf("run %d: a module with a syntax error did not fail the API; diagnostics: %+v", i, res.File.Diagnostics)
		}
		if res.Cached {
			t.Fatalf("run %d: a file with errors was served from the cache", i)
		}
		if err := report.Err(); !strings.Contains(err.Error(), `api "lib" (python)`) || !strings.Contains(err.Error(), "broken.py") {
			t.Errorf("run %d: the error does not name the API and the module: %v", i, err)
		}
		if len(report.Files()) != 1 {
			t.Errorf("run %d: the partial file should still be written", i)
		}
	}
}

func TestSameNameIsRefusedAtExtraction(t *testing.T) {
	root := t.TempDir()
	write(t, root, "pets.yaml", petsSpec)
	write(t, root, "other/pets.yaml", petsSpec)
	report := ExtractAPIs([]config.API{
		{Language: "openapi", Src: "pets.yaml"},
		{Language: "openapi", Src: "other/pets.yaml"},
	}, root, Options{})
	err := report.Err()
	if err == nil || !strings.Contains(err.Error(), "already used by api \"pets\"") {
		t.Fatalf("got %v", err)
	}
	if len(report.Files()) != 1 {
		t.Errorf("the first API should still be written")
	}
}

func TestRustCrateIsNamedByItsCargoPackage(t *testing.T) {
	root := t.TempDir()
	write(t, root, "fixtures/rust/Cargo.toml", "[package]\nname = \"demo_rs\"\nversion = \"0.1.0\"\n")
	if got := resolveName(config.API{Language: "rust", Src: "fixtures/rust"}, root); got != "demo_rs" {
		t.Errorf("name: got %q, want the Cargo package name", got)
	}
	if got := resolveName(config.API{Language: "rust", Name: "chosen", Src: "fixtures/rust"}, root); got != "chosen" {
		t.Errorf("an explicit name must win, got %q", got)
	}
	if got := resolveName(config.API{Language: "rust", Src: "fixtures/missing"}, root); got != "missing" {
		t.Errorf("without a manifest the directory stands in, got %q", got)
	}
}

func TestReportWriteSkipsFailedAPIs(t *testing.T) {
	root := t.TempDir()
	write(t, root, "pets.yaml", petsSpec)
	report := ExtractAPIs([]config.API{{Language: "openapi", Name: "gone", Src: "gone.yaml"}, petsAPI("pets")}, root, Options{})
	out := filepath.Join(root, "out")
	written, err := report.Write(out)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "pets.docs.json")); err != nil {
		t.Errorf("the working API was not written: %v (written %v)", err, written)
	}
	if _, err := os.Stat(filepath.Join(out, "gone.docs.json")); err == nil {
		t.Error("the failed API must not leave a file")
	}
}

func TestPruneStaleRemovesRemovedAPIs(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "keep.docs.json", `{"docyard":"2"}`)
	write(t, dir, "old.docs.json", `{"docyard":"2","spec":"old.openapi.yaml"}`)
	write(t, dir, "old.openapi.yaml", "x")
	write(t, dir, "unrelated.txt", "x")
	if err := PruneStale(dir, []string{filepath.Join(dir, "keep.docs.json")}); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"old.docs.json", "old.openapi.yaml"} {
		if _, err := os.Stat(filepath.Join(dir, gone)); err == nil {
			t.Errorf("%s should have been removed", gone)
		}
	}
	for _, kept := range []string{"keep.docs.json", "unrelated.txt"} {
		if _, err := os.Stat(filepath.Join(dir, kept)); err != nil {
			t.Errorf("%s should have been kept: %v", kept, err)
		}
	}
	if err := PruneStale(filepath.Join(dir, "absent"), nil); err != nil {
		t.Errorf("a directory that does not exist is not an error: %v", err)
	}
}

// gitRepo makes a repository in a new directory and returns it with a
// function that runs git there.
func gitRepo(t *testing.T) (string, func(...string)) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	return root, git
}

func TestVersionedAPIIsExtractedOncePerVersion(t *testing.T) {
	root, git := gitRepo(t)
	release := func(tag, path string) {
		write(t, root, "api/pets.yaml", strings.Replace(petsSpec, "/pets:", path+":", 1))
		git("add", "-A")
		git("commit", "-qm", tag)
		git("tag", tag)
	}
	release("v1.0.0", "/v1")
	release("v1.0.1", "/v101")
	release("v1.1.0", "/v11")
	write(t, root, "api/pets.yaml", strings.Replace(petsSpec, "/pets:", "/next:", 1))
	git("commit", "-qam", "unreleased")
	// The working tree is not a version: only what is committed is.
	write(t, root, "api/pets.yaml", "not yaml: [")

	api := config.API{Language: "openapi", Name: "pets", Src: "api/pets.yaml", Versions: []string{"v*.*.+", "main"}}
	report := ExtractAPIs([]config.API{api}, root, Options{SourceDir: t.TempDir()})
	if err := report.Err(); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if _, err := report.Write(out); err != nil {
		t.Fatal(err)
	}
	for slug, path := range map[string]string{"v1.1": "/v11", "v1.0": "/v101", "main": "/next"} {
		data, err := os.ReadFile(filepath.Join(out, "pets", slug, "pets.docs.json"))
		if err != nil {
			t.Errorf("version %s: %v", slug, err)
			continue
		}
		if !strings.Contains(string(data), path) {
			t.Errorf("version %s does not describe %s", slug, path)
		}
	}
	data, err := os.ReadFile(filepath.Join(out, "pets.versions.json"))
	if err != nil {
		t.Fatal(err)
	}
	var list VersionList
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, v := range list.Versions {
		got = append(got, fmt.Sprintf("%s=%s/%v", v.Slug, v.Version, v.Unreleased))
	}
	if want := "v1.1=v1.1.0/false v1.0=v1.0.1/false main=main/true"; strings.Join(got, " ") != want || list.Latest != "v1.1" || list.Name != "pets" {
		t.Errorf("versions file: latest %q, %s; want latest v1.1, %s", list.Latest, strings.Join(got, " "), want)
	}
	if _, err := os.Stat(filepath.Join(out, "pets.docs.json")); err == nil {
		t.Error("a versioned API has no unversioned file")
	}
}

func TestPruneStaleRemovesRemovedVersions(t *testing.T) {
	dir := t.TempDir()
	keep := []string{
		write(t, dir, "pets.versions.json", `{}`),
		write(t, dir, "pets/v2.0/pets.docs.json", `{"docyard":"2"}`),
	}
	write(t, dir, "pets/v1.0/pets.docs.json", `{"docyard":"2"}`)
	write(t, dir, "old/v1.0/old.docs.json", `{"docyard":"2"}`)
	write(t, dir, "old.versions.json", `{}`)
	write(t, dir, "@v1.0/pets.docs.json", `{"docyard":"2"}`)
	write(t, dir, "images/logo.png", "png")
	if err := PruneStale(dir, keep); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"pets/v1.0", "old.versions.json", "old"} {
		if _, err := os.Stat(filepath.Join(dir, gone)); err == nil {
			t.Errorf("%s should have been removed", gone)
		}
	}
	for _, kept := range []string{"pets.versions.json", "pets/v2.0/pets.docs.json", "@v1.0/pets.docs.json", "images/logo.png"} {
		if _, err := os.Stat(filepath.Join(dir, kept)); err != nil {
			t.Errorf("%s should have been kept: %v", kept, err)
		}
	}
}

func TestFetchedPythonPackageIsNamedByItsSourceNotItsCacheDirectory(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not in PATH")
	}
	parent := t.TempDir()
	repo := filepath.Join(parent, "mylib")
	write(t, repo, "mylib/__init__.py", "\"\"\"My library.\"\"\"\n\ndef hello() -> str:\n    \"\"\"Say hello.\"\"\"\n    return \"hi\"\n")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
	git("init", "-q", "-b", "main")
	git("add", "-A")
	git("commit", "-qm", "one")
	git("tag", "v1.0.0")

	api := config.API{Language: "python", Src: "git+file://" + repo + "@v1.0.0"}
	report := ExtractAPIs([]config.API{api}, t.TempDir(), Options{SourceDir: t.TempDir()})
	if err := report.Err(); err != nil {
		t.Fatal(err)
	}
	f := report.Results[0].File
	if f.Name != "mylib" || f.Root != "mylib" || len(f.Items) < 2 {
		t.Errorf("got %s rooted at %s with %d items, want mylib with its function", f.Name, f.Root, len(f.Items))
	}
}

func TestAVersionThatCannotBeFetchedFailsAloneAndKeepsTheOthersCached(t *testing.T) {
	root, git := gitRepo(t)
	write(t, root, "README", "x")
	git("add", "-A")
	git("commit", "-qm", "before the spec")
	git("tag", "v1.0.0")
	write(t, root, "api/pets.yaml", petsSpec)
	git("add", "-A")
	git("commit", "-qm", "spec")
	git("tag", "v1.1.0")

	api := config.API{Language: "openapi", Name: "pets", Src: "api/pets.yaml", Versions: []string{"v*.*.+"}}
	cacheDir := t.TempDir()
	var log bytes.Buffer
	opts := Options{SourceDir: t.TempDir(), CacheDir: cacheDir, Log: &log}
	report := ExtractAPIs([]config.API{api}, root, opts)
	if report.Err() == nil {
		t.Fatal("a version without the source must fail")
	}
	var got []string
	for _, res := range report.Results {
		got = append(got, fmt.Sprintf("%s:%v", res.Version, res.Failed()))
	}
	if strings.Join(got, " ") != "v1.1:false v1.0:true" {
		t.Errorf("results %v, want v1.1 extracted and v1.0 failed", got)
	}
	again := ExtractAPIs([]config.API{api}, root, opts)
	if !again.Results[0].Cached {
		t.Errorf("the version that was extracted must stay cached:\n%s", log.String())
	}
}

func TestPythonPackageOfARelease(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "yaml/__init__.py", "")
	write(t, dir, "_yaml/__init__.py", "")
	write(t, dir, "PyYAML-6.0.dist-info/top_level.txt", "_yaml\nyaml\n")
	if got, err := pythonPackage(dir, "pyyaml"); err != nil || got != "yaml" {
		t.Errorf("PyYAML: got %q, %v; want yaml (the only public package)", got, err)
	}
	two := t.TempDir()
	write(t, two, "attr/__init__.py", "")
	write(t, two, "attrs/__init__.py", "")
	if got, err := pythonPackage(two, "attrs"); err != nil || got != "attrs" {
		t.Errorf("attrs: got %q, %v; want the package named like the release", got, err)
	}
	if _, err := pythonPackage(two, "other"); err == nil || !strings.Contains(err.Error(), "entry") {
		t.Errorf("an unclear choice must ask for entry, got %v", err)
	}
	mod := t.TempDir()
	write(t, mod, "six.py", "")
	if got, err := pythonPackage(mod, "six"); err != nil || got != "six" {
		t.Errorf("single module: got %q, %v", got, err)
	}
}
