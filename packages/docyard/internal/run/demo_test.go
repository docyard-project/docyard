package run

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
	"github.com/docyard-project/docyard/packages/docyard/internal/typescript"
)

// The tests in this file run every extractor on the demo project's fixtures
// (docyard.toml and fixtures/ of the demo site) and hold the results to the
// rules every language shares. A language whose toolchain is not installed is
// skipped, and the skip message says which tool is missing, so a run that
// covers fewer languages than expected is visible with -v.

// demoProject loads the demo site in this repository.
func demoProject(t *testing.T) (string, *config.Config) {
	t.Helper()
	abs, err := filepath.Abs(filepath.FromSlash("../../../../demo"))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(filepath.Join(abs, "docyard.toml"))
	if err != nil {
		t.Fatalf("the demo project at %s does not load: %v", abs, err)
	}
	return abs, cfg
}

// missingToolchain explains why an extraction failed for want of a tool rather
// than for a defect, or returns "".
func missingToolchain(api config.API, err error) string {
	if errors.Is(err, typescript.ErrNoCompiler) {
		return "typescript toolchain missing: no usable TypeScript 5 compiler for Node"
	}
	msg := err.Error()
	for _, marker := range []string{
		"executable file not found",
		"needs a nightly Rust toolchain",
		"is not installed",
	} {
		if strings.Contains(msg, marker) {
			return fmt.Sprintf("%s toolchain missing (%s): %v", api.Language, marker, firstLine(msg))
		}
	}
	return ""
}

// requireToolchain skips the test when the tools a language needs cannot run,
// and says which one is missing. It checks what the extractor would otherwise
// report only on its standard error.
func requireToolchain(t *testing.T, api config.API) {
	t.Helper()
	switch api.Language {
	case config.LangPython:
		python, err := exec.LookPath("python3")
		if err != nil {
			t.Skip("python toolchain missing: python3 is not on PATH")
		}
		if exec.Command(python, "-c", "import griffe").Run() != nil {
			t.Skip("python toolchain missing: the griffe package cannot be imported by python3")
		}
	case config.LangRust:
		if _, err := exec.LookPath("cargo"); err != nil {
			t.Skip("rust toolchain missing: cargo is not on PATH (source a toolchain that emits rustdoc JSON to cover Rust)")
		}
		out, err := exec.Command("rustc", "--version").Output()
		if err != nil {
			t.Skip("rust toolchain missing: rustc does not run")
		}
		if !strings.Contains(string(out), "nightly") && os.Getenv("RUSTC_BOOTSTRAP") != "1" {
			t.Skipf("rust toolchain missing: %s is not nightly and RUSTC_BOOTSTRAP is not 1, so rustdoc cannot emit JSON", strings.TrimSpace(string(out)))
		}
	case config.LangTypeScript:
		if _, err := exec.LookPath("node"); err != nil {
			t.Skip("typescript toolchain missing: node is not on PATH")
		}
	}
}

type demoRun struct {
	file *schema.File
	data []byte
	err  error
}

var (
	demoMu   sync.Mutex
	demoRuns = map[string]demoRun{}
)

// extractDemo runs one API of the demo without a cache. n numbers the run so
// that the determinism test can ask for a second, independent one. A missing
// toolchain skips the test.
func extractDemo(t *testing.T, root string, api config.API, n int) demoRun {
	t.Helper()
	requireToolchain(t, api)
	key := fmt.Sprintf("%s/%d", api.EffectiveName(), n)
	demoMu.Lock()
	run, ok := demoRuns[key]
	demoMu.Unlock()
	if !ok {
		f, err := ExtractAPI(api, root)
		run = demoRun{file: f, err: err}
		if err == nil {
			run.data, run.err = schema.Marshal(*f)
		}
		demoMu.Lock()
		demoRuns[key] = run
		demoMu.Unlock()
	}
	if run.err != nil {
		if why := missingToolchain(api, run.err); why != "" {
			t.Skip(why)
		}
		t.Fatalf("extract %s (%s): %v", api.EffectiveName(), api.Language, run.err)
	}
	return run
}

// What each language's fixture must show, so a regression that drops a whole
// class of symbols fails here and not only in a language's own tests.
var wantKinds = map[string][]string{
	config.LangPython:     {"module", "class", "method", "function", "field", "enum", "variant"},
	config.LangTypeScript: {"module", "class", "interface", "enum", "variant", "function", "method", "typealias"},
	config.LangRust:       {"module", "struct", "enum", "variant", "function", "method", "trait", "macro"},
	config.LangOpenAPI:    {"module", "operation", "schema", "field"},
}

// Prose that still holds the markup of another documentation format.
var residue = []string{
	":class:`", ":func:`", ":meth:`", ":attr:`", ":exc:`", ":mod:`", ":ref:`",
	".. deprecated::", ".. versionadded::", ".. versionchanged::", ".. note::", ".. warning::",
	"\nArgs:\n", "\nReturns:\n", "\nRaises:\n", "\nYields:\n", "\nParameters\n----------",
	"{@link", "{@inheritDoc", "\n@param ", "\n@returns", "\n@throws", "\n@deprecated",
	"\n# Errors\n", "\n# Panics\n", "\n# Safety\n", "\n# Examples\n",
}

