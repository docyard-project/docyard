package lock

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const commit = "8130e1a4c2b94f7d0a6e35bb1f0c7d2e9a4bc629"

func TestWriteSortsKeysAndEndsWithANewline(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	f := &File{
		Docyard:     "1.1.0",
		LockVersion: 1,
		Sources: map[string]Entry{"family": {
			Src:    "git+https://x/r",
			Commit: commit,
			Ref:    "refs/heads/main",
			URL:    "https://x/r",
		}},
	}
	if err := Write(path, f); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"docyard\": \"1.1.0\",\n  \"lockVersion\": 1,\n  \"sources\": {\n" +
		"    \"family\": {\n      \"commit\": \"" + commit + "\",\n" +
		"      \"ref\": \"refs/heads/main\",\n      \"src\": \"git+https://x/r\",\n" +
		"      \"url\": \"https://x/r\"\n    }\n  }\n}\n"
	if string(got) != want {
		t.Fatalf("got\n%q\nwant\n%q", got, want)
	}
}

func TestWriteSortsNestedKeysAndKeepsHTMLCharacters(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	f := New()
	f.Sources["api:x"] = Entry{
		Src: "git+https://x/r?a=1&b=<2>",
		Selected: []Selected{{
			Slug: "v1", Name: "v1", Unreleased: true, Commit: commit,
		}},
	}
	if err := Write(path, f); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	want := "{\n  \"lockVersion\": 1,\n  \"sources\": {\n    \"api:x\": {\n" +
		"      \"selected\": [\n        {\n          \"commit\": \"" + commit + "\",\n" +
		"          \"name\": \"v1\",\n          \"slug\": \"v1\",\n" +
		"          \"unreleased\": true\n        }\n      ],\n" +
		"      \"src\": \"git+https://x/r?a=1&b=<2>\"\n    }\n  }\n}\n"
	if string(got) != want {
		t.Fatalf("got\n%q\nwant\n%q", got, want)
	}
}

func TestWriteDevelopmentFileOmitsTheVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	if err := Write(path, New()); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if want := "{\n  \"lockVersion\": 1,\n  \"sources\": {}\n}\n"; string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestWriteRejectsAnotherFormat(t *testing.T) {
	for _, v := range []int{0, 2} {
		path := filepath.Join(t.TempDir(), FileName)
		err := Write(path, &File{LockVersion: v})
		if err == nil || !strings.Contains(err.Error(), "this Docyard writes 1") {
			t.Fatalf("LockVersion %d: got %v", v, err)
		}
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("LockVersion %d: the file was written", v)
		}
	}
}

func TestWriteLeavesNoTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	if err := Write(filepath.Join(dir, FileName), New()); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != FileName {
		t.Fatalf("directory holds %v, want only %s", entries, FileName)
	}
}

func TestWriteThenReadRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	f := &File{
		Docyard:        "1.1.0",
		DocyardFollows: "family",
		LockVersion:    1,
		Sources: map[string]Entry{
			"design": {Src: "git+https://x/d#brand/DESIGN.md", URL: "https://x/d", Ref: "refs/tags/v1", Commit: commit},
			"api:py": {
				Src:      "pypi:requests@2.32.3",
				Version:  "2.32.3",
				Checksum: "sha256:abc123",
				Versions: []string{"v*"},
				Selected: []Selected{
					{Slug: "v2", Name: "v2", Commit: commit, Version: "2.0.0", Checksum: "sha256:def"},
					{Slug: "main", Name: "main", Unreleased: true, Prerelease: true},
				},
			},
		},
	}
	if err := Write(path, f); err != nil {
		t.Fatal(err)
	}
	got, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, f) {
		t.Fatalf("got %+v, want %+v", got, f)
	}
}

func TestReadMissingFile(t *testing.T) {
	_, err := Read(filepath.Join(t.TempDir(), FileName))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("got %v, want an error wrapping fs.ErrNotExist", err)
	}
}

func readString(t *testing.T, content string) (*File, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return Read(path)
}

