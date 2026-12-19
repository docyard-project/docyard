package deps

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/run"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
)

// gitKeys maps each role a git source can fill to the setting it fills.
// The role is also the source's name in the lock.
var gitKeys = map[string]string{"design": "site.design"}

// gitRoles lists the roles of gitKeys in order.
var gitRoles = []string{"design"}

var fullCommit = regexp.MustCompile(`^[0-9a-f]{40}$`)

// ParseSources reads --source values, role=dir, into a map from role to
// the absolute directory. A value without "=", a role other than those of
// git sources, a role given twice, or a directory that does not exist is an
// error naming the value.
func ParseSources(values []string) (map[string]string, error) {
	out := map[string]string{}
	for _, v := range values {
		role, dir, ok := strings.Cut(v, "=")
		if !ok || role == "" || dir == "" {
			return nil, fmt.Errorf("--source %s: write role=dir, such as design=../site", v)
		}
		if _, ok := gitKeys[role]; !ok {
			return nil, fmt.Errorf("--source %s: the role is one of %s, not %s", v, strings.Join(gitRoles, ", "), role)
		}
		if _, ok := out[role]; ok {
			return nil, fmt.Errorf("--source %s: %s is given twice", v, role)
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return nil, fmt.Errorf("--source %s: %w", v, err)
		}
		if info, err := os.Stat(abs); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("--source %s: %s is not a directory", v, dir)
		}
		out[role] = abs
	}
	return out, nil
}

// gitWants adds the project's git sources to want, by role.
func gitWants(p *config.Project, want map[string]lock.Want) {
	if design := p.Config.Site.Design; strings.HasPrefix(design, "git+") {
		want["design"] = lock.Want{Src: design}
	}
}

// gitEntry resolves spec, as it is now, to a lock entry.
func gitEntry(spec source.Spec) (lock.Entry, error) {
	commit, ref, err := source.ResolveGit(spec)
	if err != nil {
		return lock.Entry{}, err
	}
	return lock.Entry{Src: spec.String(), URL: spec.URL, Ref: ref, Commit: commit}, nil
}

// pin resolves each git source in want whose entry is missing, stale,
// names a commit that is not 40 hex digits (edited by hand), or is named
// by move, and reports whether an entry changed.
// It contacts each such repository (git ls-remote), and fetches nothing.
func pin(f *lock.File, want map[string]lock.Want, move func(role string) bool) (bool, error) {
	stale := map[string]bool{}
	for _, pr := range f.Problems(want) {
		stale[pr.Key] = pr.Reason != lock.NoLongerUsed
	}
	for _, role := range gitRoles {
		if e, ok := f.Sources[role]; ok && !fullCommit.MatchString(e.Commit) {
			stale[role] = true
		}
	}
	changed := false
	for _, role := range gitRoles {
		w, ok := want[role]
		if !ok || !stale[role] && !move(role) {
			continue
		}
		spec, err := source.Parse(w.Src)
		if err != nil {
			return false, fmt.Errorf("%s: %w", gitKeys[role], err)
		}
		e, err := gitEntry(spec)
		if err != nil {
			return false, fmt.Errorf("%s: %w", gitKeys[role], err)
		}
		if old, ok := f.Sources[role]; !ok || old.Src != e.Src || old.URL != e.URL || old.Ref != e.Ref || old.Commit != e.Commit {
			f.Sources[role] = e
			changed = true
		}
	}
	return changed, nil
}

// resolver makes the trees of a project's git sources local.
type resolver struct {
	o Options
	// lockName names the lock in messages.
	lockName string
	// offline forbids fetching.
	offline bool
	// cache is the source cache, found when first needed.
	cache string
}

func newResolver(t target, o Options, offline bool) *resolver {
	return &resolver{o: o, lockName: t.name, offline: offline, cache: o.SourceDir}
}

func (r *resolver) cacheDir() (string, error) {
	if r.cache == "" {
		dir, err := run.DefaultSourceDir()
		if err != nil {
			return "", err
		}
		r.cache = dir
	}
	return r.cache, nil
}

