package typescript_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
	"github.com/docyard-project/docyard/packages/docyard/internal/typescript"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// extract runs the extractor, skipping the test on machines without Node or a
// TypeScript 5 compiler.
func extract(t *testing.T, opts typescript.Options) *schema.File {
	t.Helper()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not found in PATH")
	}
	if opts.TmpDir == "" {
		opts.TmpDir = t.TempDir()
	}
	f, err := typescript.Extract(opts)
	if err != nil {
		if errors.Is(err, typescript.ErrNoCompiler) {
			t.Skip("no TypeScript 5 compiler: install typescript or put tsc on PATH")
		}
		t.Fatalf("Extract: %v", err)
	}
	return f
}

// The demo and edge libraries are extracted once per test run; tests only
// read the result.
var (
	cacheMu sync.Mutex
	cache   = map[string]*schema.File{}
)

func cached(t *testing.T, key string, opts typescript.Options) *schema.File {
	t.Helper()
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if f, ok := cache[key]; ok {
		return f
	}
	f := extract(t, opts)
	cache[key] = f
	return f
}

func demo(t *testing.T) *schema.File { return cached(t, "demo", demoOptions(t)) }
func edge(t *testing.T) *schema.File { return cached(t, "edge", edgeOptions(t)) }

// canonical returns the bytes of a file with the fields that depend on the
// installed toolchain removed.
func canonical(t *testing.T, f *schema.File) []byte {
	t.Helper()
	c := *f
	c.Generator.Version = ""
	c.Generator.ToolVersion = ""
	b, err := schema.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func checkGolden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden (run with -update to create it): %v", err)
	}
	// The files are formatted by the repository's formatter, which lays JSON
	// out differently from the canonical encoder, so the content is compared,
	// not the bytes.
	var gotValue, wantValue any
	if err := json.Unmarshal(got, &gotValue); err != nil {
		t.Fatalf("decode output: %v", err)
	}
	if err := json.Unmarshal(want, &wantValue); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("output differs from %s; rerun with -update and review the diff", path)
	}
}

func demoOptions(t *testing.T) typescript.Options {
	t.Helper()
	dir, err := filepath.Abs("testdata/demo")
	if err != nil {
		t.Fatal(err)
	}
	return typescript.Options{
		Name: "docyard-demo-ts",
		Src:  filepath.Join(dir, "index.ts"),
		Root: dir,
	}
}

// The demo library (nine files, an entry that re-exports from the others) is
// extracted to a file that conforms to the schema and matches the golden file.
func TestGoldenDemo(t *testing.T) {
	f := demo(t)
	if err := schema.ValidateFile(*f); err != nil {
		t.Fatalf("output does not conform to the schema:\n%v", err)
	}
	checkGolden(t, "demo.golden.json", canonical(t, f))
}

// Two extractions of one source give identical bytes.
func TestDeterministic(t *testing.T) {
	first := canonical(t, extract(t, demoOptions(t)))
	second := canonical(t, extract(t, demoOptions(t)))
	if cached := canonical(t, demo(t)); !bytes.Equal(first, cached) {
		t.Error("a run differs from the cached extraction of the same source")
	}
	if !bytes.Equal(first, second) {
		t.Error("two runs on the same source produced different output")
	}
}

func edgeOptions(t *testing.T) typescript.Options {
	t.Helper()
	dir, err := filepath.Abs("testdata/edge")
	if err != nil {
		t.Fatal(err)
	}
	return typescript.Options{Name: "edgelib", Src: filepath.Join(dir, "index.ts"), Root: dir}
}

// Re-exports through star and namespace exports, merged declarations, hidden
// symbols, decorators, call signatures, and the other cases the demo library
// does not cover.
func TestGoldenEdge(t *testing.T) {
	f := edge(t)
	if err := schema.ValidateFile(*f); err != nil {
		t.Fatalf("output does not conform to the schema:\n%v", err)
	}
	checkGolden(t, "edge.golden.json", canonical(t, f))
}
