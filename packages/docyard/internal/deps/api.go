package deps

import (
	"fmt"
	"reflect"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/run"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
)

// remote reports whether an [[api]] table reads a remote source,
// which docyard.lock pins.
func remote(api config.API) bool {
	spec, err := source.Parse(api.Src)
	return err == nil && spec.Remote()
}

// apiWants adds an entry for each remote [[api]] table to want,
// under its run.PinKey, with src and versions as written.
// Two remote tables with one key fail (see run.CheckPinKeys).
func apiWants(p *config.Project, want map[string]lock.Want) error {
	if err := run.CheckPinKeys(p.Config.APIs); err != nil {
		return err
	}
	for _, api := range p.Config.APIs {
		if remote(api) {
			want[run.PinKey(api)] = apiWant(api)
		}
	}
	return nil
}

// apiWant is what a remote [[api]] table asks of its entry: src and versions
// as written, and for a Git source, full commits and, without versions, the
// repository src names as the url.
func apiWant(api config.API) lock.Want {
	w := lock.Want{Src: api.Src, Versions: api.Versions}
	if spec, err := source.Parse(api.Src); err == nil && spec.Kind == source.KindGit {
		w.Git = true
		if api.Versions == nil {
			w.URL = spec.URL
		}
	}
	return w
}

// pinAPIs resolves each remote [[api]] table whose entry is missing, stale,
// names another repository or a commit that is not 40 hex digits (see lock.Problems),
// or is named by move, with run.ResolveAPI, which fetches what it pins into the
// source cache, and reports whether an entry changed.
func pinAPIs(p *config.Project, f *lock.File, want map[string]lock.Want, move func(string) bool, r *resolver) (bool, error) {
	stale := map[string]bool{}
	for _, pr := range f.Problems(want) {
		stale[pr.Key] = pr.Reason != lock.NoLongerUsed
	}
	changed := false
	for i, api := range p.Config.APIs {
		key := run.PinKey(api)
		if _, ok := want[key]; !ok || !remote(api) {
			continue
		}
		if !stale[key] && !move(key) {
			continue
		}
		if !move(key) && repairURL(f, key, want[key]) {
			changed = true
			continue
		}
		cache, err := r.cacheDir()
		if err != nil {
			return false, fmt.Errorf("api[%d]: %w", i, err)
		}
		e, err := run.ResolveAPI(api, p.Root, cache)
		if err != nil {
			return false, fmt.Errorf("api[%d]: %w", i, err)
		}
		if old, ok := f.Sources[key]; !ok || !reflect.DeepEqual(old, e) {
			f.Sources[key] = e
			changed = true
		}
	}
	return changed, nil
}