// tree returns the top of the tree of role at the commit e pins:
// the --source directory for role; else the tree in the source cache;
// else, unless offline, the tree fetched into the cache.
// Callers join spec.Sub.
func (r *resolver) tree(role string, spec source.Spec, e lock.Entry) (string, error) {
	key := gitKeys[role]
	if dir, ok := r.o.Sources[role]; ok {
		return dir, nil
	}
	if !fullCommit.MatchString(e.Commit) {
		return "", fmt.Errorf("%s: %s gives %s the commit %q, which is not 40 hex digits; run docyard update %s",
			key, r.lockName, role, e.Commit, role)
	}
	cache, err := r.cacheDir()
	if err != nil {
		return "", fmt.Errorf("%s: %w", key, err)
	}
	if f, ok := source.CachedGit(spec, e.Commit, cache); ok {
		return f.Top, nil
	}
	if r.offline {
		return "", fmt.Errorf("%s: commit %s of %s is not in the source cache; "+
			"run docyard lock with network access, or pass --source %s=<dir>", key, e.Commit[:12], e.Src, role)
	}
	f, err := source.Fetch(spec, e.Commit, "", "", cache)
	if err != nil {
		return "", fmt.Errorf("%s: %w", key, err)
	}
	return f.Top, nil
}

// apply makes the tree of each git source in want local, points the
// setting it fills at the file inside it, and lists where each came from.
// f holds a current entry for each.
func (r *resolver) apply(p *config.Project, f *lock.File, want map[string]lock.Want) ([]Origin, error) {
	for _, role := range gitRoles {
		if _, ok := r.o.Sources[role]; ok {
			if _, wanted := want[role]; !wanted {
				return nil, fmt.Errorf("--source %s: %s is not a git source, so there is no tree to replace", role, gitKeys[role])
			}
		}
	}
	var origins []Origin
	for _, role := range gitRoles {
		w, ok := want[role]
		if !ok {
			continue
		}
		key := gitKeys[role]
		spec, err := source.Parse(w.Src)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		e := f.Sources[role]
		top, err := r.tree(role, spec, e)
		if err != nil {
			return nil, err
		}
		file := filepath.Join(top, filepath.FromSlash(spec.Sub))
		dir := r.o.Sources[role]
		// A directory named like the file is not the file.
		if info, err := os.Stat(file); err != nil || info.IsDir() {
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return nil, fmt.Errorf("%s: %w", key, err)
			}
			if dir != "" {
				return nil, fmt.Errorf("%s: --source %s=%s has no %s", key, role, dir, spec.Sub)
			}
			return nil, fmt.Errorf("%s: %s at %s has no %s", key, e.Src, e.Commit, spec.Sub)
		}
		switch role {
		case "design":
			if err := keepDesignInside(top, file, spec.Sub); err != nil {
				return nil, fmt.Errorf("%s: %s: %w", key, where(role, e, dir), err)
			}
			p.Config.Site.Design = file
		}
		origins = append(origins, Origin{Role: role, Src: e.Src, Commit: e.Commit, Dir: dir, Keys: []string{key}})
	}
	return origins, nil
}

// where names the tree of role for a message: the --source directory dir,
// or the source at the commit e pins.
func where(role string, e lock.Entry, dir string) string {
	if dir != "" {
		return fmt.Sprintf("--source %s=%s", role, dir)
	}
	commit := e.Commit
	if len(commit) > 12 {
		commit = commit[:12]
	}
	return fmt.Sprintf("%s at %s", e.Src, commit)
}

// keepDesignInside fails when the design file, or the extra.css the theme
// reads beside it, lies outside the tree top once symbolic links are
// followed. sub is the design's path in the tree, for the message.
func keepDesignInside(top, file, sub string) error {
	if _, err := fsutil.Inside(top, file); err != nil {
		return leaves(sub, err)
	}
	if _, err := fsutil.Inside(top, filepath.Join(filepath.Dir(file), "extra.css")); err != nil {
		return leaves("extra.css beside "+sub, err)
	}
	return nil
}

// leaves describes an error of fsutil.Inside for the file name.
func leaves(name string, err error) error {
	if errors.Is(err, fsutil.ErrOutside) {
		return fmt.Errorf("%s leaves its repository", name)
	}
	return fmt.Errorf("%s: %w", name, err)
}

// moveNone moves no entry that is current.
func moveNone(string) bool { return false }

// moveNamed moves the entries names lists, or every entry without names.
func moveNamed(names []string) func(string) bool {
	return func(role string) bool { return len(names) == 0 || slices.Contains(names, role) }
}
