package run

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// This file holds the rules that decide which inputs of a TypeScript or Rust
// extraction are tracked by the cache key. What the key cannot follow makes the
// key fail, and the API is then extracted on every run: a cache that might be
// stale is worse than none.

// typescriptInputs adds what compiling the entry depends on and refuses what
// the key cannot follow. base is the entry's directory.
func (k *keyHasher) typescriptInputs(tsconfig, base, root string) string {
	if k.err != nil {
		return base
	}
	// The extractor compiles with the explicit tsconfig, or else the closest
	// one above the entry, which it looks for up to the filesystem root.
	if tsconfig == "" {
		for _, dir := range ancestors(base, filepath.VolumeName(base)+string(filepath.Separator)) {
			if _, err := os.Stat(filepath.Join(dir, "tsconfig.json")); err == nil {
				tsconfig = filepath.Join(dir, "tsconfig.json")
				break
			}
		}
	}
	project := base
	if tsconfig != "" {
		project = filepath.Dir(tsconfig)
		chain, err := tsconfigChain(tsconfig, map[string]bool{}, 0)
		if err != nil {
			k.err = err
			return project
		}
		for _, file := range chain {
			k.file("tsconfig", file)
		}
	}

	k.tree("src", project, nodeSkip, typescriptFile)
	k.noEscapingImports(project)
	k.noWorkspaceLinks(project)
	k.manifests(base, root, "package.json", "bun.lock", "bun.lockb",
		"package-lock.json", "pnpm-lock.yaml", "yarn.lock", "npm-shrinkwrap.json")
	k.manifests(project, root, "package.json", "bun.lock", "bun.lockb",
		"package-lock.json", "pnpm-lock.yaml", "yarn.lock", "npm-shrinkwrap.json")
	return project
}

// tsconfigChain returns the tsconfig and every file it extends, or an error
// when it configures module resolution or the file set in a way the key does
// not follow: paths, baseUrl, rootDirs, typeRoots, project references, or an
// include or files entry that leaves the configuration's directory.
func tsconfigChain(path string, seen map[string]bool, depth int) ([]string, error) {
	if seen[path] {
		return nil, nil
	}
	seen[path] = true
	if depth > 10 {
		return nil, fmt.Errorf("%s extends more than 10 levels deep", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg struct {
		Extends         json.RawMessage            `json:"extends"`
		CompilerOptions map[string]json.RawMessage `json:"compilerOptions"`
		References      []json.RawMessage          `json:"references"`
		Include         []string                   `json:"include"`
		Files           []string                   `json:"files"`
	}
	if err := json.Unmarshal(stripJSONC(data), &cfg); err != nil {
		return nil, fmt.Errorf("%s cannot be read to track what it configures: %w", path, err)
	}
	for _, option := range []string{"paths", "baseUrl", "rootDirs", "typeRoots", "plugins"} {
		if _, ok := cfg.CompilerOptions[option]; ok {
			return nil, fmt.Errorf("%s sets compilerOptions.%s, which the cache does not follow", path, option)
		}
	}
	if len(cfg.References) > 0 {
		return nil, fmt.Errorf("%s has project references, which the cache does not follow", path)
	}
	for _, entry := range append(append([]string{}, cfg.Include...), cfg.Files...) {
		if filepath.IsAbs(entry) || strings.HasPrefix(filepath.ToSlash(entry), "..") {
			return nil, fmt.Errorf("%s includes %q, outside its own directory", path, entry)
		}
	}

	chain := []string{path}
	var extends []string
	if len(cfg.Extends) > 0 {
		if err := json.Unmarshal(cfg.Extends, &extends); err != nil {
			var one string
			if err := json.Unmarshal(cfg.Extends, &one); err != nil {
				return nil, fmt.Errorf("%s: extends is neither a string nor a list", path)
			}
			extends = []string{one}
		}
	}
	for _, spec := range extends {
		target, err := resolveExtends(filepath.Dir(path), spec)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		more, err := tsconfigChain(target, seen, depth+1)
		if err != nil {
			return nil, err
		}
		chain = append(chain, more...)
	}
	return chain, nil
}

// resolveExtends finds the file an "extends" value names: a relative or
// absolute path, or a package found in a node_modules above dir.
func resolveExtends(dir, spec string) (string, error) {
	candidates := func(base string) []string {
		out := []string{base}
		if filepath.Ext(base) != ".json" {
			out = append(out, base+".json", filepath.Join(base, "tsconfig.json"))
		}
		return out
	}
	var options []string
	if filepath.IsAbs(spec) || strings.HasPrefix(spec, "./") || strings.HasPrefix(spec, "../") {
		options = candidates(filepath.Join(dir, spec))
	} else {
		for _, d := range ancestors(dir, filepath.VolumeName(dir)+string(filepath.Separator)) {
			options = append(options, candidates(filepath.Join(d, "node_modules", spec))...)
		}
	}
	for _, c := range options {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c, nil
		}
	}
	return "", fmt.Errorf("cannot find the configuration %q it extends", spec)
}

// stripJSONC removes the comments and trailing commas a tsconfig may hold.
func stripJSONC(data []byte) []byte {
	var out bytes.Buffer
	inString := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		switch {
		case inString:
			out.WriteByte(c)
			if c == '\\' && i+1 < len(data) {
				i++
				out.WriteByte(data[i])
			} else if c == '"' {
				inString = false
			}
		case c == '"':
			inString = true
			out.WriteByte(c)
		case c == '/' && i+1 < len(data) && data[i+1] == '/':
			for i < len(data) && data[i] != '\n' {
				i++
			}
			out.WriteByte('\n')
		case c == '/' && i+1 < len(data) && data[i+1] == '*':
			i += 2
			for i+1 < len(data) && !(data[i] == '*' && data[i+1] == '/') {
				i++
			}
			i++
		default:
			out.WriteByte(c)
		}
	}
	return trailingComma.ReplaceAll(out.Bytes(), []byte("$1"))
}

