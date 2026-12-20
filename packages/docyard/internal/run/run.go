package run

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/openapi"
	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/python"
	"github.com/docyard-project/docyard/packages/docyard/internal/rust"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
	"github.com/docyard-project/docyard/packages/docyard/internal/typescript"
)

// ExtractAll loads the configuration at configPath and extracts every API in
// it, resolving their paths against the file's directory, without a cache and
// without writing files. A versioned API gives one file per version, newest
// release first, then its branches; the files share the API's name and differ
// in the version each records. Every API is attempted; when any fails the error
// names each failed API and its cause, and the files of the others are still
// returned.
//
// A remote API is extracted at the commits and releases docyard.lock beside
// the file records for it, when the entry matches the table as written.
// Without a lock nothing is pinned; a lock that cannot be read, or that a
// newer Docyard wrote, is an error, as it is for the command line, and so
// are two remote tables that would share an entry (see CheckPinKeys).
func ExtractAll(configPath string) ([]schema.File, error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	if err := CheckPinKeys(cfg.APIs); err != nil {
		return nil, err
	}
	dir := filepath.Dir(configPath)
	var opts Options
	f, err := lock.Read(filepath.Join(dir, lock.FileName))
	switch {
	case err == nil:
		opts.Pins = CurrentPins(f, cfg.APIs)
	case !errors.Is(err, fs.ErrNotExist):
		return nil, unreadableLock(err)
	}
	report := ExtractAPIs(cfg.APIs, dir, opts)
	return report.Files(), report.Err()
}

// WriteFile writes f to dir as <name>.docs.json, with the raw OpenAPI spec
// beside it when f has one, and returns the paths written.
func WriteFile(f schema.File, dir string) ([]string, error) {
	b, err := schema.Marshal(f)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, filepath.Base(f.Name)+".docs.json")
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return nil, err
	}
	written := []string{path}
	if f.Spec != "" && len(f.SpecContent) > 0 {
		spec := filepath.Join(dir, filepath.Base(f.Spec))
		if err := os.WriteFile(spec, f.SpecContent, 0o644); err != nil {
			return nil, err
		}
		written = append(written, spec)
	}
	return written, nil
}

// ExtractAPI extracts one API into a docs file that conforms to the schema.
// It is the single place where an [[api]] table becomes extractor input and
// where the fixed file-level fields, source links, and canonical order are
// applied, so extractors only fill what they know.
//
// Extractor call convention. Every language package exposes
//
//	Extract(opts <Package>.Options) (*schema.File, error)
//
// with its own options struct (python.Options, rust.Options,
// typescript.Options, openapi.Options) that does not import this package's
// configuration types. The options carry, per language:
//
//	Name        API name (file stem); all languages
//	Src         source path, absolute; python (package directory), typescript
//	            (entry file or directory), openapi (spec file)
//	Crate       rust: crate directory, absolute
//	Entry       python: importable package name; typescript: entry file below Src
//	DocstringStyle  python: auto, google, numpy, or sphinx ("" is auto)
//	Features, AllFeatures  rust: cargo features to enable
//	Tsconfig    typescript: tsconfig.json to compile with
//	Root        every language: absolute project root; Source.File paths and
//	            diagnostic files in the result are relative to it
//	CacheDir    rust: directory for build products kept between runs; "" uses
//	            TmpDir, so a single extraction builds from nothing
//	TmpDir      python, rust, typescript: scratch directory
//
// An extractor starts from schema.NewFile(language, name), fills Items, Root,
// Version, Title, Generator.Tool and ToolVersion, Diagnostics, and for OpenAPI
// Spec, SpecContent, Servers, and SecuritySchemes, and returns the file. It
// may call schema.Normalize but need not: ExtractAPI does, then sets
// Repository from the API's source_url (with the git revision of root for
// {rev}), expands source links, and rejects a file that fails schema.Check.
func ExtractAPI(api config.API, root string) (*schema.File, error) {
	return extractAPI(api, root, "", "")
}

