package source

import (
	"fmt"
	"mime"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// fetchHTTPS downloads an OpenAPI document as is. It has no version, so it is
// downloaded on every call and replaces the previous copy. The file keeps its
// name when that ends in .json, .yaml, or .yml; otherwise the content type
// decides between openapi.json and openapi.yaml.
func fetchHTTPS(s Spec, cacheDir string) (Fetched, error) {
	u, err := url.Parse(s.URL)
	if err != nil {
		return Fetched{}, fmt.Errorf("%s: %w", s.URL, err)
	}
	dir := filepath.Join(cacheDir, "https", shortHash(s.URL))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Fetched{}, err
	}
	removeStale(dir)
	resp, err := request(s.URL, "")
	if err != nil {
		return Fetched{}, err
	}
	defer resp.Body.Close()

	name := path.Base(u.Path)
	switch path.Ext(name) {
	case ".json", ".yaml", ".yml":
	default:
		mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
		switch {
		case strings.HasSuffix(mediaType, "json"):
			name = "openapi.json"
		case strings.HasSuffix(mediaType, "yaml"):
			name = "openapi.yaml"
		default:
			return Fetched{}, fmt.Errorf("%s: neither the address (.json, .yaml, .yml) nor the content type %q says whether the document is JSON or YAML", s.URL, resp.Header.Get("Content-Type"))
		}
	}

	tmp, err := os.CreateTemp(dir, ".tmp-download-*")
	if err != nil {
		return Fetched{}, err
	}
	err = copyAtMost(tmp, resp.Body, maxDocument, s.URL)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	file := filepath.Join(dir, name)
	if err == nil {
		err = os.Rename(tmp.Name(), file)
	}
	if err != nil {
		os.Remove(tmp.Name())
		return Fetched{}, err
	}
	return Fetched{Root: dir, Path: file, Top: dir}, nil
}
