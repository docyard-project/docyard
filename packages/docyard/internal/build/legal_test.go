package build

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/site"
)

func TestLegalPagesGoToGeneratedContentOnly(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "LICENSE"), []byte("the terms"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &config.Project{Root: root, Config: &config.Config{
		Site:   config.Site{Content: "docs"},
		Render: config.Render{Mode: "static", Target: "node"},
		Search: config.Search{Backend: "pagefind"},
		Legal:  config.Legal{License: config.LegalLicense{Page: true}, Cookies: config.LegalCookies{Policy: true, Contact: "privacy@example.org"}},
	}}
	if err := writeLegal(p, Options{}); err != nil {
		t.Fatal(err)
	}
	gen := site.GeneratedContentDir(root)
	license, err := os.ReadFile(filepath.Join(gen, "legal", "license.md"))
	if err != nil || !strings.Contains(string(license), base64.StdEncoding.EncodeToString([]byte("the terms"))) {
		t.Errorf("license page does not carry the license text: %v\n%s", err, license)
	}
	cookies, err := os.ReadFile(filepath.Join(gen, "legal", "cookies.md"))
	if err != nil || !strings.Contains(string(cookies), "privacy@example.org") {
		t.Errorf("cookie policy: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "legal")); err == nil {
		t.Error("the project's content directory was written to")
	}
	if !strings.Contains(gen, filepath.Join(".docyard", "generated")) {
		t.Errorf("generated pages are not in the workspace directory: %s", gen)
	}
}

func TestTurningThePagesOffRemovesThem(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "LICENSE"), []byte("the terms"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &config.Project{Root: root, Config: &config.Config{Legal: config.Legal{License: config.LegalLicense{Page: true}}}}
	if err := writeLegal(p, Options{}); err != nil {
		t.Fatal(err)
	}
	page := filepath.Join(site.GeneratedContentDir(root), "legal", "license.md")
	if _, err := os.Stat(page); err != nil {
		t.Fatalf("the first build writes the page: %v", err)
	}
	p.Config.Legal.License.Page = false
	if err := writeLegal(p, Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(page); err == nil {
		t.Error("a page turned off must not stay on the site")
	}
}

func TestFontsHostFollowsTheConfiguredLink(t *testing.T) {
	t.Setenv("DOCYARD_THEME_FONTS_LINK", "")
	cases := map[string]string{
		"": "fonts.googleapis.com",
		"https://fonts.example.org/css2?family=Inter": "fonts.example.org",
		"/fonts/inter.css":                            "",
	}
	for link, want := range cases {
		c := &config.Config{Env: map[string]string{"DOCYARD_THEME_FONTS_LINK": link}}
		if got := fontsHost(c); got != want {
			t.Errorf("fontsHost(%q) = %q, want %q", link, got, want)
		}
	}
}

func TestLegalPagesAreOffWhenDisabled(t *testing.T) {
	root := t.TempDir()
	p := &config.Project{Root: root, Config: &config.Config{Legal: config.Legal{}}}
	if err := writeLegal(p, Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(site.GeneratedContentDir(root)); err == nil {
		t.Error("nothing is generated when every legal page is off")
	}
}
