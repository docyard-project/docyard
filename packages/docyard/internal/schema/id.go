package schema

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Item ids
//
// An id is a list of segments joined by ".". Segment i is the name of the
// item's i-th ancestor (the item itself last), so the id of a method is
// "pkg.Class.method" in every language; Rust's "::" and the file separators of
// TypeScript modules are display matters, never part of an id.
//
// Escaping. A name keeps letters, digits, "_", "$", and "-" as they are; every
// other character, "." included, is written as the percent-encoding of its
// UTF-8 bytes with upper-case hex ("[Symbol.iterator]" becomes
// "%5BSymbol%2Eiterator%5D"). The result needs no further URL encoding and
// contains no ".", "/", "~", or "#".
//
// Disambiguation. When two items of one parent would share an id (a Rust
// function and macro both named "point"; two impls of one method name; a
// TypeScript const and type of one name), the later one's segment gets a
// suffix "~<tag>" with tag in [a-z0-9]+: its kind ("point~macro") when that
// separates them, else the ordinal "~2", "~3". A literal "~" in a name is
// escaped, so a "~" in an id always starts a suffix. Item.Name and Item.Path
// never carry the suffix.
//
// Root. The first segment is the root item, one per file (File.Root). Ids are
// rooted in every language, and the root segment is the package, crate, or
// library name as the language knows it (File.Name when it has none).
//
// URL slugs. The page for an item lives at /api/<File.Name>/<slug> where the
// slug is the id's segments after the root, joined by "/", each segment
// verbatim (already URL-safe). The root item is the API's index page. Because
// "." never occurs inside a segment, a request path with a dot in a segment is
// not canonical and is redirected after splitting it on ".". Anchors for
// members on their parent's page are "m-" plus the last segment with "%"
// replaced by "_".

var hintRE = regexp.MustCompile(`^[a-z0-9]+$`)

var segmentRE = regexp.MustCompile(`^(?:[\p{L}\p{N}_$-]|%[0-9A-F]{2})+(?:~[a-z0-9]+)?$`)

// ValidID reports whether id is a well-formed id.
func ValidID(id string) bool {
	if id == "" {
		return false
	}
	for _, seg := range strings.Split(id, ".") {
		if !segmentRE.MatchString(seg) {
			return false
		}
	}
	return true
}

func isSafe(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' || r == '$' || r == '-'
}

// EscapeSegment escapes one name for use as an id segment.
func EscapeSegment(name string) string {
	var b strings.Builder
	var buf [utf8.UTFMax]byte
	for _, r := range name {
		if isSafe(r) && r != utf8.RuneError {
			b.WriteRune(r)
			continue
		}
		n := utf8.EncodeRune(buf[:], r)
		for _, c := range buf[:n] {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// UnescapeSegment reverses EscapeSegment on a segment without a suffix.
func UnescapeSegment(seg string) (string, error) {
	var out []byte
	for i := 0; i < len(seg); i++ {
		if seg[i] != '%' {
			out = append(out, seg[i])
			continue
		}
		if i+2 >= len(seg) {
			return "", fmt.Errorf("truncated escape in %q", seg)
		}
		v, err := strconv.ParseUint(seg[i+1:i+3], 16, 8)
		if err != nil {
			return "", fmt.Errorf("bad escape in %q", seg)
		}
		out = append(out, byte(v))
		i += 2
	}
	return string(out), nil
}

// JoinID builds an id from names, escaping each. Use ChildID to add a
// disambiguator.
func JoinID(names ...string) string {
	segs := make([]string, len(names))
	for i, n := range names {
		segs[i] = EscapeSegment(n)
	}
	return strings.Join(segs, ".")
}

// ChildID returns the id of the child called name under parent ("" for a
// root).
func ChildID(parent, name string) string {
	if parent == "" {
		return EscapeSegment(name)
	}
	return parent + "." + EscapeSegment(name)
}

// ParentID returns the id of id's parent, "" for a one-segment id.
func ParentID(id string) string {
	if i := strings.LastIndex(id, "."); i >= 0 {
		return id[:i]
	}
	return ""
}

// Names returns the unescaped names of an id's segments, suffixes removed.
func Names(id string) ([]string, error) {
	if !ValidID(id) {
		return nil, fmt.Errorf("%q is not a well-formed id", id)
	}
	segs := strings.Split(id, ".")
	names := make([]string, len(segs))
	for i, seg := range segs {
		base, _, _ := strings.Cut(seg, "~")
		name, err := UnescapeSegment(base)
		if err != nil {
			return nil, err
		}
		names[i] = name
	}
	return names, nil
}

// Slug returns the URL path segments of an item: the id's segments after the
// root. The root itself has an empty slug.
func Slug(id string) []string {
	segs := strings.Split(id, ".")
	return segs[1:]
}

// FromSlug is the inverse of Slug for a file whose root item has id root.
func FromSlug(root string, slug []string) string {
	if len(slug) == 0 {
		return root
	}
	return root + "." + strings.Join(slug, ".")
}

// IDAllocator hands out ids that are unique within a file, adding the
// disambiguation suffix where names collide. Items must be claimed in source
// order, so that the first keeps the plain id.
//
// A child's id must be built from its parent's allocated id (the value Child
// returned for the parent), never recomputed from names with JoinID: when the
// parent was disambiguated ("point~macro"), recomputing would point at the
// other item of that name.
type IDAllocator struct{ used map[string]bool }

// NewIDAllocator returns an empty allocator.
func NewIDAllocator() *IDAllocator { return &IDAllocator{used: map[string]bool{}} }

// Reserve marks id as taken.
func (a *IDAllocator) Reserve(id string) { a.used[id] = true }

// Child claims the id of the child called name under parent ("" for a root).
// hint, a lower-case alphanumeric word such as the item's kind, is tried as
// the suffix before an ordinal is.
func (a *IDAllocator) Child(parent, name, hint string) string {
	id := ChildID(parent, name)
	if !a.used[id] {
		a.used[id] = true
		return id
	}
	if hint != "" && hintRE.MatchString(hint) {
		if try := id + "~" + hint; !a.used[try] {
			a.used[try] = true
			return try
		}
	}
	for n := 2; ; n++ {
		if try := id + "~" + strconv.Itoa(n); !a.used[try] {
			a.used[try] = true
			return try
		}
	}
}
