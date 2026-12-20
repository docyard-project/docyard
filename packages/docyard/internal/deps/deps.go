// Package deps resolves a project's docyard.lock for the command line:
// it writes missing and out-of-date entries, or, in locked mode,
// fails on them and on another Docyard version,
// it makes the locked tree of each git source local,
// and it gives the build the entries of remote API sources.
//
// A family member's lock pins its root's commit (the "family" entry),
// and its Docyard version is a copy of the one in the root's lock
// at that commit, marked as following "family".
// A root's own view of its family needs nothing from the lock.
//
// It is the one place that writes the lock.
// Whether a command runs locked is decided by the command line
// and passed in as Options.Mode.
package deps

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/family"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/run"
)

// Mode says what Resolve may do with the lock.
type Mode int

const (
	// Write is for build, dev, deploy, and check outside CI:
	// write missing and stale entries.
	Write Mode = iota
	// Locked is for --locked or CI: never write;
	// fail on a missing or stale lock or another Docyard version.
	Locked
	// Offline is for site export: Locked, and never fetch.
	Offline
	// Peek is for extract all: read the lock if current,
	// never write, never fetch, never fail on it,
	// and leave the project's design as written.
	// It refuses Options.Sources, since it reads no tree.
	Peek
)

// Options configures Resolve, Lock, and Update.
type Options struct {
	// LockPath is the lock file; "" uses DefaultLockPath.
	LockPath string
	// Mode applies to Resolve; Lock and Update always write.
	Mode Mode
	// Sources maps a role to a directory that replaces its fetched tree
	// (--source role=dir).
	Sources map[string]string
	// SourceDir holds fetched sources; "" uses run.DefaultSourceDir().
	SourceDir string
	// LockOnly checks the lock, or in Write mode completes it,
	// and makes no git source's tree local: the settings keep their git sources,
	// and Result.Origins is empty. It refuses Sources.
	// Completing the lock resolves a missing or stale git entry with
	// git ls-remote and fetches nothing for it,
	// except a member's family entry, whose root's tree is fetched
	// to copy the Docyard version from the root's lock;
	// a missing or stale API entry is resolved as in any Write mode,
	// by fetching what it pins (see run.ResolveAPI).
	// In Locked mode a member's copy of the version is not compared
	// with the root's lock, which would need the root's tree.
	// It is for deploy --no-build, which publishes what is built.
	LockOnly bool
	// Version is the running Docyard, version.Version.
	Version string
	// Log receives warnings and "docyard: wrote docyard.lock"; nil discards them.
	Log io.Writer
}

// Result is what Resolve, Lock, and Update found.
type Result struct {
	// Lock is the lock as read or written.
	// In Peek mode it is nil when there is no readable file.
	Lock *lock.File
	// Wrote reports whether the file was written.
	Wrote bool
	// Origins lists the remote sources that supplied the project's settings.
	Origins []Origin
	// APIPins holds the current entries of remote API sources,
	// as run.CurrentPins keeps them, for build.Options.Pins
	// or run.Options.Pins. It is nil when there is no lock to read.
	APIPins map[string]lock.Entry
}

// Origin is one remote source and the settings it supplied:
// the tree of Commit, or the directory Dir that --source put in its place.
type Origin struct {
	Role, Src, Commit string
	// Dir is the --source directory used instead of the locked tree, or "".
	Dir  string
	Keys []string
}

// DefaultLockPath is docyard.lock beside the configuration file.
func DefaultLockPath(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), lock.FileName)
}

// LockedByEnv reports whether the CI environment variable asks for Locked mode:
// it is set to anything but "false" (in any case) or "0".
func LockedByEnv(getenv func(string) string) bool {
	v := getenv("CI")
	return v != "" && v != "0" && !strings.EqualFold(v, "false")
}

// Resolve reads the project's lock as o.Mode allows.
// On a member it also applies the root at the locked commit
// (family.ReadRoot and family.Inherit), except in Peek mode and with LockOnly;
// on a root it sets p.Family to the root's own view.
func Resolve(p *config.Project, o Options) (*Result, error) {
	want, err := wanted(p)
	if err != nil {
		return nil, err
	}
	ownView(p)
	return resolve(p, o, want)
}

