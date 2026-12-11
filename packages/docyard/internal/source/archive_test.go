package source

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractTarStripsTopDirectory(t *testing.T) {
	dir := t.TempDir()
	b := tarball(t, []entry{
		{name: "pkg-1.0/"},
		{name: "pkg-1.0/a.txt", body: "a"},
		{name: "pkg-1.0/bin/run", body: "#!", mode: 0o755},
		{name: "pkg-1.0/link", link: "a.txt"},
	})
	if err := extractTarGz(bytes.NewReader(b), dir, true); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(dir, "a.txt")); got != "a" {
		t.Errorf("a.txt: got %q", got)
	}
	if info, err := os.Stat(filepath.Join(dir, "bin/run")); err != nil || info.Mode()&0o100 == 0 {
		t.Errorf("bin/run: got %v, %v; want an executable file", info, err)
	}
	if got := read(t, filepath.Join(dir, "link")); got != "a" {
		t.Errorf("link: got %q", got)
	}
}

func TestExtractRejectsEscapes(t *testing.T) {
	for name, entries := range map[string][]entry{
		"dotdot":                      {{name: "../evil", body: "x"}},
		"absolute":                    {{name: "/evil", body: "x"}},
		"symlink out":                 {{name: "x", link: "../../etc/passwd"}},
		"symlink abs":                 {{name: "x", link: "/etc/passwd"}},
		"through a link":              {{name: "d", link: "."}, {name: "d/../../evil", body: "x"}},
		"link in a link":              {{name: "d", link: "."}, {name: "d/x", link: ".."}},
		"file in a link":              {{name: "d", link: "."}, {name: "d/x", body: "x"}},
		"target through a link":       {{name: "a", link: "."}, {name: "b", link: "a/.."}},
		"target through a later link": {{name: "b", link: "a/.."}, {name: "a", link: "."}},
		"chain out and back in":       {{name: "a", link: "."}, {name: "esc", link: "a/../later"}},
		"chain out through two links": {{name: "a", link: "b"}, {name: "b", link: "."}, {name: "c/esc", link: "../a/../x"}},
	} {
		t.Run(name, func(t *testing.T) {
			err := extractTarGz(bytes.NewReader(tarball(t, entries)), t.TempDir(), false)
			wantErr(t, err, "outside")
		})
	}
}

// A link that leaves the directory and names something that does not exist
// yet must not read what appears there later.
func TestExtractedLinkCannotReachALaterOutsideFile(t *testing.T) {
	parent := t.TempDir()
	out := filepath.Join(parent, "out")
	b := tarball(t, []entry{{name: "a", link: "."}, {name: "esc", link: "a/../later"}})
	err := extractTarGz(bytes.NewReader(b), out, false)
	if err := os.WriteFile(filepath.Join(parent, "later"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	wantErr(t, err, "esc", "outside")
	if got, err := os.ReadFile(filepath.Join(out, "esc")); err == nil {
		t.Errorf("the link reads %q from outside the archive", got)
	}
}

func TestExtractRemovesLinksToNothing(t *testing.T) {
	dir := t.TempDir()
	b := tarball(t, []entry{
		{name: "a.txt", body: "a"},
		{name: "gone", link: "missing"},
		{name: "via", link: "gone"},
		{name: "loop", link: "loop"},
		{name: "ok", link: "a.txt"},
		{name: "sub/up", link: "../a.txt"},
	})
	if err := extractTarGz(bytes.NewReader(b), dir, false); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"gone", "via", "loop"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s resolves to nothing and should be removed", name)
		}
	}
	for _, name := range []string{"ok", "sub/up"} {
		if got := read(t, filepath.Join(dir, name)); got != "a" {
			t.Errorf("%s: got %q", name, got)
		}
	}
}

func TestExtractIsLimited(t *testing.T) {
	setVar(t, &maxArchiveSize, 10)
	b := tarball(t, []entry{{name: "a", body: "123456"}, {name: "b", body: "123456"}})
	wantErr(t, extractTarGz(bytes.NewReader(b), t.TempDir(), false), "more than 10 bytes")
	file := filepath.Join(t.TempDir(), "x.whl")
	if err := os.WriteFile(file, zipball(t, []entry{{name: "a", body: "123456"}, {name: "b", body: "123456"}}), 0o644); err != nil {
		t.Fatal(err)
	}
	wantErr(t, extractZip(file, t.TempDir()), "more than 10 bytes")

	setVar(t, &maxArchiveSize, 1<<20)
	setVar(t, &maxArchiveEntries, 2)
	b = tarball(t, []entry{{name: "a", body: "1"}, {name: "b", body: "2"}, {name: "c", body: "3"}})
	wantErr(t, extractTarGz(bytes.NewReader(b), t.TempDir(), false), "more than 2 entries")
	if err := os.WriteFile(file, zipball(t, []entry{{name: "a"}, {name: "b"}, {name: "c"}}), 0o644); err != nil {
		t.Fatal(err)
	}
	wantErr(t, extractZip(file, t.TempDir()), "more than 2 entries")
}

func TestExtractStripNeedsOneTopDirectory(t *testing.T) {
	b := tarball(t, []entry{{name: "a/x", body: "1"}, {name: "b/y", body: "2"}})
	wantErr(t, extractTarGz(bytes.NewReader(b), t.TempDir(), true), "one top-level directory")
	b = tarball(t, []entry{{name: "README", body: "2"}})
	wantErr(t, extractTarGz(bytes.NewReader(b), t.TempDir(), true), "one top-level directory", "README")
}

func TestExtractZip(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(t.TempDir(), "x.whl")
	if err := os.WriteFile(file, zipball(t, []entry{{name: "pkg/__init__.py", body: "x = 1"}}), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := extractZip(file, dir); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(dir, "pkg/__init__.py")); got != "x = 1" {
		t.Errorf("got %q", got)
	}
	if err := os.WriteFile(file, zipball(t, []entry{{name: "../evil", body: "x"}}), 0o644); err != nil {
		t.Fatal(err)
	}
	wantErr(t, extractZip(file, t.TempDir()), "outside")
}

func TestCachedPublishesOnlyComplete(t *testing.T) {
	cache := t.TempDir()
	dir := filepath.Join(cache, "a", "b")
	err := cached(dir, func(tmp string) error {
		os.WriteFile(filepath.Join(tmp, "half"), nil, 0o644)
		return errors.New("broken download")
	})
	wantErr(t, err, "broken download")
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("a failed fill left %s behind", dir)
	}
	noTemp(t, cache)

	calls := 0
	fill := func(tmp string) error {
		calls++
		return os.WriteFile(filepath.Join(tmp, "done"), []byte("ok"), 0o644)
	}
	for range 2 {
		if err := cached(dir, fill); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 || read(t, filepath.Join(dir, "done")) != "ok" {
		t.Errorf("fill ran %d times, want once", calls)
	}
}
