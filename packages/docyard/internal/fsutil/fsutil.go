// Package fsutil copies directory trees.
package fsutil

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// maxDepth bounds the walk, so a link loop is reported instead of followed.
const maxDepth = 40

// WriteFile writes body to dest, creating its directory.
func WriteFile(dest string, body io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, body)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

// CopyFile copies one file. The copy is writable even when the source is not.
func CopyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if err := WriteFile(dst, in); err != nil {
		return err
	}
	return os.Chmod(dst, info.Mode().Perm()|0o200)
}

// CopyTree copies src to dst, following symbolic links, so the copy stands on
// its own.
func CopyTree(src, dst string) error {
	return walk(src, "", 0, func(rel string, info fs.FileInfo) error {
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return CopyFile(filepath.Join(src, rel), target)
	})
}

// Walk calls fn for root and everything below it, as CopyTree visits them:
// rel is the path below root ("" for root itself), and links are followed.
func Walk(root string, fn func(rel string, info fs.FileInfo) error) error {
	return walk(root, "", 0, fn)
}

func walk(root, rel string, depth int, fn func(string, fs.FileInfo) error) error {
	if depth > maxDepth {
		return fmt.Errorf("%s: nested more than %d directories; is there a link loop?", filepath.Join(root, rel), maxDepth)
	}
	info, err := os.Stat(filepath.Join(root, rel))
	if err != nil {
		return err
	}
	if err := fn(rel, info); err != nil {
		return err
	}
	if !info.IsDir() {
		return nil
	}
	entries, err := os.ReadDir(filepath.Join(root, rel))
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := walk(root, filepath.Join(rel, entry.Name()), depth+1, fn); err != nil {
			return err
		}
	}
	return nil
}

// Mirror keeps the files it copies from one directory to another up to date.
// Files it did not put in the destination are left alone.
type Mirror struct {
	src, dst string
	copied   map[string]time.Time // relative path -> source modification time
}

// NewMirror mirrors src into dst.
func NewMirror(src, dst string) *Mirror {
	return &Mirror{src: src, dst: dst, copied: map[string]time.Time{}}
}

// Sync copies new and changed files and removes those deleted from the source.
func (m *Mirror) Sync() error {
	seen := map[string]bool{}
	err := walk(m.src, "", 0, func(rel string, info fs.FileInfo) error {
		if info.IsDir() {
			return nil
		}
		seen[rel] = true
		if at, ok := m.copied[rel]; ok && at.Equal(info.ModTime()) {
			return nil
		}
		if err := CopyFile(filepath.Join(m.src, rel), filepath.Join(m.dst, rel)); err != nil {
			return err
		}
		m.copied[rel] = info.ModTime()
		return nil
	})
	if err != nil {
		return err
	}
	for rel := range m.copied {
		if !seen[rel] {
			if err := os.Remove(filepath.Join(m.dst, rel)); err != nil && !os.IsNotExist(err) {
				return err
			}
			delete(m.copied, rel)
		}
	}
	return nil
}
