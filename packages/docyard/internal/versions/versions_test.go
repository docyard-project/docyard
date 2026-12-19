package versions

import (
	"testing"
)

// A target that starts at a root or names a drive is rooted on every system:
// Windows does not count "/etc/passwd" as absolute, yet a link to it reaches
// C:\etc\passwd, and a drive or share is rooted whatever system extracts it.
func TestRootedLink(t *testing.T) {
	cases := map[string]bool{
		"/etc/passwd":    true,
		`\etc\passwd`:    true,
		"/":              true,
		`C:\Windows`:     true,
		`c:\Windows`:     true,
		`C:Windows`:      true,
		"C:/Windows":     true,
		"z:":             true,
		`\\host\share\x`: true,
		"//host/share/x": true,
		"../a.md":        false,
		"a/b.md":         false,
		"./a.md":         false,
		"a\\b.md":        false,
		"1:a.md":         false,
		"ab:c.md":        false,
		"C":              false,
	}
	for target, want := range cases {
		if got := rootedLink(target); got != want {
			t.Errorf("rootedLink(%q) = %v, want %v", target, got, want)
		}
	}
}

func TestParseSemver(t *testing.T) {
	cases := []struct {
		tag        string
		ok         bool
		major      int
		minor      int
		patch      int
		prerelease string
	}{
		{"v1.2.3", true, 1, 2, 3, ""},
		{"v0.10.0", true, 0, 10, 0, ""},
		{"v2.0.0-alpha.1", true, 2, 0, 0, "alpha.1"}, // pre-release parsed
		{"v1.2.3+build.1", true, 1, 2, 3, ""},
		{"v1.2.3-beta.3+build.4", true, 1, 2, 3, "beta.3"},
		{"v1.2", false, 0, 0, 0, ""}, // not a 3-part semver
		{"notSemver", false, 0, 0, 0, ""},
	}
	for _, c := range cases {
		sv, ok := parseSemver(c.tag)
		if ok != c.ok {
			t.Errorf("parseSemver(%q): ok=%v want %v", c.tag, ok, c.ok)
			continue
		}
		if !ok {
			continue
		}
		if sv.major != c.major || sv.minor != c.minor || sv.patch != c.patch || sv.prerelease != c.prerelease {
			t.Errorf("parseSemver(%q): got (%d,%d,%d,%q) want (%d,%d,%d,%q)",
				c.tag, sv.major, sv.minor, sv.patch, sv.prerelease, c.major, c.minor, c.patch, c.prerelease)
		}
	}
}

func TestTagToSlug(t *testing.T) {
	sv := semverTag{major: 1, minor: 2, patch: 3, raw: "v1.2.3"}
	if s := tagToSlug(sv, "major"); s != "v1" {
		t.Errorf("major: got %q", s)
	}
	if s := tagToSlug(sv, "minor"); s != "v1.2" {
		t.Errorf("minor: got %q", s)
	}
	if s := tagToSlug(sv, "patch"); s != "v1.2.3" {
		t.Errorf("patch: got %q", s)
	}
}

func TestCmpSemver(t *testing.T) {
	a := semverTag{major: 1, minor: 2, patch: 4}
	b := semverTag{major: 1, minor: 2, patch: 3}
	c := semverTag{major: 2, minor: 0, patch: 0}
	if cmpSemver(a, b) <= 0 {
		t.Error("1.2.4 should be greater than 1.2.3")
	}
	if cmpSemver(b, a) >= 0 {
		t.Error("1.2.3 should be less than 1.2.4")
	}
	if cmpSemver(c, a) <= 0 {
		t.Error("2.0.0 should be greater than 1.2.4")
	}
	if cmpSemver(a, a) != 0 {
		t.Error("same version should compare equal")
	}

	// Pre-release vs stable
	pre1 := semverTag{major: 1, minor: 2, patch: 3, prerelease: "alpha.1", raw: "v1.2.3-alpha.1"}
	stable1 := semverTag{major: 1, minor: 2, patch: 3, prerelease: "", raw: "v1.2.3"}
	if cmpSemver(pre1, stable1) >= 0 {
		t.Error("pre-release should be less than stable")
	}
	if cmpSemver(stable1, pre1) <= 0 {
		t.Error("stable should be greater than pre-release")
	}

	// Pre-release numeric comparison (alpha.2 vs alpha.10)
	pre2 := semverTag{major: 1, minor: 2, patch: 3, prerelease: "alpha.2", raw: "v1.2.3-alpha.2"}
	pre10 := semverTag{major: 1, minor: 2, patch: 3, prerelease: "alpha.10", raw: "v1.2.3-alpha.10"}
	if cmpSemver(pre2, pre10) >= 0 {
		t.Error("alpha.2 should be less than alpha.10")
	}
	if cmpSemver(pre10, pre2) <= 0 {
		t.Error("alpha.10 should be greater than alpha.2")
	}

	// Pre-release mix of numeric and non-numeric
	preAlpha := semverTag{major: 1, minor: 2, patch: 3, prerelease: "alpha", raw: "v1.2.3-alpha"}
	preAlpha1 := semverTag{major: 1, minor: 2, patch: 3, prerelease: "alpha.1", raw: "v1.2.3-alpha.1"}
	if cmpSemver(preAlpha, preAlpha1) >= 0 {
		t.Error("alpha should be less than alpha.1")
	}

	// Pre-release numeric comparison with huge integers (overflow-safe)
	preHuge1 := semverTag{major: 1, minor: 2, patch: 3, prerelease: "alpha.999999999999999999999999999999", raw: "v1.2.3-alpha.999999999999999999999999999999"}
	preHuge2 := semverTag{major: 1, minor: 2, patch: 3, prerelease: "alpha.1000000000000000000000000000000", raw: "v1.2.3-alpha.1000000000000000000000000000000"}
	if cmpSemver(preHuge1, preHuge2) >= 0 {
		t.Error("alpha.999999999999999999999999999999 should be less than alpha.1000000000000000000000000000000")
	}
	if cmpSemver(preHuge2, preHuge1) <= 0 {
		t.Error("alpha.1000000000000000000000000000000 should be greater than alpha.999999999999999999999999999999")
	}
}
