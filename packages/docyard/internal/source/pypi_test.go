package source

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type pypiFile struct {
	Filename    string            `json:"filename"`
	URL         string            `json:"url"`
	PackageType string            `json:"packagetype"`
	Digests     map[string]string `json:"digests"`
	Yanked      bool              `json:"yanked"`
}

// pypiRelease serves a release of the package whose files are the given
// archives, by filename.
func pypiRelease(t *testing.T, s *server, name, version string, archives map[string][]byte, sums map[string]string) {
	var urls []pypiFile
	for _, fn := range sortedKeys(archives) {
		kind := "sdist"
		if filepath.Ext(fn) == ".whl" {
			kind = "bdist_wheel"
		}
		sum := sha256hex(archives[fn])
		if s, ok := sums[fn]; ok {
			sum = s
		}
		path := "/files/" + fn
		s.handle(path, archives[fn])
		urls = append(urls, pypiFile{Filename: fn, URL: s.URL + path, PackageType: kind, Digests: map[string]string{"sha256": sum}})
	}
	b, _ := json.Marshal(map[string]any{"info": map[string]any{"name": name, "version": version}, "urls": urls})
	s.handle("/pypi/"+name+"/"+version+"/json", b)
}

func sortedKeys[V any](m map[string]V) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func TestRefsPyPI(t *testing.T) {
	s := newServer(t)
	setVar(t, &PyPIURL, s.URL)
	s.handle("/pypi/demo/json", []byte(`{"releases": {
		"1.0": [{"yanked": false}],
		"1.1": [{"yanked": true}],
		"1.2": [{"yanked": true}, {"yanked": false}],
		"2.0rc1": [],
		"2.0": [{"yanked": false}]}}`))
	got, err := Refs(Spec{Kind: KindPyPI, Name: "demo"}, "")
	if err != nil {
		t.Fatal(err)
	}
	wantRefs(t, got, []Ref{{Name: "1.0"}, {Name: "1.2"}, {Name: "2.0"}})

	_, err = Refs(Spec{Kind: KindPyPI, Name: "absent"}, "")
	wantErr(t, err, "pypi:absent", "not found")
}

func TestFetchPyPIPureWheel(t *testing.T) {
	s := newServer(t)
	setVar(t, &PyPIURL, s.URL)
	pure := zipball(t, files(map[string]string{"demo/__init__.py": "x = 1", "demo-1.0.dist-info/METADATA": ""}))
	compiled := zipball(t, files(map[string]string{"demo/_c.cpython-312-x86_64-linux-gnu.so": ""}))
	pypiRelease(t, s, "demo", "1.0", map[string][]byte{
		"demo-1.0-cp312-cp312-manylinux_2_17_x86_64.whl": compiled,
		"demo-1.0-py3-none-any.whl":                      pure,
		"demo-1.0.tar.gz":                                tarball(t, files(map[string]string{"demo-1.0/demo/__init__.py": "sdist"})),
	}, nil)
	cache := t.TempDir()
	f, err := Fetch(Spec{Kind: KindPyPI, Name: "demo", Sub: "demo"}, "1.0", "python", "", cache)
	if err != nil {
		t.Fatal(err)
	}
	if f.Path != filepath.Join(f.Root, "demo") || read(t, filepath.Join(f.Path, "__init__.py")) != "x = 1" || f.Rev != "" {
		t.Errorf("got %+v", f)
	}
	// The checksum is that of the file read: the pure wheel.
	wantChecksum(t, f, "sha256:"+sha256hex(pure))
	noTemp(t, cache)

	// A second fetch reads the cache, checksum included, without asking the registry.
	before := s.count()
	f, err = Fetch(Spec{Kind: KindPyPI, Name: "demo"}, "1.0", "python", "", cache)
	if err != nil {
		t.Fatal(err)
	}
	if s.count() != before {
		t.Errorf("a cached release made %d requests", s.count()-before)
	}
	wantChecksum(t, f, "sha256:"+sha256hex(pure))
}