// Lock creates the project's lock or completes it,
// and removes entries the project no longer uses.
// It sets the Docyard version only when the lock names none
// and o.Version is a release.
// On a member it instead copies the version from the root's lock
// at the locked commit, and reads nothing else of the root.
// It writes the file only when its content changed.
func Lock(p *config.Project, o Options) (*Result, error) {
	want, err := wanted(p)
	if err != nil {
		return nil, err
	}
	ownView(p)
	return lockFile(p, o, want, false)
}

// Update moves the named entries of the lock: "docyard" sets the
// Docyard version to o.Version, forward or back;
// "family", "design", and "api:<name>" resolve that source again.
// Without names, every entry moves and the version moves only forward.
// On a member the version is the root's, as Lock copies it,
// also when that is older, and "docyard" is refused.
func Update(p *config.Project, names []string, o Options) (*Result, error) {
	want, err := wanted(p)
	if err != nil {
		return nil, err
	}
	ownView(p)
	return update(p, names, o, want)
}

// ownView sets a root's view of its own family, which needs no lock.
func ownView(p *config.Project) {
	if p.Config.Family.IsRoot() {
		p.Family = family.Own(p.Config)
	}
}

// member reports whether want holds a family root to follow.
func member(want map[string]lock.Want) bool {
	_, ok := want["family"]
	return ok
}

// wanted lists the lock entries the project needs, by name:
// "family" for a member's root, "design" for a git design,
// and "api:<name>" for each remote [[api]] table.
// It reads the configuration as written,
// so it runs before Resolve points site.design at the fetched file.
// Two remote tables that share an entry are an error.
func wanted(p *config.Project) (map[string]lock.Want, error) {
	want := map[string]lock.Want{}
	gitWants(p, want)
	if err := apiWants(p, want); err != nil {
		return nil, err
	}
	return want, nil
}

// target is one call's lock path, the name to show for it, and its log.
type target struct {
	path, name string
	log        io.Writer
}

func newTarget(p *config.Project, o Options) target {
	r := target{path: o.LockPath, name: lock.FileName, log: o.Log}
	if r.path == "" {
		r.path = DefaultLockPath(p.ConfigPath)
	}
	if r.path != DefaultLockPath(p.ConfigPath) {
		r.name = r.path
	}
	if r.log == nil {
		r.log = io.Discard
	}
	return r
}

func (r target) warn(format string, args ...any) {
	fmt.Fprintf(r.log, "docyard: warning: "+format+"\n", args...)
}

// read returns the lock, or nil when the file does not exist.
func (r target) read() (*lock.File, error) {
	f, err := lock.Read(r.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return f, err
}

// unreadable describes a lock that exists but cannot be read,
// and how to get a readable one:
// a file it can open when opening or reading it failed,
// a newer Docyard for its format, or else a repaired or new file.
func (r target) unreadable(err error) error {
	// lock.Read returns the error of opening or reading the file unwrapped,
	// and wraps only the errors of its content.
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return fmt.Errorf("%s cannot be read: %s; make it a file that this user can read", r.name, pathErr.Err)
	}
	msg := strings.TrimPrefix(err.Error(), r.path+": ")
	if errors.Is(err, lock.ErrNewerFormat) {
		return fmt.Errorf("%s cannot be read: %s; upgrade Docyard to read it", r.name, msg)
	}
	return fmt.Errorf("%s cannot be read: %s; repair it, or delete it and run docyard lock", r.name, msg)
}

func (r target) write(f *lock.File) error {
	if err := lock.Write(r.path, f); err != nil {
		return err
	}
	fmt.Fprintf(r.log, "docyard: wrote %s\n", r.name)
	return nil
}

func resolve(p *config.Project, o Options, want map[string]lock.Want) (*Result, error) {
	switch o.Mode {
	case Write:
		res, err := lockFile(p, o, want, true)
		if err != nil {
			return nil, err
		}
		warnAboutVersion(newTarget(p, o), res.Lock, o.Version, member(want))
		return res, nil
	case Locked, Offline:
		r := newTarget(p, o)
		if o.LockOnly {
			if err := refuseSources(o); err != nil {
				return nil, err
			}
		}
		trees := newResolver(r, o, o.Mode == Offline)
		res, err := locked(r, o, want, trees)
		if err != nil {
			return nil, err
		}
		res.APIPins = run.CurrentPins(res.Lock, p.Config.APIs)
		if o.LockOnly {
			return res, nil
		}
		if res.Origins, err = trees.apply(p, res.Lock, want, true); err != nil {
			return nil, err
		}
		return res, nil
	case Peek:
		if err := refuseSources(o); err != nil {
			return nil, err
		}
		res, err := peek(newTarget(p, o), want)
		if err != nil {
			return nil, err
		}
		res.APIPins = run.CurrentPins(res.Lock, p.Config.APIs)
		return res, nil
	}
	return nil, fmt.Errorf("unknown lock mode %d", o.Mode)
}

