package site

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
)

// The archive is not committed. A build that has not generated it fails here
// rather than producing a command line that cannot build sites.
//
//go:generate go run ../../tools/embedassets -theme ../../../docyard-theme -template ../../../../templates/site -out assets.tar.gz
//go:embed assets.tar.gz
var assets []byte

// each calls fn for every file in the embedded archive.
func each(fn func(name string, body io.Reader) error) error {
	gz, err := gzip.NewReader(bytes.NewReader(assets))
	if err != nil {
		return fmt.Errorf("embedded site files: %w", err)
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("embedded site files: %w", err)
		}
		if err := fn(hdr.Name, tr); err != nil {
			return err
		}
	}
}

func unpack(dir string) error {
	return each(func(name string, body io.Reader) error {
		if !filepath.IsLocal(filepath.FromSlash(name)) {
			return fmt.Errorf("embedded site files: unsafe path %q", name)
		}
		return fsutil.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), body)
	})
}

// Presets lists the designs a project can name.
func Presets() ([]string, error) {
	var names []string
	err := each(func(name string, _ io.Reader) error {
		dir, file := path.Split(name)
		if file == "DESIGN.md" && strings.HasPrefix(dir, "theme/designs/") {
			if preset := path.Base(dir); preset != "base" {
				names = append(names, preset)
			}
		}
		return nil
	})
	slices.Sort(names)
	return names, err
}