// The prose fields of a docs file, by JSON key.
var proseKeys = map[string]bool{"summary": true, "description": true, "doc": true, "markdown": true}

var placeholderSignature = regexp.MustCompile(`\(\s*_\s*(,\s*_\s*)*\)`)

func TestDemoConformance(t *testing.T) {
	root, cfg := demoProject(t)
	for _, api := range cfg.APIs {
		t.Run(api.EffectiveName()+"/"+api.Language, func(t *testing.T) {
			run := extractDemo(t, root, api, 1)
			for _, p := range conformanceProblems(t.Logf, root, api, run) {
				t.Error(p)
			}
		})
	}
}

// conformanceProblems returns every way run breaks the rules the languages
// share, and logs the diagnostics the extractor reported.
func conformanceProblems(logf func(string, ...any), root string, api config.API, run demoRun) []string {
	var problems []string
	fail := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	f := run.file

	// The full contract: JSON Schema (closed kinds, closed vocabularies,
	// field shapes) and the rules it cannot state (ids, parents, orders,
	// links, prose Markdown).
	if err := schema.Validate(run.data); err != nil {
		fail("schema.Validate:\n%v", err)
	}

	if f.Name != api.EffectiveName() {
		fail("name: got %q, want %q", f.Name, api.EffectiveName())
	}
	if f.Language != api.Language {
		fail("language: got %q, want %q", f.Language, api.Language)
	}
	if f.Generator.Name != "docyard-"+api.Language || f.Generator.Tool == "" || f.Generator.Version == "" {
		fail("generator: got %+v", f.Generator)
	}
	if f.Version == "" {
		fail("version: empty; the fixture declares one")
	}
	if len(f.Items) == 0 {
		fail("no items")
		return problems
	}
	for _, d := range f.Diagnostics {
		if d.Level == schema.LevelError {
			fail("error diagnostic on a fixture that extracts cleanly: %+v", d)
		}
		if d.Level != schema.LevelInfo {
			logf("diagnostic: %s%s %s", d.Level, location(d), d.Message)
		}
	}

	kinds := map[string]bool{}
	children := map[string][]int{}
	seen := map[string]int{}
	deprecated, examples := 0, 0
	for i, it := range f.Items {
		kinds[it.Kind] = true
		if !schema.ValidID(it.ID) {
			fail("item %d: id %q is not in the id grammar", i, it.ID)
		}
		if names, err := schema.Names(it.ID); err != nil || schema.JoinID(names...) != it.ID {
			fail("item %q: id does not survive a split and join (%v)", it.ID, err)
		}
		if schema.JoinID(it.Path...) != it.ID {
			fail("item %q: path %q does not rebuild the id", it.ID, it.Path)
		}
		if _, dup := seen[it.ID]; dup {
			fail("duplicate id %q", it.ID)
		}
		seen[it.ID] = i
		if p, ok := seen[it.Parent]; it.Parent != "" && (!ok || p > i) {
			fail("item %q appears before its parent %q", it.ID, it.Parent)
		}
		children[it.Parent] = append(children[it.Parent], it.Order)

		if placeholderSignature.MatchString(it.Signature) {
			fail("item %q: placeholder signature %q", it.ID, it.Signature)
		}
		if it.Source != nil {
			if it.Source.Line < 1 {
				fail("item %q: source line %d", it.ID, it.Source.Line)
			}
			if filepath.IsAbs(it.Source.File) || strings.Contains(it.Source.File, "..") {
				fail("item %q: source %q is not relative to the project root", it.ID, it.Source.File)
			} else if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(it.Source.File))); err != nil {
				fail("item %q: source %q is not a file below the project root", it.ID, it.Source.File)
			}
			if it.Source.URL != "" {
				fail("item %q: a source URL without source_url configured", it.ID)
			}
		}
		if it.Deprecated != nil {
			deprecated++
		}
		for _, ex := range it.Examples {
			examples++
			if strings.Contains(ex.Code, "```") || strings.TrimSpace(ex.Code) == "" {
				fail("item %q: example code is empty or still fenced: %q", it.ID, ex.Code)
			}
			// A doctest keeps its prompts, and says so with the pycon language.
			if strings.HasPrefix(strings.TrimSpace(ex.Code), ">>>") && ex.Language != "pycon" {
				fail("item %q: an example with doctest prompts is %q, not pycon", it.ID, ex.Language)
			}
		}
	}
	for parent, orders := range children {
		seenOrder := map[int]bool{}
		for _, o := range orders {
			seenOrder[o] = true
		}
		for want := range orders {
			if !seenOrder[want] {
				fail("children of %q: orders are not 0..%d without gaps (%v)", parent, len(orders)-1, orders)
				break
			}
		}
	}

	for _, want := range wantKinds[api.Language] {
		if !kinds[want] {
			fail("no item of kind %q; the %s fixture has one", want, api.Language)
		}
	}
	if api.Language != config.LangOpenAPI {
		if deprecated == 0 {
			fail("no deprecated item; the %s fixture has one", api.Language)
		}
		if examples == 0 {
			fail("no example; the %s fixture has some", api.Language)
		}
	}

	var doc any
	if err := json.Unmarshal(run.data, &doc); err != nil {
		fail("not JSON: %v", err)
		return problems
	}
	walkProse(doc, "", func(path, text string) {
		for _, bad := range residue {
			if strings.Contains("\n"+text+"\n", bad) {
				fail("%s still holds %q markup: %.120q", path, strings.TrimSpace(bad), text)
			}
		}
	})
	return problems
}

