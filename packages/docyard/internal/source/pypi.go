package source

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var pypiSeparators = regexp.MustCompile(`[-_.]+`)

// pypiKey is a project name in PyPI's normalized form (PEP 503).
func pypiKey(name string) string {
	return pypiSeparators.ReplaceAllString(strings.ToLower(name), "-")
}

// pypiRefs lists the releases of a project that have at least one file that
// is not yanked.
func pypiRefs(s Spec) ([]Ref, error) {
	b, err := get(PyPIURL + "/pypi/" + pypiKey(s.Name) + "/json")
	if err != nil {
		return nil, registryError(at(s), "PyPI", err)
	}
	var project struct {
		Releases map[string][]pypiDist `json:"releases"`
	}
	if err := json.Unmarshal(b, &project); err != nil {
		return nil, fmt.Errorf("%s: PyPI's answer is not the JSON API's: %w", at(s), err)
	}
	var refs []Ref
	for version, files := range project.Releases {
		if slices.ContainsFunc(files, func(f pypiDist) bool { return !f.Yanked }) {
			refs = append(refs, Ref{Name: version})
		}
	}
	return refs, nil
}

type pypiDist struct {
	Filename    string            `json:"filename"`
	URL         string            `json:"url"`
	PackageType string            `json:"packagetype"`
	Digests     map[string]string `json:"digests"`
	Yanked      bool              `json:"yanked"`
}

// fetchPyPI unpacks one file of a release: a pure-Python wheel, else any
// wheel, else the sdist. A wheel's compiled modules each need a .pyi stub; an
// sdist must hold Python modules.
func fetchPyPI(s Spec, version, cacheDir string) (Fetched, error) {
	name := label(s, version)
	dir := filepath.Join(cacheDir, "pypi", pypiKey(s.Name), version)
	fill := func(tmp string) (string, error) {
		file, want, err := pypiDownload(s, version, name)
		if err != nil {
			return "", err
		}
		unpack, check := extractTarGzFile, checkModules
		if file.PackageType == "bdist_wheel" {
			unpack, check = extractZip, checkStubs
		}
		sum, err := fetchArchive(name, file.URL, want, tmp, unpack)
		if err != nil {
			return "", err
		}
		return sum, check(name, tmp)
	}
	published := func() (string, error) {
		_, sum, err := pypiDownload(s, version, name)
		return sum, err
	}
	sum, err := cachedRelease(dir, fill, published)
	if err != nil {
		return Fetched{}, err
	}
	return Fetched{Root: dir, Path: subPath(dir, s.Sub), Top: dir, Checksum: sum}, nil
}

// pypiDownload is the file of a release that fetchPyPI reads, and the checksum
// PyPI publishes for it.
func pypiDownload(s Spec, version, name string) (pypiDist, string, error) {
	b, err := get(PyPIURL + "/pypi/" + pypiKey(s.Name) + "/" + version + "/json")
	if err != nil {
		return pypiDist{}, "", registryError(name, "PyPI", err)
	}
	var release struct {
		URLs []pypiDist `json:"urls"`
	}
	if err := json.Unmarshal(b, &release); err != nil {
		return pypiDist{}, "", fmt.Errorf("%s: PyPI's answer is not the JSON API's: %w", name, err)
	}
	file, ok := choosePyPIFile(release.URLs)
	if !ok {
		return pypiDist{}, "", fmt.Errorf("%s: the release has no wheel or sdist (.tar.gz) to read", name)
	}
	digest := file.Digests["sha256"]
	if digest == "" {
		return pypiDist{}, "", fmt.Errorf("%s: PyPI publishes no sha256 for %s", name, file.Filename)
	}
	sum, err := sha256Checksum(name, "PyPI", digest)
	if err != nil {
		return pypiDist{}, "", err
	}
	return file, sum, nil
}

// choosePyPIFile picks the file to read: a pure-Python wheel, then any
// wheel, then a .tar.gz sdist. Yanked files are skipped.
func choosePyPIFile(files []pypiDist) (pypiDist, bool) {
	rank := func(f pypiDist) int {
		switch {
		case f.Yanked:
			return 0
		case f.PackageType == "bdist_wheel" && strings.HasSuffix(f.Filename, "-none-any.whl"):
			return 3
		case f.PackageType == "bdist_wheel":
			return 2
		case f.PackageType == "sdist" && strings.HasSuffix(f.Filename, ".tar.gz"):
			return 1
		}
		return 0
	}
	best, bestRank := pypiDist{}, 0
	for _, f := range files {
		if r := rank(f); r > bestRank {
			best, bestRank = f, r
		}
	}
	return best, bestRank > 0
}

// checkStubs fails when a compiled module (.so or .pyd) of the unpacked wheel
// in dir has no .pyi stub beside it, listing every such module.
func checkStubs(name, dir string) error {
	var missing []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		ext := filepath.Ext(p)
		if ext != ".so" && ext != ".pyd" {
			return nil
		}
		module, _, _ := strings.Cut(d.Name(), ".")
		if !importable(dir, filepath.Dir(p), module) {
			return nil
		}
		stub := filepath.Join(filepath.Dir(p), module+".pyi")
		if _, err := os.Stat(stub); errors.Is(err, fs.ErrNotExist) {
			rel, _ := filepath.Rel(dir, filepath.Join(filepath.Dir(p), module))
			missing = append(missing, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return fmt.Errorf("%s: the wheel has compiled modules without a .pyi stub, so their API cannot be read: %s", name, strings.Join(missing, ", "))
	}
	return nil
}

// importable reports whether module in the directory pkg below root can be
// imported: its name and every directory between root and pkg are Python
// identifiers. Libraries a wheel vendors (in "<name>.libs") and its .data and
// .dist-info directories are not.
func importable(root, pkg, module string) bool {
	rel, err := filepath.Rel(root, pkg)
	if err != nil {
		return false
	}
	parts := []string{module}
	if rel != "." {
		parts = append(parts, strings.Split(filepath.ToSlash(rel), "/")...)
	}
	for _, part := range parts {
		if !identifier.MatchString(part) {
			return false
		}
	}
	return true
}

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// checkModules fails when the unpacked sdist in dir holds no Python module
// besides a setup.py at its top.
func checkModules(name, dir string) error {
	found := errors.New("found")
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".py" {
			return err
		}
		if filepath.Dir(p) == dir && d.Name() == "setup.py" {
			return nil
		}
		return found
	})
	if err == found {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("%s: the release has no wheel, and its sdist holds no Python modules", name)
}

// registryError describes a failed registry request; a 404 means the
// package or release does not exist.
func registryError(name, registry string, err error) error {
	if errors.Is(err, errNotFound) {
		return fmt.Errorf("%s: not found on %s", name, registry)
	}
	return fmt.Errorf("%s: %w", name, err)
}
