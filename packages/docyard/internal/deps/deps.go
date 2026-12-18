// Package deps resolves a project's docyard.lock for the command line:
// it writes missing and out-of-date entries, or, in locked mode,
// fails on them and on another Docyard version,
// it makes the locked tree of each git source local,
// and it gives the build the entries of remote API sources.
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
	// but a missing or stale API entry is resolved as in any Write mode,
	// by fetching what it pins (see run.ResolveAPI).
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
func Resolve(p *config.Project, o Options) (*Result, error) {
	want, err := wanted(p)
	if err != nil {
		return nil, err
	}
	return resolve(p, o, want)
}

// Lock creates the project's lock or completes it,
// and removes entries the project no longer uses.
// It sets the Docyard version only when the lock names none
// and o.Version is a release.
// It writes the file only when its content changed.
func Lock(p *config.Project, o Options) (*Result, error) {
	want, err := wanted(p)
	if err != nil {
		return nil, err
	}
	return lockFile(p, o, want)
}

// Update moves the named entries of the lock: "docyard" sets the
// Docyard version to o.Version, forward or back;
// "design" and "api:<name>" resolve that source again.
// Without names, every entry moves and the version moves only forward.
func Update(p *config.Project, names []string, o Options) (*Result, error) {
	want, err := wanted(p)
	if err != nil {
		return nil, err
	}
	return update(p, names, o, want)
}

// wanted lists the lock entries the project needs, by name:
// "design" for a git design, and "api:<name>" for each remote [[api]] table.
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
		res, err := lockFile(p, o, want)
		if err != nil {
			return nil, err
		}
		warnAboutVersion(newTarget(p, o), res.Lock, o.Version)
		return res, nil
	case Locked, Offline:
		r := newTarget(p, o)
		if o.LockOnly {
			if err := refuseSources(o); err != nil {
				return nil, err
			}
		}
		res, err := locked(r, o, want)
		if err != nil {
			return nil, err
		}
		res.APIPins = run.CurrentPins(res.Lock, p.Config.APIs)
		if o.LockOnly {
			return res, nil
		}
		if res.Origins, err = newResolver(r, o, o.Mode == Offline).apply(p, res.Lock, want); err != nil {
			return nil, err
		}
		return res, nil
	case Peek:
		if err := refuseSources(o); err != nil {
			return nil, err
		}
		res := peek(newTarget(p, o), want)
		res.APIPins = run.CurrentPins(res.Lock, p.Config.APIs)
		return res, nil
	}
	return nil, fmt.Errorf("unknown lock mode %d", o.Mode)
}

// refuseSources fails on a --source directory, for a call that reads no tree.
func refuseSources(o Options) error {
	for _, role := range gitRoles {
		if dir, ok := o.Sources[role]; ok {
			return fmt.Errorf("--source %s=%s: this command reads no source's tree, so there is nothing to replace", role, dir)
		}
	}
	return nil
}

// locked checks the lock without writing it.
func locked(r target, o Options, want map[string]lock.Want) (*Result, error) {
	f, err := r.read()
	if err != nil {
		return nil, r.unreadable(err)
	}
	if f == nil {
		return nil, fmt.Errorf("%s is missing; run docyard lock and commit the file", r.name)
	}
	if problems := f.Problems(want); len(problems) > 0 {
		lines := make([]string, len(problems))
		for i, pr := range problems {
			lines[i] = fmt.Sprintf("%s: %s is out of date (%s); run docyard lock", r.name, pr.Key, pr.Reason)
		}
		return nil, errors.New(strings.Join(lines, "\n"))
	}
	if err := checkVersion(r, f, o.Version); err != nil {
		return nil, err
	}
	return &Result{Lock: f}, nil
}

// peek reads the lock without writing it or failing on it,
// and warns about each remote API the lock does not pin.
func peek(r target, want map[string]lock.Want) *Result {
	f, err := r.read()
	if err != nil {
		r.warn("%v; reading no pins from it", err)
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
	return &Result{Lock: f}
}

// lockFile reads the lock, or starts a new one, and completes it.
// It resolves the git sources and remote API sources
// whose entries are missing or stale,
// and makes the tree of each git source local before it writes the file.
func lockFile(p *config.Project, o Options, want map[string]lock.Want) (*Result, error) {
	return write(p, o, want, moveNone, nil)
}

// write completes the lock, moves the entries move names,
// sets the version if the lock has none, makes the git sources' trees local,
// and writes the file if it changed.
// moveVersion, if not nil, says whether to set the version to o.Version,
// given the version the lock names.
func write(p *config.Project, o Options, want map[string]lock.Want, move func(string) bool, moveVersion func(locked string) bool) (*Result, error) {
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
	if fillVersion(f, o.Version) {
		changed = true
	}
	if moveVersion != nil && moveVersion(f.Docyard) && f.Docyard != o.Version {
		f.Docyard = o.Version
		changed = true
	}
	var origins []Origin
	if !o.LockOnly {
		if origins, err = trees.apply(p, f, want); err != nil {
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
	moveDocyard := false
	for _, name := range names {
		if name == "docyard" {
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
	return write(p, o, want, moveNamed(names), moveVersion)
}
