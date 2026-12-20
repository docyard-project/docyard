package run

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/apiversion"
	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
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
	// pinned is what a failed extraction adds for an API docyard.lock pins:
	// for a git source, the commit and how to pin it again; for a registry
	// source, the release and that a newer one may fix it. It is "" for an
	// unpinned API and for an https source, whose entry pins nothing.
	pinned string
}

// plan turns one [[api]] table into its extractions. An unversioned local API
// is one extraction in the project; a remote one is fetched first; a
// versioned one is one extraction per version, with the list that names them.
// rev is the revision {rev} stands for in an unversioned local API; empty
// reads it from root.
//
// pin is the API's docyard.lock entry, or nil. With one, plan neither lists
// versions nor resolves tags: it fetches the commit or the registry release
// the entry records, and a release whose checksum differs from the recorded
// one fails.
func plan(api config.API, root, sourceDir, rev string, pin *lock.Entry) ([]job, *VersionList, error) {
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
	key := PinKey(api)
	if api.Versions == nil {
		version, checksum := "", ""
		if pin != nil {
			if version, checksum, err = pinned(spec, key, pin.Commit, pin.Version, pin.Checksum); err != nil {
				return nil, nil, err
			}
		}
		j, err := fetchJob(api, spec, version, checksum, root, sourceDir)
		if err != nil {
			if pin != nil {
				err = pinFailed(spec, version, key, err)
			}
			return nil, nil, err
		}
		if pin != nil {
			j.pinned = pinHint(spec, key, version, false)
		}
		return []job{j}, nil, nil
	}

	var selected []lock.Selected
	if pin != nil {
		if selected = pin.Selected; len(selected) == 0 {
			return nil, nil, fmt.Errorf("docyard.lock records no versions for %s; run docyard update %s", key, key)
		}
	} else if selected, err = selectVersions(api, spec, root); err != nil {
		return nil, nil, err
	}
	list := &VersionList{}
	var jobs []job
	for _, sel := range selected {
		at, checksum := firstNonEmpty(sel.Commit, sel.Version), ""
		var err error
		if pin != nil {
			at, checksum, err = pinned(spec, key, sel.Commit, sel.Version, sel.Checksum)
		}
		var j job
		if err == nil {
			if j, err = fetchJob(api, spec, at, checksum, root, sourceDir); err != nil && pin != nil {
				err = pinFailed(spec, at, key, err)
			} else if pin != nil {
				j.pinned = pinHint(spec, key, at, true)
			}
		}
		if err != nil {
			// The version fails on its own; the others are still extracted
			// and keep their cached results.
			j = job{api: api, err: fmt.Errorf("version %s: %w", sel.Name, err)}
		}
		j.slug = sel.Slug
		jobs = append(jobs, j)
		list.Versions = append(list.Versions, VersionEntry{Slug: sel.Slug, Version: sel.Name, Unreleased: sel.Unreleased, Prerelease: sel.Prerelease})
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

// selectVersions lists what the source of a versioned API offers and selects
// its versions. A git tag or branch is selected at the commit the listing
// names: a branch moves, so the commit it points at now is what is
// extracted, and a tag needs no second lookup. A registry release is
// selected by its version.
func selectVersions(api config.API, spec source.Spec, root string) ([]lock.Selected, error) {
	refs, err := source.Refs(spec, root)
	if err != nil {
		return nil, fmt.Errorf("list the versions of %s: %w", describe(spec), err)
	}
	available := make([]apiversion.Ref, len(refs))
	for i, r := range refs {
		available[i] = apiversion.Ref{Name: r.Name, Branch: r.Branch}
	}
	chosen, err := apiversion.Select(api.Versions, available)
	if err != nil {
		return nil, fmt.Errorf("versions of %s: %w", describe(spec), err)
	}
	selected := make([]lock.Selected, len(chosen))
	for i, c := range chosen {
		ref := refs[c.Ref]
		selected[i] = lock.Selected{Slug: c.Slug, Name: ref.Name, Unreleased: c.Unreleased, Prerelease: c.Prerelease, Commit: ref.Commit}
		if registry(spec.Kind) {
			selected[i].Version = ref.Name
		}
	}
	return selected, nil
}

// registry reports whether a source of kind is a registry release, which
// docyard.lock pins by its version and checksum.
func registry(kind source.Kind) bool {
	return kind == source.KindPyPI || kind == source.KindNPM || kind == source.KindCrates
}

// pinned is what a pin of docyard.lock fetches: the recorded commit of a git
// source, or the recorded release of a registry source and its checksum,
// which the fetch must match. key names the entry in messages.
func pinned(spec source.Spec, key, commit, version, checksum string) (at, sum string, err error) {
	switch {
	case spec.Kind == source.KindGit:
		if commit == "" {
			return "", "", fmt.Errorf("docyard.lock records no commit for %s; run docyard update %s", key, key)
		}
		return commit, "", nil
	case registry(spec.Kind):
		if version == "" || checksum == "" {
			return "", "", fmt.Errorf("docyard.lock records no version and checksum for %s; run docyard update %s", key, key)
		}
		return version, checksum, nil
	}
	return "", "", nil
}

// pinFailed describes the failure of a pinned fetch at version: a registry
// release that no longer has the recorded checksum says how to accept it,
// and a git tree that cannot be read at the recorded commit how to pin
// another.
func pinFailed(spec source.Spec, version, key string, err error) error {
	var changed *source.ChangedError
	if errors.As(err, &changed) {
		return checksumMismatch(spec, version, key, changed.Published, changed.Pinned)
	}
	if spec.Kind == source.KindGit {
		return fmt.Errorf("%w; %s", err, pinHint(spec, key, version, false))
	}
	return err
}

// pinHint says what docyard.lock pins an API to and what docyard update can
// do about a pinned tree that cannot be read or extracted: pin a git source
// again, or move a registry source to a newer release, which for an API
// without versions src names. It is "" when the entry pins no commit or
// release, as for an https source.
func pinHint(spec source.Spec, key, at string, versioned bool) string {
	switch {
	case at == "":
		return ""
	case spec.Kind == source.KindGit:
		return fmt.Sprintf("docyard.lock pins %s at %s: run docyard update %s to pin it again", key, at, key)
	case registry(spec.Kind) && versioned:
		return fmt.Sprintf("docyard.lock pins %s to release %s; a newer release may fix it: run docyard update %s", key, at, key)
	case registry(spec.Kind):
		return fmt.Sprintf("docyard.lock pins %s to release %s; a newer release may fix it: name the newer release in src and run docyard update %s", key, at, key)
	}
	return ""
}

// checksumMismatch is the error of a registry release whose checksum got
// differs from the checksum want that docyard.lock records under key. A
// PyPI release can gain files after it was published, and the file read is
// then another one, so the message says the release changed.
func checksumMismatch(spec source.Spec, version, key, got, want string) error {
	spec.Version, spec.Sub = version, ""
	if spec.Kind == source.KindPyPI {
		return fmt.Errorf("%s: the release changed on PyPI after docyard.lock recorded it, as when a wheel is added to it: the file Docyard reads now has checksum %s, and docyard.lock records %s; run docyard update %s to accept it", spec, got, want, key)
	}
	return fmt.Errorf("%s: the registry's file has checksum %s, and docyard.lock records %s; run docyard update %s to accept it", spec, got, want, key)
}

// PinKey is the name of an API's entry in docyard.lock: "api:<name>".
func PinKey(api config.API) string { return "api:" + api.EffectiveName() }

// CheckPinKeys fails when two remote [[api]] tables in apis have one PinKey,
// since one lock entry cannot pin both. Only an unnamed Rust table can share
// its name with another, as validation leaves that name to the crate's
// Cargo.toml. The error names the tables by their index in apis.
func CheckPinKeys(apis []config.API) error {
	first := map[string]int{}
	for i, api := range apis {
		if spec, err := source.Parse(api.Src); err != nil || !spec.Remote() {
			continue
		}
		key := PinKey(api)
		if j, ok := first[key]; ok {
			return fmt.Errorf("api[%d]: shares the lock entry %s with api[%d]; set name on one of them", i, key, j)
		}
		first[key] = i
	}
	return nil
}

// ResolveAPI resolves a remote [[api]] table to its lock entry, fetching what
// it pins: a git commit, whose tree must hold the #path and suit the
// language; a registry version and its checksum, as the registry publishes
// it now; for `versions`, the selection apiversion.Select makes now, each
// fetched; for https, the address alone, fetching nothing. What it fetches
// stays in the source cache for the build. A version that cannot be fetched
// fails the whole entry. root is the project root, and sourceDir keeps
// fetched sources (empty uses DefaultSourceDir).
func ResolveAPI(api config.API, root, sourceDir string) (lock.Entry, error) {
	spec, err := source.Parse(api.Src)
	if err != nil {
		return lock.Entry{}, err
	}
	if !spec.Remote() {
		return lock.Entry{}, fmt.Errorf("%s is a local path, which docyard.lock does not pin", api.Src)
	}
	entry := lock.Entry{Src: api.Src}
	if spec.Kind == source.KindHTTPS {
		return entry, nil
	}
	if sourceDir == "" {
		if sourceDir, err = DefaultSourceDir(); err != nil {
			return lock.Entry{}, err
		}
	}
	if api.Versions == nil {
		if spec.Kind == source.KindGit {
			commit, ref, err := source.ResolveGit(spec)
			if err != nil {
				return lock.Entry{}, err
			}
			if err := checkTree(api, spec, commit, root, sourceDir); err != nil {
				return lock.Entry{}, err
			}
			entry.URL, entry.Ref, entry.Commit = spec.URL, ref, commit
			return entry, nil
		}
		sum, err := releaseChecksum(api, spec, spec.Version, sourceDir)
		if err != nil {
			return lock.Entry{}, err
		}
		entry.Version, entry.Checksum = spec.Version, sum
		return entry, nil
	}
	selected, err := selectVersions(api, spec, root)
	if err != nil {
		return lock.Entry{}, err
	}
	key := PinKey(api)
	for i, sel := range selected {
		if registry(spec.Kind) {
			if selected[i].Checksum, err = releaseChecksum(api, spec, sel.Version, sourceDir); err != nil {
				return lock.Entry{}, fmt.Errorf("version %s: the release could not be downloaded, so %s cannot be locked; narrow the API's versions to leave it out, or try again: %w", sel.Name, key, err)
			}
			continue
		}
		if err := checkTree(api, spec, sel.Commit, root, sourceDir); err != nil {
			return lock.Entry{}, fmt.Errorf("version %s: the tree at %s could not be read, so %s cannot be locked; narrow the API's versions to leave it out, or try again: %w", sel.Name, sel.Commit, key, err)
		}
	}
	entry.Versions, entry.Selected = slices.Clone(api.Versions), selected
	return entry, nil
}

// checkTree fetches a git source at commit and checks what the extraction
// reads there: the #path exists, the package of a Python API can be found,
// an OpenAPI document is a file, and a Rust crate has its Cargo.toml.
func checkTree(api config.API, spec source.Spec, commit, root, sourceDir string) error {
	j, err := fetchJob(api, spec, commit, "", root, sourceDir)
	if err != nil {
		return err
	}
	at := spec
	at.Version, at.Sub = commit, ""
	switch api.Language {
	case config.LangOpenAPI:
		if !isFile(j.api.Src) {
			return fmt.Errorf("%s: %s is not a file, which an OpenAPI document is", at, spec.Sub)
		}
	case config.LangRust:
		if !isFile(filepath.Join(j.api.Src, "Cargo.toml")) {
			return fmt.Errorf("%s: %s holds no Cargo.toml, which a Rust crate has", at, firstNonEmpty(spec.Sub, "the repository's top"))
		}
	}
	return nil
}

// releaseChecksum fetches a registry release as the registry publishes it
// now and returns its checksum. For PyPI that is the file it would choose
// among the release's files today, so a cached entry of another file of the
// release, such as an sdist cached before a wheel was added, is replaced.
func releaseChecksum(api config.API, spec source.Spec, version, sourceDir string) (string, error) {
	if version == "" {
		return "", fmt.Errorf("%s: a %s source needs a version", spec, spec.Kind)
	}
	published, err := source.Published(spec, version)
	if err != nil {
		return "", err
	}
	got, err := source.FetchPinned(spec, version, published, api.Language, sourceDir)
	if err != nil {
		return "", err
	}
	return got.Checksum, nil
}

// fetchSource makes the source local at version, pinned to checksum when it
// is not empty.
func fetchSource(api config.API, spec source.Spec, version, checksum, root, sourceDir string) (source.Fetched, error) {
	if checksum != "" {
		return source.FetchPinned(spec, version, checksum, api.Language, sourceDir)
	}
	return source.Fetch(spec, version, api.Language, root, sourceDir)
}

// CurrentPins keeps the entries of f that match apis as written: the entry
// under an API's PinKey whose src and versions equal the table's, for a
// remote API. A nil f gives nil.
func CurrentPins(f *lock.File, apis []config.API) map[string]lock.Entry {
	if f == nil {
		return nil
	}
	pins := map[string]lock.Entry{}
	for _, api := range apis {
		key := PinKey(api)
		if e, ok := f.Sources[key]; ok && pinMatches(api, e) {
			pins[key] = e
		}
	}
	return pins
}

// pinMatches reports whether e pins the remote api as written. A git entry
// pins only with full commits, since a branch written in by hand would
// move, and without versions only with the url of src's repository: the
// entries lock.Problems reports as out of date pin nothing.
func pinMatches(api config.API, e lock.Entry) bool {
	spec, err := source.Parse(api.Src)
	if err != nil || !spec.Remote() || e.Src != api.Src || !slices.Equal(e.Versions, api.Versions) {
		return false
	}
	if spec.Kind != source.KindGit {
		return true
	}
	if api.Versions == nil {
		return e.URL == spec.URL && lock.IsCommit(e.Commit)
	}
	for _, sel := range e.Selected {
		if !lock.IsCommit(sel.Commit) {
			return false
		}
	}
	return true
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
// it. The API keeps its options; src becomes the fetched path. A registry
// release with a checksum is fetched pinned to it (see source.FetchPinned).
func fetchJob(api config.API, spec source.Spec, version, checksum, root, sourceDir string) (job, error) {
	got, err := fetchSource(api, spec, version, checksum, root, sourceDir)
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
