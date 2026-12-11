// Command embedassets packs the theme and the managed site template into the
// archive the command line carries. Run it with `go generate ./...` from the
// Go module before building anything that includes the command line.
//
// The theme contributes what its package.json "files" list publishes, so the
// embedded copy and the npm package cannot differ. Tests are left out.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// templateEntries are the files of the managed site application.
var templateEntries = []string{"app", "bun.lock", "content.config.ts", "nuxt.config.ts", "package.json"}

var skippedDirs = map[string]bool{"node_modules": true, ".nuxt": true, ".output": true, "__tests__": true}

func main() {
	theme := flag.String("theme", "", "theme package directory")
	template := flag.String("template", "", "managed site template directory")
	out := flag.String("out", "assets.tar.gz", "archive to write")
	flag.Parse()

	archive, err := pack(*theme, *template)
	if err == nil {
		err = os.WriteFile(*out, archive, 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "embedassets:", err)
		os.Exit(1)
	}
}

// pack returns a reproducible gzipped tar: the template at the top level and
// the theme under theme/.
func pack(theme, template string) ([]byte, error) {
	files := map[string]string{} // archive name -> source path

	themeEntries, err := published(theme)
	if err != nil {
		return nil, err
	}
	for _, entry := range append(themeEntries, "package.json") {
		if err := collect(files, theme, entry, "theme"); err != nil {
			return nil, err
		}
	}
	for _, entry := range templateEntries {
		if err := collect(files, template, entry, ""); err != nil {
			return nil, err
		}
	}

	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, name := range names {
		body, err := os.ReadFile(files[name])
		if err != nil {
			return nil, err
		}
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Format: tar.FormatPAX}); err != nil {
			return nil, err
		}
		if _, err := tw.Write(body); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// published reads the "files" list of the theme's package.json.
func published(theme string) ([]string, error) {
	b, err := os.ReadFile(filepath.Join(theme, "package.json"))
	if err != nil {
		return nil, err
	}
	var manifest struct {
		Files []string `json:"files"`
	}
	if err := json.Unmarshal(b, &manifest); err != nil {
		return nil, err
	}
	if len(manifest.Files) == 0 {
		return nil, fmt.Errorf("%s/package.json lists no files", theme)
	}
	return manifest.Files, nil
}

// collect adds the files matched by entry (a file, a directory, or a glob)
// below root. An entry that matches nothing is an error, except a declaration
// file the package may generate at publish time.
func collect(files map[string]string, root, entry, prefix string) error {
	matches, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(entry)))
	if err != nil {
		return err
	}
	if len(matches) == 0 {
		return fmt.Errorf("%s: no such file in %s", entry, root)
	}
	for _, match := range matches {
		err := filepath.WalkDir(match, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if skippedDirs[d.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.Contains(d.Name(), ".test.") || strings.Contains(d.Name(), ".spec.") {
				return nil
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			files[path.Join(prefix, filepath.ToSlash(rel))] = p
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}
