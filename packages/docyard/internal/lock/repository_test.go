package lock

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The locks the repository commits for the projects it builds and the starters it ships.
var committedLocks = []string{
	"demo/docyard.lock",
	"nix/fixture-locks/other-version/docyard.lock",
	"nix/fixture/docyard.lock",
	"templates/combined/docyard.lock",
	"templates/nix/docyard.lock",
	"templates/node/docyard.lock",
	"templates/python/docyard.lock",
	"templates/rust/docyard.lock",
}

// trackedLocks lists the lock files git tracks in the repository at root,
// relative to it and written with "/". Untracked files in the working tree
// are left out, so a scratch lock does not fail the test.
func trackedLocks(t *testing.T, root string) []string {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not in PATH")
	}
	cmd := exec.Command(git, "ls-files", "-z", "--", "*"+FileName)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v\n%s", err, stderr.String())
	}
	var found []string
	for _, rel := range strings.Split(string(out), "\x00") {
		if rel != "" && filepath.Base(rel) == FileName {
			found = append(found, rel)
		}
	}
	return found
}

// Each lock in the repository is written as Write writes it,
// so the first docyard lock that runs on it changes nothing.
func TestRepositoryLocksAreWrittenAsWriteWritesThem(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "flake.nix")); err != nil {
		t.Fatalf("no repository at %s: %v", root, err)
	}
	found := trackedLocks(t, root)
	for _, want := range committedLocks {
		if !slices.Contains(found, want) {
			t.Errorf("%s is not tracked", want)
		}
	}
	for _, rel := range found {
		t.Run(rel, func(t *testing.T) {
			path := filepath.Join(root, filepath.FromSlash(rel))
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			f, err := Read(path)
			if err != nil {
				t.Fatal(err)
			}
			again := filepath.Join(t.TempDir(), FileName)
			if err := Write(again, f); err != nil {
				t.Fatal(err)
			}
			if written, err := os.ReadFile(again); err != nil {
				t.Fatal(err)
			} else if !bytes.Equal(written, data) {
				t.Errorf("Write writes it as\n%s\nnot as\n%s", written, data)
			}
		})
	}
}
