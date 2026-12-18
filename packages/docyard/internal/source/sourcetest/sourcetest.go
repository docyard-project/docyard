// Package sourcetest serves a package registry for the tests of packages
// that fetch sources: fixed answers by path, a record of the requests, and
// PyPI releases built from a few files. Only test files import it.
//
// A test points the registry address it needs at the server with Point.
// The package imports package source, for NewTLS, so the tests inside
// package source cannot use it.
package sourcetest

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/source"
)

// Registry is a test registry server.
type Registry struct {
	*httptest.Server
	mu       sync.Mutex
	routes   map[string][]byte
	failing  map[string]bool
	requests []string
	// pypi holds the files of each PyPI release, by project and version.
	pypi map[string]map[string][]pypiFile
}

type pypiFile struct {
	Filename    string            `json:"filename"`
	URL         string            `json:"url"`
	PackageType string            `json:"packagetype"`
	Digests     map[string]string `json:"digests"`
	Yanked      bool              `json:"yanked"`
}

// New starts a registry that answers 404 to every path until one is handled.
// It stops when the test ends.
func New(t testing.TB) *Registry {
	t.Helper()
	return start(t, httptest.NewServer)
}

// NewTLS starts a registry as New does, at an https address, and sets
// source.HTTPClient to a client that trusts the server's certificate until
// the test ends.
func NewTLS(t testing.TB) *Registry {
	t.Helper()
	r := start(t, httptest.NewTLSServer)
	old := source.HTTPClient
	source.HTTPClient = r.Client()
	t.Cleanup(func() { source.HTTPClient = old })
	return r
}

func start(t testing.TB, serve func(http.Handler) *httptest.Server) *Registry {
	r := &Registry{routes: map[string][]byte{}, failing: map[string]bool{}, pypi: map[string]map[string][]pypiFile{}}
	r.Server = serve(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		path := req.URL.EscapedPath()
		r.mu.Lock()
		r.requests = append(r.requests, path)
		body, ok := r.routes[path]
		failing := r.failing[path]
		r.mu.Unlock()
		switch {
		case failing:
			http.Error(w, "the registry failed", http.StatusInternalServerError)
		case !ok:
			http.NotFound(w, req)
		default:
			w.Write(body)
		}
	}))
	t.Cleanup(r.Close)
	return r
}

// Point sets the registry address *addr (such as source.PyPIURL) to the
// server until the test ends.
func (r *Registry) Point(t testing.TB, addr *string) {
	t.Helper()
	old := *addr
	*addr = r.URL
	t.Cleanup(func() { *addr = old })
}

// Handle answers path, as escaped in the request, with body.
func (r *Registry) Handle(path string, body []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.routes[path] = body
}

// Fail answers path with 500 Internal Server Error from now on.
func (r *Registry) Fail(path string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failing[path] = true
}

// Requests lists the escaped paths requested so far, in order.
func (r *Registry) Requests() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.requests)
}

// PyPIListing is the path of the PyPI JSON document that lists a project's
// releases.
func PyPIListing(project string) string { return "/pypi/" + project + "/json" }

// PyPIWheel adds a pure-Python wheel holding files (by path in the wheel) to
// the release version of the PyPI project, and returns the wheel's checksum,
// "sha256:<hex>". project is written as PyPI normalizes it.
func (r *Registry) PyPIWheel(t testing.TB, project, version string, files map[string]string) string {
	t.Helper()
	return r.addPyPIFile(project, version, project+"-"+version+"-py3-none-any.whl", "bdist_wheel", zipped(t, files))
}

// zipped is a zip archive holding files.
func zipped(t testing.TB, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range sortedKeys(files) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(files[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// PyPICompiledWheel adds a wheel for one platform holding files to the release
// version of the PyPI project, and returns its checksum, "sha256:<hex>".
func (r *Registry) PyPICompiledWheel(t testing.TB, project, version string, files map[string]string) string {
	t.Helper()
	return r.addPyPIFile(project, version, project+"-"+version+"-cp312-cp312-manylinux_2_17_x86_64.whl", "bdist_wheel", zipped(t, files))
}

// PyPISdist adds a source distribution holding files (by path below the
// sdist's top directory) to the release version of the PyPI project, and
// returns its checksum, "sha256:<hex>".
func (r *Registry) PyPISdist(t testing.TB, project, version string, files map[string]string) string {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	top := project + "-" + version + "/"
	for _, name := range sortedKeys(files) {
		body := files[name]
		h := &tar.Header{Name: top + name, Mode: 0o644, Typeflag: tar.TypeReg, Size: int64(len(body))}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return r.addPyPIFile(project, version, project+"-"+version+".tar.gz", "sdist", buf.Bytes())
}

// addPyPIFile serves a file of a release, and the release's and the
// project's JSON documents with it.
func (r *Registry) addPyPIFile(project, version, filename, kind string, body []byte) string {
	sum := sha256.Sum256(body)
	digest := hex.EncodeToString(sum[:])
	path := "/files/" + filename
	r.Handle(path, body)

	r.mu.Lock()
	releases := r.pypi[project]
	if releases == nil {
		releases = map[string][]pypiFile{}
		r.pypi[project] = releases
	}
	releases[version] = append(releases[version], pypiFile{
		Filename: filename, URL: r.URL + path, PackageType: kind, Digests: map[string]string{"sha256": digest},
	})
	release, _ := json.Marshal(map[string]any{"info": map[string]any{"name": project, "version": version}, "urls": releases[version]})
	listing, _ := json.Marshal(map[string]any{"info": map[string]any{"name": project}, "releases": releases})
	r.mu.Unlock()

	r.Handle("/pypi/"+project+"/"+version+"/json", release)
	r.Handle(PyPIListing(project), listing)
	return "sha256:" + digest
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
