package site

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
)

// familyFiles are the files the root of a family writes at the top of the
// site, so site.assets may not hold them.
var familyFiles = []string{"sites.json", "sitemap_index.xml"}

// faviconAddress is the favicon a member takes from its root, as a path
// below the site's public files, or "" without one.
func faviconAddress(f *config.FamilyView) string {
	if f == nil || f.Favicon == nil {
		return ""
	}
	address := path.Clean(strings.TrimLeft(f.Favicon.Public, "/"))
	// The copy stays in public/, whatever the view holds.
	if address == "." || !filepath.IsLocal(filepath.FromSlash(address)) {
		return ""
	}
	return address
}

// IsFamilyFavicon reports whether rel, a slash path below site.assets, is
// the address of the favicon the project takes from its family.
func IsFamilyFavicon(f *config.FamilyView, rel string) bool {
	address := faviconAddress(f)
	return address != "" && rel == address
}

// FamilyFileError is the error for a file of site.assets that the family
// owns the address of, or nil. rel is the file's slash path below
// site.assets, file where it is, assets the setting's value, and isDir
// whether it is a folder.
//
// A member serves its root's favicon at the root's address, so a file
// there must have the same contents. A root writes sites.json and
// sitemap_index.xml, so it may not have them.
func FamilyFileError(f *config.FamilyView, assets, rel, file string, isDir bool) error {
	if f == nil {
		return nil
	}
	if rel == faviconAddress(f) {
		same := false
		if !isDir {
			var err error
			if same, err = sameContents(f.Favicon.Source, file); err != nil {
				return fmt.Errorf("site.favicon: %w", err)
			}
		}
		if !same {
			return fmt.Errorf("site.favicon: the family's favicon %s and site.assets/%s differ; "+
				"set site.favicon to use your own, or remove the file", f.Favicon.Public, rel)
		}
	}
	if !f.Member {
		for _, name := range familyFiles {
			if rel == name {
				return fmt.Errorf("site.assets: %s is written by the family root; remove it", path.Join(filepath.ToSlash(assets), rel))
			}
		}
	}
	return nil
}

// CheckFamilyFavicon fails when the project has a file at the address of the
// favicon it takes from its family, and the contents differ from the
// favicon's, or when the favicon's name holds a "%" (see NameError).
func CheckFamilyFavicon(p *config.Project) error {
	address := faviconAddress(p.Family)
	if address == "" {
		return nil
	}
	if err := NameError("site.favicon", p.Family.Favicon.Public, false); err != nil {
		return err
	}
	assets := p.Config.Site.Assets
	if assets == "" {
		return nil
	}
	file := filepath.Join(p.Root, assets, filepath.FromSlash(address))
	info, err := os.Stat(file)
	// A file where a folder of the address should be holds nothing there.
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("site.assets: %w", err)
	}
	return FamilyFileError(p.Family, assets, address, file, info.IsDir())
}

// sameContents reports whether the files a and b hold the same bytes.
func sameContents(a, b string) (bool, error) {
	x, err := os.ReadFile(a)
	if err != nil {
		return false, err
	}
	y, err := os.ReadFile(b)
	if err != nil {
		return false, err
	}
	return bytes.Equal(x, y), nil
}

// copyFamilyFavicon puts the favicon the project takes from its family in
// the public files of the application at dir.
func copyFamilyFavicon(p *config.Project, dir string) error {
	address := faviconAddress(p.Family)
	if address == "" {
		return nil
	}
	if err := fsutil.CopyFile(p.Family.Favicon.Source, filepath.Join(dir, "public", filepath.FromSlash(address))); err != nil {
		return fmt.Errorf("site.favicon: %w", err)
	}
	return nil
}
