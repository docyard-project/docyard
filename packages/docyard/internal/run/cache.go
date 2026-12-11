package run

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
	"github.com/docyard-project/docyard/packages/docyard/internal/version"
)

// CacheDir returns the project's extraction cache, below the workspace
// directory the command line owns. It holds the last result of each API in
// api/<name>/ and the build products extractors keep between runs in build/.
func CacheDir(root string) string {
	return filepath.Join(root, config.WorkspaceDir, "cache")
}

// OpenCache returns the project's extraction cache directory after making sure
// the workspace holding it is ignored by version control, so a run that only
// extracts leaves nothing to commit.
func OpenCache(root string) (string, error) {
	if err := config.IgnoreWorkspace(root); err != nil {
		return "", fmt.Errorf("prepare the workspace: %w", err)
	}
	return CacheDir(root), nil
}

// cacheSalt changes whenever the layout of a cache entry or the set of inputs
// that decide its key changes, so an older entry is never read as current.
const cacheSalt = "docyard-api-cache-1"

// cache keeps the last extraction of each API, with the key of the inputs it
// was made from. An entry is used only when the key matches exactly, so the
// cache can serve a stale result only if an input was missed by cacheKey; every
// input that could change the output, and any that cannot be read, goes into
// the key or disables caching for that API.
type cache struct{ dir string }

func (c *cache) entry(name string) string { return filepath.Join(c.dir, filepath.Base(name)) }

// load returns the cached file of the API when it was extracted from inputs
// with key. The entry's key file also holds the hash of each file saved with
// it, so a file edited or truncated afterwards is a miss, as is any other
// problem with the entry.
//
// entry names the cache entry (the API's name, with its version for a
// versioned API) and name the API the file must be of.
func (c *cache) load(entry, name, key string) (*schema.File, bool) {
	dir := c.entry(entry)
	stored, err := os.ReadFile(filepath.Join(dir, "key"))
	if err != nil {
		return nil, false
	}
	lines := strings.Split(strings.TrimSpace(string(stored)), "\n")
	if len(lines) != 3 || lines[0] != key {
		return nil, false
	}
	data, err := os.ReadFile(filepath.Join(dir, entry+".docs.json"))
	if err != nil || sum(data) != lines[1] {
		return nil, false
	}
	f, err := schema.Decode(data)
	if err != nil || f.Name != name || schema.Check(f) != nil {
		return nil, false
	}
	if again, err := schema.Marshal(f); err != nil || !bytes.Equal(again, data) {
		return nil, false
	}
	var spec []byte
	if f.Spec != "" {
		if spec, err = os.ReadFile(filepath.Join(dir, filepath.Base(f.Spec))); err != nil {
			return nil, false
		}
		f.SpecContent = spec
	}
	if sum(spec) != lines[2] {
		return nil, false
	}
	return &f, true
}

func sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// save replaces the entry of the API. The key file is written last, so an entry
// interrupted half way is never read. Failing to save only costs the next run
// an extraction.
func (c *cache) save(name, key string, f *schema.File) {
	dir := c.entry(name)
	if err := os.RemoveAll(dir); err != nil {
		return
	}
	data, err := schema.Marshal(*f)
	if err != nil {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	if err := os.WriteFile(filepath.Join(dir, name+".docs.json"), data, 0o644); err != nil {
		return
	}
	var spec []byte
	if f.Spec != "" {
		spec = f.SpecContent
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(f.Spec)), spec, 0o644); err != nil {
			return
		}
	}
	_ = os.WriteFile(filepath.Join(dir, "key"), []byte(key+"\n"+sum(data)+"\n"+sum(spec)+"\n"), 0o644)
}

// prune removes the entries of APIs that are no longer configured.
func (c *cache) prune(keep map[string]bool) {
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() && !keep[e.Name()] {
			_ = os.RemoveAll(filepath.Join(c.dir, e.Name()))
		}
	}
}

