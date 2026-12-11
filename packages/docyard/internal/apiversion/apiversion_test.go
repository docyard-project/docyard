package apiversion

import (
	"strings"
	"testing"
)

func refs(names ...string) []Ref {
	out := make([]Ref, len(names))
	for i, n := range names {
		if b, ok := strings.CutPrefix(n, "branch:"); ok {
			out[i] = Ref{Name: b, Branch: true}
		} else {
			out[i] = Ref{Name: n}
		}
	}
	return out
}

func slugs(t *testing.T, entries []string, available []Ref) []string {
	t.Helper()
	got, err := Select(entries, available)
	if err != nil {
		t.Fatalf("Select(%q): %v", entries, err)
	}
	var out []string
	for _, s := range got {
		label := s.Slug + "=" + available[s.Ref].Name
		if s.Unreleased {
			label += "*"
		}
		out = append(out, label)
	}
	return out
}

func TestSelectKeepsStarPartsAndTakesTheHighestPlusPart(t *testing.T) {
	available := refs("v1.0.0", "v1.0.3", "v1.1.0", "v2.0.0", "v2.0.1", "v2.1.0-rc.1", "not-a-version")
	got := strings.Join(slugs(t, []string{"v*.*.+"}, available), " ")
	if want := "v2.0=v2.0.1 v1.1=v1.1.0 v1.0=v1.0.3"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestSelectPerMajorAndExactVersions(t *testing.T) {
	available := refs("1.0.0", "1.4.9", "2.0.0", "2.1.0", "2.1.1")
	got := strings.Join(slugs(t, []string{"*.+.+", "2.1.0"}, available), " ")
	if want := "v2=2.1.1 v2.1.0=2.1.0 v1=1.4.9"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestSelectIgnoresTheLeadingV(t *testing.T) {
	got := strings.Join(slugs(t, []string{"v*.+"}, refs("3.2.1", "3.10.0")), " ")
	if want := "v3=3.10.0"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestMissingPatternPartsAreHighest(t *testing.T) {
	got := strings.Join(slugs(t, []string{"v*.*"}, refs("v1.2.0", "v1.2.7")), " ")
	if want := "v1.2=v1.2.7"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestPreReleasesNeedAPatternThatNamesThem(t *testing.T) {
	available := refs("v2.0.0-rc.1", "v2.0.0-rc.2", "v1.0.0")
	if got := strings.Join(slugs(t, []string{"v*.*.*"}, available), " "); got != "v1.0.0=v1.0.0" {
		t.Errorf("releases only: got %s", got)
	}
	if got := strings.Join(slugs(t, []string{"v2.0.0-rc.2"}, available), " "); got != "v2.0.0-rc.2=v2.0.0-rc.2" {
		t.Errorf("exact pre-release: got %s", got)
	}
	if got := strings.Join(slugs(t, []string{"v*.*.*-*"}, available), " "); got != "v2.0.0-rc.2=v2.0.0-rc.2 v2.0.0-rc.1=v2.0.0-rc.1" {
		t.Errorf("every pre-release: got %s", got)
	}
}

func TestBranchesFollowReleasesInConfigurationOrder(t *testing.T) {
	available := refs("v1.0.0", "branch:main", "branch:release/2.x")
	got := strings.Join(slugs(t, []string{"release/2.x", "v*.+.+", "main"}, available), " ")
	if want := "v1=v1.0.0 release-2.x=release/2.x* main=main*"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestSelectRejects(t *testing.T) {
	cases := []struct {
		entries   []string
		available []Ref
		want      string
	}{
		{[]string{"main"}, refs("v1.0.0"), "no branch"},
		{[]string{"main"}, refs("main", "branch:main"), "both a tag and a branch"},
		{[]string{"v9.*.+"}, refs("v1.0.0"), "matches no version"},
		{[]string{"v2.0"}, refs("v2.0.0", "branch:v2.0"), "both"},
	}
	for _, c := range cases {
		_, err := Select(c.entries, c.available)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("Select(%q) = %v, want an error about %q", c.entries, err, c.want)
		}
	}
}

func TestCheckEntries(t *testing.T) {
	for _, ok := range [][]string{{"v*.*.+"}, {"*.+.+", "2.1.0"}, {"main", "release/2.x"}, {"v1.0.0-rc.1"}} {
		if err := Check(ok, true); err != nil {
			t.Errorf("Check(%q): %v", ok, err)
		}
	}
	cases := []struct {
		entries  []string
		branches bool
		want     string
	}{
		{[]string{}, true, "empty"},
		{[]string{"*.+.*"}, true, "after"},
		{[]string{"v*.x"}, true, "pattern"},
		{[]string{"main", "main"}, true, "twice"},
		{[]string{"main"}, false, "branch"},
		{[]string{"bad name"}, true, "branch name"},
		{[]string{""}, true, "empty"},
	}
	for _, c := range cases {
		err := Check(c.entries, c.branches)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("Check(%q, %v) = %v, want an error about %q", c.entries, c.branches, err, c.want)
		}
	}
}

func TestPEP440VersionsAreOrdered(t *testing.T) {
	order := []string{"1.0.dev0", "1.0.0-1", "1.0a1.dev0", "1.0a1", "1.0b2", "1.0rc1", "1.0", "1.0.post1.dev0", "1.0.post1", "1.1", "1!0.1"}
	for i := range order {
		for j := range order {
			a, okA := parseVersion(order[i])
			b, okB := parseVersion(order[j])
			if !okA || !okB {
				t.Fatalf("%q or %q does not parse", order[i], order[j])
			}
			got := compare(a, b)
			if (i < j) != (got < 0) || (i == j) != (got == 0) {
				t.Errorf("compare(%s, %s) = %d", order[i], order[j], got)
			}
		}
	}
	for _, pre := range []string{"1.0.0-1", "0.0.0-20240101", "1.0.dev0", "1.0a1.dev0", "1.0a1", "2.0b2", "2.0rc1", "1.0.post1.dev0", "2.0.0-rc.1"} {
		if v, _ := parseVersion(pre); !v.prerelease() {
			t.Errorf("%s is a pre-release", pre)
		}
	}
	for _, rel := range []string{"1.0", "1.0.post1", "1!2.0", "v2.0.0"} {
		if v, _ := parseVersion(rel); v.prerelease() {
			t.Errorf("%s is not a pre-release", rel)
		}
	}
}

func TestSelectPEP440(t *testing.T) {
	available := refs("1.0", "1.0.post1", "2.0a1", "2.0b2", "2.0rc1", "1.1.dev0", "1!2.0")
	if got := strings.Join(slugs(t, []string{"*.+"}, available), " "); got != "v1=1.0.post1" {
		t.Errorf("releases: got %s", got)
	}
	if got := strings.Join(slugs(t, []string{"1.0.post1", "1.0"}, available), " "); got != "v1.0.post1=1.0.post1 v1.0=1.0" {
		t.Errorf("exact: got %s", got)
	}
	if got := strings.Join(slugs(t, []string{"2.0rc1", "1!2.0"}, available), " "); got != "v1-2.0=1!2.0 v2.0rc1=2.0rc1" {
		t.Errorf("pre-release and epoch: got %s", got)
	}
	if got := strings.Join(slugs(t, []string{"*.*-*"}, available), " "); got != "v2.0-rc1=2.0rc1 v2.0-b2=2.0b2 v2.0-a1=2.0a1 v1.1-dev0=1.1.dev0" {
		t.Errorf("every pre-release: got %s", got)
	}
	if err := Check([]string{"1.0.post1", "2.0rc1", "2.0a1", "2.0b2", "1.0.dev0", "1!2.0"}, false); err != nil {
		t.Errorf("a registry takes exact PEP 440 versions: %v", err)
	}
}

// A semantic version's numeric pre-release ("1.0.0-1", a snapshot) is not a
// PEP 440 post-release, so a releases-only pattern skips it.
func TestNumericPreReleaseIsNotARelease(t *testing.T) {
	if got := strings.Join(slugs(t, []string{"v*.*.+"}, refs("1.0.0", "1.0.1-1", "0.0.0-20240101")), " "); got != "v1.0=1.0.0" {
		t.Errorf("got %s", got)
	}
}

func TestSelectMarksPreReleases(t *testing.T) {
	available := refs("v2.0.0-rc.1", "v1.0.0", "2.1b1", "branch:main")
	got, err := Select([]string{"v2.0.*-*", "v*.*.*", "2.1b1", "main"}, available)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, s := range got {
		out = append(out, s.Slug+"/"+map[bool]string{true: "pre", false: "rel"}[s.Prerelease])
	}
	if want := "v2.1b1/pre v2.0.0-rc.1/pre v1.0.0/rel main/rel"; strings.Join(out, " ") != want {
		t.Errorf("got %s, want %s", strings.Join(out, " "), want)
	}
}

func TestBranchNamedLikeAVersion(t *testing.T) {
	available := refs("v2.0.0", "branch:3.0-stable", "branch:2.0-maintenance", "branch:v2.0.0")
	if got := strings.Join(slugs(t, []string{"3.0-stable", "2.0-maintenance"}, available), " "); got != "3.0-stable=3.0-stable* 2.0-maintenance=2.0-maintenance*" {
		t.Errorf("got %s", got)
	}
	_, err := Select([]string{"v2.0.0"}, available)
	if err == nil || !strings.Contains(err.Error(), "both") {
		t.Errorf("a version that is both a tag and a branch: got %v", err)
	}
}

func TestSlugsAreSafe(t *testing.T) {
	available := refs("v1.2.0-rc/1", "branch:fix#12", "branch:feature/ü", "branch:fix-12")
	if got := strings.Join(slugs(t, []string{"v*.*.*-*", "fix#12", "feature/ü"}, available), " "); got != "v1.2.0-rc-1=v1.2.0-rc/1 fix-12=fix#12* feature--=feature/ü*" {
		t.Errorf("got %s", got)
	}
	_, err := Select([]string{"fix#12", "fix-12"}, available)
	if err == nil || !strings.Contains(err.Error(), `"fix-12"`) {
		t.Errorf("two branches with one slug: got %v", err)
	}
	_, err = Select([]string{"v*.*.*-*"}, refs("v1.0.0-rc/1", "v1.0.0-rc-1"))
	if err == nil || !strings.Contains(err.Error(), `"v1.0.0-rc-1"`) {
		t.Errorf("two pre-releases with one slug: got %v", err)
	}
	for _, e := range []string{"+", "+.+.+", "v+.+"} {
		if err := Check([]string{e}, true); err == nil || !strings.Contains(err.Error(), "keeps no part") {
			t.Errorf("Check(%q) = %v, want an error about keeping no part", e, err)
		}
	}
}
