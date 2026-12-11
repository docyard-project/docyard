package run

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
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
