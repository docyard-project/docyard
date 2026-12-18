package deps

import (
	"fmt"
	"reflect"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/run"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
)

// shortCommit reports whether e, the entry of a git API, names a commit
// that is not 40 hex digits, for the API or for one of its versions,
// as only a hand edit writes.
func shortCommit(api config.API, e lock.Entry) bool {
	spec, err := source.Parse(api.Src)
	if err != nil || spec.Kind != source.KindGit {
		return false
	}
	if api.Versions == nil {
		return !fullCommit.MatchString(e.Commit)
	}
	for _, sel := range e.Selected {
		if !fullCommit.MatchString(sel.Commit) {
			return true
		}
	}
	return false
}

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
			want[run.PinKey(api)] = lock.Want{Src: api.Src, Versions: api.Versions}
		}
	}
	return nil
}

// pinAPIs resolves each remote [[api]] table whose entry is missing, stale,
// names a commit that is not 40 hex digits (see shortCommit),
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
		if e, ok := f.Sources[key]; ok && shortCommit(api, e) {
			stale[key] = true
		}
		if !stale[key] && !move(key) {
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
