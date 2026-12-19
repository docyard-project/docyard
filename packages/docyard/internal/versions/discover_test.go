package versions

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// repo makes a git repository with one tagged content file per tag.
func repo(t *testing.T, tags ...string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.org",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.org",
			"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	for _, tag := range tags {
		path := filepath.Join(dir, "docs", "index.md")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(tag), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", "-A")
		git("commit", "-qm", tag)
		git("tag", tag)
	}
	return dir
}

func TestDiscoverAndExtractInAnotherDirectory(t *testing.T) {
	dir := repo(t, "v1.0.0", "v1.0.1", "v1.1.0", "v2.0.0")
	slots, err := Discover(Options{Dir: dir, Filter: `^v\d+\.\d+\.\d+$`, Granularity: "minor", Exclude: []string{"v2.0"}})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(slots) != 2 || slots[0].Tag != "v1.1.0" || slots[1].Tag != "v1.0.1" {
		t.Fatalf("slots = %+v, want v1.1.0 then v1.0.1", slots)
	}
	out := t.TempDir()
	extracted, err := Extract(dir, slots, "docs", out, os.Stderr)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(extracted) != 2 {
		t.Fatalf("extracted = %+v", extracted)
	}
	got, err := os.ReadFile(filepath.Join(out, "v1.0", "index.md"))
	if err != nil || string(got) != "v1.0.1" {
		t.Errorf("v1.0 content = %q, %v; want the v1.0.1 tag's page", got, err)
	}
}

func TestExtractLeavesOutTagsWithoutContent(t *testing.T) {
	dir := repo(t, "v1.0.0")
	slots := []Slot{{Slug: "v1.0", Tag: "v1.0.0"}}
	extracted, err := Extract(dir, slots, "no-such-dir", t.TempDir(), os.Stderr)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(extracted) != 0 {
		t.Errorf("extracted = %+v, want none", extracted)
	}
}

// commitWithLink commits the work tree's files below docs, and a symlink
// entry docs/a pointing at target, and tags the commit v1.0.0. The entry is
// written with git's plumbing, so no symlink is made on disk, which would
// need privileges on Windows.
func commitWithLink(t *testing.T, dir, target string) {
	t.Helper()
	git := func(stdin string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Stdin = strings.NewReader(stdin)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.org",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.org",
			"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(string(out))
	}
	if _, err := os.Stat(filepath.Join(dir, "docs")); err == nil {
		git("", "add", "docs")
	}
	blob := git(target, "hash-object", "-w", "--stdin")
	git("", "update-index", "--add", "--cacheinfo", "120000,"+blob+",docs/a")
	git("", "commit", "-qm", "link")
	git("", "tag", "v1.0.0")
}

// An entry that cannot be written ends the extraction while git still has
// output to write; git is stopped rather than left blocked on it.
func TestExtractStopsGitAtABadEntry(t *testing.T) {
	dir := repo(t)
	docs := filepath.Join(dir, "docs")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	// More than a pipe holds, after the bad entry.
	big := make([]byte, 4<<20)
	for i := range big {
		big[i] = byte(i*7919 + i>>8)
	}
	if err := os.WriteFile(filepath.Join(docs, "z"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	commitWithLink(t, dir, "/etc/passwd")
	done := make(chan error, 1)
	go func() { done <- gitArchiveExtract(dir, "v1.0.0", "docs", t.TempDir()) }()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "absolute symlink target not allowed") {
			t.Errorf("gitArchiveExtract: got %v, want the absolute symlink refused", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("gitArchiveExtract did not return after the bad entry")
	}
}

// A link whose target starts at the root of a drive or file system, or names
// a drive or share, is refused on every system, whatever that system counts
// as absolute: on Windows "/etc/passwd" is not absolute, and a link to it
// reaches C:\etc.
func TestExtractRefusesRootedSymlinks(t *testing.T) {
	targets := map[string]string{
		"slash-rooted":     "/etc/passwd",
		"backslash-rooted": `\etc\passwd`,
		"drive-rooted":     `C:\Windows`,
		"drive-relative":   `C:Windows`,
		"share":            `\\host\share\x`,
	}
	for name, target := range targets {
		t.Run(name, func(t *testing.T) {
			dir := repo(t)
			commitWithLink(t, dir, target)
			out := t.TempDir()
			err := gitArchiveExtract(dir, "v1.0.0", "docs", out)
			if err == nil || !strings.Contains(err.Error(), "absolute symlink target not allowed") {
				t.Errorf("gitArchiveExtract: got %v, want the link refused", err)
			}
			if _, err := os.Lstat(filepath.Join(out, "a")); err == nil {
				t.Errorf("the link was written")
			}
		})
	}
}
