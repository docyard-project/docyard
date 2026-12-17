package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func names(t *testing.T, archive []byte) []string {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	var out []string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, hdr.Name)
	}
}

func fixture(t *testing.T) sources {
	theme := tree(t, map[string]string{
		"package.json":              `{"files": ["app", "nuxt.config.ts", "designs/*/DESIGN.md"]}`,
		"nuxt.config.ts":            "export default {}",
		"app/app.vue":               "<template />",
		"app/utils/x.ts":            "",
		"app/utils/x.test.ts":       "",
		"app/node_modules/dep/i.js": "",
		"designs/buoy/DESIGN.md":    "---\n---",
		"designs/buoy/notes.txt":    "",
		"test/unit.ts":              "",
		"vitest.config.ts":          "",
	})
	template := tree(t, map[string]string{
		"package.json":            "{}",
		"bun.lock":                "{}",
		"bun.nix":                 "{}",
		"nuxt.config.ts":          "",
		"content.config.ts":       "",
		"app/assets/css/site.css": "",
		"node_modules/x/y.js":     "",
		".nuxt/gen.ts":            "",
	})
	specimen := tree(t, map[string]string{
		"docyard.toml":     "",
		"content/index.md": "",
		"api/x.docs.json":  "{}",
		"README.md":        "",
	})
	sample := tree(t, map[string]string{
		"docyard.toml":                  "",
		"content/1.guide/2.elements.md": "",
		"api/s.docs.json":               "{}",
		"source/s/__init__.py":          "",
	})
	demo := tree(t, map[string]string{
		"public/references.bib":  "",
		"content/components.md":  "",
		"content/blog/post.md":   "",
		"content/legal/terms.md": "",
		"content/benchmarks.md":  "",
		"public/image.svg":       "",
		"public/benchmarks.json": "",
	})
	return sources{theme: theme, template: template, specimen: specimen, sample: sample, demo: demo, demoPages: same("content/components.md", "content/blog", "content/legal", "public/image.svg"), sampleFiles: []string{"public/image.svg", "public/references.bib"}}
}

func TestPackShipsWhatThePackagesPublish(t *testing.T) {
	src := fixture(t)
	archive, err := pack(src)
	if err != nil {
		t.Fatal(err)
	}
	got := names(t, archive)
	want := []string{
		"app/assets/css/site.css",
		"bun.lock",
		"content.config.ts",
		"nuxt.config.ts",
		"package.json",
		"sample/api/s.docs.json",
		"sample/content/1.guide/2.elements.md",
		"sample/docyard.toml",
		"sample/public/image.svg",
		"sample/public/references.bib",
		"specimen/api/x.docs.json",
		"specimen/content/blog/post.md",
		"specimen/content/components.md",
		"specimen/content/index.md",
		"specimen/content/legal/terms.md",
		"specimen/docyard.toml",
		"specimen/public/image.svg",
		"theme/app/app.vue",
		"theme/app/utils/x.ts",
		"theme/designs/buoy/DESIGN.md",
		"theme/nuxt.config.ts",
		"theme/package.json",
	}
	if !slices.Equal(got, want) {
		t.Errorf("archive holds\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestPackIsReproducible(t *testing.T) {
	src := fixture(t)
	a, err := pack(src)
	if err != nil {
		t.Fatal(err)
	}
	later := filepath.Join(src.theme, "nuxt.config.ts")
	if err := os.Chmod(later, 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := pack(src)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Error("two packs of the same content differ")
	}
}

func TestPackFailsWhenAListedEntryIsMissing(t *testing.T) {
	src := fixture(t)
	if err := os.Remove(filepath.Join(src.theme, "nuxt.config.ts")); err != nil {
		t.Fatal(err)
	}
	if _, err := pack(src); err == nil || !strings.Contains(err.Error(), "nuxt.config.ts") {
		t.Fatalf("want an error naming nuxt.config.ts, got %v", err)
	}
}

func TestPackFailsWithoutALockfile(t *testing.T) {
	src := fixture(t)
	if err := os.Remove(filepath.Join(src.template, "bun.lock")); err != nil {
		t.Fatal(err)
	}
	if _, err := pack(src); err == nil || !strings.Contains(err.Error(), "bun.lock") {
		t.Fatalf("want an error naming bun.lock, got %v", err)
	}
}

// read returns the body of one file of the archive.
func read(t *testing.T, archive []byte, name string) string {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			t.Fatalf("no %s in the archive", name)
		}
		if err != nil {
			t.Fatal(err)
		}
		if hdr.Name == name {
			b, err := io.ReadAll(tr)
			if err != nil {
				t.Fatal(err)
			}
			return string(b)
		}
	}
}

func TestPackMovesDemoPagesAndTheirLinks(t *testing.T) {
	src := fixture(t)
	body := "See [the post](/blog/post), [quarto](/quarto#top), and [paper](/papers/one).\n" +
		"hero:\n  links:\n    - to: /components\n    - to: \"/elsewhere\"\n"
	for name, content := range map[string]string{
		"content/components.md": body,
		"content/quarto.qmd":    "",
		"content/papers/one.md": "",
		"content/blog/post.md":  "",
	} {
		path := filepath.Join(src.demo, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	src.demoPages = []demoPage{
		{src: "content/components.md", dst: "content/1.guide/1.elements/components.md"},
		{src: "content/quarto.qmd", dst: "content/1.guide/2.authoring/quarto.qmd"},
		{src: "content/papers", dst: "content/1.guide/4.papers"},
		{src: "content/blog"},
	}
	archive, err := pack(src)
	if err != nil {
		t.Fatal(err)
	}
	got := names(t, archive)
	for _, want := range []string{
		"specimen/content/1.guide/1.elements/components.md",
		"specimen/content/1.guide/2.authoring/quarto.qmd",
		"specimen/content/1.guide/4.papers/one.md",
		"specimen/content/blog/post.md",
	} {
		if !slices.Contains(got, want) {
			t.Errorf("archive lacks %s", want)
		}
	}
	if slices.Contains(got, "specimen/content/components.md") {
		t.Error("a moved page is also kept at its old place")
	}
	moved := read(t, archive, "specimen/content/1.guide/1.elements/components.md")
	for _, want := range []string{
		"](/blog/post)",
		"](/guide/authoring/quarto#top)",
		"](/guide/papers/one)",
		"to: /guide/elements/components\n",
		`to: "/elsewhere"`,
	} {
		if !strings.Contains(moved, want) {
			t.Errorf("moved page lacks %q:\n%s", want, moved)
		}
	}
}