// extractAPI is ExtractAPI with a directory for build products that may
// persist between runs (a Rust target directory; empty keeps them in the
// scratch directory) and the revision {rev} stands for (empty reads the git
// revision of root).
func extractAPI(api config.API, root, buildDir, rev string) (*schema.File, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	resolve := func(p string) string {
		if filepath.IsAbs(p) {
			return filepath.Clean(p)
		}
		return filepath.Join(root, p)
	}
	require := func(what, value string) error {
		if value == "" {
			return fmt.Errorf("%s api %q: %s is required", api.Language, api.Name, what)
		}
		return nil
	}

	name := resolveName(api, root)
	tmp, err := os.MkdirTemp("", "docyard-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	var f *schema.File
	switch api.Language {
	case config.LangPython:
		if err := require("src path", api.Src); err != nil {
			return nil, err
		}
		src := resolve(api.Src)
		f, err = python.Extract(python.Options{
			Name: name, Src: src, Entry: api.Entry, DocstringStyle: api.Style(),
			Root: root, TmpDir: tmp,
		})
	case config.LangTypeScript:
		if err := require("src path", api.Src); err != nil {
			return nil, err
		}
		src := resolve(api.Src)
		tsconfig := api.Tsconfig
		if tsconfig != "" {
			tsconfig = resolve(tsconfig)
		}
		f, err = typescript.Extract(typescript.Options{
			Name: name, Src: src, Entry: api.Entry, Tsconfig: tsconfig,
			Root: root, TmpDir: tmp,
		})
	case config.LangRust:
		if err := require("src path", api.Src); err != nil {
			return nil, err
		}
		crate := resolve(api.Src)
		f, err = rust.Extract(rust.Options{
			Name: name, Crate: crate, Features: api.Features, AllFeatures: api.AllFeatures,
			Root: root, CacheDir: buildDir, TmpDir: tmp,
		})
	case config.LangOpenAPI:
		if err := require("src path", api.Src); err != nil {
			return nil, err
		}
		src := resolve(api.Src)
		f, err = openapi.Extract(openapi.Options{Name: name, Src: src, Root: root})
	default:
		return nil, fmt.Errorf("unsupported language: %s", api.Language)
	}
	if err != nil {
		return nil, err
	}

	if f.Name != name {
		return nil, fmt.Errorf("the %s extractor named the API %q, not %q", api.Language, f.Name, name)
	}
	schema.Normalize(f)
	fillVersion(f, api, root)
	if api.SourceURL != "" {
		f.Repository = &schema.Repository{URL: api.SourceURL}
		if strings.Contains(api.SourceURL, "{rev}") {
			f.Repository.Rev = firstNonEmpty(rev, revision(root))
		}
		schema.ApplySourceURLs(f)
	}
	if err := schema.Check(*f); err != nil {
		return nil, fmt.Errorf("the %s extractor produced a file that does not conform to schema version %s:\n%w", api.Language, schema.Version, err)
	}
	return f, nil
}

// revision returns the commit HEAD of the git repository at dir, or "" when
// there is none.
func revision(dir string) string {
	out, err := proc.Command(tools.Path("git"), "-C", dir, "rev-parse", "HEAD").Output("git rev-parse")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// resolveName is the API's name. A Rust crate without an explicit name is
// named by its package in Cargo.toml, which cargo is asked to document by that
// name; the crate directory only stands in when the manifest cannot be read.
// An OpenAPI spec without a name is named by openapi.DefaultName, which is
// also what the extractor uses, so the two never disagree.
func resolveName(api config.API, root string) string {
	if api.Name == "" && api.Language == config.LangRust && api.Src != "" {
		crate := api.Src
		if !filepath.IsAbs(crate) {
			crate = filepath.Join(root, crate)
		}
		if data, err := os.ReadFile(filepath.Join(crate, "Cargo.toml")); err == nil {
			var manifest struct {
				Package struct {
					Name string `toml:"name"`
				} `toml:"package"`
			}
			if _, err := toml.Decode(string(data), &manifest); err == nil && manifest.Package.Name != "" {
				return manifest.Package.Name
			}
		}
	}
	return api.EffectiveName()
}

// unreadableLock describes a docyard.lock that exists but cannot be read,
// and how to get a readable one, in the words of the command line.
func unreadableLock(err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return fmt.Errorf("%s cannot be read: %s; make it a file that this user can read", lock.FileName, pathErr.Err)
	}
	msg := err.Error()
	if _, rest, ok := strings.Cut(msg, lock.FileName+": "); ok {
		msg = rest
	}
	if errors.Is(err, lock.ErrNewerFormat) {
		return fmt.Errorf("%s cannot be read: %s; upgrade Docyard to read it", lock.FileName, msg)
	}
	return fmt.Errorf("%s cannot be read: %s; repair it, or delete it and run docyard lock", lock.FileName, msg)
}
