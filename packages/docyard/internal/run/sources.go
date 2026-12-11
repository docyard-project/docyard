package run

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/apiversion"
	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
)

// DefaultSourceDir is where fetched sources are kept when Options.SourceDir is
// empty: below the user's cache directory, shared by every project, since a
// release or a commit never changes.
func DefaultSourceDir() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("find the user cache directory for fetched sources: %w", err)
	}
	return filepath.Join(dir, "docyard", "sources"), nil
}

// VersionEntry is one version in a versioned API's list.
type VersionEntry struct {
	Slug       string `json:"slug"`
	Version    string `json:"version"`
	Unreleased bool   `json:"unreleased"`
	Prerelease bool   `json:"prerelease"`
}

// VersionList is the <name>.versions.json file of a versioned API: releases
// newest first, then branches in configuration order. Latest is chosen by
// latestSlug.
type VersionList struct {
	Name     string         `json:"name"`
	Latest   string         `json:"latest"`
	Versions []VersionEntry `json:"versions"`
}

// job is one extraction: an [[api]] table whose src is a local path, the
// project or fetched tree it is read in, and the version it is, if any.
type job struct {
	api  config.API // Src is a local path
	root string     // what Src and source links are relative to
	rev  string     // the revision {rev} stands for; "" reads it from root
	name string     // the API's name, the same for every version
	slug string     // the version; "" for an unversioned API
	// entry names the cache entry: the name, and the version when there is one.
	entry string
	// err is why the version could not be made local; nil when it was.
	err error
}

// plan turns one [[api]] table into its extractions. An unversioned local API
// is one extraction in the project; a remote one is fetched first; a
// versioned one is one extraction per version, with the list that names them.
// rev is the revision {rev} stands for in an unversioned local API; empty
// reads it from root.
func plan(api config.API, root, sourceDir, rev string) ([]job, *VersionList, error) {
	spec, err := source.Parse(api.Src)
	if err != nil {
		return nil, nil, err
	}
	if api.Versions == nil && !spec.Remote() {
		name := resolveName(api, root)
		return []job{{api: api, root: root, rev: rev, name: name, entry: name}}, nil, nil
	}
	if sourceDir == "" {
		if sourceDir, err = DefaultSourceDir(); err != nil {
			return nil, nil, err
		}
	}
	if api.Versions == nil {
		j, err := fetchJob(api, spec, "", root, sourceDir)
		if err != nil {
			return nil, nil, err
		}
		return []job{j}, nil, nil
	}

	refs, err := source.Refs(spec, root)
	if err != nil {
		return nil, nil, fmt.Errorf("list the versions of %s: %w", describe(spec), err)
	}
	available := make([]apiversion.Ref, len(refs))
	for i, r := range refs {
		available[i] = apiversion.Ref{Name: r.Name, Branch: r.Branch}
	}
	selected, err := apiversion.Select(api.Versions, available)
	if err != nil {
		return nil, nil, fmt.Errorf("versions of %s: %w", describe(spec), err)
	}
	list := &VersionList{}
	var jobs []job
	for _, sel := range selected {
		ref := refs[sel.Ref]
		at := ref.Name
		if ref.Commit != "" {
			// The listing names the commit: a branch moves, so the commit it
			// points at now is what is extracted, and a tag needs no second
			// lookup.
			at = ref.Commit
		}
		j, err := fetchJob(api, spec, at, root, sourceDir)
		if err != nil {
			// The version fails on its own; the others are still extracted
			// and keep their cached results.
			j = job{api: api, err: fmt.Errorf("version %s: %w", ref.Name, err)}
		}
		j.slug = sel.Slug
		jobs = append(jobs, j)
		list.Versions = append(list.Versions, VersionEntry{Slug: sel.Slug, Version: ref.Name, Unreleased: sel.Unreleased, Prerelease: sel.Prerelease})
	}
	// Every version shares one name, which is the URL: that of the newest
	// version that could be fetched, since a version that could not has no
	// name of its own (a fetched crate is named by its Cargo.toml).
	list.Name = resolveName(api, root)
	for _, j := range jobs {
		if j.err == nil {
			list.Name = j.name
			break
		}
	}
	list.Latest = latestSlug(list.Versions)
	for i := range jobs {
		jobs[i].name = list.Name
		jobs[i].entry = list.Name + "@" + jobs[i].slug
	}
	return jobs, list, nil
}

