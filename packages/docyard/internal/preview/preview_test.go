package preview

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func site(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{
		"index.html":        "home",
		"guide.html":        "guide page",
		"guide/_payload":    "payload",
		"blog/index.html":   "blog index",
		"404.html":          "not here",
		"_nuxt/app.js":      "js",
		"../secret-sibling": "secret",
	} {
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

func get(t *testing.T, h http.Handler, path string) (int, string, http.Header) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	b, _ := io.ReadAll(rec.Body)
	return rec.Code, string(b), rec.Header()
}

// Pages are addressed without ".html", as static hosts serve them.
func TestHandlerServesCleanURLsUnderTheBasePath(t *testing.T) {
	h := Handler(site(t), "/docs/")
	for path, want := range map[string]string{
		"/docs/":             "home",
		"/docs/guide":        "guide page",
		"/docs/guide?x=1":    "guide page",
		"/docs/blog":         "blog index",
		"/docs/_nuxt/app.js": "js",
	} {
		if code, body, _ := get(t, h, path); code != 200 || body != want {
			t.Errorf("GET %s = %d %q, want 200 %q", path, code, body, want)
		}
	}
	if code, body, _ := get(t, h, "/docs/missing"); code != 404 || body != "not here" {
		t.Errorf("missing page = %d %q", code, body)
	}
	if code, _, header := get(t, h, "/"); code != 302 || header.Get("Location") != "/docs/" {
		t.Errorf("root = %d %q, want a redirect to the base path", code, header.Get("Location"))
	}
	if code, body, _ := get(t, h, "/docs/../secret-sibling"); body == "secret" {
		t.Errorf("served a file outside the site (%d)", code)
	}
}

func TestHandlerAtTheRoot(t *testing.T) {
	h := Handler(site(t), "/")
	if code, body, _ := get(t, h, "/guide"); code != 200 || body != "guide page" {
		t.Errorf("= %d %q", code, body)
	}
}

// An address with a trailing slash names a directory's index, which a static
// host looks up before a file of the same name: an API version's index
// (v1/index.html) and an item named index (v1/index/index.html) are two
// pages.
func TestHandlerServesADirectoryIndexAtTheSlash(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"api/x/v1/index.html":       "version index",
		"api/x/v1/index/index.html": "item named index",
		"guide.html":                "guide page",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h := Handler(dir, "/")
	for path, want := range map[string]string{
		"/api/x/v1/":       "version index",
		"/api/x/v1":        "version index",
		"/api/x/v1/index/": "item named index",
		"/guide/":          "guide page",
	} {
		if code, body, _ := get(t, h, path); code != 200 || body != want {
			t.Errorf("GET %s = %d %q, want 200 %q", path, code, body, want)
		}
	}
}
