// Package fsutil copies directory trees and tells whether a path stays
// inside one.
package fsutil

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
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
	// reject, when set, returns an error for a file or folder not to copy.
	reject   func(rel string, info fs.FileInfo) error
	reported map[string]bool // rejected paths already reported
}

// ErrSkip is what a reject function returns for a file or folder that is not
// copied and not reported: the destination already has what it needs there.
var ErrSkip = errors.New("not copied")

// NewMirror mirrors src into dst. reject, if not nil, returns an error for
// each file or folder (by its path below src) that must not be copied; Sync
// leaves it and what is below it out and reports it once. It never removes
// a rejected path from dst, so what the destination holds there stays. A
// reject that returns ErrSkip leaves the path out without reporting it.
func NewMirror(src, dst string, reject func(rel string, info fs.FileInfo) error) *Mirror {
	return &Mirror{src: src, dst: dst, copied: map[string]time.Time{}, reject: reject, reported: map[string]bool{}}
}

// Sync copies new and changed files and removes those deleted from the source.
// It returns the errors of the files and folders it newly rejects, after it
// has copied the rest. When the walk itself fails, it returns that error with
// the rejections it found before, and removes nothing.
func (m *Mirror) Sync() error {
	seen := map[string]bool{}
	rejected := map[string]bool{}
	var rejectedDirs []string
	var problems []error
	err := walk(m.src, "", 0, func(rel string, info fs.FileInfo) error {
		if rel == "" {
			return nil
		}
		for _, dir := range rejectedDirs {
			if strings.HasPrefix(rel, dir+string(filepath.Separator)) {
				return nil
			}
		}
		if m.reject != nil {
			if err := m.reject(rel, info); err != nil {
				seen[rel] = true
				if info.IsDir() {
					rejectedDirs = append(rejectedDirs, rel)
				}
				if errors.Is(err, ErrSkip) {
					return nil
				}
				rejected[rel] = true
				if !m.reported[rel] {
					problems = append(problems, err)
				}
				return nil
			}
		}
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
		// The walk saw only part of the source: what it rejected is reported
		// now and not again, and what it did not reach keeps its state.
		for rel := range rejected {
			m.reported[rel] = true
		}
		return errors.Join(append(problems, err)...)
	}
	// A path renamed and added again is reported again.
	m.reported = rejected
	for rel := range m.copied {
		if !seen[rel] {
			if err := os.Remove(filepath.Join(m.dst, rel)); err != nil && !os.IsNotExist(err) {
				return err
			}
			delete(m.copied, rel)
		}
	}
	return errors.Join(problems...)
}

// ErrOutside is the error Inside returns for a path outside the directory.
var ErrOutside = errors.New("lies outside the directory")

// Inside fails with ErrOutside when file lies outside top, before or after
// following symbolic links, and reports whether it is a regular file that
// exists. A file that does not exist, or a link to nothing, is inside when
// its path is.
func Inside(top, file string) (found bool, err error) {
	within := func(top, file string) bool {
		rel, err := filepath.Rel(top, file)
		return err == nil && filepath.IsLocal(rel)
	}
	if !within(top, file) {
		return false, ErrOutside
	}
	real, err := filepath.EvalSymlinks(file)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	realTop, err := filepath.EvalSymlinks(top)
	if err != nil {
		return false, err
	}
	if !within(realTop, real) {
		return false, ErrOutside
	}
	info, err := os.Stat(real)
	if err != nil {
		return false, err
	}
	return info.Mode().IsRegular(), nil
}
