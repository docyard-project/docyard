// Package preview serves a built static site the way static hosts do.
package preview

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Handler serves the files in dir under the base path (with leading and
// trailing slashes): pages without their ".html", and 404.html for the rest.
func Handler(dir, base string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rel, ok := strings.CutPrefix(r.URL.Path, base)
		if !ok {
			if r.URL.Path == "/" || r.URL.Path+"/" == base {
				http.Redirect(w, r, base, http.StatusFound)
				return
			}
			notFound(w, dir)
			return
		}
		// Cleaning a rooted path cannot climb above it.
		clean := strings.TrimPrefix(path.Clean("/"+rel), "/")
		file := filepath.Join(dir, filepath.FromSlash(clean))
		for _, candidate := range []string{file, file + ".html", filepath.Join(file, "index.html")} {
			if serve(w, r, candidate) {
				return
			}
		}
		notFound(w, dir)
	})
}

func serve(w http.ResponseWriter, r *http.Request, file string) bool {
	f, err := os.Open(file)
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		return false
	}
	// ServeContent, not ServeFile, which would redirect index.html requests.
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
	return true
}

func notFound(w http.ResponseWriter, dir string) {
	body, err := os.ReadFile(filepath.Join(dir, "404.html"))
	if err != nil {
		body = []byte("404 page not found\n")
	} else {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	}
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write(body)
}