// walkProse calls fn with every prose string of a decoded docs file and the
// JSON path it was found at.
func walkProse(v any, path string, fn func(path, text string)) {
	switch v := v.(type) {
	case map[string]any:
		for k, child := range v {
			if s, ok := child.(string); ok && proseKeys[k] {
				fn(path+"."+k, s)
				continue
			}
			walkProse(child, path+"."+k, fn)
		}
	case []any:
		for i, child := range v {
			label := fmt.Sprint(i)
			if m, ok := child.(map[string]any); ok {
				if id, ok := m["id"].(string); ok {
					label = id
				}
			}
			walkProse(child, path+"["+label+"]", fn)
		}
	}
}

// The same inputs must give the same bytes: extractors that walk maps, sort by
// an unstable key, or number items by visiting order are caught here.
func TestDemoDeterminism(t *testing.T) {
	root, cfg := demoProject(t)
	for _, api := range cfg.APIs {
		t.Run(api.EffectiveName()+"/"+api.Language, func(t *testing.T) {
			first := extractDemo(t, root, api, 1)
			second := extractDemo(t, root, api, 2)
			if !bytes.Equal(first.data, second.data) {
				t.Errorf("two extractions of %s differ:\n%s", api.EffectiveName(), firstDifference(first.data, second.data))
			}
			if !bytes.Equal(first.file.SpecContent, second.file.SpecContent) {
				t.Errorf("the spec copy of %s differs between runs", api.EffectiveName())
			}
		})
	}
}

func firstDifference(a, b []byte) string {
	la, lb := strings.Split(string(a), "\n"), strings.Split(string(b), "\n")
	for i := 0; i < len(la) && i < len(lb); i++ {
		if la[i] != lb[i] {
			return fmt.Sprintf("line %d:\n  first:  %s\n  second: %s", i+1, la[i], lb[i])
		}
	}
	return fmt.Sprintf("lengths differ: %d and %d lines", len(la), len(lb))
}

// A second run over unchanged sources is served from the cache and is
// identical to the extraction it replaces; removing the cache extracts again.
func TestDemoCacheServesIdenticalFiles(t *testing.T) {
	root, cfg := demoProject(t)
	for _, api := range cfg.APIs {
		t.Run(api.EffectiveName()+"/"+api.Language, func(t *testing.T) {
			fresh := extractDemo(t, root, api, 1)
			opts := Options{CacheDir: t.TempDir()}
			first := ExtractAPIs([]config.API{api}, root, opts).Results[0]
			if first.Failed() {
				t.Fatal(first.Err)
			}
			second := ExtractAPIs([]config.API{api}, root, opts).Results[0]
			if !second.Cached {
				t.Fatalf("the second run was not cached")
			}
			got, _ := schema.Marshal(*second.File)
			if !bytes.Equal(got, fresh.data) {
				t.Errorf("the cached file differs from a fresh extraction:\n%s", firstDifference(fresh.data, got))
			}
			if !bytes.Equal(second.File.SpecContent, fresh.file.SpecContent) {
				t.Error("the cached spec copy differs from a fresh extraction")
			}
		})
	}
}

// The conformance rules must actually reject what they are written against; a
// file that breaks several at once reports each.
func TestConformanceRulesCatchViolations(t *testing.T) {
	root := t.TempDir()
	f := schema.NewFile(schema.LangPython, "lib")
	f.Version = ""
	f.Root = "lib"
	f.Items = []schema.Item{
		{ID: "lib", Kind: "module", Name: "lib", Path: []string{"lib"}, Order: 0, Description: "See :class:`Thing`."},
		{ID: "lib.f", Kind: "function", Name: "f", Path: []string{"lib", "f"}, Parent: "lib", Order: 0,
			Signature: "def f(_, _)", Source: &schema.Source{File: "missing.py", Line: 1}},
		{ID: "lib.g", Kind: "function", Name: "g", Path: []string{"lib", "g"}, Parent: "lib", Order: 0, Signature: "def g()"},
	}
	data, err := schema.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	api := config.API{Language: config.LangPython, Name: "lib", Src: "lib"}
	got := strings.Join(conformanceProblems(func(string, ...any) {}, root, api, demoRun{file: &f, data: data}), "\n")
	for _, want := range []string{
		"order 0 is also used by sibling",
		"placeholder signature",
		`source "missing.py" is not a file below the project root`,
		"version: empty",
		"still holds",
		`no item of kind "class"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no problem mentioning %q in:\n%s", want, got)
		}
	}
}
