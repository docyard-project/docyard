package rust

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// TestUpdateTestdata regenerates the checked-in test data from the rustdoc
// JSON of the crate in testdata/fixture, built with its extra feature. It is
// skipped unless DOCYARD_RUSTDOC_JSON names that file (build it in the fixture
// directory with `cargo rustdoc --features extra -- -Z unstable-options
// --output-format json`):
//
//	DOCYARD_RUSTDOC_JSON=/path/to/docyard_rust_fixture.json go test ./internal/rust -run TestUpdateTestdata
//
// It writes testdata/fixture.rustdoc.json, the input trimmed to what the
// normalizer reads, and testdata/fixture.docs.json, the expected output.
func TestUpdateTestdata(t *testing.T) {
	in := os.Getenv("DOCYARD_RUSTDOC_JSON")
	if in == "" {
		t.Skip("DOCYARD_RUSTDOC_JSON is not set")
	}
	data, err := os.ReadFile(in)
	if err != nil {
		t.Fatal(err)
	}
	trimmed, err := trimRustdoc(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("testdata", "fixture.rustdoc.json"), trimmed, 0o644); err != nil {
		t.Fatal(err)
	}
	out := normalizeFixture(t, trimmed)
	if err := os.WriteFile(filepath.Join("testdata", "fixture.docs.json"), out, 0o644); err != nil {
		t.Fatal(err)
	}
}

// trimRustdoc drops what the normalizer never reads from rustdoc JSON: the
// target description, the paths of external crates, and all but one blanket
// impl and one auto-trait impl (kept so the filters stay exercised) with their
// members, and the members of trait impls that carry no text.
func trimRustdoc(data []byte) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	delete(doc, "target")
	index := doc["index"].(map[string]any)

	ids := make([]int, 0, len(index))
	for k := range index {
		id, _ := strconv.Atoi(k)
		ids = append(ids, id)
	}
	sort.Ints(ids)

	removed := map[int]bool{}
	keptBlanket, keptSynthetic := false, false
	for _, id := range ids {
		item := index[strconv.Itoa(id)].(map[string]any)
		impl, ok := item["inner"].(map[string]any)["impl"].(map[string]any)
		if !ok {
			continue
		}
		blanket := impl["blanket_impl"] != nil
		synthetic, _ := impl["is_synthetic"].(bool)
		switch {
		case blanket && !keptBlanket:
			keptBlanket = true
			continue
		case synthetic && !keptSynthetic:
			keptSynthetic = true
			continue
		case !blanket && !synthetic:
			continue
		}
		removed[id] = true
		for _, m := range impl["items"].([]any) {
			removed[int(m.(float64))] = true
		}
	}
	// Members of trait impls that have no text of their own are never read.
	for _, id := range ids {
		item := index[strconv.Itoa(id)]
		if item == nil {
			continue
		}
		impl, ok := item.(map[string]any)["inner"].(map[string]any)["impl"].(map[string]any)
		if !ok || impl["trait"] == nil || removed[id] {
			continue
		}
		var keep []any
		for _, m := range impl["items"].([]any) {
			member, _ := index[strconv.Itoa(int(m.(float64)))].(map[string]any)
			if docs, _ := member["docs"].(string); docs != "" {
				keep = append(keep, m)
			} else {
				removed[int(m.(float64))] = true
			}
		}
		impl["items"] = keep
	}
	for id := range removed {
		delete(index, strconv.Itoa(id))
	}
	for _, v := range index {
		inner := v.(map[string]any)["inner"].(map[string]any)
		for _, body := range inner {
			m, ok := body.(map[string]any)
			if !ok {
				continue
			}
			for _, key := range []string{"impls", "implementations"} {
				if list, ok := m[key].([]any); ok {
					var kept []any
					for _, e := range list {
						if !removed[int(e.(float64))] {
							kept = append(kept, e)
						}
					}
					m[key] = kept
				}
			}
		}
	}

	// Keep the paths and crates that something left in the index refers to.
	used := map[int]bool{}
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, e := range x {
				if n, ok := e.(float64); ok && (k == "id" || k == "root") {
					used[int(n)] = true
				}
				if k == "links" {
					for _, l := range e.(map[string]any) {
						used[int(l.(float64))] = true
					}
					continue
				}
				walk(e)
			}
		case []any:
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(index)
	paths := doc["paths"].(map[string]any)
	usedCrates := map[int]bool{}
	for k, p := range paths {
		id, _ := strconv.Atoi(k)
		pm := p.(map[string]any)
		if !used[id] || int(pm["crate_id"].(float64)) == 0 {
			delete(paths, k)
			continue
		}
		usedCrates[int(pm["crate_id"].(float64))] = true
	}
	crates := doc["external_crates"].(map[string]any)
	for k, c := range crates {
		id, _ := strconv.Atoi(k)
		if !usedCrates[id] {
			delete(crates, k)
			continue
		}
		delete(c.(map[string]any), "path")
	}
	return json.Marshal(doc)
}

// normalizeFixture normalizes the trimmed fixture rustdoc JSON the way the
// golden file records it.
func normalizeFixture(t *testing.T, data []byte) []byte {
	t.Helper()
	doc, err := ParseRustdoc(data)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Normalize(doc, NormalizeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	f := schema.NewFile(schema.LangRust, "docyard-rust-fixture")
	f.Version = doc.CrateVersion
	f.Generator.Tool = "rustdoc-json"
	f.Generator.ToolVersion = strconv.Itoa(doc.FormatVersion)
	f.Root = res.Root
	f.Items = res.Items
	f.Diagnostics = res.Diagnostics
	out, err := schema.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
