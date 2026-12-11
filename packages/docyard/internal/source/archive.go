package source

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// extractTarGz unpacks a gzipped tar stream into dir.
func extractTarGz(r io.Reader, dir string, strip bool) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	defer gz.Close()
	return extractTar(gz, dir, strip)
}

// extractTarGzFile unpacks a gzipped tar file into dir, dropping the single
// top-level directory every entry is under.
func extractTarGzFile(file, dir string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	return extractTarGz(f, dir, true)
}

// extractTar unpacks a tar stream into dir. With strip, every entry must be
// under one top-level directory, which is dropped. Entries that would land
// outside dir, directly or through a symbolic link, are an error, and so is
// an archive larger than the limits.
func extractTar(r io.Reader, dir string, strip bool) error {
	tr := tar.NewReader(r)
	top := ""
	budget := newBudget()
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return checkLinks(dir)
		}
		if err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeXGlobalHeader, tar.TypeXHeader:
			continue
		}
		if err := budget.entry(); err != nil {
			return err
		}
		name := h.Name
		if strip {
			first, rest, nested := strings.Cut(strings.TrimPrefix(name, "./"), "/")
			if !nested && h.Typeflag != tar.TypeDir {
				return fmt.Errorf("the archive should hold one top-level directory, but %s is a file at its top", name)
			}
			if top == "" {
				top = first
			} else if first != top {
				return fmt.Errorf("the archive has more than one top-level directory (%s and %s)", top, first)
			}
			if strings.Trim(rest, "/") == "" {
				continue
			}
			name = rest
		}
		target, err := inside(dir, name)
		if err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := writeFile(target, tr, h.FileInfo().Mode(), budget); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if path.IsAbs(h.Linkname) {
				return fmt.Errorf("%s links to %s, outside the archive", h.Name, h.Linkname)
			}
			rel, err := filepath.Rel(dir, filepath.Join(filepath.Dir(target), filepath.FromSlash(h.Linkname)))
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				return fmt.Errorf("%s links to %s, outside the archive", h.Name, h.Linkname)
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(h.Linkname, target); err != nil {
				return err
			}
		case tar.TypeLink:
			link := h.Linkname
			if strip {
				_, link, _ = strings.Cut(strings.TrimPrefix(link, "./"), "/")
			}
			old, err := inside(dir, link)
			if err != nil {
				return err
			}
			if err := os.Link(old, target); err != nil {
				return err
			}
		}
	}
}

// extractZip unpacks a zip file (a wheel) into dir.
func extractZip(file, dir string) error {
	zr, err := zip.OpenReader(file)
	if err != nil {
		return err
	}
	defer zr.Close()
	if len(zr.File) > maxArchiveEntries {
		return fmt.Errorf("the archive holds more than %d entries", maxArchiveEntries)
	}
	budget := newBudget()
	for _, f := range zr.File {
		target, err := inside(dir, f.Name)
		if err != nil {
			return err
		}
		if strings.HasSuffix(f.Name, "/") {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		err = writeFile(target, rc, f.Mode(), budget)
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// inside joins the archive path name to dir, failing when the result is not
// below dir or passes through a symbolic link already written there.
func inside(dir, name string) (string, error) {
	slashed := strings.ReplaceAll(name, `\`, "/")
	clean := path.Clean(slashed)
	if path.IsAbs(slashed) || clean == ".." || strings.HasPrefix(clean, "../") || clean == "." {
		return "", fmt.Errorf("the archive entry %q lands outside the archive", name)
	}
	target := filepath.Join(dir, filepath.FromSlash(clean))
	// A link written earlier must not carry a later entry out of dir.
	for p := filepath.Dir(target); p != dir && len(p) > len(dir); p = filepath.Dir(p) {
		if info, err := os.Lstat(p); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("the archive entry %q passes through a link and may land outside the archive", name)
		}
	}
	return target, nil
}

// budget is what is left of the limits while an archive is unpacked.
type budget struct {
	bytes   int64
	entries int
}

func newBudget() *budget { return &budget{bytes: maxArchiveSize, entries: maxArchiveEntries} }

func (b *budget) entry() error {
	if b.entries == 0 {
		return fmt.Errorf("the archive holds more than %d entries", maxArchiveEntries)
	}
	b.entries--
	return nil
}

// writeFile writes r to the new file target, counting the bytes written
// against b.
func writeFile(target string, r io.Reader, mode os.FileMode, b *budget) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	perm := os.FileMode(0o644)
	if mode&0o111 != 0 {
		perm = 0o755
	}
	f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("the archive holds %s twice", target)
		}
		return err
	}
	n, err := io.Copy(f, io.LimitReader(r, b.bytes+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > b.bytes {
		err = fmt.Errorf("the archive unpacks to more than %s", size(maxArchiveSize))
	}
	b.bytes -= n
	return err
}

// checkLinks resolves every symbolic link in dir once the tree is complete,
// since a link's target can pass through another link written before or
// after it. A link fails when resolving it leaves dir at any step, even if a
// later step comes back in: dir is renamed once it is complete, so a path
// that leaves and comes back may land elsewhere then. A link that resolves
// to nothing is removed, so nothing that appears later can be read through
// it.
func checkLinks(dir string) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.Type()&fs.ModeSymlink == 0 {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		exists, err := resolveLink(dir, rel)
		if err != nil || !exists {
			// A partial tree left behind by the failure holds no escaping
			// link either.
			if rmErr := os.Remove(p); err == nil {
				err = rmErr
			}
		}
		return err
	})
}

// maxLinkHops is how many links one resolution follows, as Linux's
// MAXSYMLINKS; a longer chain is a loop and resolves to nothing.
const maxLinkHops = 40

// resolveLink follows the link at rel (relative to dir) one path component
// at a time, as the kernel does: ".." goes to the parent of the directory
// reached so far, and a link's target is resolved from the directory that
// holds the link. It fails when a step leaves dir, and reports whether the
// link resolves to something that exists.
func resolveLink(dir, rel string) (bool, error) {
	outside := func() error {
		target, _ := os.Readlink(filepath.Join(dir, rel))
		return fmt.Errorf("%s links to %s, outside the archive", filepath.ToSlash(rel), target)
	}
	var cur []string
	if parent := filepath.Dir(rel); parent != "." {
		cur = strings.Split(parent, string(filepath.Separator))
	}
	rest := []string{filepath.Base(rel)}
	hops := 0
	for len(rest) > 0 {
		c := rest[0]
		rest = rest[1:]
		switch c {
		case "", ".":
			continue
		case "..":
			if len(cur) == 0 {
				return false, outside()
			}
			cur = cur[:len(cur)-1]
			continue
		}
		p := filepath.Join(append([]string{dir}, append(cur, c)...)...)
		info, err := os.Lstat(p)
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			if hops++; hops > maxLinkHops {
				return false, nil
			}
			target, err := os.Readlink(p)
			if err != nil {
				return false, err
			}
			if filepath.IsAbs(target) {
				return false, outside()
			}
			rest = append(strings.Split(filepath.ToSlash(target), "/"), rest...)
			continue
		}
		if !info.IsDir() && len(rest) > 0 {
			// A file in the middle of a path resolves to nothing.
			return false, nil
		}
		cur = append(cur, c)
	}
	return true, nil
}
