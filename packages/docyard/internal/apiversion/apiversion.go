// Package apiversion chooses the versions of a versioned API from the
// versions its source offers, following the entries of the API's `versions`
// list: version patterns, exact versions, and branch names.
//
// In a pattern, `*` keeps that part of the version, so it becomes part of the
// version's name, and `+` takes the highest value of that part: `v*.*.+` is one
// version per vX.Y at its newest patch. A pattern without wildcards names one
// version. A leading "v" is ignored on both sides, and a version's name is "v"
// followed by the kept parts. Versions are read as semantic versions or as
// PEP 440 versions (epochs, pre-, post-, and development releases).
// Pre-releases match only a pattern that names a pre-release, either exactly
// or with `-*`. Any other entry is a branch name, and so is an exact version
// that no tag or release matches when a branch has its name.
//
// A version's name, its slug, appears in URLs and file paths, so it holds
// only ASCII letters, digits, ".", "_", and "-"; any other character becomes
// "-".
package apiversion

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Ref is one version a source offers: a tag or release, or a branch.
type Ref struct {
	Name   string
	Branch bool
}

// Selected is one version of the API.
type Selected struct {
	// Slug is the version's name in URLs and file paths ("v2.0", "main").
	Slug string
	// Ref is the index of the chosen version in the list given to Select.
	Ref int
	// Unreleased is true for a branch.
	Unreleased bool
	// Prerelease is true for a pre-release: a semantic version with a
	// pre-release part, or a PEP 440 alpha, beta, release candidate, or
	// development release.
	Prerelease bool
}

// pattern is a parsed version entry.
type pattern struct {
	raw   string
	epoch int
	parts []string // "*", "+", or digits
	pre   string   // "" (releases only), "*", or an exact pre-release
	// version is the entry read as a version, when it has no wildcards; the
	// pattern then matches the versions equal to it.
	version *version
}

// version is a parsed version: a semantic version, or a PEP 440 version.
type version struct {
	epoch int
	parts []int
	// label is what follows the release numbers, without a leading
	// separator: "rc.1", "post1", "a1.dev0"; "" for a plain release.
	label string
	// semverPre is the pre-release part of a semantic version that PEP 440
	// does not read ("alpha.beta", "0.3.7").
	semverPre string
	// The PEP 440 parts: the pre-release kind (0 a, 1 b, 2 rc; -1 none) and
	// number, and the post and development release numbers (-1 none).
	preKind, preNum, post, dev int
}

// prerelease reports whether v is a pre-release; a post-release is not.
func (v version) prerelease() bool { return v.semverPre != "" || v.preKind >= 0 || v.dev >= 0 }

// splitEpoch cuts a PEP 440 epoch ("1!") from the front of s.
func splitEpoch(s string) (int, string, bool) {
	e, rest, found := strings.Cut(s, "!")
	if !found {
		return 0, s, true
	}
	if !isDigits(e) {
		return 0, "", false
	}
	n, err := strconv.Atoi(e)
	return n, rest, err == nil
}

