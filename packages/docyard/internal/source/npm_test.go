package source

import (
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func integrity(b []byte) string {
	sum := sha512.Sum512(b)
	return "sha512-" + base64.StdEncoding.EncodeToString(sum[:])
}

// npmPackage serves a packument for name whose versions are the given
// tarballs; integrities overrides the published integrity of a version.
func npmPackage(t *testing.T, s *server, name string, tarballs map[string][]byte, integrities map[string]string) {
	versions := map[string]any{}
	for v, b := range tarballs {
		path := "/tarballs/" + filepath.Base(name) + "-" + v + ".tgz"
		s.handle(path, b)
		in := integrity(b)
		if i, ok := integrities[v]; ok {
			in = i
		}
		versions[v] = map[string]any{"name": name, "version": v, "dist": map[string]any{"tarball": s.URL + path, "integrity": in}}
	}
	b, _ := json.Marshal(map[string]any{"name": name, "versions": versions})
	s.handle("/"+npmEscape(name), b)
}

func npmTarball(t *testing.T, pkg string, extra map[string]string) []byte {
	m := map[string]string{"package/package.json": pkg}
	for k, v := range extra {
		m["package/"+k] = v
	}
	return tarball(t, files(m))
}

func TestRefsNPM(t *testing.T) {
	s := newServer(t)
	setVar(t, &NPMURL, s.URL)
	npmPackage(t, s, "@acme/widgets", map[string][]byte{"1.0.0": nil, "2.1.0": nil}, nil)
	got, err := Refs(Spec{Kind: KindNPM, Name: "@acme/widgets"}, "")
	if err != nil {
		t.Fatal(err)
	}
	wantRefs(t, got, []Ref{{Name: "1.0.0"}, {Name: "2.1.0"}})
	if s.requests[0] != "/@acme%2Fwidgets" {
		t.Errorf("requested %s, want the scope's / escaped", s.requests[0])
	}
}

func TestFetchNPMTypes(t *testing.T) {
	s := newServer(t)
	setVar(t, &NPMURL, s.URL)
	dts := map[string]string{"dist/index.d.ts": "export declare const x: number;", "dist/index.js": ""}
	for name, tc := range map[string]struct{ pkg, want string }{
		"types":          {`{"types": "dist/index.d.ts"}`, "dist/index.d.ts"},
		"typings":        {`{"typings": "./dist/index.d.ts"}`, "dist/index.d.ts"},
		"types first":    {`{"types": "dist/index.d.ts", "exports": {".": {"types": "dist/other.d.ts"}}}`, "dist/index.d.ts"},
		"exports string": {`{"exports": {".": {"types": "./dist/index.d.ts", "default": "./dist/index.js"}}}`, "dist/index.d.ts"},
		"exports sugar":  {`{"exports": {"types": "./dist/index.d.ts", "default": "./dist/index.js"}}`, "dist/index.d.ts"},
		"exports nested": {`{"exports": {".": {"import": {"types": "./dist/index.d.ts", "default": "./dist/index.js"}, "require": {"types": "./dist/other.d.ts"}}}}`, "dist/index.d.ts"},
		"exports ts":     {`{"exports": {".": {"types": "./src/index.ts"}}}`, "src/index.ts"},
		"top directory":  {`{"types": "dist/index.d.ts"}`, "dist/index.d.ts"},
	} {
		t.Run(name, func(t *testing.T) {
			extra := map[string]string{"src/index.ts": ""}
			for k, v := range dts {
				extra[k] = v
			}
			b := npmTarball(t, tc.pkg, extra)
			npmPackage(t, s, "lib", map[string][]byte{"1.0.0": b}, nil)
			f, err := Fetch(Spec{Kind: KindNPM, Name: "lib"}, "1.0.0", "typescript", "", t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if f.Path != filepath.Join(f.Root, tc.want) {
				t.Errorf("Path %s, want Root/%s", f.Path, tc.want)
			}
			if read(t, filepath.Join(f.Root, "package.json")) != tc.pkg {
				t.Errorf("Root does not hold package.json")
			}
		})
	}
}

func TestFetchNPMCached(t *testing.T) {
	s := newServer(t)
	setVar(t, &NPMURL, s.URL)
	tgz := npmTarball(t, `{"types": "index.d.ts"}`, map[string]string{"index.d.ts": ""})
	npmPackage(t, s, "@acme/widgets", map[string][]byte{"2.1.0": tgz}, nil)
	cache := t.TempDir()
	fetch := func() (Fetched, error) {
		return Fetch(Spec{Kind: KindNPM, Name: "@acme/widgets"}, "2.1.0", "typescript", "", cache)
	}
	for range 2 {
		f, err := fetch()
		if err != nil {
			t.Fatal(err)
		}
		wantChecksum(t, f, integrity(tgz))
	}
	if s.count() != 2 {
		t.Errorf("made %d requests (%v), want 2 for one download", s.count(), s.requests)
	}
	noTemp(t, cache)

	// A cached release without its checksum is downloaded again.
	redownloadsWithoutTheChecksum(t, s, fetch, integrity(tgz), "/tarballs/widgets-2.1.0.tgz")
	noTemp(t, cache)

	// npm publishes an integrity that is not sha512.
	npmPackage(t, s, "@acme/widgets", map[string][]byte{"2.1.0": tgz}, map[string]string{"2.1.0": "sha512-abc"})
	fresh := t.TempDir()
	_, err := Fetch(Spec{Kind: KindNPM, Name: "@acme/widgets"}, "2.1.0", "typescript", "", fresh)
	wantErr(t, err, "npm:@acme/widgets@2.1.0", `"sha512-abc"`, "not a sha512 integrity")
	if _, statErr := os.Stat(filepath.Join(fresh, "npm", "@acme", "widgets", "2.1.0")); statErr == nil {
		t.Error("a release whose integrity is not one was kept")
	}
}

// A version may end in ".checksum"; it is a release of its own, kept apart
// from the version before that suffix.
func TestFetchNPMVersionNamedLikeAChecksum(t *testing.T) {
	s := newServer(t)
	setVar(t, &NPMURL, s.URL)
	rc := npmTarball(t, `{"types": "index.d.ts", "version": "1.0.0-rc"}`, map[string]string{"index.d.ts": ""})
	other := npmTarball(t, `{"types": "index.d.ts", "version": "1.0.0-rc.checksum"}`, map[string]string{"index.d.ts": ""})
	npmPackage(t, s, "lib", map[string][]byte{"1.0.0-rc": rc, "1.0.0-rc.checksum": other}, nil)
	cache := t.TempDir()
	fetch := func(version string) Fetched {
		t.Helper()
		f, err := Fetch(Spec{Kind: KindNPM, Name: "lib"}, version, "typescript", "", cache)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	for range 2 {
		for version, tgz := range map[string][]byte{"1.0.0-rc": rc, "1.0.0-rc.checksum": other} {
			f := fetch(version)
			wantChecksum(t, f, integrity(tgz))
			if got := read(t, filepath.Join(f.Root, "package.json")); !strings.Contains(got, `"`+version+`"`) {
				t.Errorf("%s: the tree holds %s", version, got)
			}
		}
	}
	if s.count() != 4 {
		t.Errorf("made %d requests (%v), want the package document and the download of each version, once", s.count(), s.requests)
	}
}

func TestFetchNPMErrors(t *testing.T) {
	s := newServer(t)
	setVar(t, &NPMURL, s.URL)
	fetch := func(pkg string, extra map[string]string, in map[string]string) error {
		npmPackage(t, s, "lib", map[string][]byte{"1.0.0": npmTarball(t, pkg, extra)}, in)
		_, err := Fetch(Spec{Kind: KindNPM, Name: "lib"}, "1.0.0", "typescript", "", t.TempDir())
		return err
	}
	wantErr(t, fetch(`{"main": "index.js"}`, map[string]string{"index.js": ""}, nil),
		"npm:lib@1.0.0", "no TypeScript declarations", "types", "typings", "exports")
	wantErr(t, fetch(`{"types": "index.js"}`, map[string]string{"index.js": ""}, nil),
		"npm:lib@1.0.0", "index.js", ".d.ts")
	wantErr(t, fetch(`{"types": "dist/index.d.ts"}`, nil, nil),
		"npm:lib@1.0.0", "dist/index.d.ts", "does not contain")
	wantErr(t, fetch(`{"exports": "./index.js"}`, map[string]string{"index.js": ""}, nil),
		"npm:lib@1.0.0", "no TypeScript declarations")
	wantErr(t, fetch(`{"types": "../x.d.ts"}`, nil, nil),
		"npm:lib@1.0.0", "outside")
	wantErr(t, fetch(`{"types": "index.d.ts"}`, map[string]string{"index.d.ts": ""}, map[string]string{"1.0.0": integrity([]byte("other"))}),
		"npm:lib@1.0.0", "but the registry publishes", integrity([]byte("other")))
	wantErr(t, fetch(`{"types": "index.d.ts"}`, map[string]string{"index.d.ts": ""}, map[string]string{"1.0.0": "sha1-AAAA"}),
		"npm:lib@1.0.0", "sha512")

	_, err := Fetch(Spec{Kind: KindNPM, Name: "lib"}, "9.0.0", "typescript", "", t.TempDir())
	wantErr(t, err, "npm:lib@9.0.0", "not found")
	_, err = Fetch(Spec{Kind: KindNPM, Name: "absent"}, "1.0.0", "typescript", "", t.TempDir())
	wantErr(t, err, "npm:absent", "not found")
}

func TestNPMExplicitSub(t *testing.T) {
	s := newServer(t)
	setVar(t, &NPMURL, s.URL)
	npmPackage(t, s, "lib", map[string][]byte{"1.0.0": npmTarball(t, `{}`, map[string]string{"types/main.d.ts": ""})}, nil)
	f, err := Fetch(Spec{Kind: KindNPM, Name: "lib", Sub: "types/main.d.ts"}, "1.0.0", "typescript", "", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if f.Path != filepath.Join(f.Root, "types/main.d.ts") {
		t.Errorf("Path %s", f.Path)
	}
}

// A tarball's top directory need not be called package.
func TestFetchNPMOtherTopDirectory(t *testing.T) {
	s := newServer(t)
	setVar(t, &NPMURL, s.URL)
	b := tarball(t, files(map[string]string{"lib/package.json": `{"types": "index.d.ts"}`, "lib/index.d.ts": ""}))
	npmPackage(t, s, "lib", map[string][]byte{"1.0.0": b}, nil)
	f, err := Fetch(Spec{Kind: KindNPM, Name: "lib"}, "1.0.0", "typescript", "", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if f.Path != filepath.Join(f.Root, "index.d.ts") {
		t.Errorf("Path %s", f.Path)
	}
}
