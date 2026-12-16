package landing

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCheckRejectsTheCenteredHero(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "index.md", "---\nhero:\n  variant: centered\n---\n\n# Home\n")
	err := Check(dir)
	if err == nil {
		t.Fatal("Check accepted hero.variant centered")
	}
	for _, want := range []string{"index.md", `"centered" was removed`, `"standard"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestCheckRejectsAnUnknownHero(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "index.qmd", "---\nhero:\n  variant: wide\n---\n")
	err := Check(dir)
	if err == nil || !strings.Contains(err.Error(), "standard, featured, minimal, search, none") {
		t.Fatalf("Check(%q) = %v, want an error that lists the layouts", "wide", err)
	}
}

func TestCheckAcceptsTheLayouts(t *testing.T) {
	for _, body := range []string{
		"# Home\n",
		"---\ntitle: Home\n---\n",
		"---\nhero:\n  variant: standard\n---\n",
		"---\nhero:\n  variant: featured\n  terminal: \"npm i x\"\n---\n",
		"---\nhero:\n  variant: minimal\n---\n",
		"---\nhero:\n  variant: search\n---\n",
		"---\nhero:\n  variant: none\n---\n",
	} {
		dir := t.TempDir()
		write(t, dir, "index.md", body)
		if err := Check(dir); err != nil {
			t.Errorf("Check(%q) = %v", body, err)
		}
	}
}

func TestCheckWithoutALandingPage(t *testing.T) {
	if err := Check(t.TempDir()); err != nil {
		t.Fatalf("Check of a directory without index page = %v", err)
	}
}
