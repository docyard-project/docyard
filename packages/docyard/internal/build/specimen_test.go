package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/site"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDesignFile(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "DESIGN.md"), "---\n---")
	write(t, filepath.Join(dir, "brand", "DESIGN.md"), "---\n---")
	write(t, filepath.Join(dir, "other", "custom.md"), "---\n---")
	empty := filepath.Join(dir, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct{ arg, want string }{
		{"", filepath.Join(dir, "DESIGN.md")},
		{".", filepath.Join(dir, "DESIGN.md")},
		{"brand", filepath.Join(dir, "brand", "DESIGN.md")},
		{filepath.Join(dir, "brand"), filepath.Join(dir, "brand", "DESIGN.md")},
		{"other/custom.md", filepath.Join(dir, "other", "custom.md")},
		// A name that is no file is a preset, which the build checks.
		{"beacon", "beacon"},
	} {
		got, err := designFile(dir, tc.arg)
		if err != nil || got != tc.want {
			t.Errorf("designFile(%q) = %q, %v; want %q", tc.arg, got, err, tc.want)
		}
	}

	if _, err := designFile(dir, "empty"); err == nil || !strings.Contains(err.Error(), "no DESIGN.md") {
		t.Errorf("a directory without a DESIGN.md: %v", err)
	}
	// A misspelled path is not taken for a preset name.
	if _, err := designFile(dir, "brand/DESING.md"); err == nil {
		t.Error("a missing file was taken for a preset")
	}
}

func TestCheckRoutesNamesTheMissingPages(t *testing.T) {
	routes, err := site.SpecimenRoutes()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	// A static build writes a page as route.html; the home page is index.html.
	for _, route := range routes {
		if route == "/guide/elements/components" {
			continue
		}
		file := filepath.FromSlash(route) + ".html"
		if route == "/" {
			file = "index.html"
		}
		write(t, filepath.Join(dir, file), "")
	}
	err = checkRoutes(dir)
	if err == nil || !strings.Contains(err.Error(), "/guide/elements/components") || strings.Contains(err.Error(), "/guide/authoring/quarto") {
		t.Fatalf("want an error naming only /guide/elements/components, got %v", err)
	}
	write(t, filepath.Join(dir, "guide", "elements", "components.html"), "")
	if err := checkRoutes(dir); err != nil {
		t.Fatal(err)
	}
}

func TestDevArgsPassTheHostOn(t *testing.T) {
	if got := (Specimen{}).devArgs(); len(got) != 0 {
		t.Errorf("no host: %v", got)
	}
	got := Specimen{Host: "100.64.0.1"}.devArgs()
	if len(got) != 2 || got[0] != "--host" || got[1] != "100.64.0.1" {
		t.Errorf("host: %v", got)
	}
}
