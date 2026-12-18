package contentfile

import (
	"slices"
	"testing"
)

func TestExtensions(t *testing.T) {
	want := []string{".ipynb", ".markdoc", ".md", ".mdoc", ".qmd"}
	if got := Extensions(); !slices.Equal(got, want) {
		t.Errorf("Extensions() = %v, want %v", got, want)
	}
	for _, ext := range want {
		if !IsPage(ext) {
			t.Errorf("IsPage(%q) = false", ext)
		}
	}
	for _, ext := range []string{"", ".txt", ".MD", "md"} {
		if IsPage(ext) {
			t.Errorf("IsPage(%q) = true", ext)
		}
	}
}

func TestWithoutOrder(t *testing.T) {
	for name, want := range map[string]string{
		"2.docs":     "docs",
		"10.guide":   "guide",
		"docs":       "docs",
		"1.2.x":      "2.x",
		"v1.docs":    "v1.docs",
		"2docs":      "2docs",
		"3.index.md": "index.md",
	} {
		if got := WithoutOrder(name); got != want {
			t.Errorf("WithoutOrder(%q) = %q, want %q", name, got, want)
		}
	}
}
