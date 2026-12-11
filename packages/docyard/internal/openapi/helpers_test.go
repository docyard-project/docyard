package openapi_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/openapi"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// extract runs the extractor on src and checks the file against the schema.
func extract(t *testing.T, name, src string) (*schema.File, map[string]schema.Item) {
	t.Helper()
	f, err := openapi.Extract(openapi.Options{Name: name, Src: src})
	if err != nil {
		t.Fatalf("Extract(%s): %v", src, err)
	}
	if err := schema.ValidateFile(*f); err != nil {
		t.Fatalf("%s does not conform to the schema:\n%v", src, err)
	}
	return f, index(f)
}

func index(f *schema.File) map[string]schema.Item {
	byID := make(map[string]schema.Item, len(f.Items))
	for _, it := range f.Items {
		byID[it.ID] = it
	}
	return byID
}

// extractText writes spec to a temporary file with the given extension and
// extracts it; the spec is a complete document.
func extractText(t *testing.T, ext, spec string) (*schema.File, map[string]schema.Item) {
	t.Helper()
	src := filepath.Join(t.TempDir(), "spec"+ext)
	if err := os.WriteFile(src, []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	return extract(t, "api", src)
}

// withSchemas wraps component schemas in a minimal 3.1 document.
func withSchemas(schemas string) string {
	return "openapi: 3.1.0\ninfo: {title: T, version: '1'}\npaths: {}\ncomponents:\n  schemas:\n" + indent(schemas, "    ")
}

func indent(s, prefix string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, l := range lines {
		lines[i] = prefix + l
	}
	return strings.Join(lines, "\n") + "\n"
}

func mustItem(t *testing.T, byID map[string]schema.Item, id string) schema.Item {
	t.Helper()
	it, ok := byID[id]
	if !ok {
		t.Fatalf("no item %q", id)
	}
	return it
}

func findParam(t *testing.T, it schema.Item, name string) schema.Param {
	t.Helper()
	for _, p := range it.Params {
		if p.Name == name {
			return p
		}
	}
	t.Fatalf("%s has no parameter %q (has %v)", it.ID, name, it.Params)
	return schema.Param{}
}

func findResponse(t *testing.T, it schema.Item, status string) schema.Response {
	t.Helper()
	for _, r := range it.HTTP.Responses {
		if r.Status == status {
			return r
		}
	}
	t.Fatalf("%s has no response %q", it.ID, status)
	return schema.Response{}
}

func ids(items []schema.Item) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.ID)
	}
	return out
}

func childrenOf(f *schema.File, parent string) []string {
	var out []string
	for _, it := range f.Items {
		if it.Parent == parent {
			out = append(out, it.Name)
		}
	}
	return out
}

func eq[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func eqList(t *testing.T, what string, got, want []string) {
	t.Helper()
	if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
		t.Errorf("%s: got %q, want %q", what, got, want)
	}
}
