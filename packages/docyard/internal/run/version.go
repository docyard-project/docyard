package run

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// A versionSource is one place a project records its version.
type versionSource struct {
	// file is the manifest's name, looked for in the source directory and each
	// directory above it up to the project root.
	file string
	// read returns the version a manifest holds, or "" when it holds none.
	read func(data []byte) string
}

// versionSources lists, per language, where the version is looked up when the
// extractor found none (the extractor's own source, such as a package's
// __version__ or a crate's metadata, always comes first). The first manifest
// that yields a version wins.
func versionSources(language string) []versionSource {
	switch language {
	case config.LangPython:
		return []versionSource{{"pyproject.toml", readPyproject}}
	case config.LangTypeScript:
		return []versionSource{{"package.json", readPackageJSON}}
	case config.LangRust:
		return []versionSource{{"Cargo.toml", readCargo}}
	}
	return nil
}

// fillVersion completes f.Version from the project's manifests when the
// extractor left it empty, and records in the file's diagnostics (level info)
// where the version came from, or where it looked and found none. An API whose
// version is known is left as the extractor wrote it.
func fillVersion(f *schema.File, api config.API, root string) {
	if f.Version != "" {
		return
	}
	sources := versionSources(api.Language)
	if len(sources) == 0 {
		if api.Language == config.LangOpenAPI {
			f.Diagnostics = append(f.Diagnostics, schema.Diagnostic{
				Level:   schema.LevelInfo,
				Message: "no version: the spec has no info.version",
			})
		}
		return
	}
	start := api.Src
	if !filepath.IsAbs(start) {
		start = filepath.Join(root, start)
	}
	if info, err := os.Stat(start); err == nil && !info.IsDir() {
		start = filepath.Dir(start)
	}

	var tried []string
	for _, src := range sources {
		for _, dir := range ancestors(start, root) {
			path := filepath.Join(dir, src.file)
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			rel := schema.ProjectPath(root, root, path)
			if v := src.read(data); v != "" {
				f.Version = v
				f.Diagnostics = append(f.Diagnostics, schema.Diagnostic{
					Level:   schema.LevelInfo,
					Message: fmt.Sprintf("version %s read from %s; the extractor found none", v, rel),
					File:    rel,
				})
				return
			}
			tried = append(tried, rel)
		}
	}
	msg := "no version found: the extractor found none"
	if len(tried) > 0 {
		msg += fmt.Sprintf(", and %s declares none", strings.Join(tried, ", "))
	} else {
		msg += fmt.Sprintf(", and there is no %s", versionSources(api.Language)[0].file)
	}
	f.Diagnostics = append(f.Diagnostics, schema.Diagnostic{Level: schema.LevelInfo, Message: msg})
}

// ancestors lists dir and each directory above it, nearest first, up to and
// including stop. A dir outside stop yields only dir.
func ancestors(dir, stop string) []string {
	dir, stop = filepath.Clean(dir), filepath.Clean(stop)
	if rel, err := filepath.Rel(stop, dir); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return []string{dir}
	}
	var out []string
	for {
		out = append(out, dir)
		if dir == stop {
			return out
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return out
		}
		dir = parent
	}
}

func readPyproject(data []byte) string {
	var doc struct {
		Project struct {
			Version string `toml:"version"`
		} `toml:"project"`
		Tool struct {
			Poetry struct {
				Version string `toml:"version"`
			} `toml:"poetry"`
		} `toml:"tool"`
	}
	if _, err := toml.Decode(string(data), &doc); err != nil {
		return ""
	}
	if doc.Project.Version != "" {
		return doc.Project.Version
	}
	return doc.Tool.Poetry.Version
}

func readPackageJSON(data []byte) string {
	var doc struct {
		Version string `json:"version"`
	}
	if json.Unmarshal(data, &doc) != nil {
		return ""
	}
	return doc.Version
}

func readCargo(data []byte) string {
	var doc struct {
		Package struct {
			Version any `toml:"version"`
		} `toml:"package"`
		Workspace struct {
			Package struct {
				Version string `toml:"version"`
			} `toml:"package"`
		} `toml:"workspace"`
	}
	if _, err := toml.Decode(string(data), &doc); err != nil {
		return ""
	}
	// "version.workspace = true" is a table, resolved from the workspace root.
	if v, ok := doc.Package.Version.(string); ok {
		return v
	}
	return doc.Workspace.Package.Version
}
