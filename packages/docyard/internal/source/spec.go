// Package source reads where an API's code comes from: a local path, a git
// repository, or a release on PyPI, npm, or crates.io. It parses the `src`
// string of an [[api]] table, lists the versions a source offers, and makes a
// source local so an extractor can read it.
package source

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
)

// Kind is where a source comes from.
type Kind string

// The kinds of source.
const (
	KindPath   Kind = "path"
	KindGit    Kind = "git"
	KindPyPI   Kind = "pypi"
	KindNPM    Kind = "npm"
	KindCrates Kind = "crates"
	KindHTTPS  Kind = "https"
)

// Spec is a parsed `src` string.
type Spec struct {
	Kind Kind
	// Path is the local path as written (KindPath).
	Path string
	// URL is the repository without "git+" and the revision (KindGit), or the
	// whole address (KindHTTPS).
	URL string
	// Name is the registry package name; an npm name keeps its scope.
	Name string
	// Version is the pinned release or git revision, "" when absent.
	Version string
	// Sub is the path inside the source named by a "#" suffix, "" when absent.
	Sub string
}

// Remote reports whether the source has to be fetched.
func (s Spec) Remote() bool { return s.Kind != KindPath }

// Registries maps the prefix of each registry form to its kind.
var registries = map[string]Kind{"pypi:": KindPyPI, "npm:": KindNPM, "crates:": KindCrates}

var names = map[Kind]*regexp.Regexp{
	// PEP 508 names.
	KindPyPI: regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9._-]*[A-Za-z0-9])?$`),
	// npm names: lowercase, with an optional scope.
	KindNPM:    regexp.MustCompile(`^(@[a-z0-9~-][a-z0-9._~-]*/)?[a-z0-9~-][a-z0-9._~-]*$`),
	KindCrates: regexp.MustCompile(`^[A-Za-z0-9_-]+$`),
}

// Parse reads a `src` string. The forms are pypi:<name>[@<version>],
// npm:<name>[@<version>], crates:<name>[@<version>], git+https://,
// git+ssh://, or git+file:// followed by the repository and an optional
// @<revision>, and https:// for an OpenAPI document. Every form but https
// takes a #<path> suffix naming a path inside the source. Any other string
// is a local path.
func Parse(s string) (Spec, error) {
	if s == "" {
		return Spec{}, errors.New("the source is empty")
	}
	for prefix, kind := range registries {
		if rest, ok := strings.CutPrefix(s, prefix); ok {
			return parseRegistry(kind, rest)
		}
	}
	switch {
	case strings.HasPrefix(s, "git+"):
		return parseGit(strings.TrimPrefix(s, "git+"))
	case strings.HasPrefix(s, "https://"):
		if strings.Contains(s, "#") {
			return Spec{}, fmt.Errorf("%q: an https source takes no #fragment", s)
		}
		if len(s) == len("https://") {
			return Spec{}, fmt.Errorf("%q: the address is empty", s)
		}
		return Spec{Kind: KindHTTPS, URL: s}, nil
	case strings.HasPrefix(s, "http://"):
		return Spec{}, fmt.Errorf("%q: documents are fetched over https only", s)
	}
	return Spec{Kind: KindPath, Path: s}, nil
}

func parseRegistry(kind Kind, rest string) (Spec, error) {
	spec := Spec{Kind: kind}
	rest, sub, err := cutSub(string(kind), rest)
	if err != nil {
		return Spec{}, err
	}
	spec.Sub = sub
	// The version follows the last "@" that is not the start of an npm scope.
	if at := strings.LastIndex(rest, "@"); at > 0 {
		rest, spec.Version = rest[:at], rest[at+1:]
		if spec.Version == "" {
			return Spec{}, fmt.Errorf("%s:%s@: the version after @ is empty", kind, rest)
		}
	}
	if !names[kind].MatchString(rest) {
		return Spec{}, fmt.Errorf("%s:%s: %q is not a %s package name", kind, rest, rest, kind)
	}
	spec.Name = rest
	return spec, nil
}

func parseGit(rest string) (Spec, error) {
	scheme, after, ok := strings.Cut(rest, "://")
	if !ok || (scheme != "https" && scheme != "ssh" && scheme != "file") {
		return Spec{}, fmt.Errorf("git+%s: use git+https://, git+ssh://, or git+file://", rest)
	}
	after, sub, err := cutSub("git", after)
	if err != nil {
		return Spec{}, err
	}
	spec := Spec{Kind: KindGit, Sub: sub}
	// The revision follows the last "@" of the path; an "@" before the first
	// "/" belongs to the user name of an ssh address. A branch name may hold
	// "/" itself, so the revision runs to the end.
	slash := strings.Index(after, "/")
	if slash < 0 {
		slash = len(after)
	}
	if at := strings.LastIndex(after[slash:], "@"); at >= 0 {
		at += slash
		after, spec.Version = after[:at], after[at+1:]
		if spec.Version == "" {
			return Spec{}, fmt.Errorf("git+%s://%s@: the revision after @ is empty", scheme, after)
		}
	}
	if strings.Trim(after, "/") == "" {
		return Spec{}, fmt.Errorf("git+%s://: the repository is missing", scheme)
	}
	spec.URL = scheme + "://" + after
	return spec, nil
}

// cutSub splits off the "#path" suffix and checks that it stays inside the
// source.
func cutSub(kind, s string) (string, string, error) {
	before, sub, found := strings.Cut(s, "#")
	if !found {
		return s, "", nil
	}
	clean := path.Clean(sub)
	if sub == "" || strings.HasPrefix(sub, "/") || clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(sub, `\`) {
		return "", "", fmt.Errorf("%s source %q: the #path must be a path inside the source, written with /", kind, s)
	}
	return before, sub, nil
}

// String writes the spec back in the form Parse reads.
func (s Spec) String() string {
	var b strings.Builder
	switch s.Kind {
	case KindPath:
		return s.Path
	case KindHTTPS:
		return s.URL
	case KindGit:
		b.WriteString("git+" + s.URL)
	default:
		b.WriteString(string(s.Kind) + ":" + s.Name)
	}
	if s.Version != "" {
		b.WriteString("@" + s.Version)
	}
	if s.Sub != "" {
		b.WriteString("#" + s.Sub)
	}
	return b.String()
}
