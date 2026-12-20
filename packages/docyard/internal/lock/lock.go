// Package lock reads and writes docyard.lock, the file that records
// what each remote source of a project resolved to.
//
// The file is JSON with sorted keys at every level, two-space indentation,
// and a final newline, so that a regenerated lock differs from a committed one
// only where a source actually changed.
package lock

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// FileName is the name of the lock file, next to docyard.toml.
const FileName = "docyard.lock"

// FormatVersion is the only format of the file this package reads and writes.
const FormatVersion = 1

// File is the content of docyard.lock.
type File struct {
	// Docyard is the release of Docyard that last wrote the file.
	// A development build never sets it.
	Docyard string `json:"docyard,omitempty"`
	// DocyardFollows is "family" on a member whose family sets the version.
	DocyardFollows string `json:"docyardFollows,omitempty"`
	// LockVersion is the format of the file.
	LockVersion int `json:"lockVersion"`
	// Sources maps a source name ("design", "family", "api:<name>") to its entry.
	Sources map[string]Entry `json:"sources"`
}

// Entry is what one source resolved to.
type Entry struct {
	// Src is the source as written in docyard.toml.
	Src string `json:"src"`
	// URL is the address a Git source was fetched from.
	URL string `json:"url,omitempty"`
	// Ref is the full ref a Git source resolved through.
	Ref string `json:"ref,omitempty"`
	// Commit is the commit a Git source resolved to.
	Commit string `json:"commit,omitempty"`
	// Version is the registry release a registry source resolved to.
	Version string `json:"version,omitempty"`
	// Checksum is the digest of a registry release:
	// "sha256:<hex>", or the integrity string npm publishes.
	Checksum string `json:"checksum,omitempty"`
	// Versions is an [[api]] versions list as written.
	Versions []string `json:"versions,omitempty"`
	// Selected holds one pin for each selected API version.
	Selected []Selected `json:"selected,omitempty"`
}

// Selected pins one version of an API.
type Selected struct {
	// Slug is the version's path segment.
	Slug string `json:"slug"`
	// Name is the ref name shown in the version list.
	Name string `json:"name"`
	// Unreleased marks a branch or a tag-less revision.
	Unreleased bool `json:"unreleased,omitempty"`
	// Prerelease marks a pre-release tag.
	Prerelease bool `json:"prerelease,omitempty"`
	// Commit is the commit the version was extracted at.
	Commit string `json:"commit,omitempty"`
	// Version is the registry release to fetch; empty for a Git source.
	Version string `json:"version,omitempty"`
	// Checksum is the digest of that release.
	Checksum string `json:"checksum,omitempty"`
}

// ErrNewerFormat is wrapped by the error Read returns
// for a lock whose lockVersion is above FormatVersion,
// which only a newer Docyard writes.
var ErrNewerFormat = errors.New("lock written by a newer Docyard")

// formatError reports a lockVersion Read does not read.
type formatError struct {
	msg   string
	newer bool
}

func (e *formatError) Error() string { return e.msg }

func (e *formatError) Is(target error) bool { return e.newer && target == ErrNewerFormat }

// New returns an empty lock in the current format.
func New() *File {
	return &File{LockVersion: FormatVersion, Sources: map[string]Entry{}}
}

