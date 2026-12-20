package deps

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
)

// project loads a project from a docyard.toml with [site] only,
// in a fresh directory, and returns it with the default lock path.
func project(t *testing.T) (*config.Project, string) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, config.Filenames[0])
	if err := os.WriteFile(path, []byte("[site]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := config.Resolve(config.Source{ConfigPath: path, Dir: root})
	if err != nil {
		t.Fatal(err)
	}
	return p, DefaultLockPath(p.ConfigPath)
}

func options(path string, mode Mode, version string) (Options, *bytes.Buffer) {
	var log bytes.Buffer
	return Options{LockPath: path, Mode: mode, Version: version, Log: &log}, &log
}

// seed writes a lock naming version (none when empty) with the given entries.
func seed(t *testing.T, path, version string, sources map[string]lock.Entry) []byte {
	t.Helper()
	f := lock.New()
	f.Docyard = version
	for k, e := range sources {
		f.Sources[k] = e
	}
	if err := lock.Write(path, f); err != nil {
		t.Fatal(err)
	}
	return read(t, path)
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func readLock(t *testing.T, path string) *lock.File {
	t.Helper()
	f, err := lock.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func wantError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || err.Error() != want {
		t.Fatalf("got error %v, want %q", err, want)
	}
}

func TestDefaultLockPath(t *testing.T) {
	if got, want := DefaultLockPath("/x/site/docyard.toml"), "/x/site/docyard.lock"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestWriteModeCreatesTheLock(t *testing.T) {
	p, path := project(t)
	o, log := options(path, Write, "1.1.0")
	res, err := Resolve(p, o)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(read(t, path)), "{\n  \"docyard\": \"1.1.0\",\n  \"lockVersion\": 1,\n  \"sources\": {}\n}\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if !res.Wrote {
		t.Error("Wrote is false")
	}
	if res.Lock == nil || res.Lock.Docyard != "1.1.0" {
		t.Errorf("Result.Lock is %+v", res.Lock)
	}
	if got, want := log.String(), "docyard: wrote docyard.lock\n"; got != want {
		t.Errorf("log %q, want %q", got, want)
	}
}

func TestWriteModeLeavesACurrentLockAlone(t *testing.T) {
	p, path := project(t)
	o, log := options(path, Write, "1.1.0")
	if _, err := Resolve(p, o); err != nil {
		t.Fatal(err)
	}
	// An old time shows a rewrite even on a coarse clock,
	// and SameFile shows one even if the time were kept,
	// because Write renames a new file into place.
	old := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	log.Reset()

	res, err := Resolve(p, o)
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if res.Wrote || !after.ModTime().Equal(old) || !os.SameFile(before, after) {
		t.Fatalf("the lock was written again (Wrote %v, modified %v)", res.Wrote, after.ModTime())
	}
	if log.Len() != 0 {
		t.Errorf("log %q, want nothing", log)
	}
}

func TestWriteModeWarnsAboutAnotherVersion(t *testing.T) {
	p, path := project(t)
	seed(t, path, "1.0.0", nil)
	o, log := options(path, Write, "1.1.0")
	res, err := Resolve(p, o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Wrote {
		t.Error("Wrote is true")
	}
	if got := readLock(t, path).Docyard; got != "1.0.0" {
		t.Fatalf("the lock names %q, want 1.0.0", got)
	}
	if got, want := log.String(), "docyard: warning: docyard.lock names Docyard 1.0.0, and this is 1.1.0\n"; got != want {
		t.Fatalf("log %q, want %q", got, want)
	}
}

func TestDevelopmentBuildWritesNoVersion(t *testing.T) {
	for _, version := range []string{"dev", "1.1.0-rc.1", "1.1.0-snapshot"} {
		t.Run(version, func(t *testing.T) {
			p, path := project(t)
			o, log := options(path, Write, version)
			if _, err := Resolve(p, o); err != nil {
				t.Fatal(err)
			}
			if got, want := string(read(t, path)), "{\n  \"lockVersion\": 1,\n  \"sources\": {}\n}\n"; got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
			if strings.Contains(log.String(), "warning") {
				t.Errorf("log %q, want no warning in Write mode", log)
			}
		})
	}
}

func TestDevelopmentBuildKeepsTheLockedVersion(t *testing.T) {
	p, path := project(t)
	data := seed(t, path, "1.0.0", nil)
	o, log := options(path, Write, "dev")
	res, err := Resolve(p, o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Wrote || !bytes.Equal(read(t, path), data) || log.Len() != 0 {
		t.Fatalf("Wrote %v, log %q, lock %s", res.Wrote, log, read(t, path))
	}
}

func TestWriteModeRemovesUnusedEntries(t *testing.T) {
	p, path := project(t)
	seed(t, path, "1.1.0", map[string]lock.Entry{"design": {Src: "git+https://x/d#DESIGN.md"}})
	o, log := options(path, Write, "1.1.0")
	res, err := Resolve(p, o)
	if err != nil {
		t.Fatal(err)
	}
	if got := readLock(t, path); len(got.Sources) != 0 || got.Docyard != "1.1.0" {
		t.Fatalf("the lock is %+v, want no entries and version 1.1.0", got)
	}
	if !res.Wrote || !strings.Contains(log.String(), "wrote docyard.lock") {
		t.Fatalf("Wrote %v, log %q", res.Wrote, log)
	}
}

func TestWriteModeKeepsALockFromANewerDocyard(t *testing.T) {
	p, path := project(t)
	data := []byte(`{"lockVersion": 2, "sources": {}}` + "\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	o, _ := options(path, Write, "1.1.0")
	_, err := Resolve(p, o)
	if err == nil || !strings.Contains(err.Error(), "lockVersion 2 is not supported") {
		t.Fatalf("got %v", err)
	}
	if !bytes.Equal(read(t, path), data) {
		t.Fatal("the lock was rewritten")
	}
}

// lockedModes are the modes that never write and fail on the lock.
var lockedModes = map[string]Mode{"Locked": Locked, "Offline": Offline}

func TestLockedModeNeedsTheFile(t *testing.T) {
	for name, mode := range lockedModes {
		t.Run(name, func(t *testing.T) {
			p, path := project(t)
			o, _ := options(path, mode, "1.1.0")
			_, err := Resolve(p, o)
			wantError(t, err, "docyard.lock is missing; run docyard lock and commit the file")
			if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
				t.Fatal("the lock was written")
			}
		})
	}
}

func TestLockedModeNamesACustomLockPath(t *testing.T) {
	p, _ := project(t)
	path := filepath.Join(t.TempDir(), "ci.lock")
	o, _ := options(path, Locked, "1.1.0")
	_, err := Resolve(p, o)
	wantError(t, err, path+" is missing; run docyard lock and commit the file")
}

func TestLockedModeNeedsTheVersion(t *testing.T) {
	for name, mode := range lockedModes {
		t.Run(name, func(t *testing.T) {
			p, path := project(t)
			data := seed(t, path, "", nil)
			o, _ := options(path, mode, "1.1.0")
			_, err := Resolve(p, o)
			wantError(t, err, "docyard.lock names no Docyard version; run docyard update docyard")
			if !bytes.Equal(read(t, path), data) {
				t.Fatal("the lock was written")
			}
		})
	}
}

func TestLockedModeRefusesAnotherVersion(t *testing.T) {
	for name, mode := range lockedModes {
		t.Run(name, func(t *testing.T) {
			p, path := project(t)
			seed(t, path, "1.0.0", nil)
			o, _ := options(path, mode, "1.1.0")
			_, err := Resolve(p, o)
			wantError(t, err, "docyard.lock names Docyard 1.0.0, and this is 1.1.0; "+
				"install docyard@1.0.0, or run docyard update docyard to move the lock to 1.1.0")
		})
	}
}

// A lock can name a version that is not a release only by hand,
// since a development build never writes its version.
func TestLockedModeRefusesALockedDevelopmentVersion(t *testing.T) {
	p, path := project(t)
	seed(t, path, "dev", nil)
	o, _ := options(path, Locked, "1.1.0")
	_, err := Resolve(p, o)
	wantError(t, err, "docyard.lock names Docyard dev, which is not a release; run docyard update docyard")
}

func TestWriteModeWarnsAboutALockedDevelopmentVersion(t *testing.T) {
	p, path := project(t)
	seed(t, path, "1.0.0-rc.1", nil)
	o, log := options(path, Write, "1.1.0")
	if _, err := Resolve(p, o); err != nil {
		t.Fatal(err)
	}
	if got, want := log.String(), "docyard: warning: docyard.lock names Docyard 1.0.0-rc.1, which is not a release; run docyard update docyard\n"; got != want {
		t.Fatalf("log %q, want %q", got, want)
	}
}

func TestLockedModeAcceptsACurrentLock(t *testing.T) {
	for name, mode := range lockedModes {
		t.Run(name, func(t *testing.T) {
			p, path := project(t)
			seed(t, path, "1.1.0", nil)
			o, log := options(path, mode, "1.1.0")
			res, err := Resolve(p, o)
			if err != nil {
				t.Fatal(err)
			}
			if res.Wrote || res.Lock == nil || res.Lock.Docyard != "1.1.0" || log.Len() != 0 {
				t.Fatalf("Wrote %v, Lock %+v, log %q", res.Wrote, res.Lock, log)
			}
		})
	}
}

// An entry the project no longer uses fails Locked mode,
// though the spec defines a stale lock as one whose src changed
// or that lacks an entry: a committed lock naming a removed source has drifted.
func TestLockedModeNeverWrites(t *testing.T) {
	for name, mode := range lockedModes {
		t.Run(name, func(t *testing.T) {
			p, path := project(t)
			data := seed(t, path, "1.1.0", map[string]lock.Entry{"design": {Src: "git+https://x/d#DESIGN.md"}})
			o, log := options(path, mode, "1.1.0")
			_, err := Resolve(p, o)
			wantError(t, err, "docyard.lock: design is out of date (no longer used); run docyard lock")
			if !bytes.Equal(read(t, path), data) {
				t.Fatal("the lock was written")
			}
			if log.Len() != 0 {
				t.Errorf("log %q, want nothing", log)
			}
		})
	}
}

func TestLockedModeListsEveryProblem(t *testing.T) {
	p, path := project(t)
	seed(t, path, "1.1.0", map[string]lock.Entry{
		"api:old": {Src: "pypi:old@1"},
		"api:x":   {Src: "pypi:x@1"},
		"design":  {Src: "git+https://x/d#DESIGN.md"},
	})
	o, _ := options(path, Locked, "1.1.0")
	want := map[string]lock.Want{"api:new": {Src: "pypi:new@1"}, "api:x": {Src: "pypi:x@2"}}
	_, err := resolve(p, o, want)
	wantError(t, err, strings.Join([]string{
		"docyard.lock: api:new is out of date (missing); run docyard lock",
		"docyard.lock: api:old is out of date (no longer used); run docyard lock",
		"docyard.lock: api:x is out of date (src changed from pypi:x@1 to pypi:x@2); run docyard lock",
		"docyard.lock: design is out of date (no longer used); run docyard lock",
	}, "\n"))
}

func TestLockedModeReportsAnUnreadableLock(t *testing.T) {
	p, path := project(t)
	if err := os.WriteFile(path, []byte(`{"lockVersion": 1,`), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, mode := range map[string]Mode{"Write": Write, "Locked": Locked, "Offline": Offline} {
		t.Run(name, func(t *testing.T) {
			o, _ := options(path, mode, "1.1.0")
			_, err := Resolve(p, o)
			wantError(t, err, "docyard.lock cannot be read: unexpected end of JSON input; "+
				"repair it, or delete it and run docyard lock")
		})
	}
	t.Run("a lock given by path", func(t *testing.T) {
		elsewhere := filepath.Join(t.TempDir(), "elsewhere.lock")
		if err := os.WriteFile(elsewhere, []byte(`{"lockVersion": 1,`), 0o644); err != nil {
			t.Fatal(err)
		}
		o, _ := options(elsewhere, Locked, "1.1.0")
		_, err := Resolve(p, o)
		wantError(t, err, elsewhere+" cannot be read: unexpected end of JSON input; "+
			"repair it, or delete it and run docyard lock")
	})
}

// A lock from a newer Docyard needs that Docyard, not a new lock.
func TestUnreadableNewerLockNamesTheFix(t *testing.T) {
	p, path := project(t)
	if err := os.WriteFile(path, []byte(`{"lockVersion": 2, "sources": {}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, mode := range map[string]Mode{"Write": Write, "Locked": Locked, "Offline": Offline} {
		t.Run(name, func(t *testing.T) {
			o, _ := options(path, mode, "1.1.0")
			_, err := Resolve(p, o)
			wantError(t, err, "docyard.lock cannot be read: lockVersion 2 is not supported; "+
				"this Docyard reads 1; upgrade Docyard to read it")
		})
	}
}

// A lock that cannot be opened or read as a file needs the file fixed,
// not a new lock.
func TestUnreadableLockFileNamesTheFix(t *testing.T) {
	t.Run("a directory", func(t *testing.T) {
		p, path := project(t)
		if err := os.Mkdir(path, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, mode := range map[string]Mode{"Write": Write, "Locked": Locked, "Offline": Offline} {
			t.Run(name, func(t *testing.T) {
				o, _ := options(path, mode, "1.1.0")
				_, err := Resolve(p, o)
				wantError(t, err, "docyard.lock cannot be read: is a directory; "+
					"make it a file that this user can read")
			})
		}
	})
	t.Run("permission denied", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root reads any file")
		}
		p, path := project(t)
		seed(t, path, "1.1.0", nil)
		if err := os.Chmod(path, 0); err != nil {
			t.Fatal(err)
		}
		o, _ := options(path, Locked, "1.1.0")
		_, err := Resolve(p, o)
		wantError(t, err, "docyard.lock cannot be read: permission denied; "+
			"make it a file that this user can read")
	})
}

func TestLockedDevelopmentBuildWarnsOnce(t *testing.T) {
	for _, tt := range []struct{ name, locked, version string }{
		{"no version in the lock", "", "dev"},
		{"a release in the lock", "1.0.0", "dev"},
		{"a pre-release binary", "1.0.0", "1.1.0-rc.1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, path := project(t)
			data := seed(t, path, tt.locked, nil)
			o, log := options(path, Locked, tt.version)
			if _, err := Resolve(p, o); err != nil {
				t.Fatal(err)
			}
			if got, want := log.String(), "docyard: warning: a development build does not check the Docyard version in docyard.lock\n"; got != want {
				t.Fatalf("log %q, want %q", got, want)
			}
			if !bytes.Equal(read(t, path), data) {
				t.Fatal("the lock was written")
			}
		})
	}
}

func TestPeekModeReadsTheLock(t *testing.T) {
	p, path := project(t)
	data := seed(t, path, "1.0.0", map[string]lock.Entry{"design": {Src: "git+https://x/d#DESIGN.md"}})
	o, log := options(path, Peek, "1.1.0")
	res, err := Resolve(p, o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Wrote || res.Lock == nil || res.Lock.Docyard != "1.0.0" {
		t.Fatalf("Wrote %v, Lock %+v", res.Wrote, res.Lock)
	}
	if !bytes.Equal(read(t, path), data) || log.Len() != 0 {
		t.Fatalf("log %q, lock %s", log, read(t, path))
	}
}

// Peek mode reads past a missing lock or one that names another version,
// as extract all needs no lock to extract.
func TestPeekModeNeverFailsOnAReadableLock(t *testing.T) {
	for name, content := range map[string]string{
		"missing":       "",
		"no version":    `{"lockVersion": 1, "sources": {}}`,
		"other version": `{"docyard": "9.0.0", "lockVersion": 1, "sources": {}}`,
	} {
		t.Run(name, func(t *testing.T) {
			p, path := project(t)
			if content != "" {
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			o, _ := options(path, Peek, "1.1.0")
			res, err := Resolve(p, o)
			if err != nil {
				t.Fatal(err)
			}
			if res.Wrote {
				t.Fatal("Wrote is true")
			}
			if content == "" {
				if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
					t.Fatal("the lock was written")
				}
			} else if got := string(read(t, path)); got != content {
				t.Fatalf("the lock was written: %q", got)
			}
		})
	}
}

// Peek mode fails on a lock that exists but cannot be read, as run.ExtractAll
// does for the Python and Rust packages, and leaves it as it is.
func TestPeekModeFailsOnAnUnreadableLock(t *testing.T) {
	for name, tt := range map[string]struct{ content, want string }{
		"broken":       {`{"lockVersion": 1,`, "docyard.lock cannot be read: "},
		"newer format": {`{"lockVersion": 2, "sources": {}}`, "lockVersion 2"},
	} {
		t.Run(name, func(t *testing.T) {
			p, path := project(t)
			if err := os.WriteFile(path, []byte(tt.content), 0o644); err != nil {
				t.Fatal(err)
			}
			o, log := options(path, Peek, "1.1.0")
			_, err := Resolve(p, o)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err %v, want %q", err, tt.want)
			}
			if got := string(read(t, path)); got != tt.content {
				t.Fatalf("the lock was written: %q", got)
			}
			if log.Len() != 0 {
				t.Errorf("log %q, want nothing besides the error", log)
			}
		})
	}
}

func TestPeekModeWarnsAboutUnpinnedAPIs(t *testing.T) {
	p, path := project(t)
	seed(t, path, "1.1.0", map[string]lock.Entry{
		"api:current": {Src: "pypi:current@1"},
		"api:old":     {Src: "pypi:old@1"},
		"api:stale":   {Src: "pypi:stale@1"},
		"api:x":       {Src: "s", Versions: []string{"v*"}},
	})
	want := map[string]lock.Want{
		"api:current": {Src: "pypi:current@1"},
		"api:new":     {Src: "pypi:new@1"},
		"api:stale":   {Src: "pypi:stale@2"},
		"api:x":       {Src: "s", Versions: []string{"v1.*"}},
		"design":      {Src: "git+https://x/d#DESIGN.md"},
	}
	o, log := options(path, Peek, "1.1.0")
	if _, err := resolve(p, o, want); err != nil {
		t.Fatal(err)
	}
	if got, want := log.String(), ""+
		"docyard: warning: docyard.lock does not pin api:new; extracting from the source as written\n"+
		"docyard: warning: docyard.lock does not pin api:stale; extracting from the source as written\n"+
		"docyard: warning: docyard.lock does not pin api:x; extracting from the source as written\n"; got != want {
		t.Fatalf("log\n%s\nwant\n%s", got, want)
	}

	// Without a lock, every remote API is unpinned.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	log.Reset()
	if _, err := resolve(p, o, map[string]lock.Want{"api:a": {Src: "pypi:a@1"}}); err != nil {
		t.Fatal(err)
	}
	if got, want := log.String(), "docyard: warning: docyard.lock does not pin api:a; extracting from the source as written\n"; got != want {
		t.Fatalf("log %q, want %q", got, want)
	}
}

func TestUpdateDocyard(t *testing.T) {
	for _, tt := range []struct {
		name   string
		names  []string
		locked string
		want   string
		wrote  bool
	}{
		{"back by name", []string{"docyard"}, "1.2.0", "1.1.0", true},
		{"forward by name", []string{"docyard"}, "1.0.0", "1.1.0", true},
		{"forward", nil, "1.0.0", "1.1.0", true},
		{"never back", nil, "1.2.0", "1.2.0", false},
		{"unchanged", nil, "1.1.0", "1.1.0", false},
		{"no version yet", nil, "", "1.1.0", true},
		{"from a development version", nil, "dev", "1.1.0", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, path := project(t)
			seed(t, path, tt.locked, nil)
			o, log := options(path, Write, "1.1.0")
			res, err := Update(p, tt.names, o)
			if err != nil {
				t.Fatal(err)
			}
			if got := readLock(t, path).Docyard; got != tt.want {
				t.Fatalf("the lock names %q, want %q", got, tt.want)
			}
			if res.Wrote != tt.wrote || res.Lock.Docyard != tt.want {
				t.Fatalf("Wrote %v, Lock %+v", res.Wrote, res.Lock)
			}
			if tt.wrote != strings.Contains(log.String(), "wrote docyard.lock") {
				t.Fatalf("log %q", log)
			}
		})
	}
}

func TestUpdateCreatesTheLock(t *testing.T) {
	p, path := project(t)
	o, _ := options(path, Write, "1.1.0")
	if _, err := Update(p, nil, o); err != nil {
		t.Fatal(err)
	}
	if got := readLock(t, path).Docyard; got != "1.1.0" {
		t.Fatalf("the lock names %q", got)
	}
}

func TestUpdateFromADevelopmentBuildKeepsTheVersion(t *testing.T) {
	p, path := project(t)
	data := seed(t, path, "1.0.0", nil)
	o, _ := options(path, Write, "dev")
	res, err := Update(p, nil, o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Wrote || !bytes.Equal(read(t, path), data) {
		t.Fatalf("Wrote %v, lock %s", res.Wrote, read(t, path))
	}
}

func TestUpdateOfAnEntryFillsAnEmptyVersion(t *testing.T) {
	p, path := project(t)
	o, _ := options(path, Write, "1.1.0")
	want := map[string]lock.Want{"api:a": {Src: "a"}}
	if _, err := update(p, []string{"api:a"}, o, want); err != nil {
		t.Fatal(err)
	}
	if got := readLock(t, path).Docyard; got != "1.1.0" {
		t.Fatalf("the lock names %q, want 1.1.0", got)
	}
}

func TestUpdateIgnoresLockedMode(t *testing.T) {
	p, path := project(t)
	seed(t, path, "1.0.0", nil)
	o, _ := options(path, Locked, "1.1.0")
	if _, err := Update(p, []string{"docyard"}, o); err != nil {
		t.Fatal(err)
	}
	if got := readLock(t, path).Docyard; got != "1.1.0" {
		t.Fatalf("the lock names %q", got)
	}
}

func TestUpdateRejectsUnknownNames(t *testing.T) {
	p, path := project(t)
	data := seed(t, path, "1.0.0", nil)
	o, _ := options(path, Write, "1.1.0")
	_, err := Update(p, []string{"docyard", "x"}, o)
	wantError(t, err, `unknown name "x"; the lock holds docyard`)
	if !bytes.Equal(read(t, path), data) {
		t.Fatal("the lock was written")
	}

	want := map[string]lock.Want{"design": {Src: "d"}, "api:a": {Src: "a"}}
	_, err = update(p, []string{"api:b"}, o, want)
	wantError(t, err, `unknown name "api:b"; the lock holds docyard, api:a, design`)
}

func TestUpdateDocyardFromADevelopmentBuild(t *testing.T) {
	p, path := project(t)
	data := seed(t, path, "1.0.0", nil)
	o, _ := options(path, Write, "dev")
	_, err := Update(p, []string{"docyard"}, o)
	wantError(t, err, "this is a development build, which has no version to write; run docyard update docyard with a release")
	if !bytes.Equal(read(t, path), data) {
		t.Fatal("the lock was written")
	}
}

func TestLockCompletesTheFile(t *testing.T) {
	p, path := project(t)
	seed(t, path, "", map[string]lock.Entry{"design": {Src: "x"}})
	o, _ := options(path, Locked, "1.1.0")
	res, err := Lock(p, o)
	if err != nil {
		t.Fatal(err)
	}
	if got := readLock(t, path); got.Docyard != "1.1.0" || len(got.Sources) != 0 || !res.Wrote {
		t.Fatalf("Wrote %v, lock %+v", res.Wrote, got)
	}
}

func TestLockKeepsTheLockedVersion(t *testing.T) {
	p, path := project(t)
	data := seed(t, path, "1.2.0", nil)
	o, _ := options(path, Write, "1.1.0")
	res, err := Lock(p, o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Wrote || !bytes.Equal(read(t, path), data) {
		t.Fatalf("Wrote %v, lock %s", res.Wrote, read(t, path))
	}
}

func TestLockedByEnv(t *testing.T) {
	for value, want := range map[string]bool{
		"":     false,
		"true": true,
		"1":    true,
		"yes":  true,
		// The spec body says Locked mode applies when CI is set.
		// An explicit "false" or "0" is an opt-out instead:
		// GitHub Actions sets CI=true and the Nix build CI=1,
		// so these two values only come from a user turning it off.
		"false": false,
		"False": false,
		"FALSE": false,
		"0":     false,
	} {
		getenv := func(name string) string {
			if name == "CI" {
				return value
			}
			return ""
		}
		if got := LockedByEnv(getenv); got != want {
			t.Errorf("CI=%q: got %v, want %v", value, got, want)
		}
	}
}