// latestSlug is the version a reader sees first: the newest release that is
// not a pre-release, else the newest pre-release, else the first branch.
// versions are in the order of a VersionList.
func latestSlug(versions []VersionEntry) string {
	for _, released := range []bool{true, false} {
		for _, v := range versions {
			if !v.Unreleased && (!released || !v.Prerelease) {
				return v.Slug
			}
		}
	}
	if len(versions) > 0 {
		return versions[0].Slug
	}
	return ""
}

// fetchJob makes the source local at version and describes the extraction of
// it. The API keeps its options; src becomes the fetched path.
func fetchJob(api config.API, spec source.Spec, version, root, sourceDir string) (job, error) {
	got, err := source.Fetch(spec, version, api.Language, root, sourceDir)
	if err != nil {
		return job{}, err
	}
	local := api
	local.Src = got.Path
	local.Versions = nil
	// A git or registry tree without #path: the package is somewhere in it.
	wholeTree := spec.Sub == "" && spec.Kind != source.KindPath
	switch {
	case api.Language == config.LangPython && api.Entry == "":
		// The fetched directory is named by a version or a commit, so the
		// package is named by the source: by its #path, or else by what the
		// release holds, since a distribution's name often differs from
		// its import name (PyYAML installs yaml).
		unnamed := api
		unnamed.Name = ""
		local.Entry = unnamed.EffectiveName()
		if wholeTree {
			dir, pkg, err := pythonPackageDir(got.Path, local.Entry)
			if err != nil {
				return job{}, fmt.Errorf("%s: %w", describe(spec), err)
			}
			local.Src, local.Entry = dir, pkg
		}
	case api.Language == config.LangPython && wholeTree:
		local.Src = pythonEntryDir(got.Path, api.Entry)
	case api.Language == config.LangTypeScript && api.Tsconfig == "" && got.Top != "":
		tsconfig, err := fetchedTsconfig(local, got.Top)
		if err != nil {
			return job{}, fmt.Errorf("%s: %w", describe(spec), err)
		}
		local.Tsconfig = tsconfig
	}
	if local.SourceURL == "" && spec.Kind == source.KindGit {
		local.SourceURL = defaultSourceURL(spec.URL)
	}
	rev := got.Rev
	if rev == "" {
		rev = firstNonEmpty(version, spec.Version)
	}
	name := api.Name
	if name == "" {
		name = api.EffectiveName()
		if api.Language == config.LangRust {
			// A crate is named by its package, as a local one is.
			name = resolveName(local, got.Root)
		}
	}
	// The fetched path names a release or commit directory, or a file such as
	// dist/index.d.ts, so the extractor is given the API's name.
	local.Name = name
	return job{api: local, root: got.Root, rev: rev, name: name, entry: name}, nil
}

// limitTsconfigSearch gives each TypeScript job without a tsconfig the one
// closest above its entry, looked for up to top only, or else a generated one
// at top (see fetchedTsconfig). It is for a copied tree, whose parents are
// the source cache and not the project's.
func limitTsconfigSearch(jobs []job, top string) error {
	for i := range jobs {
		j := &jobs[i]
		if j.err != nil || j.api.Language != config.LangTypeScript || j.api.Tsconfig != "" {
			continue
		}
		local := j.api
		if !filepath.IsAbs(local.Src) {
			local.Src = filepath.Join(j.root, filepath.FromSlash(local.Src))
		}
		tsconfig, err := fetchedTsconfig(local, top)
		if err != nil {
			return err
		}
		j.api.Tsconfig = tsconfig
	}
	return nil
}

