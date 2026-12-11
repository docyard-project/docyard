package build

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
	"github.com/docyard-project/docyard/packages/docyard/internal/run"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
	"github.com/docyard-project/docyard/packages/docyard/internal/versions"
)

// siteVersionAPIs writes the API files of every past site version to
// dest/@<version>/: each API whose code is in the project is extracted from
// the project as it was at the version's tag, without API versions, and each
// API with a remote source is copied from the current build (its newest
// release when it is versioned). An API that cannot be extracted at a tag,
// usually because its source did not exist yet, is left out of that version
// with a warning. dest is the directory the current APIs were written to, and
// names the name each [[api]] table was written under there (nil derives it
// from the table).
func siteVersionAPIs(p *config.Project, o Options, slots []versions.Slot, dest string, names []string) error {
	entries, err := os.ReadDir(dest)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "@") {
			if err := os.RemoveAll(filepath.Join(dest, e.Name())); err != nil {
				return err
			}
		}
	}
	if !o.NoCache {
		pruneSiteScopes(run.CacheDir(p.Root), slots)
	}
	if len(slots) == 0 || len(p.Config.APIs) == 0 {
		return nil
	}

	var local []config.API
	var remote []string
	for i, api := range p.Config.APIs {
		spec, err := source.Parse(api.Src)
		if err != nil {
			return err
		}
		if spec.Remote() {
			// A fetched crate is named by its Cargo.toml, which only the
			// current extraction read.
			name := api.EffectiveName()
			if i < len(names) && names[i] != "" {
				name = names[i]
			}
			remote = append(remote, name)
			continue
		}
		api.Versions = nil
		local = append(local, api)
	}

	sourceDir, err := run.DefaultSourceDir()
	if err != nil {
		return err
	}
	for _, slot := range slots {
		out := filepath.Join(dest, "@"+slot.Slug)
		if err := os.MkdirAll(out, 0o755); err != nil {
			return err
		}
		for _, name := range remote {
			if err := copyCurrentAPI(dest, name, out); err != nil {
				return fmt.Errorf("version %s: %w", slot.Slug, err)
			}
		}
		if len(local) == 0 {
			continue
		}
		tree, err := source.Fetch(source.Spec{Kind: source.KindPath, Path: "."}, slot.Tag, "", p.Root, sourceDir)
		if err != nil {
			warn(o.Stderr, "version %s: no API reference: %v", slot.Slug, err)
			continue
		}
		// The tree is a copy, not a checkout, so {rev} is given its commit.
		runOpts := run.Options{Strict: o.Strict || p.Config.Extract.Strict, CacheScope: "site-" + slot.Slug, SourceDir: sourceDir, Rev: tree.Rev, Top: tree.Top}
		if !o.NoCache {
			if runOpts.CacheDir, err = run.OpenCache(p.Root); err != nil {
				return err
			}
		}
		report := run.ExtractAPIs(local, tree.Root, runOpts)
		for _, res := range report.Failures() {
			warn(o.Stderr, "version %s: %s is left out: %v", slot.Slug, res.Name, res.Err)
		}
		for i := range report.Results {
			if report.Results[i].Failed() {
				report.Results[i].File = nil
			}
		}
		if _, err := report.Write(out); err != nil {
			return fmt.Errorf("version %s: %w", slot.Slug, err)
		}
	}
	return nil
}

// copyCurrentAPI copies the current files of the API name to out: the
// unversioned file, or the newest release of a versioned API, with the spec
// copy an OpenAPI file names.
func copyCurrentAPI(dest, name, out string) error {
	dir := dest
	if data, err := os.ReadFile(filepath.Join(dest, name+".versions.json")); err == nil {
		var list run.VersionList
		if err := json.Unmarshal(data, &list); err != nil {
			return fmt.Errorf("read the versions of api %q: %w", name, err)
		}
		dir = filepath.Join(dest, name, list.Latest)
	}
	file := filepath.Join(dir, name+".docs.json")
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		// The API failed in the current build, which reports it.
		return nil
	}
	if err != nil {
		return err
	}
	if err := fsutil.CopyFile(file, filepath.Join(out, name+".docs.json")); err != nil {
		return err
	}
	var head struct {
		Spec string `json:"spec"`
	}
	if json.Unmarshal(data, &head) == nil && head.Spec != "" {
		spec := filepath.Base(head.Spec)
		return fsutil.CopyFile(filepath.Join(dir, spec), filepath.Join(out, spec))
	}
	return nil
}

// pruneSiteScopes removes the cached extractions of site versions that are no
// longer built.
func pruneSiteScopes(cacheDir string, slots []versions.Slot) {
	keep := map[string]bool{}
	for _, s := range slots {
		keep["site-"+s.Slug] = true
	}
	entries, _ := os.ReadDir(filepath.Join(cacheDir, "scopes"))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "site-") && !keep[e.Name()] {
			_ = os.RemoveAll(filepath.Join(cacheDir, "scopes", e.Name()))
		}
	}
}

func warn(w io.Writer, format string, args ...any) {
	if w != nil {
		fmt.Fprintf(w, "docyard: "+format+"\n", args...)
	}
}