// The checksum is the digest of the download, in lowercase,
// whatever case the registry writes it in.
// A cached release without its checksum is downloaded again.
func TestFetchPyPIChecksum(t *testing.T) {
	s := newServer(t)
	setVar(t, &PyPIURL, s.URL)
	wheel := zipball(t, files(map[string]string{"demo/__init__.py": ""}))
	pypiRelease(t, s, "demo", "1.0", map[string][]byte{"demo-1.0-py3-none-any.whl": wheel},
		map[string]string{"demo-1.0-py3-none-any.whl": strings.ToUpper(sha256hex(wheel))})
	cache := t.TempDir()
	fetch := func() (Fetched, error) { return Fetch(Spec{Kind: KindPyPI, Name: "demo"}, "1.0", "python", "", cache) }
	f, err := fetch()
	if err != nil {
		t.Fatal(err)
	}
	want := "sha256:" + sha256hex(wheel)
	wantChecksum(t, f, want)
	redownloadsWithoutTheChecksum(t, s, fetch, want, "/files/demo-1.0-py3-none-any.whl")
	noTemp(t, cache)

	// A digest that is not one fails, and nothing is kept.
	pypiRelease(t, s, "demo", "1.0", map[string][]byte{"demo-1.0-py3-none-any.whl": wheel},
		map[string]string{"demo-1.0-py3-none-any.whl": "abc"})
	fresh := t.TempDir()
	_, err = Fetch(Spec{Kind: KindPyPI, Name: "demo"}, "1.0", "python", "", fresh)
	wantErr(t, err, "pypi:demo@1.0", `"abc"`, "not a sha256 digest")
	if _, statErr := os.Stat(filepath.Join(fresh, "pypi", "demo", "1.0")); statErr == nil {
		t.Error("a release whose digest is not one was kept")
	}
}

// Without network access, a release the cache does not hold with its
// checksum fails, naming the fix: a release cached by Docyard 1.0.7 or
// earlier, or none at all. A registry that answers is not offline.
func TestFetchOfflineNamesTheFix(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	for _, tc := range []struct {
		spec              Spec
		language, dir     string
		addr              *string
		registry, version string
	}{
		{Spec{Kind: KindPyPI, Name: "demo"}, "python", "pypi/demo", &PyPIURL, "PyPI", "1.0"},
		{Spec{Kind: KindNPM, Name: "demo"}, "typescript", "npm/demo", &NPMURL, "npm", "1.0.0"},
		{Spec{Kind: KindCrates, Name: "demo"}, "rust", "crates/demo", &CratesIndexURL, "crates.io", "1.0.0"},
	} {
		t.Run(tc.registry, func(t *testing.T) {
			name := tc.spec.String() + "@" + tc.version
			setVar(t, tc.addr, closed.URL)
			old := t.TempDir()
			if err := os.MkdirAll(filepath.Join(old, filepath.FromSlash(tc.dir), tc.version, "demo"), 0o755); err != nil {
				t.Fatal(err)
			}
			_, err := Fetch(tc.spec, tc.version, tc.language, "", old)
			wantErr(t, err, name, "run once with network access", "Docyard 1.0.7")
			_, err = Fetch(tc.spec, tc.version, tc.language, "", t.TempDir())
			wantErr(t, err, name, "run once with network access")
			if strings.Contains(err.Error(), "1.0.7") {
				t.Errorf("an empty cache is said to hold an old entry: %q", err)
			}

			// A registry that answers, or redirects to an address that is
			// refused, is reachable.
			redirect := httptest.NewServer(http.RedirectHandler("http://example.invalid/x", http.StatusFound))
			t.Cleanup(redirect.Close)
			for _, tr := range []struct{ url, want string }{
				{newServer(t).URL, "not found on " + tc.registry},
				{redirect.URL, "not https"},
			} {
				setVar(t, tc.addr, tr.url)
				_, err := Fetch(tc.spec, tc.version, tc.language, "", old)
				wantErr(t, err, name, tr.want)
				if strings.Contains(err.Error(), "network access") {
					t.Errorf("a registry that answers %q is called unreachable", err)
				}
			}
		})
	}
}

func TestFetchPyPICompiledWheel(t *testing.T) {
	s := newServer(t)
	setVar(t, &PyPIURL, s.URL)
	pypiRelease(t, s, "fast", "1.0", map[string][]byte{
		"fast-1.0-cp312-cp312-manylinux_2_17_x86_64.whl": zipball(t, files(map[string]string{
			"fast/__init__.py":                            "",
			"fast/_core.cpython-312-x86_64-linux-gnu.so":  "",
			"fast/_core.pyi":                              "",
			"fast/_speed.cpython-312-x86_64-linux-gnu.so": "",
			"fast/ext/__init__.pyd":                       "",
		})),
	}, nil)
	_, err := Fetch(Spec{Kind: KindPyPI, Name: "fast"}, "1.0", "python", "", t.TempDir())
	wantErr(t, err, "pypi:fast@1.0", "without a .pyi stub", "fast/_speed", "fast/ext/__init__")
	if err != nil && strings.Contains(err.Error(), "fast/_core.") {
		t.Errorf("error lists fast/_core, which has a stub: %v", err)
	}

	pypiRelease(t, s, "stubbed", "1.0", map[string][]byte{
		"stubbed-1.0-cp312-cp312-win_amd64.whl": zipball(t, files(map[string]string{
			"stubbed/_core.cp312-win_amd64.pyd": "",
			"stubbed/_core.pyi":                 "",
			"stubbed/__init__.py":               "",
		})),
	}, nil)
	if _, err := Fetch(Spec{Kind: KindPyPI, Name: "stubbed"}, "1.0", "python", "", t.TempDir()); err != nil {
		t.Errorf("stubbed compiled wheel: %v", err)
	}
}

