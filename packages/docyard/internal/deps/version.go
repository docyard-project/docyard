package deps

import (
	"errors"
	"fmt"

	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
)

// A development build is any Docyard whose version is not a release
// (see lock.IsRelease): "dev", a snapshot, or a pre-release.
// It never writes its version into the lock
// and is never compared with the version the lock names.

// followRoot is how a member moves its Docyard version,
// which it copies from its root's lock.
const followRoot = "run docyard update docyard in the root, push it, and run docyard update family"

// checkVersion fails Locked mode when the lock names no Docyard version
// or one that is not a release or differs from the running Docyard.
// A development build skips both checks with one warning.
// member says the lock's version is a copy of the family root's,
// which changes the fix each message names.
func checkVersion(r target, f *lock.File, version string, member bool) error {
	if !lock.IsRelease(version) {
		r.warn("a development build does not check the Docyard version in %s", r.name)
		return nil
	}
	switch {
	case f.Docyard == "" && member:
		return fmt.Errorf("%s names no Docyard version; %s", r.name, followRoot)
	case f.Docyard == "":
		return fmt.Errorf("%s names no Docyard version; run docyard update docyard", r.name)
	case !lock.IsRelease(f.Docyard):
		return errors.New(notARelease(r, f.Docyard, member))
	case f.Docyard == version:
		return nil
	case member:
		return fmt.Errorf("%s names Docyard %s, and this is %s; "+
			"install docyard@%s, or run docyard update family to follow the root's newest commit",
			r.name, f.Docyard, version, f.Docyard)
	}
	return fmt.Errorf("%s names Docyard %s, and this is %s; "+
		"install docyard@%s, or run docyard update docyard to move the lock to %s",
		r.name, f.Docyard, version, f.Docyard, version)
}

// warnAboutVersion warns in Write mode when the lock names another release
// than the running one, or a version that is not a release.
func warnAboutVersion(r target, f *lock.File, version string, member bool) {
	switch {
	case !lock.IsRelease(version) || f.Docyard == "" || f.Docyard == version:
	case !lock.IsRelease(f.Docyard):
		r.warn("%s", notARelease(r, f.Docyard, member))
	default:
		r.warn("%s names Docyard %s, and this is %s", r.name, f.Docyard, version)
	}
}

// notARelease describes a lock naming a Docyard version that is not a release,
// which only a hand edit can write: on a member, a hand edit of the root's lock.
func notARelease(r target, locked string, member bool) string {
	fix := "run docyard update docyard"
	if member {
		fix = followRoot
	}
	return fmt.Sprintf("%s names Docyard %s, which is not a release; %s", r.name, locked, fix)
}

// fillVersion sets the Docyard version of a lock that names none
// to version when that is a release, and reports whether it did.
func fillVersion(f *lock.File, version string) bool {
	if f.Docyard != "" || !lock.IsRelease(version) {
		return false
	}
	f.Docyard = version
	return true
}

// movesForward reports whether Update without names moves the lock
// from locked to version: version is a release,
// and the lock names none, one that is not a release, or an older one.
func movesForward(locked, version string) bool {
	if !lock.IsRelease(version) {
		return false
	}
	if !lock.IsRelease(locked) {
		return true
	}
	c, ok := lock.Compare(locked, version)
	return ok && c < 0
}
