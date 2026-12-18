package source

import (
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRedirectAwayFromHTTPSIsRefused(t *testing.T) {
	plain := newServer(t)
	plain.handle("/doc.json", []byte(`{}`))
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/same":
			http.Redirect(w, r, "/doc.json", http.StatusFound)
		case "/doc.json":
			w.Write([]byte(`{"ok": true}`))
		default:
			http.Redirect(w, r, plain.URL+"/doc.json", http.StatusFound)
		}
	}))
	t.Cleanup(secure.Close)
	// The test server's certificate is trusted, and the redirect policy kept.
	c := *httpClient
	c.Transport = secure.Client().Transport
	setVar(t, &httpClient, &c)

	_, err := get(secure.URL + "/away")
	wantErr(t, err, plain.URL+"/doc.json", "not https")
	if plain.count() != 0 {
		t.Errorf("the plain http server was asked %d times", plain.count())
	}
	if b, err := get(secure.URL + "/same"); err != nil || string(b) != `{"ok": true}` {
		t.Errorf("a redirect that stays on https: got %q, %v", b, err)
	}
}

func TestDownloadsAreLimited(t *testing.T) {
	s := newServer(t)
	s.handle("/big", []byte(strings.Repeat("x", 100)))
	s.handle("/small", []byte("tiny"))
	setVar(t, &httpClient, s.Client())
	setVar(t, &maxDownload, 64)
	setVar(t, &maxDocument, 32)
	dir := t.TempDir()

	_, _, err := download(s.URL+"/big", dir, sha256.New())
	wantErr(t, err, s.URL+"/big", "larger than 64 bytes")
	noTemp(t, dir)
	file, _, err := download(s.URL+"/small", dir, sha256.New())
	if err != nil || read(t, file) != "tiny" {
		t.Errorf("a small download: %v", err)
	}

	_, err = get(s.URL + "/big")
	wantErr(t, err, s.URL+"/big", "larger than 32 bytes")

	setVar(t, &NPMURL, s.URL)
	s.handle("/big-pkg", []byte(`{"versions": {}, "pad": "`+strings.Repeat("x", 64)+`"}`))
	_, err = npmRefs(Spec{Kind: KindNPM, Name: "big-pkg"})
	wantErr(t, err, "npm:big-pkg", "larger than 32 bytes")

	_, err = Fetch(Spec{Kind: KindHTTPS, URL: s.URL + "/big.json"}, "", "openapi", "", t.TempDir())
	wantErr(t, err, "404")
	s.handle("/big.json", []byte(strings.Repeat(" ", 40)+"{}"))
	cache := t.TempDir()
	_, err = Fetch(Spec{Kind: KindHTTPS, URL: s.URL + "/big.json"}, "", "openapi", "", cache)
	wantErr(t, err, s.URL+"/big.json", "larger than 32 bytes")
	noTemp(t, cache)
}

func TestCachedRemovesStaleTemporaries(t *testing.T) {
	cache := t.TempDir()
	stale := filepath.Join(cache, ".tmp-123")
	live := filepath.Join(cache, ".tmp-456")
	staleFile := filepath.Join(cache, ".tmp-download-789")
	for _, d := range []string{stale, live} {
		if err := os.MkdirAll(filepath.Join(d, "sub"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(staleFile, []byte("half"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * time.Hour)
	for _, p := range []string{stale, staleFile} {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	recent := time.Now().Add(-time.Minute)
	if err := os.Chtimes(live, recent, recent); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(cache, "done"), 0o755); err != nil {
		t.Fatal(err)
	}
	// The entry exists already, so nothing is fetched, but the cache is used.
	if err := cached(filepath.Join(cache, "done"), func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{stale, staleFile} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Errorf("%s is older than an hour and should be gone", filepath.Base(p))
		}
	}
	if _, err := os.Stat(live); err != nil {
		t.Errorf("a temporary a running fetch may still use was removed: %v", err)
	}
}

func TestLimitErrorsNameTheSource(t *testing.T) {
	s := newServer(t)
	setVar(t, &CratesIndexURL, s.URL)
	setVar(t, &NPMURL, s.URL)
	crate := tarball(t, files(map[string]string{"demo-1.0.0/Cargo.toml": "[package]", "demo-1.0.0/src/lib.rs": strings.Repeat("/", 100)}))
	cratesIndex(t, s, "demo", s.URL+"/dl", map[string]any{"vers": "1.0.0", "cksum": sha256hex(crate)})
	s.handle("/dl/demo/1.0.0/download", crate)
	npmPackage(t, s, "lib", map[string][]byte{"1.0.0": npmTarball(t, `{"types": "index.d.ts"}`, map[string]string{"index.d.ts": strings.Repeat("/", 100)})}, nil)
	cache := t.TempDir()

	setVar(t, &maxArchiveSize, 50)
	_, err := Fetch(Spec{Kind: KindCrates, Name: "demo"}, "1.0.0", "rust", "", cache)
	wantErr(t, err, "crates:demo@1.0.0", "more than 50 bytes")
	_, err = Fetch(Spec{Kind: KindNPM, Name: "lib"}, "1.0.0", "typescript", "", cache)
	wantErr(t, err, "npm:lib@1.0.0", "more than 50 bytes")

	setVar(t, &maxDownload, 20)
	_, err = Fetch(Spec{Kind: KindCrates, Name: "demo"}, "1.0.0", "rust", "", cache)
	wantErr(t, err, "crates:demo@1.0.0", "larger than 20 bytes")
	noTemp(t, cache)
}

// When another run publishes the release between this run's check and its
// moving the old entry aside, the other run's entry stays where its reader
// found it.
func TestPublishKeepsAnEntryAnotherRunPublished(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "1.0")
	sum := "sha256:" + sha256hex([]byte("release"))
	entry := func(path, marker string) {
		if err := os.MkdirAll(filepath.Join(path, "tree"), 0o755); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(path, "tree", marker), nil, 0o644)
		os.WriteFile(filepath.Join(path, "checksum"), []byte(sum+"\n"), 0o644)
	}
	// A tree kept by Docyard 1.0.7 is in the way.
	if err := os.MkdirAll(filepath.Join(dir, "old"), 0o755); err != nil {
		t.Fatal(err)
	}
	ours := filepath.Join(parent, "ours")
	entry(ours, "ours")
	setVar(t, &moveAside, func(from, to string) error {
		os.RemoveAll(from)
		entry(from, "theirs")
		return os.Rename(from, to)
	})
	if err := publish(ours, dir, sum); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tree", "theirs")); err != nil {
		t.Errorf("the entry another run published was replaced: %v", err)
	}
	noTemp(t, parent)
}
