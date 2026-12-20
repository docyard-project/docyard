package deps

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/family"
	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/run"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
)

// gitKeys maps each role a git source can fill to the setting it fills.
// The role is also the source's name in the lock.
var gitKeys = map[string]string{"family": "family.root", "design": "site.design"}

// gitRoles lists the roles of gitKeys in order.
var gitRoles = []string{"family", "design"}

// takenFromFamily are the keys a member always takes from its root,
// besides those family.Inherit returns.
var takenFromFamily = []string{"family.bar", "family.switcher", "family.sites"}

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
	if f := p.Config.Family; f.IsMember() {
		want["family"] = gitWant(f.Root)
	}
	if design := p.Config.Site.Design; strings.HasPrefix(design, "git+") {
		want["design"] = gitWant(design)
	}
}

// gitWant is what a git source asks of its entry: src as written, a full
// commit, and the url of the repository src names, which the Nix module
// fetches. A src that does not parse is reported where it is read.
func gitWant(src string) lock.Want {
	w := lock.Want{Src: src, Git: true}
	if spec, err := source.Parse(src); err == nil {
		w.URL = spec.URL
	}
	return w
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
// by move, and reports whether an entry changed. An entry whose only
// problem is its url keeps its commit (see repairURL).
// It contacts each such repository (git ls-remote), and fetches nothing.
func pin(f *lock.File, want map[string]lock.Want, move func(role string) bool) (bool, error) {
	stale := map[string]bool{}
	for _, pr := range f.Problems(want) {
		stale[pr.Key] = pr.Reason != lock.NoLongerUsed
	}
	changed := false
	for _, role := range gitRoles {
		w, ok := want[role]
		if !ok || !stale[role] && !move(role) {
			continue
		}
		if !move(role) && repairURL(f, role, w) {
			changed = true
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

// repairURL gives an entry whose only problem is a url edited by hand the
// url of the repository src names, keeping its commit, and reports whether
// it did. An entry with another problem, such as a commit that is not 40
// hex digits, is resolved again instead.
func repairURL(f *lock.File, key string, w lock.Want) bool {
	e, ok := f.Sources[key]
	if !ok || w.URL == "" || e.URL == w.URL {
		return false
	}
	e.URL = w.URL
	if len((&lock.File{Sources: map[string]lock.Entry{key: e}}).Problems(map[string]lock.Want{key: w})) > 0 {
		return false
	}
	f.Sources[key] = e
	return true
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
	// tops holds the tree each role was made local in, by role.
	tops map[string]string
}

func newResolver(t target, o Options, offline bool) *resolver {
	return &resolver{o: o, lockName: t.name, offline: offline, cache: o.SourceDir, tops: map[string]string{}}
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
	if dir, ok := r.o.Sources[role]; ok {
		return dir, nil
	}
	return r.pinned(role, spec, e)
}

// pinned returns the top of the tree of role at the commit e pins, from the
// source cache or fetched into it, never a --source directory.
func (r *resolver) pinned(role string, spec source.Spec, e lock.Entry) (string, error) {
	if top, ok := r.tops[role]; ok {
		return top, nil
	}
	top, err := r.makeLocal(role, spec, e)
	if err != nil {
		return "", err
	}
	r.tops[role] = top
	return top, nil
}

func (r *resolver) makeLocal(role string, spec source.Spec, e lock.Entry) (string, error) {
	key := gitKeys[role]
	if !lock.IsCommit(e.Commit) {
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
		// Without network access the fetch fails as it does offline; a commit
		// gone from the repository, such as after a force push, needs a new one.
		return "", fmt.Errorf("%s: %w; run docyard lock with network access, or pass --source %s=<dir>, "+
			"or, if the commit no longer exists upstream, run docyard update %s", key, err, role, role)
	}
	return f.Top, nil
}

// rootLock reads the family root's docyard.lock, and only that file of the
// root: in the --source directory, or else at the commit f pins.
// pinned reads it at that commit even with a --source directory.
// A root without a lock is an error.
func (r *resolver) rootLock(f *lock.File, w lock.Want, pinned bool) (*lock.File, error) {
	key := gitKeys["family"]
	spec, err := source.Parse(w.Src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", key, err)
	}
	e := f.Sources["family"]
	var top, dir string
	if pinned {
		top, err = r.pinned("family", spec, e)
	} else {
		top, err = r.tree("family", spec, e)
		dir = r.o.Sources["family"]
	}
	if err != nil {
		return nil, err
	}
	root, err := family.ReadLock(top, spec.Sub)
	if err != nil {
		return nil, fmt.Errorf("%s: %s: %w", key, where("family", e, dir), err)
	}
	if root == nil {
		fix := "run docyard lock in the root and push it"
		if dir != "" {
			fix = "run docyard lock in it"
		}
		return nil, fmt.Errorf("%s: %s has no %s; %s", key, where("family", e, dir), lock.FileName, fix)
	}
	return root, nil
}

// checkCopy fails when a member's copy of the Docyard version differs from
// the version in its root's lock. Two files are compared, so it applies to a
// development build too.
//
// With a --source directory the comparison is with that directory's lock,
// whose version a lock never copies: the fix is to push the root and follow
// it, or to build from the locked commit.
func (r *resolver) checkCopy(t target, f *lock.File, w lock.Want) error {
	root, err := r.rootLock(f, w, false)
	if err != nil {
		return err
	}
	if root.Docyard == f.Docyard {
		return nil
	}
	theirs := "the root's lock at " + short(f.Sources["family"].Commit)
	fix := "run docyard lock"
	if dir, ok := r.o.Sources["family"]; ok {
		theirs = "the lock in --source family=" + dir
		// In the Nix build the directory is the pinned commit, so a copy that
		// differs from it is the member's: docyard lock repairs that.
		fix = "run docyard lock, or push it and run docyard update family, or leave out --source family"
	}
	ours, names := "Docyard "+f.Docyard, root.Docyard
	if ours == "Docyard " {
		ours = "no Docyard version"
	}
	if names == "" {
		names = "none"
	}
	return fmt.Errorf("%s names %s, and %s names %s; %s", t.name, ours, theirs, names, fix)
}

// apply makes the tree of each git source in want local and lists where
// each came from. With settings, it also applies each to the project:
// it points site.design at the design's file, and applies a member's root
// with family.ReadRoot and family.Inherit.
// Without settings, a member reads nothing of its root here, so that
// docyard lock and docyard update can follow a root whose docyard.toml
// only a newer Docyard reads.
// f holds a current entry for each.
func (r *resolver) apply(p *config.Project, f *lock.File, want map[string]lock.Want, settings bool) ([]Origin, error) {
	for _, role := range gitRoles {
		if _, ok := r.o.Sources[role]; ok {
			if _, wanted := want[role]; !wanted {
				if role == "family" {
					return nil, fmt.Errorf("--source family: the site names no family.root, so there is no tree to replace")
				}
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
		dir := r.o.Sources[role]
		var keys []string
		switch role {
		case "family":
			if !settings {
				continue
			}
			root, err := family.ReadRoot(top, spec.Sub)
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", key, where(role, e, dir), err)
			}
			if keys, err = family.Inherit(p, root); err != nil {
				return nil, fmt.Errorf("%s: %s: %w", key, where(role, e, dir), err)
			}
			keys = append(keys, takenFromFamily...)
		case "design":
			file, err := r.designFile(top, spec, e, dir)
			if err != nil {
				return nil, err
			}
			p.Config.Site.Design = file
			keys = []string{key}
		}
		origins = append(origins, Origin{Role: role, Src: e.Src, Commit: e.Commit, Dir: dir, Keys: keys})
	}
	return origins, nil
}

// designFile is the design's file in the tree top, which must be a file
// inside the tree, with the extra.css beside it inside too.
func (r *resolver) designFile(top string, spec source.Spec, e lock.Entry, dir string) (string, error) {
	key := gitKeys["design"]
	file := filepath.Join(top, filepath.FromSlash(spec.Sub))
	// A directory named like the file is not the file.
	if info, err := os.Stat(file); err != nil || info.IsDir() {
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("%s: %w", key, err)
		}
		if dir != "" {
			return "", fmt.Errorf("%s: --source design=%s has no %s", key, dir, spec.Sub)
		}
		return "", fmt.Errorf("%s: %s at %s has no %s", key, e.Src, e.Commit, spec.Sub)
	}
	if err := keepDesignInside(top, file, spec.Sub); err != nil {
		return "", fmt.Errorf("%s: %s: %w", key, where("design", e, dir), err)
	}
	return file, nil
}

// where names the tree of role for a message: the --source directory dir,
// or the source at the commit e pins.
func where(role string, e lock.Entry, dir string) string {
	if dir != "" {
		return fmt.Sprintf("--source %s=%s", role, dir)
	}
	return fmt.Sprintf("%s at %s", e.Src, short(e.Commit))
}

// short is a commit's first 12 hex digits.
func short(commit string) string {
	if len(commit) > 12 {
		return commit[:12]
	}
	return commit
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