// parsePattern reads a version entry. ok is false when the entry is not
// written as a version at all, which makes it a branch name.
func parsePattern(entry string) (p pattern, ok bool, err error) {
	if !strings.ContainsAny(entry, "*+") {
		v, isVersion := parseVersion(entry)
		if !isVersion {
			return pattern{}, false, nil
		}
		return pattern{raw: entry, version: &v}, true, nil
	}
	notPattern := fmt.Errorf("%q is not a version pattern: each part is a number, * (keep), or + (highest)", entry)
	epoch, rest, okEpoch := splitEpoch(strings.TrimPrefix(entry, "v"))
	if !okEpoch {
		return pattern{}, false, notPattern
	}
	core, pre, _ := strings.Cut(rest, "-")
	fields := strings.Split(core, ".")
	for _, f := range fields {
		if f != "*" && f != "+" && !isDigits(f) {
			return pattern{}, false, notPattern
		}
	}
	p = pattern{raw: entry, epoch: epoch, parts: fields, pre: pre}
	plus := false
	for _, f := range fields {
		switch {
		case f == "+":
			plus = true
		case plus:
			return pattern{}, false, fmt.Errorf("%q: every part after a + must be + too, since the parts after the highest one cannot be kept", entry)
		}
	}
	if pre != "*" && strings.ContainsAny(pre, "*+") {
		return pattern{}, false, fmt.Errorf("%q: a pre-release is written exactly or as -*", entry)
	}
	if fields[0] == "+" && pre == "" {
		return pattern{}, false, fmt.Errorf("%q keeps no part of the version, so every version it matches would be named \"v\"; keep a part with * or write it as a number", entry)
	}
	return p, true, nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// pep440 is a PEP 440 version after the epoch, in any of the spellings the
// specification normalizes: the release numbers, then an optional
// pre-release, post-release, and development release.
var pep440 = regexp.MustCompile(`(?i)^([0-9]+(?:\.[0-9]+)*)` +
	`(?:[-_.]?(alpha|a|beta|b|preview|pre|c|rc)[-_.]?([0-9]+)?)?` +
	`(?:-([0-9]+)|[-_.]?(post|rev|r)[-_.]?([0-9]+)?)?` +
	`(?:[-_.]?(dev)[-_.]?([0-9]+)?)?$`)

// parseVersion reads a version such as "v2.0.3", "2.0.3",
// "1.0.0-rc.1+build.5" (the build part is ignored), or the PEP 440 versions
// "2.0rc1", "1.0.post1", "1.0.dev0", and "1!2.0".
func parseVersion(s string) (version, bool) {
	s, _, _ = strings.Cut(strings.TrimPrefix(s, "v"), "+")
	epoch, s, ok := splitEpoch(s)
	if !ok {
		return version{}, false
	}
	v := version{epoch: epoch, preKind: -1, post: -1, dev: -1}
	number := func(n string) (int, bool) {
		if n == "" {
			return 0, true
		}
		x, err := strconv.Atoi(n)
		return x, err == nil && x >= 0
	}
	var core string
	// "1.0.0-1" is the implicit post-release of PEP 440, but a numeric
	// pre-release (a snapshot such as "0.0.0-20240101") to semantic
	// versioning, which tags and the npm and crates registries follow.
	if m := pep440.FindStringSubmatch(s); m != nil && m[4] == "" {
		core = m[1]
		if m[2] != "" {
			switch strings.ToLower(m[2]) {
			case "a", "alpha":
				v.preKind = 0
			case "b", "beta":
				v.preKind = 1
			default:
				v.preKind = 2
			}
			if v.preNum, ok = number(m[3]); !ok {
				return version{}, false
			}
		}
		if m[5] != "" {
			if v.post, ok = number(m[6]); !ok {
				return version{}, false
			}
		}
		if m[7] != "" {
			if v.dev, ok = number(m[8]); !ok {
				return version{}, false
			}
		}
	} else {
		// A semantic version's pre-release part may be anything after "-".
		var pre string
		var found bool
		core, pre, found = strings.Cut(s, "-")
		if !found || pre == "" || epoch != 0 {
			return version{}, false
		}
		v.semverPre = pre
	}
	for _, f := range strings.Split(core, ".") {
		if !isDigits(f) {
			return version{}, false
		}
		n, err := strconv.Atoi(f)
		if err != nil {
			return version{}, false
		}
		v.parts = append(v.parts, n)
	}
	v.label = strings.TrimLeft(s[len(core):], "-_.")
	return v, true
}

// part is the version's value at i; a missing part is 0.
func (v version) part(i int) int {
	if i < len(v.parts) {
		return v.parts[i]
	}
	return 0
}

// preRank places a version among the others of its release: a development
// release of the release itself first, then pre-releases, then the release
// and its post-releases.
func (v version) preRank() int {
	switch {
	case v.semverPre != "" || v.preKind >= 0:
		return 1
	case v.post < 0 && v.dev >= 0:
		return 0
	}
	return 2
}

// compare orders versions as PEP 440 does, which agrees with semantic
// versioning on the versions both read: the epoch first, then the release
// numbers, where a pre-release or development release comes before its
// release and a post-release after it.
func compare(a, b version) int {
	if c := a.epoch - b.epoch; c != 0 {
		return c
	}
	for i := range max(len(a.parts), len(b.parts)) {
		if c := a.part(i) - b.part(i); c != 0 {
			return c
		}
	}
	if c := a.preRank() - b.preRank(); c != 0 {
		return c
	}
	if a.preRank() == 1 {
		if a.semverPre == "" && b.semverPre == "" {
			if c := a.preKind - b.preKind; c != 0 {
				return c
			}
			if c := a.preNum - b.preNum; c != 0 {
				return c
			}
		} else if c := comparePre(a.semverLabel(), b.semverLabel()); c != 0 {
			return c
		}
	}
	if c := a.post - b.post; c != 0 {
		return c
	}
	dev := func(v version) int {
		if v.dev < 0 {
			return math.MaxInt
		}
		return v.dev
	}
	return cmpInt(dev(a), dev(b))
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// semverLabel is the pre-release part to compare with a semantic version's.
func (v version) semverLabel() string {
	if v.semverPre != "" {
		return v.semverPre
	}
	return v.label
}

// comparePre orders pre-releases by their dot-separated identifiers, numbers
// numerically and before words, as semantic versioning does.
func comparePre(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(as), len(bs)) {
		an, aErr := strconv.Atoi(as[i])
		bn, bErr := strconv.Atoi(bs[i])
		switch {
		case aErr == nil && bErr == nil:
			if an != bn {
				return an - bn
			}
		case aErr == nil:
			return -1
		case bErr == nil:
			return 1
		default:
			if c := strings.Compare(as[i], bs[i]); c != 0 {
				return c
			}
		}
	}
	return len(as) - len(bs)
}

// group returns the slug of the group v falls in, before it is made safe
// (see safeSlug), or ok false when v does not match the pattern.
func (p pattern) group(v version) (string, bool) {
	if p.version != nil {
		if compare(v, *p.version) != 0 {
			return "", false
		}
		return "v" + strings.TrimPrefix(p.raw, "v"), true
	}
	switch {
	case v.epoch != p.epoch:
		return "", false
	case p.pre == "" && v.prerelease():
		return "", false
	case p.pre == "*" && !v.prerelease():
		return "", false
	case p.pre != "" && p.pre != "*" && v.label != p.pre:
		return "", false
	}
	n := max(len(p.parts), len(v.parts))
	var kept []string
	for i := range n {
		f := "0"
		if i < len(p.parts) {
			f = p.parts[i]
		} else {
			// A shorter pattern with wildcards takes the highest of the rest.
			f = "+"
		}
		switch f {
		case "+":
			continue
		case "*":
			kept = append(kept, strconv.Itoa(v.part(i)))
		default:
			want, _ := strconv.Atoi(f)
			if v.part(i) != want {
				return "", false
			}
			if i < len(p.parts) {
				kept = append(kept, f)
			}
		}
	}
	slug := "v"
	if p.epoch != 0 {
		slug += strconv.Itoa(p.epoch) + "!"
	}
	slug += strings.Join(kept, ".")
	if p.pre != "" {
		slug += "-" + v.label
	}
	return slug, true
}

// safeSlug replaces every character of a slug that is not an ASCII letter
// or digit, ".", "_", or "-" with "-".
func safeSlug(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-' {
			return r
		}
		return '-'
	}, s)
}

