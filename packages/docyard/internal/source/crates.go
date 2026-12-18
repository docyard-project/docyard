package source

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// cratesIndexPath is where the sparse index keeps a crate's entry: by the
// length of the lowercased name, then by its first characters.
func cratesIndexPath(name string) string {
	n := strings.ToLower(name)
	return cratesPrefix(n) + "/" + n
}

// cratesPrefix is the directory prefix of a crate name, in the name's own
// case: "1", "2", "3/<first>", or "<first two>/<next two>".
func cratesPrefix(name string) string {
	switch len(name) {
	case 1, 2:
		return fmt.Sprint(len(name))
	case 3:
		return "3/" + name[:1]
	}
	return name[:2] + "/" + name[2:4]
}

type crateVersion struct {
	Name   string `json:"name"`
	Vers   string `json:"vers"`
	Cksum  string `json:"cksum"`
	Yanked bool   `json:"yanked"`
}

// crateIndex reads a crate's entry from the sparse index: one JSON line per
// published version.
func crateIndex(s Spec, name string) ([]crateVersion, error) {
	b, err := get(CratesIndexURL + "/" + cratesIndexPath(s.Name))
	if err != nil {
		return nil, registryError(name, "crates.io", err)
	}
	var versions []crateVersion
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(nil, 16<<20)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var v crateVersion
		if err := json.Unmarshal(line, &v); err != nil {
			return nil, fmt.Errorf("%s: the crates.io index entry is not JSON lines: %w", name, err)
		}
		versions = append(versions, v)
	}
	return versions, sc.Err()
}

// cratesRefs lists the versions of a crate that are not yanked.
func cratesRefs(s Spec) ([]Ref, error) {
	versions, err := crateIndex(s, at(s))
	if err != nil {
		return nil, err
	}
	var refs []Ref
	for _, v := range versions {
		if !v.Yanked {
			refs = append(refs, Ref{Name: v.Vers})
		}
	}
	return refs, nil
}

// fetchCrate unpacks a .crate archive, checked against the index's sha256.
// The crate's directory is both Root and, without a #path, Path.
func fetchCrate(s Spec, version, cacheDir string) (Fetched, error) {
	name := label(s, version)
	dir := filepath.Join(cacheDir, "crates", strings.ToLower(s.Name), version)
	fill := func(tmp string) (string, error) {
		found, want, err := crateRelease(s, version, name)
		if err != nil {
			return "", err
		}
		b, err := get(CratesIndexURL + "/config.json")
		if err != nil {
			return "", fmt.Errorf("%s: the crates.io index configuration: %w", name, err)
		}
		var config struct {
			DL string `json:"dl"`
		}
		if err := json.Unmarshal(b, &config); err != nil || config.DL == "" {
			return "", fmt.Errorf("%s: the crates.io index configuration names no download address", name)
		}
		sum, err := fetchArchive(name, crateURL(config.DL, found), want, tmp, extractTarGzFile)
		if err != nil {
			return "", err
		}
		if _, err := os.Stat(filepath.Join(tmp, "Cargo.toml")); err != nil {
			return "", fmt.Errorf("%s: the crate archive has no Cargo.toml at its top", name)
		}
		return sum, nil
	}
	published := func() (string, error) {
		_, sum, err := crateRelease(s, version, name)
		return sum, err
	}
	sum, err := cachedRelease(dir, fill, published)
	if err != nil {
		return Fetched{}, err
	}
	return Fetched{Root: dir, Path: subPath(dir, s.Sub), Top: dir, Checksum: sum}, nil
}

// crateRelease is a version's line in the crates.io index, and the checksum
// the index publishes for it.
func crateRelease(s Spec, version, name string) (*crateVersion, string, error) {
	versions, err := crateIndex(s, name)
	if err != nil {
		return nil, "", err
	}
	var found *crateVersion
	for i := range versions {
		if versions[i].Vers == version {
			found = &versions[i]
		}
	}
	if found == nil {
		return nil, "", fmt.Errorf("%s: not found on crates.io", name)
	}
	sum, err := sha256Checksum(name, "crates.io", found.Cksum)
	if err != nil {
		return nil, "", err
	}
	return found, sum, nil
}

// crateURL is the download address of a version: the index's dl template
// with its markers filled in, or, without markers, dl followed by
// /{crate}/{version}/download.
func crateURL(dl string, v *crateVersion) string {
	markers := []string{"{crate}", "{version}", "{prefix}", "{lowerprefix}", "{sha256-checksum}"}
	if !strings.Contains(dl, "{") {
		return strings.TrimSuffix(dl, "/") + "/" + v.Name + "/" + v.Vers + "/download"
	}
	prefix := cratesPrefix(v.Name)
	values := []string{v.Name, v.Vers, prefix, strings.ToLower(prefix), v.Cksum}
	for i, m := range markers {
		dl = strings.ReplaceAll(dl, m, values[i])
	}
	return dl
}
