package build

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/gittest"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
)

const extractSpec = `openapi: "3.0.0"
info: { title: Pets, version: "1.0.0" }
paths:
  /pets:
    get: { summary: List pets, responses: { "200": { description: ok } } }
`

func extractProject(t *testing.T, apis ...config.API) *config.Project {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "pets.yaml"), []byte(extractSpec), 0o644); err != nil {
		t.Fatal(err)
	}
	return &config.Project{Root: root, Config: &config.Config{APIs: apis}}
}

func TestExtractReplacesTheFilesOfRemovedAPIs(t *testing.T) {
	p := extractProject(t, config.API{Language: "openapi", Name: "pets", Src: "pets.yaml"})
	dest := filepath.Join(t.TempDir(), "public", "docyard")
	if err := os.MkdirAll(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(dest, "gone.docs.json")
	if err := os.WriteFile(stale, []byte(`{"docyard":"2"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	var log bytes.Buffer
	if err := extract(p, Options{Stderr: &log}, dest); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "pets.docs.json")); err != nil {
		t.Errorf("the configured API was not written: %v", err)
	}
	if _, err := os.Stat(stale); err == nil {
		t.Error("the file of an API that is no longer configured was kept; the theme would still render it")
	}
	if !strings.Contains(log.String(), "1 API:") {
		t.Errorf("no summary in the output:\n%s", log.String())
	}
}

func TestExtractFailsAfterTryingEveryAPI(t *testing.T) {
	p := extractProject(t,
		config.API{Language: "openapi", Name: "broken", Src: "missing.yaml"},
		config.API{Language: "openapi", Name: "pets", Src: "pets.yaml"},
	)
	var log bytes.Buffer
	err := extract(p, Options{Stderr: &log}, filepath.Join(t.TempDir(), "docyard"))
	if err == nil || !strings.Contains(err.Error(), `api "broken" (openapi)`) {
		t.Fatalf("error: got %v, want one naming the failed API", err)
	}
	if !strings.Contains(log.String(), "extracting pets") {
		t.Errorf("the API after the failing one was not attempted:\n%s", log.String())
	}
	if _, statErr := os.Stat(filepath.Join(p.Root, ".docyard", "cache", "api", "pets", "key")); statErr != nil {
		t.Errorf("the working API was not cached: %v", statErr)
	}
}

func TestExtractNoCacheLeavesNoCache(t *testing.T) {
	p := extractProject(t, config.API{Language: "openapi", Name: "pets", Src: "pets.yaml"})
	if err := extract(p, Options{NoCache: true}, filepath.Join(t.TempDir(), "docyard")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(p.Root, ".docyard")); err == nil {
		t.Error("--no-cache wrote a cache")
	}
}

// [extract] strict fails the build on a warning, as --strict does.
func TestExtractStrictFromConfiguration(t *testing.T) {
	api := config.API{Language: "openapi", Name: "pets", Src: "pets.yaml", SourceURL: "https://example.com/blob/{rev}/{path}"}
	p := extractProject(t, api)
	dest := filepath.Join(t.TempDir(), "docyard")
	if err := extract(p, Options{}, dest); err != nil {
		t.Fatalf("a warning must not fail the build by default: %v", err)
	}
	p.Config.Extract.Strict = true
	err := extract(p, Options{}, dest)
	if err == nil || !strings.Contains(err.Error(), "strict mode") {
		t.Errorf("[extract] strict did not fail the build: %v", err)
	}
}

// A remote API with a pin is extracted at the pinned commit,
// not where its tag points now.
func TestExtractReadsThePinnedCommit(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	r := gittest.New(t, map[string]string{"pets.yaml": strings.Replace(extractSpec, "Pets", "Pinned pets", 1)})
	r.Tag(t, "v1")
	pinned := r.Head()
	r.Commit(t, map[string]string{"pets.yaml": strings.Replace(extractSpec, "Pets", "Moved pets", 1)})
	r.Tag(t, "v1")
	api := config.API{Language: "openapi", Name: "pets", Src: r.Src() + "@v1#pets.yaml"}
	p := extractProject(t, api)
	pins := map[string]lock.Entry{"api:pets": {Src: api.Src, URL: r.URL(), Ref: "refs/tags/v1", Commit: pinned}}
	dest := filepath.Join(t.TempDir(), "docyard")
	if err := extract(p, Options{NoCache: true, Pins: pins}, dest); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dest, "pets.docs.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Pinned pets") || strings.Contains(string(data), "Moved pets") {
		t.Errorf("the API was not extracted at the pinned commit:\n%s", data)
	}
}
