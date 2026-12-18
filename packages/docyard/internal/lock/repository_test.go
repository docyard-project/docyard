package lock

import (
	"bytes"
	"io/fs"
	"os"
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
	var found []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != root && (d.Name() == "node_modules" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if !d.IsDir() && d.Name() == FileName {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			found = append(found, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range committedLocks {
		if !slices.Contains(found, want) {
			t.Errorf("%s is missing", want)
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