// Read parses the lock file at path.
// A missing file gives an error that wraps fs.ErrNotExist,
// and a file from a newer Docyard one that wraps ErrNewerFormat.
// The format version is checked before anything else,
// so a file written by a newer Docyard reports its version
// instead of a key this one does not know.
func Read(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	// Unmarshal also rejects content after the top-level object,
	// so the strict decode below needs no check for it.
	var head struct {
		LockVersion *int `json:"lockVersion"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if head.LockVersion == nil {
		return nil, fmt.Errorf("%s: lockVersion is missing; this Docyard reads %d", path, FormatVersion)
	}
	if v := *head.LockVersion; v != FormatVersion {
		return nil, &formatError{
			msg:   fmt.Sprintf("%s: lockVersion %d is not supported; this Docyard reads %d", path, v, FormatVersion),
			newer: v > FormatVersion,
		}
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var f File
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if f.Sources == nil {
		f.Sources = map[string]Entry{}
	}
	return &f, nil
}

// Write stores f at path with sorted keys at every level,
// two-space indentation, and a final newline.
// It writes a temporary file beside path and renames it,
// so a reader never sees a half-written lock.
// f.LockVersion must be FormatVersion; build files with New.
func Write(path string, f *File) error {
	if f.LockVersion != FormatVersion {
		return fmt.Errorf("%s: lockVersion %d is not supported; this Docyard writes %d",
			path, f.LockVersion, FormatVersion)
	}
	out := *f
	if out.Sources == nil {
		out.Sources = map[string]Entry{}
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return err
	}
	// Decoding into any and encoding again sorts every object's keys.
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var generic any
	if err := dec.Decode(&generic); err != nil {
		return err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(generic); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), "."+FileName+".*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, werr := tmp.Write(buf.Bytes())
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr, os.Chmod(name, 0o644)); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}

// Want is what a project asks of one source.
type Want struct {
	Src      string
	Versions []string
	// URL is the repository src names, for a Git source whose entry
	// records it (one without versions); the entry's url must equal it.
	URL string
	// Git marks a Git source, whose entry's commits must be 40 hex digits.
	Git bool
}

// NoLongerUsed is the Reason of a Problem whose entry the project does not want.
const NoLongerUsed = "no longer used"

// Problem says why one lock entry no longer matches the project.
type Problem struct {
	Key, Reason string
}

// Problems compares the lock with what the project wants and lists every
// difference in key order. The reasons are "missing",
// "src changed from <old> to <new>", "versions changed", "no longer used",
// and, for a Git source, "url missing, want <url>",
// "url changed from <old> to <new>", and
// "commit <commit> is not 40 hex digits", which only a hand edit writes.
func (f *File) Problems(want map[string]Want) []Problem {
	keys := make([]string, 0, len(want)+len(f.Sources))
	for k := range want {
		keys = append(keys, k)
	}
	for k := range f.Sources {
		if _, ok := want[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)

	var out []Problem
	for _, k := range keys {
		w, wanted := want[k]
		e, locked := f.Sources[k]
		switch {
		case !wanted:
			out = append(out, Problem{k, NoLongerUsed})
		case !locked:
			out = append(out, Problem{k, "missing"})
		case e.Src != w.Src:
			out = append(out, Problem{k, "src changed from " + e.Src + " to " + w.Src})
		case !slices.Equal(e.Versions, w.Versions):
			out = append(out, Problem{k, "versions changed"})
		case w.URL != "" && e.URL == "":
			out = append(out, Problem{k, fmt.Sprintf("url missing, want %q", w.URL)})
		case w.URL != "" && e.URL != w.URL:
			out = append(out, Problem{k, fmt.Sprintf("url changed from %q to %q", e.URL, w.URL)})
		case w.Git:
			if c, ok := shortCommit(e, w.Versions != nil); ok {
				out = append(out, Problem{k, fmt.Sprintf("commit %q is not 40 hex digits", c)})
			}
		}
	}
	return out
}

// fullCommit is a commit as a lock records it.
var fullCommit = regexp.MustCompile(`^[0-9a-f]{40}$`)

// IsCommit reports whether c is a commit as a lock records it: 40 hex
// digits, never a branch, a tag, or an abbreviation.
func IsCommit(c string) bool { return fullCommit.MatchString(c) }

// shortCommit gives the first commit of a Git entry that is not 40 hex
// digits: the entry's own, or for a versions list each selected version's.
func shortCommit(e Entry, versioned bool) (string, bool) {
	if !versioned {
		return e.Commit, !IsCommit(e.Commit)
	}
	for _, sel := range e.Selected {
		if !IsCommit(sel.Commit) {
			return sel.Commit, true
		}
	}
	return "", false
}

var releasePattern = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// IsRelease reports whether v is a release version, X.Y.Z.
// Anything else, such as "dev", a snapshot, or a pre-release,
// is a development build.
// A part too large for 64 bits is not a release either,
// so IsRelease and Compare agree.
func IsRelease(v string) bool {
	_, ok := parse(v)
	return ok
}

// Compare orders two release versions numerically.
// ok is false unless both are releases (see IsRelease).
func Compare(a, b string) (cmp int, ok bool) {
	pa, ok := parse(a)
	if !ok {
		return 0, false
	}
	pb, ok := parse(b)
	if !ok {
		return 0, false
	}
	for i := range pa {
		switch {
		case pa[i] < pb[i]:
			return -1, true
		case pa[i] > pb[i]:
			return 1, true
		}
	}
	return 0, true
}

func parse(v string) (p [3]uint64, ok bool) {
	if !releasePattern.MatchString(v) {
		return p, false
	}
	for i, s := range strings.Split(v, ".") {
		n, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return p, false
		}
		p[i] = n
	}
	return p, true
}