// refuseSources fails on a --source directory, for a call that reads no tree.
// With LockOnly, that is because of deploy's --no-build, which the error names.
func refuseSources(o Options) error {
	reader := "this command"
	if o.LockOnly {
		reader = "docyard deploy --no-build"
	}
	for _, role := range gitRoles {
		if dir, ok := o.Sources[role]; ok {
			return fmt.Errorf("--source %s=%s: %s reads no source's tree, so there is nothing to replace", role, dir, reader)
		}
	}
	return nil
}

// locked checks the lock without writing it.
// On a member, outside LockOnly, it also compares the copy of the version
// with the root's lock at the locked commit, which trees makes local.
func locked(r target, o Options, want map[string]lock.Want, trees *resolver) (*Result, error) {
	f, err := r.read()
	if err != nil {
		return nil, r.unreadable(err)
	}
	if f == nil {
		return nil, fmt.Errorf("%s is missing; run docyard lock and commit the file", r.name)
	}
	problems := f.Problems(want)
	if reason := markerProblem(f, member(want)); reason != "" {
		problems = append(problems, lock.Problem{Key: "docyardFollows", Reason: reason})
	}
	if len(problems) > 0 {
		lines := make([]string, len(problems))
		for i, pr := range problems {
			lines[i] = fmt.Sprintf("%s: %s is out of date (%s); run docyard lock", r.name, pr.Key, pr.Reason)
		}
		return nil, errors.New(strings.Join(lines, "\n"))
	}
	if member(want) && !o.LockOnly {
		if err := trees.checkCopy(r, f, want["family"]); err != nil {
			return nil, err
		}
	}
	if err := checkVersion(r, f, o.Version, member(want)); err != nil {
		return nil, err
	}
	return &Result{Lock: f}, nil
}

// markerProblem describes a docyardFollows that does not fit the project:
// "missing" on a member without one, the value found when it is another
// than "family", "no longer used" on any other site, else "".
func markerProblem(f *lock.File, member bool) string {
	switch {
	case member && f.DocyardFollows == "":
		return "missing"
	case member && f.DocyardFollows != "family":
		return fmt.Sprintf("found %q, want %q", f.DocyardFollows, "family")
	case !member && f.DocyardFollows != "":
		return lock.NoLongerUsed
	}
	return ""
}

// peek reads the lock without writing it, and warns about each remote API
// the lock does not pin. A missing or out-of-date lock is no error; one that
// exists but cannot be read is, as in run.ExtractAll, which the Python and
// Rust packages call.
func peek(r target, want map[string]lock.Want) (*Result, error) {
	f, err := r.read()
	if err != nil {
		return nil, r.unreadable(err)
	}
	pins := f
	if pins == nil {
		pins = lock.New()
	}
	for _, pr := range pins.Problems(want) {
		if strings.HasPrefix(pr.Key, "api:") && pr.Reason != lock.NoLongerUsed {
			r.warn("%s does not pin %s; extracting from the source as written", r.name, pr.Key)
		}
	}
	return &Result{Lock: f}, nil
}

// lockFile reads the lock, or starts a new one, and completes it.
// It resolves the git sources and remote API sources
// whose entries are missing or stale,
// and makes the tree of each git source local before it writes the file.
// settings applies the git sources to the project (see resolver.apply).
func lockFile(p *config.Project, o Options, want map[string]lock.Want, settings bool) (*Result, error) {
	return write(p, o, want, moveNone, nil, settings)
}