// cacheKey is the hash of everything an extraction depends on: this program
// (its version and the bytes of the executable, which carry the extractors),
// the schema version, the [[api]] table, the project path and the revision
// that source links use, the content of the source files, the environment
// variables the toolchains read, and the versions of the toolchains. An error
// means an input could not be read; the API is then extracted every time.
//
// rev is the revision {rev} stands for; empty reads the git revision of root.
func cacheKey(api config.API, root, rev string) (string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	exe, err := executableHash()
	if err != nil {
		return "", fmt.Errorf("hash the docyard executable: %w", err)
	}
	k := newKeyHasher()
	k.field("salt", cacheSalt)
	k.field("schema", schema.Version)
	k.field("docyard", version.Version)
	k.field("executable", exe)
	k.field("root", root)

	table, err := json.Marshal(api)
	if err != nil {
		return "", err
	}
	k.field("api", string(table))
	if strings.Contains(api.SourceURL, "{rev}") {
		k.field("revision", firstNonEmpty(rev, revision(root)))
	}
	for _, name := range keyEnv {
		k.field("env."+name, os.Getenv(name))
	}

	abs := func(p string) string {
		if filepath.IsAbs(p) {
			return filepath.Clean(p)
		}
		return filepath.Join(root, p)
	}
	switch api.Language {
	case config.LangPython:
		src := abs(api.Src)
		k.tree("src", src, pythonSkip, nil)
		k.manifests(src, root, "pyproject.toml", "setup.cfg", "setup.py")
	case config.LangTypeScript:
		src := abs(api.Src)
		base := src
		if info, err := os.Stat(src); err == nil && !info.IsDir() {
			base = filepath.Dir(src)
		}
		tsconfig := ""
		if api.Tsconfig != "" {
			tsconfig = abs(api.Tsconfig)
		}
		k.typescriptInputs(tsconfig, base, root)
	case config.LangRust:
		crate := abs(api.Src)
		top := crate
		for _, dir := range ancestors(crate, root) {
			if isWorkspaceRoot(filepath.Join(dir, "Cargo.toml")) {
				top = dir
			}
		}
		trees := map[string]bool{}
		k.rustTree(top, trees, 0)
		if k.err == nil {
			var dirs []string
			for d := range trees {
				dirs = append(dirs, d)
			}
			sort.Strings(dirs)
			k.err = rustFileReferences(dirs)
		}
		k.manifests(crate, root, "rust-toolchain", "rust-toolchain.toml", "Cargo.lock", "Cargo.toml")
		for _, dir := range ancestors(crate, root) {
			k.file("cargo-config", filepath.Join(dir, ".cargo", "config.toml"))
			k.file("cargo-config", filepath.Join(dir, ".cargo", "config"))
		}
	case config.LangOpenAPI:
		src := abs(api.Src)
		k.file("spec", src)
		// A spec may reference neighbors; any change there counts.
		entries, _ := os.ReadDir(filepath.Dir(src))
		for _, e := range entries {
			switch strings.ToLower(filepath.Ext(e.Name())) {
			case ".yaml", ".yml", ".json":
				if !e.IsDir() {
					k.file("neighbor", filepath.Join(filepath.Dir(src), e.Name()))
				}
			}
		}
	default:
		return "", fmt.Errorf("unsupported language: %s", api.Language)
	}
	if k.err != nil {
		return "", k.err
	}

	dir := abs(api.Src)
	if info, err := os.Stat(dir); err == nil && !info.IsDir() {
		dir = filepath.Dir(dir)
	}
	tools, err := toolchainVersions(api.Language, dir, root)
	if err != nil {
		return "", err
	}
	for _, t := range tools {
		k.field("toolchain", t)
	}
	return k.sum(), nil
}

// keyEnv lists the environment variables whose values change what the
// toolchains see, and so what they produce.
var keyEnv = []string{
	"PYTHONPATH", "PYTHONHOME", "VIRTUAL_ENV",
	"NODE_PATH", "NODE_OPTIONS",
	"RUSTFLAGS", "RUSTDOCFLAGS", "RUSTC_BOOTSTRAP", "RUSTUP_TOOLCHAIN",
	"CARGO_ENCODED_RUSTFLAGS", "CARGO_BUILD_RUSTFLAGS", "CARGO_BUILD_RUSTDOCFLAGS", "CARGO_HOME",
}

var (
	executableOnce sync.Once
	executableSum  string
	executableErr  error
)

// executableHash is the hash of the running program, so a different build of
// docyard (including a development build, whose version string never changes)
// never reuses another's cache.
func executableHash() (string, error) {
	executableOnce.Do(func() {
		path, err := os.Executable()
		if err != nil {
			executableErr = err
			return
		}
		f, err := os.Open(path)
		if err != nil {
			executableErr = err
			return
		}
		defer f.Close()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			executableErr = err
			return
		}
		executableSum = hex.EncodeToString(h.Sum(nil))
	})
	return executableSum, executableErr
}

// keyHasher accumulates length-prefixed fields, so no two different inputs
// hash alike by concatenation.
type keyHasher struct {
	h   hash.Hash
	err error
}

func newKeyHasher() *keyHasher { return &keyHasher{h: sha256.New()} }

func (k *keyHasher) field(name, value string) {
	fmt.Fprintf(k.h, "%d:%s=%d:%s;", len(name), name, len(value), value)
}

func (k *keyHasher) sum() string { return hex.EncodeToString(k.h.Sum(nil)) }

// bigFile is the size above which a file is identified by its size and
// modification time instead of its content. A change then always changes the
// key; a touch without a change also does, which only costs an extraction.
const bigFile = 16 << 20

// file adds the content of one file. A file that does not exist is recorded as
// absent, since its appearance later must change the key; any other read
// problem is an error.
func (k *keyHasher) file(label, path string) {
	if k.err != nil {
		return
	}
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		k.field(label, path+":absent")
		return
	}
	if err != nil {
		k.err = err
		return
	}
	if info.IsDir() {
		k.field(label, path+":directory")
		return
	}
	if info.Size() > bigFile {
		k.field(label, fmt.Sprintf("%s:%d:%d", path, info.Size(), info.ModTime().UnixNano()))
		return
	}
	sum, err := fileSum(path)
	if err != nil {
		k.err = err
		return
	}
	k.field(label, path+":"+sum)
}

