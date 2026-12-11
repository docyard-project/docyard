// Package python extracts the API of a Python package into a docs file.
//
// The bundled script reads the package statically with griffe, parses its
// docstrings, and writes items in the shape of the docs schema. Two things
// are left to this package because they need the whole file: allocating item
// ids with schema.IDAllocator, and turning the keys the script writes where
// an id belongs (and in [text](docyard:<key>) links) into those ids.
package python

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

// scripts holds the extractor and the modules it imports; Extract writes them
// side by side into the temporary directory.
//
//go:embed extract-python.py docyard_docstrings.py docyard_rst.py
var scripts embed.FS

// rawItem is an item as the script writes it: a schema item whose id fields
// hold keys, plus the key of the item and of its parent.
type rawItem struct {
	schema.Item
	Key       string `json:"key"`
	ParentKey string `json:"parentKey,omitempty"`
}

type rawPayload struct {
	Generator   schema.Generator    `json:"generator"`
	Package     string              `json:"package"`
	Version     string              `json:"version"`
	Diagnostics []schema.Diagnostic `json:"diagnostics"`
	Items       []rawItem           `json:"items"`
}

// Options selects what to document and how.
type Options struct {
	// Name is the API name (the file stem); the package is named by Entry.
	Name string
	// Src is the directory holding the package, or the package directory.
	Src string
	// Entry is the importable package name; empty means the base name of Src.
	Entry string
	// DocstringStyle is "auto", "google", "numpy", or "sphinx"; empty means
	// "auto".
	DocstringStyle string
	// Root is the project root; Source.File paths are made relative to it. Empty
	// leaves them relative to the directory that holds the package.
	Root string
	// TmpDir receives the script and its output.
	TmpDir string
}

// Extract runs the bundled script and returns the docs file for the package.
// A module that cannot be parsed is reported as an error diagnostic of the
// file; the other modules are still extracted.
func Extract(opts Options) (*schema.File, error) {
	style := opts.DocstringStyle
	if style == "" {
		style = "auto"
	}
	if !slices.Contains(config.DocstringStyles, style) {
		return nil, fmt.Errorf("python extractor: docstring style %q is not one of %s", style, strings.Join(config.DocstringStyles, ", "))
	}
	pkg := opts.Entry
	if pkg == "" {
		pkg = filepath.Base(opts.Src)
	}
	srcDir, err := filepath.Abs(opts.Src)
	if err != nil {
		return nil, err
	}
	root := opts.Root
	if root != "" {
		if root, err = filepath.Abs(root); err != nil {
			return nil, err
		}
	}
	// Accept either the directory containing the package or the package
	// directory itself (e.g. both "src" and "src/mypkg" for package mypkg):
	// griffe needs the containing directory on its search path, so when the
	// given directory IS the package, search from its parent.
	if filepath.Base(srcDir) == pkg {
		if _, err := os.Stat(filepath.Join(srcDir, "__init__.py")); err == nil {
			srcDir = filepath.Dir(srcDir)
		}
	}

	scriptPath, err := writeScripts(opts.TmpDir)
	if err != nil {
		return nil, err
	}
	outPath := filepath.Join(opts.TmpDir, "python.json")
	if err := runScript(scriptPath, pkg, srcDir, style, outPath); err != nil {
		return nil, err
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		return nil, fmt.Errorf("read output: %w", err)
	}
	var payload rawPayload
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&payload); err != nil {
		return nil, fmt.Errorf("parse output: %w", err)
	}

	f := schema.NewFile(schema.LangPython, opts.Name)
	f.Generator.Tool = payload.Generator.Tool
	f.Generator.ToolVersion = payload.Generator.ToolVersion
	f.Version = payload.Version
	items, err := convert(payload.Items, root, srcDir)
	if err != nil {
		return nil, err
	}
	f.Items = items
	if len(items) > 0 {
		f.Root = items[0].ID
	}
	for _, d := range payload.Diagnostics {
		if d.File != "" {
			if d.File = schema.ProjectPath(root, srcDir, d.File); d.File == "" {
				d.Line = 0
			}
		}
		f.Diagnostics = append(f.Diagnostics, d)
	}
	schema.Normalize(&f)
	return &f, nil
}

// writeScripts writes the embedded script files into dir and returns the path
// of the entry point.
func writeScripts(dir string) (string, error) {
	entries, err := scripts.ReadDir(".")
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		data, err := scripts.ReadFile(e.Name())
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(dir, e.Name()), data, 0o644); err != nil {
			return "", fmt.Errorf("write script: %w", err)
		}
	}
	return filepath.Join(dir, "extract-python.py"), nil
}

// runScript invokes the extraction script with the Python of this run (see
// tools.Python).
func runScript(scriptPath, pkg, srcDir, style, outPath string) error {
	pythonBin := tools.Python()
	cmd := proc.Command(pythonBin, scriptPath,
		"--package", pkg,
		"--src", srcDir,
		"--out", outPath,
		"--docstring-style", style,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run("python extractor"); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("%w\n%s", err, msg)
		}
		return err
	}
	return nil
}