func TestFetchPyPISdist(t *testing.T) {
	s := newServer(t)
	setVar(t, &PyPIURL, s.URL)
	pypiRelease(t, s, "old", "0.1", map[string][]byte{
		"old-0.1.tar.gz": tarball(t, files(map[string]string{"old-0.1/setup.py": "", "old-0.1/src/old/__init__.py": "y = 2"})),
	}, nil)
	f, err := Fetch(Spec{Kind: KindPyPI, Name: "old", Sub: "src/old"}, "0.1", "python", "", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(f.Path, "__init__.py")) != "y = 2" {
		t.Errorf("got %+v", f)
	}

	pypiRelease(t, s, "native", "0.1", map[string][]byte{
		"native-0.1.tar.gz": tarball(t, files(map[string]string{"native-0.1/setup.py": "", "native-0.1/native.c": ""})),
	}, nil)
	_, err = Fetch(Spec{Kind: KindPyPI, Name: "native"}, "0.1", "python", "", t.TempDir())
	wantErr(t, err, "pypi:native@0.1", "no wheel", "no Python modules")
}

func TestFetchPyPIErrors(t *testing.T) {
	s := newServer(t)
	setVar(t, &PyPIURL, s.URL)
	cache := t.TempDir()
	pypiRelease(t, s, "bad", "1.0", map[string][]byte{
		"bad-1.0-py3-none-any.whl": zipball(t, files(map[string]string{"bad/__init__.py": ""})),
	}, map[string]string{"bad-1.0-py3-none-any.whl": sha256hex([]byte("other"))})
	_, err := Fetch(Spec{Kind: KindPyPI, Name: "bad"}, "1.0", "python", "", cache)
	wantErr(t, err, "pypi:bad@1.0", "but the registry publishes", "sha256:"+sha256hex([]byte("other")))
	noTemp(t, cache)
	if entries, _ := filepath.Glob(filepath.Join(cache, "pypi", "bad", "*")); len(entries) != 0 {
		t.Errorf("a failed download left %v in the cache", entries)
	}

	_, err = Fetch(Spec{Kind: KindPyPI, Name: "demo"}, "9.9", "python", "", cache)
	wantErr(t, err, "pypi:demo@9.9", "not found")

	pypiRelease(t, s, "empty", "1.0", nil, nil)
	_, err = Fetch(Spec{Kind: KindPyPI, Name: "empty"}, "1.0", "python", "", cache)
	wantErr(t, err, "pypi:empty@1.0", "no wheel or sdist")

	_, err = Fetch(Spec{Kind: KindPyPI, Name: "demo"}, "1.0", "rust", "", cache)
	wantErr(t, err, "pypi", "python", "rust")
}

func TestPyPINameNormalized(t *testing.T) {
	if got := pypiKey("Zope.Interface__x"); got != "zope-interface-x" {
		t.Errorf("got %q", got)
	}
}

// A version names a cache directory, so it may not hold a path.
func TestFetchRejectsPathVersions(t *testing.T) {
	cache := t.TempDir()
	for _, s := range []Spec{{Kind: KindPyPI, Name: "demo"}, {Kind: KindNPM, Name: "demo"}, {Kind: KindCrates, Name: "demo"}} {
		lang := map[Kind]string{KindPyPI: "python", KindNPM: "typescript", KindCrates: "rust"}[s.Kind]
		for _, v := range []string{"../x", "1.0/../../x", ".."} {
			_, err := Fetch(s, v, lang, "", cache)
			wantErr(t, err, string(s.Kind)+":demo", "not a version")
		}
	}
}