// write completes the lock, moves the entries move names,
// sets the version, makes the git sources' trees local,
// and writes the file if it changed.
// The version is the root lock's on a member;
// elsewhere it is filled when the lock names none,
// and moveVersion, if not nil, says whether to set it to o.Version,
// given the version the lock names.
// settings applies the git sources to the project (see resolver.apply).
func write(p *config.Project, o Options, want map[string]lock.Want, move func(string) bool, moveVersion func(locked string) bool, settings bool) (*Result, error) {
	r := newTarget(p, o)
	if o.LockOnly {
		if err := refuseSources(o); err != nil {
			return nil, err
		}
	}
	f, changed, err := complete(r, want)
	if err != nil {
		return nil, err
	}
	before, hadFamily := f.Sources["family"]
	pinned, err := pin(f, want, move)
	if err != nil {
		return nil, err
	}
	changed = changed || pinned
	trees := newResolver(r, o, false)
	if pinned, err = pinAPIs(p, f, want, move, trees); err != nil {
		return nil, err
	}
	changed = changed || pinned
	if member(want) {
		// The copy comes from the locked commit, never from a --source
		// directory, so a lock written with one is the lock written without.
		// LockOnly, and a --source directory, which would otherwise need a
		// fetch for the copy alone, read the commit only when the entry is
		// new or moved or the marker is missing.
		e := f.Sources["family"]
		moved := !hadFamily || e.Src != before.Src || e.Ref != before.Ref || e.Commit != before.Commit
		_, fromSource := o.Sources["family"]
		if !o.LockOnly && !fromSource || moved || f.DocyardFollows != "family" {
			root, err := trees.rootLock(f, want["family"], true)
			if err != nil {
				return nil, err
			}
			if f.Docyard != root.Docyard || f.DocyardFollows != "family" {
				f.Docyard, f.DocyardFollows = root.Docyard, "family"
				changed = true
			}
		}
	} else {
		if f.DocyardFollows != "" {
			f.DocyardFollows = ""
			changed = true
		}
		if fillVersion(f, o.Version) {
			changed = true
		}
		if moveVersion != nil && moveVersion(f.Docyard) && f.Docyard != o.Version {
			f.Docyard = o.Version
			changed = true
		}
	}
	var origins []Origin
	if !o.LockOnly {
		if origins, err = trees.apply(p, f, want, settings); err != nil {
			return nil, err
		}
	}
	res, err := finish(r, f, changed)
	if err != nil {
		return nil, err
	}
	res.Origins = origins
	res.APIPins = run.CurrentPins(f, p.Config.APIs)
	return res, nil
}

// complete reads the lock, or starts a new one,
// and removes the entries the project no longer uses.
// changed reports whether the file needs writing.
func complete(r target, want map[string]lock.Want) (f *lock.File, changed bool, err error) {
	f, err = r.read()
	if err != nil {
		return nil, false, r.unreadable(err)
	}
	if f == nil {
		f, changed = lock.New(), true
	}
	for _, pr := range f.Problems(want) {
		if pr.Reason == lock.NoLongerUsed {
			delete(f.Sources, pr.Key)
			changed = true
		}
	}
	return f, changed, nil
}

func finish(r target, f *lock.File, changed bool) (*Result, error) {
	if changed {
		if err := r.write(f); err != nil {
			return nil, err
		}
	}
	return &Result{Lock: f, Wrote: changed}, nil
}

func update(p *config.Project, names []string, o Options, want map[string]lock.Want) (*Result, error) {
	r := newTarget(p, o)
	moveDocyard := false
	for _, name := range names {
		if name == "docyard" {
			if member(want) {
				return nil, fmt.Errorf("%s: the Docyard version follows the family root; "+
					"run docyard update family to move both", r.name)
			}
			moveDocyard = true
			continue
		}
		if _, ok := want[name]; !ok {
			keys := make([]string, 0, len(want))
			for k := range want {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			held := append([]string{"docyard"}, keys...)
			return nil, fmt.Errorf("unknown name %q; the lock holds %s", name, strings.Join(held, ", "))
		}
	}
	if moveDocyard && !lock.IsRelease(o.Version) {
		return nil, errors.New("this is a development build, which has no version to write; " +
			"run docyard update docyard with a release")
	}

	moveVersion := func(locked string) bool {
		return moveDocyard || len(names) == 0 && movesForward(locked, o.Version)
	}
	return write(p, o, want, moveNamed(names), moveVersion, false)
}