// fetchedTsconfigName is the configuration written into a fetched tree that
// has none of its own.
const fetchedTsconfigName = "tsconfig.docyard.json"

// fetchedTsconfig is the tsconfig.json closest above the entry of a fetched
// TypeScript API, looked for up to the top of the fetched tree only: one
// further up, such as in the home directory, is not part of the source. A
// tree without one gets a minimal configuration of its own, written at its
// top, with the settings the extractor uses when there is none. Either way
// the API names it, so neither the extractor nor the cache key looks above
// the tree.
func fetchedTsconfig(api config.API, top string) (string, error) {
	start := api.Src
	if api.Entry != "" {
		start = filepath.Join(start, filepath.FromSlash(api.Entry))
	}
	if info, err := os.Stat(start); err != nil || !info.IsDir() {
		start = filepath.Dir(start)
	}
	if within(top, start) {
		for _, dir := range ancestors(start, top) {
			if p := filepath.Join(dir, "tsconfig.json"); isFile(p) {
				return p, nil
			}
		}
	}
	path := filepath.Join(top, fetchedTsconfigName)
	if existing, err := os.ReadFile(path); err == nil && string(existing) == fetchedTsconfigContent {
		return path, nil
	}
	tmp, err := os.CreateTemp(top, "."+fetchedTsconfigName+"-*")
	if err != nil {
		return "", err
	}
	_, err = tmp.WriteString(fetchedTsconfigContent)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return path, nil
}

// fetchedTsconfigContent resolves modules as bundlers do, which reads both
// ECMAScript and CommonJS packages and their exports, and includes no
// @types package by itself, since those would be looked for above the tree.
const fetchedTsconfigContent = `{
  "compilerOptions": {
    "target": "ES2022",
    "module": "ESNext",
    "moduleResolution": "Bundler",
    "strict": true,
    "skipLibCheck": true,
    "noEmit": true,
    "allowJs": true,
    "types": []
  }
}
`

func isFile(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func isDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

// pythonPackageDir finds the package to document in a fetched Python tree:
// in src/ when that holds a package, as a source tree with that layout
// does, else at the top. It returns the directory holding the package and
// the package's import name.
func pythonPackageDir(root, want string) (string, string, error) {
	src := filepath.Join(root, "src")
	if found, _, _ := pythonCandidates(src, want); len(found) > 0 {
		pkg, err := pythonPackage(src, want)
		if err != nil {
			return "", "", fmt.Errorf("src: %w", err)
		}
		return src, pkg, nil
	}
	pkg, err := pythonPackage(root, want)
	if errors.Is(err, errNoPackage) {
		if _, namespaces, _ := pythonCandidates(src, want); len(namespaces) > 0 {
			for i, n := range namespaces {
				namespaces[i] = "src/" + n
			}
			return "", "", namespaceError(namespaces)
		}
	}
	if err != nil {
		return "", "", err
	}
	return root, pkg, nil
}

// errNoPackage is the error of a directory without Python packages.
var errNoPackage = errors.New("it holds no Python package or module")

// namespaceError says how to document a package inside a namespace package,
// which docyard cannot choose by itself.
func namespaceError(namespaces []string) error {
	return fmt.Errorf("it holds the namespace package %s (a directory without __init__.py), inside which the package to document cannot be found by itself; add #path to src naming the directory that holds the package (such as %s/<name>), and set entry to the package's name",
		strings.Join(namespaces, ", "), namespaces[0])
}

// pythonEntryDir is the directory of a fetched Python tree that holds the
// package entry names: the top, or src/ when only that holds it.
func pythonEntryDir(root, entry string) string {
	holds := func(dir string) bool {
		return isDir(filepath.Join(dir, entry)) || isFile(filepath.Join(dir, entry+".py"))
	}
	if src := filepath.Join(root, "src"); !holds(root) && holds(src) {
		return src
	}
	return root
}

// notAPackage are names at the top of a source tree that hold its tests,
// build scripts, documentation, or examples rather than its API, and the
// src/ that holds the packages of a tree with that layout.
var notAPackage = map[string]bool{
	"src": true, "setup": true, "conftest": true, "noxfile": true, "tasks": true, "manage": true,
	"fabfile": true, "dodo": true, "test": true, "tests": true, "docs": true, "doc": true,
	"examples": true, "example": true, "benchmarks": true, "benchmark": true,
	"build": true, "dist": true,
}

// pythonCandidates lists the packages and modules at the top of dir that may
// be the API: the one named want alone when there is one, else every one
// whose name is an identifier and not a test, build-tool, or documentation
// name. namespaces lists the directories that hold Python files without an
// __init__.py: namespace packages.
func pythonCandidates(dir, want string) (found []string, namespaces []string, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		name := e.Name()
		switch {
		case e.IsDir():
			if !identifier(name) {
				continue
			}
			if !isFile(filepath.Join(dir, name, "__init__.py")) {
				if !notAPackage[name] && holdsPython(filepath.Join(dir, name)) {
					namespaces = append(namespaces, name)
				}
				continue
			}
		case strings.HasSuffix(name, ".py"):
			name = strings.TrimSuffix(name, ".py")
			if !identifier(name) {
				continue
			}
		default:
			continue
		}
		if name == want {
			return []string{name}, nil, nil
		}
		if notAPackage[name] || strings.HasPrefix(name, "test_") {
			continue
		}
		found = append(found, name)
	}
	return found, namespaces, nil
}

