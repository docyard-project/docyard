package fsutil

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func put(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func content(path string) string { b, _ := os.ReadFile(path); return string(b) }

func TestCopyTreeFollowsLinksAndMakesFilesWritable(t *testing.T) {
	elsewhere, src, dst := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "out")
	put(t, filepath.Join(elsewhere, "pkg", "index.js"), "linked")
	put(t, filepath.Join(src, "a.txt"), "a")
	if err := os.Chmod(filepath.Join(src, "a.txt"), 0o444); err != nil {
		t.Fatal(err)
	}
	// Server output links dependency directories; a deployable copy cannot.
	if err := os.Symlink(filepath.Join(elsewhere, "pkg"), filepath.Join(src, "node_modules")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := CopyTree(src, dst); err != nil {
		t.Fatal(err)
	}
	if content(filepath.Join(dst, "node_modules", "index.js")) != "linked" {
		t.Error("linked directory not copied")
	}
	if info, err := os.Lstat(filepath.Join(dst, "node_modules")); err != nil || info.Mode()&os.ModeSymlink != 0 {
		t.Errorf("copy still holds a link: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dst, "a.txt"), []byte("again"), 0o644); err != nil {
		t.Errorf("copy of a read-only file is not writable: %v", err)
	}
}

func TestCopyTreeStopsAtALinkLoop(t *testing.T) {
	src := t.TempDir()
	if err := os.Symlink(src, filepath.Join(src, "self")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := CopyTree(src, filepath.Join(t.TempDir(), "out")); err == nil {
		t.Fatal("want an error for a link loop")
	}
}

func TestMirrorTracksChanges(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	// A file the destination has of its own must survive.
	put(t, filepath.Join(dst, "docyard", "api.docs.json"), "{}")
	m := NewMirror(src, dst)
	put(t, filepath.Join(src, "Demo.vue"), "one")
	put(t, filepath.Join(src, "gone.txt"), "x")
	if err := m.Sync(); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(src, "Demo.vue"), "two!")
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(filepath.Join(src, "Demo.vue"), later, later); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(src, "gone.txt")); err != nil {
		t.Fatal(err)
	}
	if err := m.Sync(); err != nil {
		t.Fatal(err)
	}
	if got := content(filepath.Join(dst, "Demo.vue")); got != "two!" {
		t.Errorf("change not mirrored: %q", got)
	}
	if _, err := os.Stat(filepath.Join(dst, "gone.txt")); err == nil {
		t.Error("deletion not mirrored")
	}
	if content(filepath.Join(dst, "docyard", "api.docs.json")) != "{}" {
		t.Error("removed a file the mirror did not put there")
	}
}
