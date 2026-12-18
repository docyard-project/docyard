package source

import (
	"encoding/json"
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
// A cached release without a kept checksum asks PyPI for it again.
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
	refetchesOnlyTheChecksum(t, s, fetch, want, "/pypi/demo/1.0/json")
	noTemp(t, cache)

	// Without the registry, a cached release without its checksum fails.
	os.Remove(f.Top + ".checksum")
	setVar(t, &PyPIURL, newServer(t).URL)
	_, err = fetch()
	wantErr(t, err, "pypi:demo@1.0", "not found on PyPI", "the source cache holds this release without its checksum")

	// A digest that is not one fails, rather than being kept.
	pypiRelease(t, s, "demo", "1.0", map[string][]byte{"demo-1.0-py3-none-any.whl": wheel},
		map[string]string{"demo-1.0-py3-none-any.whl": "abc"})
	setVar(t, &PyPIURL, s.URL)
	_, err = fetch()
	wantErr(t, err, "pypi:demo@1.0", `"abc"`, "not a sha256 digest")
	if _, statErr := os.Stat(f.Top + ".checksum"); statErr == nil {
		t.Error("a digest that is not one was kept")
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
	wantErr(t, err, "pypi:bad@1.0", "sha256")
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
