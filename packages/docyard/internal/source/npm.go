package source

import (
	"bytes"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// npmAccept asks for the abbreviated packument, which holds what installs
// need (versions and their dist) and is much smaller than the full one.
const npmAccept = "application/vnd.npm.install-v1+json; q=1.0, application/json; q=0.8"

// npmEscape writes a package name as one path segment of a registry URL:
// the "/" of a scoped name becomes %2F.
func npmEscape(name string) string { return strings.ReplaceAll(name, "/", "%2F") }

type npmVersion struct {
	Dist struct {
		Tarball   string `json:"tarball"`
		Integrity string `json:"integrity"`
	} `json:"dist"`
}

func npmPackument(s Spec, name string) (map[string]npmVersion, error) {
	resp, err := request(NPMURL+"/"+npmEscape(s.Name), npmAccept)
	if err != nil {
		return nil, registryError(name, "npm", err)
	}
	defer resp.Body.Close()
	b, err := readDocument(resp.Body, NPMURL+"/"+npmEscape(s.Name))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var doc struct {
		Versions map[string]npmVersion `json:"versions"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("%s: npm's answer is not a package document: %w", name, err)
	}
	return doc.Versions, nil
}

// npmRefs lists the published versions of a package.
func npmRefs(s Spec) ([]Ref, error) {
	versions, err := npmPackument(s, at(s))
	if err != nil {
		return nil, err
	}
	var refs []Ref
	for v := range versions {
		refs = append(refs, Ref{Name: v})
	}
	return refs, nil
}

// fetchNPM unpacks a release, checked against its sha512 integrity. Path is
// the spec's #path, or else the declarations package.json names.
func fetchNPM(s Spec, version, cacheDir string) (Fetched, error) {
	name := label(s, version)
	dir := filepath.Join(cacheDir, "npm", filepath.FromSlash(s.Name), version)
	fill := func(tmp string) (string, error) {
		v, want, err := npmRelease(s, version, name)
		if err != nil {
			return "", err
		}
		file, digest, err := download(v.Dist.Tarball, filepath.Dir(tmp), sha512.New())
		if err != nil {
			return "", fmt.Errorf("%s: %w", name, err)
		}
		defer os.Remove(file)
		got := "sha512-" + base64.StdEncoding.EncodeToString(digest)
		if got != want {
			return "", fmt.Errorf("%s: the download from %s fails its integrity check: npm publishes %s, the file has %s", name, v.Dist.Tarball, want, got)
		}
		if err := extractTarGzFile(file, tmp); err != nil {
			return "", fmt.Errorf("%s: %w", name, err)
		}
		return got, nil
	}
	published := func() (string, error) {
		_, sum, err := npmRelease(s, version, name)
		return sum, err
	}
	sum, err := cachedRelease(dir, fill, published)
	if err != nil {
		return Fetched{}, err
	}
	if s.Sub != "" {
		return Fetched{Root: dir, Path: subPath(dir, s.Sub), Top: dir, Checksum: sum}, nil
	}
	entry, err := npmTypes(name, dir)
	if err != nil {
		return Fetched{}, err
	}
	return Fetched{Root: dir, Path: entry, Top: dir, Checksum: sum}, nil
}

// npmRelease is a version's entry in the package document, and the
// integrity npm publishes for it.
func npmRelease(s Spec, version, name string) (npmVersion, string, error) {
	versions, err := npmPackument(s, name)
	if err != nil {
		return npmVersion{}, "", err
	}
	v, ok := versions[version]
	if !ok {
		return npmVersion{}, "", fmt.Errorf("%s: not found on npm", name)
	}
	sum, err := sha512Integrity(name, v.Dist.Integrity)
	if err != nil {
		return npmVersion{}, "", err
	}
	return v, sum, nil
}

// sha512Integrity is the checksum of a release whose integrity npm
// publishes as integrity: "sha512-<base64>".
func sha512Integrity(name, integrity string) (string, error) {
	algorithm, digest, _ := strings.Cut(integrity, "-")
	if algorithm != "sha512" {
		return "", fmt.Errorf("%s: npm publishes integrity %q; only sha512 integrity is accepted", name, integrity)
	}
	b, err := base64.StdEncoding.DecodeString(digest)
	if err != nil || len(b) != sha512.Size {
		return "", fmt.Errorf("%s: npm publishes the integrity %q, which is not a sha512 integrity", name, integrity)
	}
	return "sha512-" + base64.StdEncoding.EncodeToString(b), nil
}

// npmTypes is the declaration file the package.json in dir names: its types
// or typings field, or else the types condition of exports["."]. The file
// must be TypeScript and inside the package.
func npmTypes(name, dir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return "", fmt.Errorf("%s: the package has no package.json", name)
	}
	var pkg struct {
		Types   string          `json:"types"`
		Typings string          `json:"typings"`
		Exports json.RawMessage `json:"exports"`
	}
	if err := json.Unmarshal(b, &pkg); err != nil {
		return "", fmt.Errorf("%s: package.json: %w", name, err)
	}
	entry := pkg.Types
	if entry == "" {
		entry = pkg.Typings
	}
	if entry == "" && len(pkg.Exports) > 0 {
		if entry, err = exportsTypes(pkg.Exports); err != nil {
			return "", fmt.Errorf("%s: package.json exports: %w", name, err)
		}
	}
	if entry == "" {
		return "", fmt.Errorf("%s: the package has no TypeScript declarations: its package.json names none in types, typings, or the types condition of exports, and a package with JavaScript only cannot be documented", name)
	}
	clean := path.Clean(strings.TrimPrefix(entry, "./"))
	if path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("%s: package.json names the types %s, outside the package", name, entry)
	}
	if !strings.HasSuffix(clean, ".ts") && !strings.HasSuffix(clean, ".mts") && !strings.HasSuffix(clean, ".cts") {
		return "", fmt.Errorf("%s: package.json names the types %s, which is not a .d.ts or .ts file", name, entry)
	}
	p := filepath.Join(dir, filepath.FromSlash(clean))
	if info, err := os.Stat(p); err != nil || info.IsDir() {
		return "", fmt.Errorf("%s: package.json names the types %s, which the package does not contain", name, clean)
	}
	return p, nil
}

// exportsTypes finds the types condition for the package's main entry in an
// exports value. Conditions are read in the order they are written, as Node
// and TypeScript match them; a types condition at a level is taken before
// the others are searched. "" means there is none.
func exportsTypes(raw json.RawMessage) (string, error) {
	keys, values, isObject, err := orderedObject(raw)
	if err != nil || !isObject {
		return "", err
	}
	// An object whose keys are subpaths maps them; the main entry is ".".
	for i, k := range keys {
		if strings.HasPrefix(k, ".") {
			if k == "." {
				return conditionTypes(values[i])
			}
		} else {
			return conditionTypes(raw)
		}
	}
	return "", nil
}

// conditionTypes searches a conditions value for a types string.
func conditionTypes(raw json.RawMessage) (string, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) > 0 && raw[0] == '[' {
		var items []json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			return "", err
		}
		for _, item := range items {
			if t, err := conditionTypes(item); t != "" || err != nil {
				return t, err
			}
		}
		return "", nil
	}
	keys, values, isObject, err := orderedObject(raw)
	if err != nil || !isObject {
		return "", err
	}
	for i, k := range keys {
		if k == "types" {
			var s string
			if json.Unmarshal(values[i], &s) == nil && s != "" {
				return s, nil
			}
		}
	}
	for i, k := range keys {
		if k == "types" {
			continue
		}
		if t, err := conditionTypes(values[i]); t != "" || err != nil {
			return t, err
		}
	}
	return "", nil
}

// orderedObject reads a JSON object's members in the order they are written.
// isObject is false for any other JSON value.
func orderedObject(raw json.RawMessage) (keys []string, values []json.RawMessage, isObject bool, err error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil, nil, false, err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, nil, false, nil
	}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, nil, true, err
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, nil, true, err
		}
		keys = append(keys, tok.(string))
		values = append(values, v)
	}
	if _, err := dec.Token(); err != nil && err != io.EOF {
		return nil, nil, true, err
	}
	return keys, values, true, nil
}