var trailingComma = regexp.MustCompile(`,(\s*[}\]])`)

var bareImport = regexp.MustCompile(`(?:\bfrom|\bimport|\brequire)\s*\(?\s*['"]([^./'"][^'"]*)['"]`)

// noWorkspaceLinks fails the key when a bare import of a source file below dir
// resolves to a symbolic link out of its node_modules: a workspace package
// whose source the lockfile does not describe.
func (k *keyHasher) noWorkspaceLinks(dir string) {
	if k.err != nil {
		return
	}
	packages := map[string]bool{}
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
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
		for _, m := range bareImport.FindAllSubmatch(data, -1) {
			packages[packageName(string(m[1]))] = true
		}
		return nil
	})
	for pkg := range packages {
		if strings.HasPrefix(pkg, "node:") {
			continue
		}
		for _, d := range ancestors(dir, filepath.VolumeName(dir)+string(filepath.Separator)) {
			link := filepath.Join(d, "node_modules", filepath.FromSlash(pkg))
			info, err := os.Lstat(link)
			if err != nil {
				continue
			}
			if info.Mode()&os.ModeSymlink != 0 {
				real, err1 := filepath.EvalSymlinks(link)
				modules, err2 := filepath.EvalSymlinks(filepath.Join(d, "node_modules"))
				if err1 != nil || err2 != nil || !within(modules, real) {
					k.err = fmt.Errorf("import %q resolves to a linked package outside node_modules, whose source the cache does not follow", pkg)
					return
				}
			}
			break
		}
	}
}

// packageName is the package an import specifier names: "@scope/name" or the
// first path segment.
func packageName(spec string) string {
	parts := strings.Split(spec, "/")
	if strings.HasPrefix(spec, "@") && len(parts) > 1 {
		return parts[0] + "/" + parts[1]
	}
	return parts[0]
}

// within reports whether path is dir or lies below it.
func within(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

var (
	rustIncludeAny     = regexp.MustCompile(`\binclude(?:_str|_bytes)?!\s*\(`)
	rustIncludeLiteral = regexp.MustCompile(`\binclude(?:_str|_bytes)?!\s*\(\s*"([^"]*)"\s*,?\s*\)`)
	rustModPath        = regexp.MustCompile(`#\[\s*path\s*=\s*"([^"]+)"\s*\]`)
)

// rustFileReferences refuses a crate whose sources read files the key does not
// hash. trees are the directories hashed: each include and path attribute must
// name a literal path inside one of them, and a build script, which may read
// anything, is refused outright.
func rustFileReferences(trees []string) error {
	insideTrees := func(path string) bool {
		for _, t := range trees {
			if within(t, path) {
				return true
			}
		}
		return false
	}
	var problem error
	for _, tree := range trees {
		_ = filepath.WalkDir(tree, func(path string, d fs.DirEntry, err error) error {
			if err != nil || problem != nil {
				return nil
			}
			if d.IsDir() {
				if path != tree && rustSkip(d.Name()) {
					return filepath.SkipDir
				}
				return nil
			}
			if d.Name() == "build.rs" {
				problem = fmt.Errorf("%s is a build script, which may read files the cache does not follow", path)
				return nil
			}
			if filepath.Ext(d.Name()) != ".rs" {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			dir := filepath.Dir(path)
			if len(rustIncludeAny.FindAll(data, -1)) != len(rustIncludeLiteral.FindAll(data, -1)) {
				problem = fmt.Errorf("%s includes a file by a computed path, which the cache does not follow", path)
				return nil
			}
			var targets []string
			for _, m := range rustIncludeLiteral.FindAllSubmatch(data, -1) {
				targets = append(targets, string(m[1]))
			}
			for _, m := range rustModPath.FindAllSubmatch(data, -1) {
				targets = append(targets, string(m[1]))
			}
			for _, target := range targets {
				resolved := target
				if !filepath.IsAbs(resolved) {
					resolved = filepath.Join(dir, resolved)
				}
				if !insideTrees(filepath.Clean(resolved)) {
					problem = fmt.Errorf("%s reads %q, outside the directories the cache follows", path, target)
					return nil
				}
			}
			return nil
		})
	}
	return problem
}
