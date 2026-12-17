// Command embedassets packs the theme, the managed site template, and the
// design specimen into the archive the command line carries. Run it with
// `go generate ./...` from the Go module before building anything that
// includes the command line.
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
	"regexp"
	"sort"
	"strings"
)

// templateEntries are the files of the managed site application.
var templateEntries = []string{"app", "bun.lock", "content.config.ts", "nuxt.config.ts", "package.json"}

// specimenEntries are the specimen's own files: its configuration, its home
// page, and the API files it shows instead of extracting.
var specimenEntries = []string{"docyard.toml", "content", "api"}

// demoPage is a page or directory of the demo that the specimen shows, at
// dst in the specimen when that differs from src.
type demoPage struct{ src, dst string }

// same lists demo pages the specimen keeps at their own paths.
func same(paths ...string) []demoPage {
	pages := make([]demoPage, len(paths))
	for i, p := range paths {
		pages[i] = demoPage{src: p}
	}
	return pages
}

// demoPages are the demo's pages and files the specimen shows as well. The
// demo's other pages need its own application. The demo lists its pages flat;
// the specimen groups them under three sections, as a site of its size would.
// A numeric prefix on a directory sets its place in the navigation.
var demoPages = append([]demoPage{
	{src: "content/components.md", dst: "content/1.guide/1.elements/components.md"},
	{src: "content/heroes.md", dst: "content/1.guide/1.elements/heroes.md"},
	{src: "content/quarto.qmd", dst: "content/1.guide/2.authoring/quarto.qmd"},
	{src: "content/mdc.md", dst: "content/1.guide/2.authoring/mdc.md"},
	{src: "content/notebook.ipynb", dst: "content/1.guide/2.authoring/notebook.ipynb"},
	{src: "content/about.md", dst: "content/1.guide/3.templates/about.md"},
	{src: "content/contact.md", dst: "content/1.guide/3.templates/contact.md"},
	{src: "content/references.md", dst: "content/1.guide/3.templates/references.md"},
	{src: "content/papers", dst: "content/1.guide/4.papers"},
	{src: "content/blog", dst: "content/3.blog"},
}, same(
	"content/legal",
	"public/image.svg",
	"public/references.bib",
)...)

// sampleEntries are the sample specimen's own files. Its source/ holds the
// package its API file is extracted from, which no site needs.
var sampleEntries = []string{"docyard.toml", "content", "api"}

// sampleFiles are the demo's files the sample shows as well.
var sampleFiles = []string{"public/image.svg", "public/references.bib"}

// sources are the directories the archive is packed from.
type sources struct {
	theme, template, specimen, sample, demo string
	demoPages                               []demoPage
	sampleFiles                             []string
}

var skippedDirs = map[string]bool{"node_modules": true, ".nuxt": true, ".output": true, "__tests__": true}

func main() {
	theme := flag.String("theme", "", "theme package directory")
	template := flag.String("template", "", "managed site template directory")
	specimen := flag.String("specimen", "", "design specimen directory")
	sample := flag.String("sample", "", "sample specimen directory")
	demo := flag.String("demo", "", "demo site directory")
	out := flag.String("out", "assets.tar.gz", "archive to write")
	flag.Parse()

	archive, err := pack(sources{theme: *theme, template: *template, specimen: *specimen, sample: *sample, demo: *demo, demoPages: demoPages, sampleFiles: sampleFiles})
	if err == nil {
		err = os.WriteFile(*out, archive, 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "embedassets:", err)
		os.Exit(1)
	}
}

// pack returns a reproducible gzipped tar: the template at the top level, the
// theme under theme/, the specimen with the demo pages it shows under
// specimen/, and the sample specimen under sample/.
func pack(src sources) ([]byte, error) {
	theme, template := src.theme, src.template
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
	for _, entry := range specimenEntries {
		if err := collect(files, src.specimen, entry, "specimen"); err != nil {
			return nil, err
		}
	}
	for _, entry := range sampleEntries {
		if err := collect(files, src.sample, entry, "sample"); err != nil {
			return nil, err
		}
	}
	for _, entry := range src.sampleFiles {
		if err := collect(files, src.demo, entry, "sample"); err != nil {
			return nil, err
		}
	}
	links := map[string]string{} // the demo's route -> the route it moves to
	for _, page := range src.demoPages {
		if err := collectDemoPage(files, links, src.demo, page); err != nil {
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
		if isSpecimenPage(name) {
			body = moveLinks(body, links)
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

// collectDemoPage adds a demo page or directory at its place in the specimen
// and records where each page of it moved, so links to it can follow.
func collectDemoPage(files map[string]string, links map[string]string, demo string, page demoPage) error {
	moved := map[string]string{}
	if err := collect(moved, demo, page.src, ""); err != nil {
		return err
	}
	dst := page.dst
	if dst == "" {
		dst = page.src
	}
	for name, source := range moved {
		target := path.Join("specimen", dst, strings.TrimPrefix(name, page.src))
		if dst == page.src {
			target = path.Join("specimen", name)
		}
		files[target] = source
		from, to := pageRoute(name), pageRoute(strings.TrimPrefix(target, "specimen/"))
		if from != "" && to != "" && from != to {
			links[from] = to
		}
	}
	return nil
}

// order finds the numeric prefix that orders a file or directory in the
// navigation ("1.guide"), which is no part of its address.
var order = regexp.MustCompile(`(^|/)\d+\.`)

// pageRoute is the address of a page file below content/, or "" for any
// other file.
func pageRoute(name string) string {
	rest, ok := strings.CutPrefix(name, "content/")
	if !ok {
		return ""
	}
	switch ext := path.Ext(rest); ext {
	case ".md", ".qmd", ".ipynb", ".mdoc", ".markdoc":
		route := "/" + order.ReplaceAllString(strings.TrimSuffix(rest, ext), "$1")
		// A directory's index page is the directory's address.
		if route = strings.TrimSuffix(route, "/index"); route == "" {
			route = "/"
		}
		return route
	}
	return ""
}

// isSpecimenPage reports whether an archive entry is a page of the specimen
// that can hold links.
func isSpecimenPage(name string) bool {
	rest, ok := strings.CutPrefix(name, "specimen/")
	return ok && pageRoute(rest) != ""
}

// linkTarget finds the address in a Markdown link, `to: /address` in a
// frontmatter or component field, or an href attribute, and the character
// that ends it.
var linkTarget = regexp.MustCompile(`(\]\(|\bto:\s*"?|href=")(/[^)"\s#]+)([)"#\s]|$)`)

// moveLinks points links at the pages that moved.
func moveLinks(body []byte, links map[string]string) []byte {
	return linkTarget.ReplaceAllFunc(body, func(match []byte) []byte {
		m := linkTarget.FindSubmatch(match)
		if to, ok := links[string(m[2])]; ok {
			return []byte(string(m[1]) + to + string(m[3]))
		}
		return match
	})
}