// Check validates a `versions` list without knowing what the source offers.
// branches is false for sources that have no branches (registries).
func Check(entries []string, branches bool) error {
	if len(entries) == 0 {
		return errors.New("the list is empty; leave the key out for an unversioned API")
	}
	var problems []error
	seen := map[string]bool{}
	for _, e := range entries {
		if seen[e] {
			problems = append(problems, fmt.Errorf("%q is listed twice", e))
			continue
		}
		seen[e] = true
		if e == "" {
			problems = append(problems, errors.New("an entry is empty"))
			continue
		}
		_, isVersion, err := parsePattern(e)
		switch {
		case err != nil:
			problems = append(problems, err)
		case isVersion:
		case !branches:
			problems = append(problems, fmt.Errorf("%q is not a version pattern, and this source has no branch", e))
		case !validBranch(e):
			problems = append(problems, fmt.Errorf("%q is not a version pattern or a git branch name", e))
		}
	}
	return errors.Join(problems...)
}

// validBranch accepts the branch names git accepts, less the rare ones.
func validBranch(name string) bool {
	if strings.HasPrefix(name, "-") || strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") ||
		strings.HasSuffix(name, ".lock") || strings.HasSuffix(name, ".") || strings.Contains(name, "..") ||
		strings.Contains(name, "//") || strings.Contains(name, "@{") {
		return false
	}
	return !strings.ContainsFunc(name, func(r rune) bool {
		return r <= ' ' || r == 0x7f || strings.ContainsRune(`~^:?*[\`, r)
	})
}

// Select resolves the entries against the versions a source offers. Releases
// come first, newest first, then branches in the order of the entries. Every
// entry must find a version, and no two versions may share a slug.
func Select(entries []string, available []Ref) ([]Selected, error) {
	if err := Check(entries, true); err != nil {
		return nil, err
	}
	type release struct {
		Selected
		v version
	}
	var releases []release
	var branches []Selected
	type owner struct {
		entry, name string
		ref         int
	}
	slugOwner := map[string]owner{}
	// claim gives slug to the version at ref, which entry chose. Two entries
	// that choose the same version under the same slug name it once.
	claim := func(slug, entry string, ref int) (bool, error) {
		o, taken := slugOwner[slug]
		switch {
		case !taken:
			slugOwner[slug] = owner{entry, available[ref].Name, ref}
			return true, nil
		case o.ref == ref:
			return false, nil
		case o.entry == entry:
			return false, fmt.Errorf("%q names both %q and %q as the version %q; list them exactly", entry, o.name, available[ref].Name, slug)
		}
		return false, fmt.Errorf("%q and %q both name the version %q", o.entry, entry, slug)
	}
	branchIndex := func(name string) int {
		return slices.IndexFunc(available, func(r Ref) bool { return r.Branch && r.Name == name })
	}
	addBranch := func(entry string, i int) error {
		slug := safeSlug(entry)
		if _, err := claim(slug, entry, i); err != nil {
			return err
		}
		branches = append(branches, Selected{Slug: slug, Ref: i, Unreleased: true})
		return nil
	}

	for _, entry := range entries {
		p, isVersion, _ := parsePattern(entry)
		if !isVersion {
			i := branchIndex(entry)
			if i < 0 {
				return nil, fmt.Errorf("there is no branch %q; fetch it first (a CI checkout often holds only one branch)", entry)
			}
			if slices.ContainsFunc(available, func(r Ref) bool { return !r.Branch && r.Name == entry }) {
				return nil, fmt.Errorf("%q is both a tag and a branch; rename one of them", entry)
			}
			if err := addBranch(entry, i); err != nil {
				return nil, err
			}
			continue
		}
		best := map[string]release{}
		for i, r := range available {
			if r.Branch {
				continue
			}
			v, ok := parseVersion(r.Name)
			if !ok {
				continue
			}
			slug, ok := p.group(v)
			if !ok {
				continue
			}
			if cur, has := best[slug]; !has || compare(v, cur.v) > 0 {
				best[slug] = release{Selected{Slug: slug, Ref: i, Prerelease: v.prerelease()}, v}
			}
		}
		branch := branchIndex(entry)
		switch {
		case len(best) == 0 && branch >= 0:
			// A branch named like a version ("3.0-stable") that no tag or
			// release matches is that branch.
			if err := addBranch(entry, branch); err != nil {
				return nil, err
			}
			continue
		case len(best) == 0:
			return nil, fmt.Errorf("%q matches no version", entry)
		case branch >= 0:
			return nil, fmt.Errorf("%q is both a version and a branch; rename the branch or write the version as a pattern", entry)
		}
		groups := make([]string, 0, len(best))
		for g := range best {
			groups = append(groups, g)
		}
		sort.Strings(groups)
		for _, g := range groups {
			rel := best[g]
			rel.Slug = safeSlug(g)
			added, err := claim(rel.Slug, entry, rel.Ref)
			if err != nil {
				return nil, err
			}
			if added {
				releases = append(releases, rel)
			}
		}
	}
	sort.SliceStable(releases, func(i, j int) bool {
		if c := compare(releases[i].v, releases[j].v); c != 0 {
			return c > 0
		}
		return releases[i].Slug < releases[j].Slug
	})
	out := make([]Selected, 0, len(releases)+len(branches))
	for _, r := range releases {
		out = append(out, r.Selected)
	}
	return append(out, branches...), nil
}