// Libraries a wheel vendors beside its package are not Python modules and
// need no stub.
func TestFetchPyPIVendoredLibraries(t *testing.T) {
	s := newServer(t)
	setVar(t, &PyPIURL, s.URL)
	pypiRelease(t, s, "fast", "1.0", map[string][]byte{
		"fast-1.0-cp312-cp312-manylinux_2_17_x86_64.whl": zipball(t, files(map[string]string{
			"fast/__init__.py":                           "",
			"fast/_core.cpython-312-x86_64-linux-gnu.so": "",
			"fast/_core.pyi":                             "",
			"fast.libs/libfoo-1a2b3c4d.so":               "",
			"fast-1.0.data/purelib/libbar.so":            "",
		})),
	}, nil)
	if _, err := Fetch(Spec{Kind: KindPyPI, Name: "fast"}, "1.0", "python", "", t.TempDir()); err != nil {
		t.Error(err)
	}
}

// A pinned fetch reads the release whose checksum it is given: a cached entry
// with another checksum is a miss, and when PyPI publishes another checksum
// for the file it would read now, the fetch fails before downloading it.
func TestFetchPinnedPyPI(t *testing.T) {
	s := newServer(t)
	setVar(t, &PyPIURL, s.URL)
	sdist := tarball(t, files(map[string]string{"demo-1.0/demo/__init__.py": "sdist"}))
	wheel := zipball(t, files(map[string]string{"demo/__init__.py": "wheel"}))
	compiled := zipball(t, files(map[string]string{"demo/__init__.py": "", "demo/_c.cpython-312-x86_64-linux-gnu.so": ""}))
	sdistSum, wheelSum := "sha256:"+sha256hex(sdist), "sha256:"+sha256hex(wheel)
	spec := Spec{Kind: KindPyPI, Name: "demo"}
	cache := t.TempDir()

	pypiRelease(t, s, "demo", "1.0", map[string][]byte{"demo-1.0.tar.gz": sdist}, nil)
	if got, err := Published(spec, "1.0"); err != nil || got != sdistSum {
		t.Fatalf("Published %q, %v; want the sdist's %s", got, err, sdistSum)
	}
	if _, err := FetchPinned(spec, "1.0", sdistSum, "python", cache); err != nil {
		t.Fatal(err)
	}

	// A wheel is added: PyPI now publishes it as the file to read.
	pypiRelease(t, s, "demo", "1.0", map[string][]byte{"demo-1.0.tar.gz": sdist, "demo-1.0-py3-none-any.whl": wheel}, nil)
	before := s.count()
	f, err := FetchPinned(spec, "1.0", sdistSum, "python", cache)
	if err != nil || f.Checksum != sdistSum || s.count() != before {
		t.Errorf("pinned to the cached sdist: %+v, %v, %d requests; want the cache", f, err, s.count()-before)
	}
	if got, err := Published(spec, "1.0"); err != nil || got != wheelSum {
		t.Fatalf("Published %q, %v; want the wheel's %s", got, err, wheelSum)
	}
	f, err = FetchPinned(spec, "1.0", wheelSum, "python", cache)
	if err != nil {
		t.Fatal(err)
	}
	wantChecksum(t, f, wheelSum)
	if read(t, filepath.Join(f.Root, "demo", "__init__.py")) != "wheel" {
		t.Error("the entry of the sdist was not replaced by the wheel's")
	}

	// Pinned to the sdist again, on a fresh cache, with a compiled wheel
	// published first: the release changed, which is said before anything
	// is downloaded or checked.
	pypiRelease(t, s, "demo", "1.0", map[string][]byte{"demo-1.0.tar.gz": sdist, "demo-1.0-cp312-cp312-manylinux_2_17_x86_64.whl": compiled}, nil)
	fresh := t.TempDir()
	before = s.count()
	_, err = FetchPinned(spec, "1.0", sdistSum, "python", fresh)
	var changed *ChangedError
	if !errors.As(err, &changed) || changed.Pinned != sdistSum || changed.Published != "sha256:"+sha256hex(compiled) {
		t.Fatalf("got %v, want a ChangedError from %s to the compiled wheel's checksum", err, sdistSum)
	}
	if got := s.since(before); !slices.Equal(got, []string{"/pypi/demo/1.0/json"}) {
		t.Errorf("requested %q, want the release's metadata alone", got)
	}
	if _, err := os.Stat(filepath.Join(fresh, "pypi", "demo", "1.0")); err == nil {
		t.Error("a release that changed was kept in the cache")
	}
	noTemp(t, fresh)
}