func TestReadRejectsAnotherFormat(t *testing.T) {
	_, err := readString(t, `{"lockVersion": 2, "sources": {}}`)
	if err == nil || !strings.Contains(err.Error(), "lockVersion 2") || !strings.Contains(err.Error(), "this Docyard reads 1") {
		t.Fatalf("got %v", err)
	}
	if !errors.Is(err, ErrNewerFormat) {
		t.Errorf("%v does not wrap ErrNewerFormat", err)
	}
}

func TestReadReportsTheFormatOfAFutureFileBeforeItsUnknownKeys(t *testing.T) {
	_, err := readString(t, `{"lockVersion": 2, "packages": [], "sources": {"a": {"nope": 1}}}`)
	if err == nil || !strings.Contains(err.Error(), "lockVersion 2") || strings.Contains(err.Error(), "unknown") {
		t.Fatalf("got %v", err)
	}
}

func TestReadRejectsAMissingFormatVersion(t *testing.T) {
	for name, content := range map[string]string{
		"missing": `{"sources": {}}`,
		"null":    `{"lockVersion": null, "sources": {}}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := readString(t, content)
			if err == nil || !strings.Contains(err.Error(), "lockVersion is missing; this Docyard reads 1") {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestReadRejectsFormatVersionZero(t *testing.T) {
	_, err := readString(t, `{"lockVersion": 0, "sources": {}}`)
	if err == nil || !strings.Contains(err.Error(), "lockVersion 0 is not supported") {
		t.Fatalf("got %v", err)
	}
	if errors.Is(err, ErrNewerFormat) {
		t.Errorf("%v wraps ErrNewerFormat, but no Docyard writes lockVersion 0", err)
	}
}

func TestReadRejectsUnknownKeys(t *testing.T) {
	for name, content := range map[string]string{
		"top level": `{"extra": 1, "lockVersion": 1, "sources": {}}`,
		"in entry":  `{"lockVersion": 1, "sources": {"a": {"src": "x", "extra": 1}}}`,
		"selected":  `{"lockVersion": 1, "sources": {"a": {"src": "x", "selected": [{"slug": "v", "extra": 1}]}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := readString(t, content)
			if err == nil || !strings.Contains(err.Error(), "extra") {
				t.Fatalf("got %v, want an error naming extra", err)
			}
		})
	}
}

func TestReadRejectsTrailingContentAndBadJSON(t *testing.T) {
	for name, content := range map[string]string{
		"trailing": `{"lockVersion": 1, "sources": {}} {}`,
		"broken":   `{"lockVersion": 1,`,
		"empty":    ``,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := readString(t, content); err == nil {
				t.Fatal("want an error")
			}
		})
	}
}

func TestReadGivesANonNilSourcesMap(t *testing.T) {
	f, err := readString(t, `{"lockVersion": 1}`)
	if err != nil {
		t.Fatal(err)
	}
	if f.Sources == nil {
		t.Fatal("Sources is nil")
	}
}

