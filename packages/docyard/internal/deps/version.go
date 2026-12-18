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

// checkVersion fails Locked mode when the lock names no Docyard version
// or one that is not a release or differs from the running Docyard.
// A development build skips both checks with one warning.
func checkVersion(r target, f *lock.File, version string) error {
	if !lock.IsRelease(version) {
		r.warn("a development build does not check the Docyard version in %s", r.name)
		return nil
	}
	switch {
	case f.Docyard == "":
		return fmt.Errorf("%s names no Docyard version; run docyard update docyard", r.name)
	case !lock.IsRelease(f.Docyard):
		return errors.New(notARelease(r, f.Docyard))
	case f.Docyard == version:
		return nil
	}
	return fmt.Errorf("%s names Docyard %s, and this is %s; "+
		"install docyard@%s, or run docyard update docyard to move the lock to %s",
		r.name, f.Docyard, version, f.Docyard, version)
}

// warnAboutVersion warns in Write mode when the lock names another release
// than the running one, or a version that is not a release.
func warnAboutVersion(r target, f *lock.File, version string) {
	switch {
	case !lock.IsRelease(version) || f.Docyard == "" || f.Docyard == version:
	case !lock.IsRelease(f.Docyard):
		r.warn("%s", notARelease(r, f.Docyard))
	default:
		r.warn("%s names Docyard %s, and this is %s", r.name, f.Docyard, version)
	}
}

// notARelease describes a lock naming a Docyard version that is not a release,
// which only a hand edit can write.
func notARelease(r target, locked string) string {
	return fmt.Sprintf("%s names Docyard %s, which is not a release; run docyard update docyard", r.name, locked)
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
