package site

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
)

// The archive is not committed. A build that has not generated it fails here
// rather than producing a command line that cannot build sites.
//
//go:generate go run ../../tools/embedassets -theme ../../../docyard-theme -template ../../../../templates/site -specimen ../../../../templates/specimen -demo ../../../../demo -out assets.tar.gz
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
		if strings.HasPrefix(name, specimenPrefix) {
			return nil
		}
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

// specimenPrefix is where the archive keeps the design specimen.
const specimenPrefix = "specimen/"

// UnpackSpecimen writes the design specimen, a small project with every page
// type and API files already extracted, into dir. Whatever dir held is
// replaced.
func UnpackSpecimen(dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return each(func(name string, body io.Reader) error {
		rel, ok := strings.CutPrefix(name, specimenPrefix)
		if !ok {
			return nil
		}
		if !filepath.IsLocal(filepath.FromSlash(rel)) {
			return fmt.Errorf("embedded site files: unsafe path %q", name)
		}
		return fsutil.WriteFile(filepath.Join(dir, filepath.FromSlash(rel)), body)
	})
}

// orderPrefix finds the numeric prefix that orders a file or directory in the
// navigation ("1.guide"), which is no part of its address.
var orderPrefix = regexp.MustCompile(`(^|/)\d+\.`)

// SpecimenRoutes lists the pages the specimen builds into, so a build that
// silently dropped one (Nuxt exits with status 0 when a page fails to render)
// can be told from a complete one. The theme adds the blog index.
func SpecimenRoutes() ([]string, error) {
	routes := []string{"/blog"}
	err := each(func(name string, _ io.Reader) error {
		rel, ok := strings.CutPrefix(name, specimenPrefix)
		if !ok {
			return nil
		}
		if page, ok := strings.CutPrefix(rel, "content/"); ok {
			ext := path.Ext(page)
			if ext != ".md" && ext != ".qmd" && ext != ".ipynb" {
				return nil
			}
			route := "/" + orderPrefix.ReplaceAllString(strings.TrimSuffix(page, ext), "$1")
			// A directory's index page is the directory's address.
			if route = strings.TrimSuffix(route, "/index"); route == "" {
				route = "/"
			}
			routes = append(routes, route)
		}
		if file, ok := strings.CutPrefix(rel, "api/"); ok {
			if api, ok := strings.CutSuffix(file, ".docs.json"); ok {
				routes = append(routes, "/api/"+api)
			}
		}
		return nil
	})
	slices.Sort(routes)
	return routes, err
}
