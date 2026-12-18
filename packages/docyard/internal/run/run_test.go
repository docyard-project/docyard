package run

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
	"github.com/docyard-project/docyard/packages/docyard/internal/source/sourcetest"
)

func TestExtractAllReportsConfigLoadError(t *testing.T) {
	_, err := ExtractAll(filepath.Join(t.TempDir(), "does-not-exist.json"))
	if err == nil {
		t.Fatal("ExtractAll: expected an error for a missing config")
	}
	if !strings.Contains(err.Error(), "load config") {
		t.Errorf("ExtractAll error: got %q, want it to mention %q", err, "load config")
	}
}

// ExtractAPI validates required fields and the language before shelling out to
// any extractor, so these cases exercise the dispatch logic without needing a
// griffe/cargo toolchain on PATH.
func TestExtractAPIValidation(t *testing.T) {
	cases := []struct {
		name    string
		api     config.API
		wantErr string
	}{
		{
			name:    "python requires src",
			api:     config.API{Language: "python", Name: "p"},
			wantErr: "src path is required",
		},
		{
			name:    "typescript requires src",
			api:     config.API{Language: "typescript", Name: "t"},
			wantErr: "src path is required",
		},
		{
			name:    "rust requires src",
			api:     config.API{Language: "rust", Name: "r"},
			wantErr: "src path is required",
		},
		{
			name:    "openapi requires src",
			api:     config.API{Language: "openapi", Name: "api"},
			wantErr: "src path is required",
		},
		{
			name:    "unknown language is rejected",
			api:     config.API{Language: "cobol", Src: "x"},
			wantErr: "unsupported language",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ExtractAPI(tc.api, t.TempDir())
			if err == nil {
				t.Fatalf("ExtractAPI(%+v): expected an error", tc.api)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("ExtractAPI error: got %q, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

// An OpenAPI spec with no configured name takes the name the extractor itself
// derives, and its items point at the spec relative to the project root.
func TestOpenAPIDefaultNameAndSourceLocations(t *testing.T) {
	root := t.TempDir()
	write(t, root, "api/pets.openapi.yaml", petsSpec)
	api := config.API{Language: config.LangOpenAPI, Src: "api/pets.openapi.yaml"}

	f, err := ExtractAPI(api, root)
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "pets" {
		t.Errorf("name: got %q, want %q", f.Name, "pets")
	}
	var located bool
	for _, it := range f.Items {
		if it.Source != nil && it.Source.File == "api/pets.openapi.yaml" && it.Source.Line > 0 {
			located = true
		}
	}
	if !located {
		t.Error("no item carries the spec's path relative to the project root and a line")
	}
}

// ExtractAll, which the language bindings call, extracts a remote API at
// the pin of docyard.lock beside the configuration, fails on a lock it
// cannot read, and without a lock extracts the source as written.
func TestExtractAllReadsTheLock(t *testing.T) {
	// The fetched trees go to the user cache directory.
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	r := pinnedRepo(t)
	r.Tag(t, "v1")
	root := t.TempDir()
	cfg := write(t, root, "docyard.toml", `
[site]
title = "t"
content = "content"

[[api]]
language = "openapi"
name = "pets"
src = "`+r.Src()+`@v1#pets.yaml"
`)
	pin, err := ResolveAPI(config.API{Language: "openapi", Name: "pets", Src: r.Src() + "@v1#pets.yaml"}, root, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := lock.New()
	f.Sources["api:pets"] = pin
	if err := lock.Write(filepath.Join(root, lock.FileName), f); err != nil {
		t.Fatal(err)
	}
	r.Commit(t, map[string]string{"pets.yaml": strings.Replace(petsSpec, "List pets", "List cats", 1)})
	r.Tag(t, "v1")

	summary := func() string {
		t.Helper()
		files, err := ExtractAll(cfg)
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(files)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range []string{"List pets", "List cats"} {
			if strings.Contains(string(b), s) {
				return s
			}
		}
		t.Fatalf("the file holds neither summary:\n%s", b)
		return ""
	}
	if got := summary(); got != "List pets" {
		t.Errorf("with the lock: extracted %q, want the pinned commit's List pets", got)
	}
	for _, tc := range []struct{ content, want string }{
		{"not json", "delete it and run docyard lock"},
		{`{"lockVersion": 2, "sources": {}}`, "upgrade Docyard"},
	} {
		write(t, root, lock.FileName, tc.content)
		_, err := ExtractAll(cfg)
		if err == nil || !strings.Contains(err.Error(), "docyard.lock cannot be read") || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("with the lock %s: got %v, want an error naming docyard.lock and %q", tc.content, err, tc.want)
		}
	}
	if err := os.Remove(filepath.Join(root, lock.FileName)); err != nil {
		t.Fatal(err)
	}
	if got := summary(); got != "List cats" {
		t.Errorf("without a lock: extracted %q, want the tag's List cats", got)
	}
}

// The bindings refuse two remote tables that share a lock entry,
// as the command line does, before extracting anything.
func TestExtractAllRefusesTablesSharingALockEntry(t *testing.T) {
	reg := sourcetest.New(t)
	reg.Point(t, &source.CratesIndexURL)
	root := t.TempDir()
	cfg := write(t, root, "docyard.toml", `
[[api]]
language = "rust"
src = "crates:serde@1.0.0"

[[api]]
language = "rust"
src = "crates:serde@1.1.0"
`)
	files, err := ExtractAll(cfg)
	if want := "api[1]: shares the lock entry api:serde with api[0]; set name on one of them"; err == nil || err.Error() != want {
		t.Fatalf("got error %v, want %q", err, want)
	}
	if len(files) != 0 {
		t.Errorf("got %d files, want none", len(files))
	}
	if got := reg.Requests(); len(got) != 0 {
		t.Errorf("the registry was asked for %q", got)
	}
}
