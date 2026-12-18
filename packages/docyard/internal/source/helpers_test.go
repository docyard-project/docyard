package source

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// entry is one file of a test archive; a name ending in "/" is a directory,
// and link makes it a symbolic link to that target.
type entry struct {
	name, body, link string
	mode             int64
}

func files(m map[string]string) []entry {
	var out []entry
	for name, body := range m {
		out = append(out, entry{name: name, body: body})
	}
	return out
}

func tarball(t *testing.T, entries []entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		h := &tar.Header{Name: e.name, Mode: e.mode}
		switch {
		case e.link != "":
			h.Typeflag, h.Linkname = tar.TypeSymlink, e.link
		case strings.HasSuffix(e.name, "/"):
			h.Typeflag = tar.TypeDir
		default:
			h.Typeflag, h.Size = tar.TypeReg, int64(len(e.body))
		}
		if h.Mode == 0 {
			h.Mode = 0o644
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func zipball(t *testing.T, entries []entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sha256hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// server is a test registry: fixed responses by path, and a count of the
// requests it served.
type server struct {
	*httptest.Server
	mu       sync.Mutex
	routes   map[string]route
	requests []string
}

type route struct {
	body        []byte
	contentType string
}

func newServer(t *testing.T) *server {
	s := &server{routes: map[string]route{}}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests = append(s.requests, r.URL.EscapedPath())
		rt, ok := s.routes[r.URL.EscapedPath()]
		s.mu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		if rt.contentType != "" {
			w.Header().Set("Content-Type", rt.contentType)
		}
		w.Write(rt.body)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *server) handle(path string, body []byte) { s.handleType(path, "", body) }

func (s *server) handleType(path, contentType string, body []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.routes[path] = route{body, contentType}
}

func (s *server) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.requests)
}

// since lists the paths requested after the first n requests.
func (s *server) since(n int) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.requests[n:])
}

// wantChecksum checks the checksum a registry fetch reports
// and the one the cache keeps beside the release.
func wantChecksum(t *testing.T, f Fetched, want string) {
	t.Helper()
	if f.Checksum != want {
		t.Errorf("Checksum %q, want %q", f.Checksum, want)
	}
	if got := strings.TrimSpace(read(t, f.Top+".checksum")); got != want {
		t.Errorf("the cache keeps the checksum %q, want %q", got, want)
	}
}

// refetchesOnlyTheChecksum checks that a cached release whose checksum file
// is missing, or holds no checksum, reports the checksum after asking the
// registry for its metadata alone (the paths in metadata), and keeps it again,
// so the fetch after that asks nothing. fetch fetches the release.
func refetchesOnlyTheChecksum(t *testing.T, s *server, fetch func() (Fetched, error), want string, metadata ...string) {
	t.Helper()
	first, err := fetch()
	if err != nil {
		t.Fatal(err)
	}
	sidecar := first.Top + ".checksum"
	for name, damage := range map[string]func(){
		"missing": func() { os.Remove(sidecar) },
		"garbled": func() { os.WriteFile(sidecar, []byte("sha256:xyz\n"), 0o644) },
		"empty":   func() { os.WriteFile(sidecar, nil, 0o644) },
	} {
		damage()
		before := s.count()
		f, err := fetch()
		if err != nil {
			t.Fatalf("%s checksum file: %v", name, err)
		}
		if got := s.since(before); !slices.Equal(got, metadata) {
			t.Errorf("%s checksum file: requested %q, want the metadata %q alone", name, got, metadata)
		}
		wantChecksum(t, f, want)
		before = s.count()
		if f, err = fetch(); err != nil || f.Checksum != want || s.count() != before {
			t.Errorf("%s checksum file, after it was kept again: Checksum %q, %v, %d requests", name, f.Checksum, err, s.count()-before)
		}
	}
}

// setVar replaces a package variable for the duration of a test.
func setVar[T any](t *testing.T, p *T, v T) {
	old := *p
	*p = v
	t.Cleanup(func() { *p = old })
}

func needGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
}

// gitRun runs git in dir with a fixed identity and no user configuration.
func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// commit writes files into the repository and commits them.
func commit(t *testing.T, dir string, m map[string]string, msg string) string {
	t.Helper()
	for name, body := range m {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "commit", "-q", "-m", msg)
	return gitRun(t, dir, "rev-parse", "HEAD")
}

func newRepo(t *testing.T) string {
	t.Helper()
	needGit(t)
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "-b", "main")
	return dir
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func wantErr(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("got no error, want one containing %q", parts)
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("error %q does not contain %q", err, p)
		}
	}
}

// noTemp checks that the cache holds no leftover temporary files.
func noTemp(t *testing.T, cache string) {
	t.Helper()
	filepath.WalkDir(cache, func(p string, d os.DirEntry, err error) error {
		if err == nil && strings.HasPrefix(d.Name(), ".tmp-") {
			t.Errorf("leftover temporary %s", p)
		}
		return nil
	})
}
