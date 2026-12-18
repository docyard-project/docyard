package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractAllWritesWhatWorksAndFailsForTheRest(t *testing.T) {
	root := t.TempDir()
	put(t, root, "api/pets.yaml", spec)
	put(t, root, "docyard.toml", `
[[api]]
language = "openapi"
name = "broken"
src = "api/missing.yaml"

[[api]]
language = "openapi"
name = "pets"
src = "api/pets.yaml"
`)
	out := filepath.Join(t.TempDir(), "json")
	code, _, errOut := docyard(t, "extract", "all", "--root", root, "--out", out)
	if code == 0 {
		t.Fatalf("exit 0 although an API failed:\n%s", errOut)
	}
	if _, err := os.Stat(filepath.Join(out, "pets.docs.json")); err != nil {
		t.Errorf("the working API was not written: %v", err)
	}
	for _, want := range []string{`api "broken" (openapi)`, "1 failed", "broken: FAILED"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("output lacks %q:\n%s", want, errOut)
		}
	}
}

func TestExtractAllStrictFailsOnWarnings(t *testing.T) {
	root := t.TempDir()
	put(t, root, "pets.yaml", spec)
	// Outside a git repository there is no revision to fill {rev} with.
	put(t, root, "docyard.toml", `
[[api]]
language = "openapi"
name = "pets"
src = "pets.yaml"
source_url = "https://example.com/blob/{rev}/{path}"
`)
	out := filepath.Join(t.TempDir(), "json")

	if code, _, errOut := docyard(t, "extract", "all", "--root", root, "--out", out); code != 0 {
		t.Fatalf("a warning failed the run without --strict (exit %d):\n%s", code, errOut)
	} else if !strings.Contains(errOut, "warning: source links need a revision") {
		t.Errorf("the warning is not in the summary:\n%s", errOut)
	}
	code, _, errOut := docyard(t, "extract", "all", "--root", root, "--out", out, "--strict")
	if code == 0 || !strings.Contains(errOut, `api "pets" (openapi)`) {
		t.Errorf("--strict: exit %d, output:\n%s", code, errOut)
	}
}

func TestExtractAllStrictFromConfiguration(t *testing.T) {
	root := t.TempDir()
	put(t, root, "pets.yaml", spec)
	put(t, root, "docyard.toml", `
[extract]
strict = true

[[api]]
language = "openapi"
name = "pets"
src = "pets.yaml"
source_url = "https://example.com/blob/{rev}/{path}"
`)
	out := filepath.Join(t.TempDir(), "json")
	code, _, errOut := docyard(t, "extract", "all", "--root", root, "--out", out)
	if code == 0 || !strings.Contains(errOut, "strict mode") {
		t.Errorf("[extract] strict did not fail the run: exit %d, output:\n%s", code, errOut)
	}
}

func TestExtractAllCachesUnlessTold(t *testing.T) {
	root := t.TempDir()
	put(t, root, "pets.yaml", spec)
	put(t, root, "docyard.toml", "[[api]]\nlanguage = \"openapi\"\nname = \"pets\"\nsrc = \"pets.yaml\"\n")
	out := filepath.Join(t.TempDir(), "json")

	_, _, first := docyard(t, "extract", "all", "--root", root, "--out", out)
	if strings.Contains(first, "unchanged") {
		t.Fatalf("the first run cannot be cached:\n%s", first)
	}
	if _, err := os.Stat(filepath.Join(root, ".docyard", "cache", "api", "pets", "key")); err != nil {
		t.Errorf("no cache entry below the project's .docyard: %v", err)
	}
	if ignore, _ := os.ReadFile(filepath.Join(root, ".docyard", ".gitignore")); strings.TrimSpace(string(ignore)) != "*" {
		t.Errorf("the workspace holding the cache is not ignored by git: .gitignore is %q", ignore)
	}
	if err := os.Remove(filepath.Join(out, "pets.docs.json")); err != nil {
		t.Fatal(err)
	}
	_, _, second := docyard(t, "extract", "all", "--root", root, "--out", out)
	if !strings.Contains(second, "pets unchanged") {
		t.Errorf("the second run did not use the cache:\n%s", second)
	}
	if _, err := os.Stat(filepath.Join(out, "pets.docs.json")); err != nil {
		t.Errorf("a cached API must still be written to the output: %v", err)
	}
	_, _, third := docyard(t, "extract", "all", "--root", root, "--out", out, "--no-cache")
	if strings.Contains(third, "unchanged") {
		t.Errorf("--no-cache used the cache:\n%s", third)
	}
}

func TestExtractAllRejectsDuplicateNames(t *testing.T) {
	root := t.TempDir()
	put(t, root, "pets.yaml", spec)
	put(t, root, "docyard.toml", `
[[api]]
language = "openapi"
name = "pets"
src = "pets.yaml"

[[api]]
language = "openapi"
src = "pets.yaml"
`)
	code, _, errOut := docyard(t, "extract", "all", "--root", root)
	if code == 0 || !strings.Contains(errOut, `api[1].name: "pets" is already the name of api[0]`) {
		t.Errorf("exit %d, output:\n%s", code, errOut)
	}
}

func TestExtractOfOneAPIReadsFromTheProjectGivenByRoot(t *testing.T) {
	root := t.TempDir()
	put(t, root, "pets.yaml", spec)
	chdir(t, t.TempDir())

	code, _, errOut := docyard(t, "extract", "openapi", "--root", root, "--src", "pets.yaml", "--out", "json")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(root, "json", "pets.docs.json")); err != nil {
		t.Errorf("the API was not written below the project root: %v", err)
	}
}