func fileSum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// manifests adds each named file in dir and every directory above it up to
// root.
func (k *keyHasher) manifests(dir, root string, names ...string) {
	for _, d := range ancestors(dir, root) {
		for _, name := range names {
			k.file("manifest", filepath.Join(d, name))
		}
	}
}

// tree adds every file below dir in lexical order: its path relative to dir
// and its content. skip names directories that are not part of the source;
// keep, when set, restricts the files to those it accepts. A symbolic link is
// recorded by its target text and, when it points at a file, by that file's
// content.
func (k *keyHasher) tree(label, dir string, skip func(name string) bool, keep func(name string) bool) {
	if k.err != nil {
		return
	}
	info, err := os.Stat(dir)
	if err != nil {
		k.err = err
		return
	}
	if !info.IsDir() {
		k.file(label, dir)
		return
	}
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		if d.IsDir() {
			if path != dir && skip(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if keep != nil && !keep(d.Name()) {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			k.field(label+".link", filepath.ToSlash(rel)+"->"+target)
			if st, err := os.Stat(path); err == nil && st.Mode().IsRegular() {
				k.file(label, path)
			}
			return k.err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		k.field(label+".path", filepath.ToSlash(rel))
		k.file(label, path)
		return k.err
	})
	if err != nil {
		k.err = err
	}
}

// rustTree hashes a cargo workspace or crate and, because cargo follows
// `path = "..."` dependencies wherever they are, every such directory outside
// the trees hashed so far.
func (k *keyHasher) rustTree(dir string, done map[string]bool, depth int) {
	if k.err != nil || done[dir] {
		return
	}
	if depth > 8 {
		k.err = fmt.Errorf("path dependencies of %s nest deeper than 8 levels", dir)
		return
	}
	for d := range done {
		if rel, err := filepath.Rel(d, dir); err == nil && !strings.HasPrefix(rel, "..") {
			return
		}
	}
	done[dir] = true
	k.tree("crate", dir, rustSkip, nil)
	if k.err != nil {
		return
	}
	var deps []string
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != dir && rustSkip(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() != "Cargo.toml" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		for _, m := range cargoPath.FindAllSubmatch(data, -1) {
			deps = append(deps, filepath.Clean(filepath.Join(filepath.Dir(path), string(m[1]))))
		}
		return nil
	})
	sort.Strings(deps)
	for _, dep := range deps {
		if info, err := os.Stat(dep); err == nil && info.IsDir() {
			k.rustTree(dep, done, depth+1)
		}
	}
}

var cargoPath = regexp.MustCompile(`(?m)\bpath\s*=\s*"([^"]+)"`)

func isWorkspaceRoot(manifest string) bool {
	data, err := os.ReadFile(manifest)
	return err == nil && regexp.MustCompile(`(?m)^\s*\[workspace[\].]`).Match(data)
}

// nearestAbove returns the nearest directory from dir up to root that holds
// one of names, or "".
func nearestAbove(dir, root string, names ...string) string {
	for _, d := range ancestors(dir, root) {
		for _, name := range names {
			if _, err := os.Stat(filepath.Join(d, name)); err == nil {
				return d
			}
		}
	}
	return ""
}

func pythonSkip(name string) bool {
	switch name {
	case ".git", config.WorkspaceDir, "__pycache__", ".venv", "venv", ".tox", ".mypy_cache", ".pytest_cache", ".ruff_cache", "node_modules":
		return true
	}
	return false
}

func nodeSkip(name string) bool {
	switch name {
	case ".git", config.WorkspaceDir, "node_modules", ".nuxt", ".output", ".next", "target", "__pycache__", ".venv":
		return true
	}
	return false
}

func rustSkip(name string) bool {
	switch name {
	case ".git", config.WorkspaceDir, "target", "node_modules":
		return true
	}
	return false
}

// typescriptFile accepts the files a TypeScript program can read: sources,
// JSON modules, and the configuration that selects them.
func typescriptFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs", ".json", ".vue":
		// The files this program writes are not its input.
		return !strings.HasSuffix(name, ".docs.json")
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

var relativeImport = regexp.MustCompile(`(?:\bfrom|\bimport|\brequire|\bimport\()\s*\(?\s*['"](\.\.?/[^'"]*)['"]`)

// noEscapingImports fails the key when a source file below dir imports a
// relative path that leaves dir: such a file belongs to the program but is not
// hashed, so the API cannot be cached safely.
func (k *keyHasher) noEscapingImports(dir string) {
	if k.err != nil {
		return
	}
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || k.err != nil {
			return nil
		}
		if d.IsDir() {
			if path != dir && nodeSkip(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		switch strings.ToLower(filepath.Ext(d.Name())) {
		case ".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs", ".vue":
		default:
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		for _, m := range relativeImport.FindAllSubmatch(data, -1) {
			target := filepath.Join(filepath.Dir(path), string(m[1]))
			if rel, err := filepath.Rel(dir, target); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				k.err = fmt.Errorf("%s imports %q from outside %s, which is not tracked", path, m[1], dir)
				return nil
			}
		}
		return nil
	})
}