// convert allocates ids for the raw items, in the order the script wrote them
// (siblings in source order, so the first of two colliding names keeps the
// plain id), and rewrites keys to ids.
func convert(raw []rawItem, root, base string) ([]schema.Item, error) {
	alloc := schema.NewIDAllocator()
	ids := make(map[string]string, len(raw))
	for _, r := range raw {
		parent := ""
		if r.ParentKey != "" {
			var ok bool
			if parent, ok = ids[r.ParentKey]; !ok {
				return nil, fmt.Errorf("python extractor: item %q comes before its parent %q", r.Key, r.ParentKey)
			}
		}
		ids[r.Key] = alloc.Child(parent, r.Name, r.Kind)
	}

	items := make([]schema.Item, 0, len(raw))
	for _, r := range raw {
		it := r.Item
		it.ID = ids[r.Key]
		if r.ParentKey != "" {
			it.Parent = ids[r.ParentKey]
		}
		if err := finishItem(&it, ids, root, base); err != nil {
			return nil, fmt.Errorf("python extractor: item %q: %w", r.Key, err)
		}
		items = append(items, it)
	}
	return items, nil
}

// finishItem turns the keys of one item into ids and puts its prose into the
// form the schema requires.
func finishItem(it *schema.Item, ids map[string]string, root, base string) error {
	if it.AliasOf != "" {
		id, ok := ids[it.AliasOf]
		if !ok {
			return fmt.Errorf("aliasOf names the unknown item %q", it.AliasOf)
		}
		it.AliasOf = id
	}

	for i := range it.Bases {
		it.Bases[i].ID = ids[it.Bases[i].ID]
	}
	for i := range it.Raises {
		it.Raises[i].ID = ids[it.Raises[i].ID]
	}
	if it.Deprecated != nil {
		it.Deprecated.Replacement = ids[it.Deprecated.Replacement]
	}
	it.See = slices.DeleteFunc(mapRefs(it.See, ids), func(r schema.Ref) bool { return r.ID == "" && r.URL == "" })
	it.Refs = slices.DeleteFunc(mapRefs(it.Refs, ids), func(r schema.Ref) bool { return r.ID == "" && r.URL == "" })

	rewrite := func(text string) string { return linkIDs(text, ids) }
	it.Summary = schema.CleanInline(rewrite(it.Summary))
	it.Description = schema.CleanMarkdown(rewrite(it.Description))
	for i := range it.Params {
		it.Params[i].Doc = schema.CleanMarkdown(rewrite(it.Params[i].Doc))
	}
	for i := range it.TypeParams {
		it.TypeParams[i].Doc = schema.CleanMarkdown(rewrite(it.TypeParams[i].Doc))
	}
	for _, r := range []*schema.Returns{it.Returns, it.Yields} {
		if r != nil {
			r.Doc = schema.CleanMarkdown(rewrite(r.Doc))
		}
	}
	for i := range it.Raises {
		it.Raises[i].Doc = schema.CleanMarkdown(rewrite(it.Raises[i].Doc))
	}
	for i := range it.Overloads {
		it.Overloads[i].Doc = schema.CleanMarkdown(rewrite(it.Overloads[i].Doc))
		for k := range it.Overloads[i].Params {
			it.Overloads[i].Params[k].Doc = schema.CleanMarkdown(rewrite(it.Overloads[i].Params[k].Doc))
		}
	}
	if it.Deprecated != nil {
		it.Deprecated.Message = schema.CleanMarkdown(rewrite(it.Deprecated.Message))
	}
	for i := range it.Examples {
		it.Examples[i].Text = schema.CleanMarkdown(rewrite(it.Examples[i].Text))
	}
	for i := range it.Sections {
		it.Sections[i].Markdown = schema.CleanMarkdown(rewrite(it.Sections[i].Markdown))
	}
	it.Sections = slices.DeleteFunc(it.Sections, func(s schema.Section) bool { return s.Markdown == "" })

	if it.Source != nil {
		if it.Source.File = schema.ProjectPath(root, base, it.Source.File); it.Source.File == "" {
			it.Source = nil
		}
	}
	return nil
}

func mapRefs(refs []schema.Ref, ids map[string]string) []schema.Ref {
	for i := range refs {
		if refs[i].ID != "" {
			refs[i].ID = ids[refs[i].ID]
		}
	}
	return refs
}

var docLink = regexp.MustCompile(`\[([^\[\]\n]+)\]\(docyard:([^)\s]+)\)`)

// linkIDs rewrites the [text](docyard:<key>) links of a prose field to ids. A
// link whose key names no item of the file keeps only its text.
func linkIDs(text string, ids map[string]string) string {
	if !strings.Contains(text, "](docyard:") {
		return text
	}
	return docLink.ReplaceAllStringFunc(text, func(link string) string {
		m := docLink.FindStringSubmatch(link)
		if id, ok := ids[m[2]]; ok {
			return "[" + m[1] + "](docyard:" + id + ")"
		}
		return m[1]
	})
}
