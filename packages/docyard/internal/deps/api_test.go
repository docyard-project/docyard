package deps

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/gittest"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
	"github.com/docyard-project/docyard/packages/docyard/internal/source/sourcetest"
)

// apiProject writes toml as docyard.toml in a fresh directory, and returns
// a function that loads the project, since Resolve rewrites the design,
// and the default lock path.
func apiProject(t *testing.T, toml string) (load func() *config.Project, path string) {
	t.Helper()
	root := t.TempDir()
	file := filepath.Join(root, config.Filenames[0])
	if err := os.WriteFile(file, []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	load = func() *config.Project {
		t.Helper()
		p, err := config.Resolve(config.Source{ConfigPath: file, Dir: root})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	return load, DefaultLockPath(file)
}

// demoRegistry serves the PyPI release demo 1.0 and returns the registry and
// the release's checksum.
func demoRegistry(t *testing.T) (*sourcetest.Registry, string) {
	t.Helper()
	reg := sourcetest.New(t)
	reg.Point(t, &source.PyPIURL)
	return reg, reg.PyPIWheel(t, "demo", "1.0", map[string]string{"demo/__init__.py": ""})
}

const demoAPIs = "[site]\n\n" +
	"[[api]]\nlanguage = \"python\"\nsrc = \"pypi:demo@1.0\"\n\n" +
	"[[api]]\nlanguage = \"python\"\nsrc = \"lib\"\n"

func TestLockPinsRemoteAPIs(t *testing.T) {
	_, sum := demoRegistry(t)
	load, path := apiProject(t, demoAPIs)
	res, err := Lock(load(), gitOptions(path, Write, t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]lock.Entry{"api:demo": {Src: "pypi:demo@1.0", Version: "1.0", Checksum: sum}}
	if got := readLock(t, path).Sources; !reflect.DeepEqual(got, want) {
		t.Errorf("the lock holds %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(res.APIPins, want) {
		t.Errorf("APIPins %+v, want %+v", res.APIPins, want)
	}
}

// A current API entry is not resolved again: a build in Write mode
// neither asks the registry nor writes the lock.
func TestWriteModeLeavesACurrentAPIEntryAlone(t *testing.T) {
	reg, sum := demoRegistry(t)
	load, path := apiProject(t, demoAPIs)
	cache := t.TempDir()
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	before, requests := read(t, path), len(reg.Requests())

	res, err := Resolve(load(), gitOptions(path, Write, cache))
	if err != nil {
		t.Fatal(err)
	}
	if res.Wrote || string(read(t, path)) != string(before) {
		t.Errorf("the lock was written again:\n%s", read(t, path))
	}
	if got := reg.Requests()[requests:]; len(got) != 0 {
		t.Errorf("the registry was asked for %q", got)
	}
	if got := res.APIPins["api:demo"].Checksum; got != sum {
		t.Errorf("APIPins gives checksum %q, want %q", got, sum)
	}
}

func TestLockedModeNeedsTheAPIEntry(t *testing.T) {
	load, path := apiProject(t, demoAPIs)
	seed(t, path, "1.0.8", nil)
	_, err := Resolve(load(), gitOptions(path, Locked, t.TempDir()))
	wantError(t, err, "docyard.lock: api:demo is out of date (missing); run docyard lock")

	// With the entry, Locked mode gives it to the build.
	entry := lock.Entry{Src: "pypi:demo@1.0", Version: "1.0", Checksum: "sha256:" + strings.Repeat("0", 64)}
	seed(t, path, "1.0.8", map[string]lock.Entry{"api:demo": entry})
	for _, mode := range []Mode{Locked, Offline, Peek} {
		res, err := Resolve(load(), gitOptions(path, mode, t.TempDir()))
		if err != nil {
			t.Fatalf("mode %d: %v", mode, err)
		}
		if want := map[string]lock.Entry{"api:demo": entry}; !reflect.DeepEqual(res.APIPins, want) {
			t.Errorf("mode %d: APIPins %+v, want %+v", mode, res.APIPins, want)
		}
	}
}

// libRepo makes a repository holding an OpenAPI document, tagged v1.
func libRepo(t *testing.T) *gittest.Repo {
	t.Helper()
	r := gittest.New(t, map[string]string{"lib.yaml": "openapi: 3.0.0\n"})
	r.Tag(t, "v1")
	return r
}

func TestUpdateMovesOneAPI(t *testing.T) {
	design, lib := designRepo(t), libRepo(t)
	load, path := apiProject(t, "[site]\ndesign = \""+design.Src()+"@design-v1#brand/DESIGN.md\"\n\n"+
		"[[api]]\nlanguage = \"openapi\"\nsrc = \""+lib.Src()+"@v1#lib.yaml\"\n")
	cache := t.TempDir()
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	locked := readLock(t, path)
	if got := locked.Sources["api:lib"].Commit; got != lib.Head() {
		t.Fatalf("api:lib is locked at %q, want %s", got, lib.Head())
	}
	// Both tags move; only the named entry follows.
	moved := lib.Commit(t, map[string]string{"lib.yaml": "openapi: 3.0.1\n"})
	lib.Tag(t, "v1")
	design.Commit(t, map[string]string{"brand/extra.css": "a { color: blue }\n"})
	design.Tag(t, "design-v1")

	res, err := Update(load(), []string{"api:lib"}, gitOptions(path, Write, cache))
	if err != nil {
		t.Fatal(err)
	}
	after := readLock(t, path)
	if got := after.Sources["api:lib"].Commit; got != moved {
		t.Errorf("api:lib is at %s, want the moved tag's %s", got, moved)
	}
	if got, want := after.Sources["design"], locked.Sources["design"]; !reflect.DeepEqual(got, want) {
		t.Errorf("design moved from %+v to %+v", want, got)
	}
	if got := res.APIPins["api:lib"].Commit; got != moved {
		t.Errorf("APIPins gives %s, want %s", got, moved)
	}
}

// Two unnamed Rust tables of one crate both take the crate's name,
// which validation leaves to the extraction; the lock cannot tell them apart.
func TestAPIKeysCollide(t *testing.T) {
	reg := sourcetest.New(t)
	reg.Point(t, &source.CratesIndexURL)
	load, path := apiProject(t, "[site]\n\n"+
		"[[api]]\nlanguage = \"rust\"\nsrc = \"crates:serde@1.0.0\"\n\n"+
		"[[api]]\nlanguage = \"rust\"\nsrc = \"crates:serde@1.1.0\"\n")
	const want = "api[1]: shares the lock entry api:serde with api[0]; set name on one of them"
	_, err := Lock(load(), gitOptions(path, Write, t.TempDir()))
	wantError(t, err, want)
	for _, mode := range []Mode{Write, Locked, Peek} {
		_, err := Resolve(load(), gitOptions(path, mode, t.TempDir()))
		wantError(t, err, want)
	}
	if got := reg.Requests(); len(got) != 0 {
		t.Errorf("the registry was asked for %q", got)
	}
}

// An OpenAPI document at an https address is read as it is at build time,
// so its entry records the address alone, and locking fetches nothing.
func TestHTTPSEntryIsTheAddress(t *testing.T) {
	load, path := apiProject(t, "[site]\n\n"+
		"[[api]]\nlanguage = \"openapi\"\nsrc = \"https://example.invalid/pets.yaml\"\n")
	cache := t.TempDir()
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	want := "  \"sources\": {\n" +
		"    \"api:pets\": {\n" +
		"      \"src\": \"https://example.invalid/pets.yaml\"\n" +
		"    }\n" +
		"  }\n" +
		"}\n"
	if got := string(read(t, path)); !strings.HasSuffix(got, want) {
		t.Errorf("the lock is\n%s\nwant it to end with\n%s", got, want)
	}
	if entries, _ := os.ReadDir(cache); len(entries) != 0 {
		t.Errorf("the source cache holds %v", entries)
	}
}

// Write mode pins a git API again when its entry names a commit that is not
// 40 hex digits (edited by hand), as it does for the design,
// for an API with and without versions.
func TestWriteModeRepinsAShortAPICommit(t *testing.T) {
	lib := libRepo(t)
	lib.Tag(t, "v1.0.0")
	tagged := lib.Head()
	for _, tt := range []struct {
		name, table string
		short       func(e *lock.Entry)
		commit      func(e lock.Entry) string
	}{
		{"unversioned", "src = \"" + lib.Src() + "@v1#lib.yaml\"\n",
			func(e *lock.Entry) { e.Commit = e.Commit[:12] },
			func(e lock.Entry) string { return e.Commit }},
		{"versioned", "src = \"" + lib.Src() + "#lib.yaml\"\nversions = [\"v*.*.+\"]\n",
			func(e *lock.Entry) { e.Selected[0].Commit = e.Selected[0].Commit[:12] },
			func(e lock.Entry) string { return e.Selected[0].Commit }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			load, path := apiProject(t, "[site]\n\n[[api]]\nlanguage = \"openapi\"\nname = \"lib\"\n"+tt.table)
			cache := t.TempDir()
			if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
				t.Fatal(err)
			}
			f := readLock(t, path)
			e := f.Sources["api:lib"]
			if got := tt.commit(e); got != tagged {
				t.Fatalf("locked at %q, want %s", got, tagged)
			}
			tt.short(&e)
			f.Sources["api:lib"] = e
			if err := lock.Write(path, f); err != nil {
				t.Fatal(err)
			}

			res, err := Resolve(load(), gitOptions(path, Write, cache))
			if err != nil {
				t.Fatal(err)
			}
			if got := tt.commit(readLock(t, path).Sources["api:lib"]); !res.Wrote || got != tagged {
				t.Errorf("Wrote %v, the lock names %q; want the full commit %s", res.Wrote, got, tagged)
			}
		})
	}
}

// Locked mode refuses a git API entry whose commit is not 40 hex digits,
// such as a branch name written by hand, which the fetch would resolve to
// whatever the branch holds at build time.
func TestLockedModeRefusesAShortAPICommit(t *testing.T) {
	lib := libRepo(t)
	load, path := apiProject(t, "[site]\n\n[[api]]\nlanguage = \"openapi\"\nname = \"lib\"\nsrc = \""+lib.Src()+"@v1#lib.yaml\"\n")
	cache := t.TempDir()
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	f := readLock(t, path)
	e := f.Sources["api:lib"]
	e.Commit = "main"
	f.Sources["api:lib"] = e
	if err := lock.Write(path, f); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []Mode{Locked, Offline} {
		_, err := Resolve(load(), gitOptions(path, mode, cache))
		wantError(t, err, `docyard.lock: api:lib is out of date (commit "main" is not 40 hex digits); run docyard lock`)
	}
}

// docyard lock repairs the url of a git API entry edited by hand without
// resolving the source again, so the commit stays after the branch moved.
func TestLockRepairsAnAPIURLAndKeepsTheCommit(t *testing.T) {
	lib := libRepo(t)
	load, path := apiProject(t, "[site]\n\n[[api]]\nlanguage = \"openapi\"\nname = \"lib\"\nsrc = \""+lib.Src()+"@main#lib.yaml\"\n")
	cache := t.TempDir()
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	f := readLock(t, path)
	locked := f.Sources["api:lib"]
	lib.Commit(t, map[string]string{"lib.yaml": "openapi: 3.0.1\n"})
	e := locked
	e.URL = "https://example.invalid/other"
	f.Sources["api:lib"] = e
	if err := lock.Write(path, f); err != nil {
		t.Fatal(err)
	}
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	if got := readLock(t, path).Sources["api:lib"]; !reflect.DeepEqual(got, locked) {
		t.Errorf("after a url repair the entry is %+v, want %+v", got, locked)
	}
}