// holdsPython reports whether a .py or .pyi file is anywhere below dir.
func holdsPython(dir string) bool {
	found := errors.New("found")
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && (strings.HasSuffix(p, ".py") || strings.HasSuffix(p, ".pyi")) {
			return found
		}
		return nil
	})
	return err == found
}

// pythonPackage returns the import name of the package or module at the top
// of dir: the one named want (a distribution name written as an import name),
// else the only one whose name is public. Metadata directories, vendored
// libraries, and test, build-tool, and documentation modules are not
// packages.
func pythonPackage(dir, want string) (string, error) {
	all, namespaces, err := pythonCandidates(dir, want)
	if err != nil {
		return "", err
	}
	var public []string
	for _, name := range all {
		if !strings.HasPrefix(name, "_") {
			public = append(public, name)
		}
	}
	switch {
	case len(all) == 1 && all[0] == want:
		return want, nil
	case len(public) == 1:
		return public[0], nil
	case len(all) == 0 && len(namespaces) > 0:
		return "", namespaceError(namespaces)
	case len(all) == 0:
		return "", errNoPackage
	}
	return "", fmt.Errorf("it holds the packages %s; set entry to the one to document", strings.Join(all, ", "))
}

func identifier(name string) bool {
	if name == "" || (name[0] >= '0' && name[0] <= '9') {
		return false
	}
	return !strings.ContainsFunc(name, func(r rune) bool {
		return !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
	})
}

// describe names a source in messages: the src string without its version.
func describe(spec source.Spec) string {
	if spec.Kind == source.KindPath {
		return spec.Path
	}
	spec.Version = ""
	return spec.String()
}

// defaultSourceURL is the file view of a repository on a host whose URLs are
// known, as a source_url template, or "" for any other host.
func defaultSourceURL(repo string) string {
	u, err := url.Parse(repo)
	if err != nil || u.Host == "" {
		return ""
	}
	project := strings.TrimSuffix(strings.Trim(u.Path, "/"), ".git")
	if strings.Count(project, "/") < 1 {
		return ""
	}
	base := "https://" + u.Hostname() + "/" + project
	switch u.Hostname() {
	case "github.com":
		return base + "/blob/{rev}/{path}#L{line}"
	case "gitlab.com":
		return base + "/-/blob/{rev}/{path}#L{line}"
	case "codeberg.org":
		return base + "/src/commit/{rev}/{path}#L{line}"
	}
	return ""
}

// writeVersionList writes a versioned API's list beside its directory.
func writeVersionList(list VersionList, dir string) (string, error) {
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, list.Name+".versions.json")
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return "", err
	}
	return path, nil
}