func TestProblems(t *testing.T) {
	a := Want{Src: "git+https://a"}
	tests := []struct {
		name string
		file map[string]Entry
		want map[string]Want
		out  []Problem
	}{
		{"missing", nil, map[string]Want{"family": a},
			[]Problem{{"family", "missing"}}},
		{"src changed", map[string]Entry{"family": {Src: "git+https://b"}}, map[string]Want{"family": a},
			[]Problem{{"family", "src changed from git+https://b to git+https://a"}}},
		{"no longer used", map[string]Entry{"family": {Src: "git+https://a"}, "design": {Src: "x"}}, map[string]Want{"family": a},
			[]Problem{{"design", "no longer used"}}},
		{"versions changed",
			map[string]Entry{"api:x": {Src: "s", Versions: []string{"v*"}}},
			map[string]Want{"api:x": {Src: "s", Versions: []string{"v1.*"}}},
			[]Problem{{"api:x", "versions changed"}}},
		{"versions removed",
			map[string]Entry{"api:x": {Src: "s", Versions: []string{"v*"}}},
			map[string]Want{"api:x": {Src: "s"}},
			[]Problem{{"api:x", "versions changed"}}},
		{"equal", map[string]Entry{"family": {Src: "git+https://a", Commit: commit}}, map[string]Want{"family": a}, nil},
		{"equal versions", map[string]Entry{"api:x": {Src: "s", Versions: []string{"v*"}}},
			map[string]Want{"api:x": {Src: "s", Versions: []string{"v*"}}}, nil},
		// A hand-edited url or commit of a Git source is out of date, so
		// no build fetches another repository or a branch's moving head.
		{"url changed",
			map[string]Entry{"family": {Src: "git+https://a", URL: "https://b", Commit: commit}},
			map[string]Want{"family": {Src: "git+https://a", URL: "https://a", Git: true}},
			[]Problem{{"family", `url changed from "https://b" to "https://a"`}}},
		{"url missing",
			map[string]Entry{"family": {Src: "git+https://a", Commit: commit}},
			map[string]Want{"family": {Src: "git+https://a", URL: "https://a", Git: true}},
			[]Problem{{"family", `url missing, want "https://a"`}}},
		{"commit that is a branch",
			map[string]Entry{"api:x": {Src: "git+https://a@v1", URL: "https://a", Commit: "main"}},
			map[string]Want{"api:x": {Src: "git+https://a@v1", URL: "https://a", Git: true}},
			[]Problem{{"api:x", `commit "main" is not 40 hex digits`}}},
		{"commit of a version that is short",
			map[string]Entry{"api:x": {Src: "git+https://a", Versions: []string{"v*"}, Selected: []Selected{{Commit: commit}, {Commit: commit[:12]}}}},
			map[string]Want{"api:x": {Src: "git+https://a", Versions: []string{"v*"}, Git: true}},
			[]Problem{{"api:x", `commit "` + commit[:12] + `" is not 40 hex digits`}}},
		{"equal git source",
			map[string]Entry{"family": {Src: "git+https://a", URL: "https://a", Commit: commit}},
			map[string]Want{"family": {Src: "git+https://a", URL: "https://a", Git: true}}, nil},
		{"key order",
			map[string]Entry{"z": {Src: "s"}, "b": {Src: "old"}},
			map[string]Want{"b": {Src: "new"}, "a": {Src: "s"}},
			[]Problem{{"a", "missing"}, {"b", "src changed from old to new"}, {"z", "no longer used"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &File{LockVersion: 1, Sources: tt.file}
			if got := f.Problems(tt.want); !reflect.DeepEqual(got, tt.out) {
				t.Fatalf("got %v, want %v", got, tt.out)
			}
		})
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		a, b string
		cmp  int
		ok   bool
	}{
		{"1.2.0", "1.10.0", -1, true},
		{"1.10.0", "1.2.0", 1, true},
		{"1.1.0", "1.1.0", 0, true},
		{"2.0.0", "1.99.99", 1, true},
		{"1.0.8", "1.0.9", -1, true},
		{"dev", "1.0.0", 0, false},
		{"1.0.0", "dev", 0, false},
		{"1.0", "1.0.0", 0, false},
		{"1.0.0-rc.1", "1.0.0", 0, false},
		{"1.0.0+build", "1.0.0", 0, false},
		{"v1.0.0", "1.0.0", 0, false},
		{"", "1.0.0", 0, false},
		{"99999999999999999999.0.0", "1.0.0", 0, false},
	}
	for _, tt := range tests {
		cmp, ok := Compare(tt.a, tt.b)
		if cmp != tt.cmp || ok != tt.ok {
			t.Errorf("Compare(%q, %q) = (%d, %v), want (%d, %v)", tt.a, tt.b, cmp, ok, tt.cmp, tt.ok)
		}
	}
}

func TestIsRelease(t *testing.T) {
	for v, want := range map[string]bool{
		"1.0.8": true, "10.20.30": true,
		"dev": false, "": false, "1.0": false, "1.0.8-rc.1": false, "1.0.8-snapshot": false, "v1.0.8": false,
		"99999999999999999999.0.0": false,
	} {
		if got := IsRelease(v); got != want {
			t.Errorf("IsRelease(%q) = %v, want %v", v, got, want)
		}
	}
}
