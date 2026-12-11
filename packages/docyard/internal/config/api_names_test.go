package config

import (
	"fmt"
	"strings"
	"testing"
)

func apiConfig(apis ...API) *Config {
	return &Config{APIs: apis}
}

func namesProblems(t *testing.T, apis ...API) string {
	t.Helper()
	var problems []string
	apiConfig(apis...).validateAPINames(func(format string, args ...any) {
		problems = append(problems, strings.TrimSpace(fmt.Sprintf(format, args...)))
	})
	return strings.Join(problems, "\n")
}

func TestEffectiveName(t *testing.T) {
	cases := []struct {
		api  API
		want string
	}{
		{API{Language: "python", Name: "x", Src: "a/b"}, "x"},
		{API{Language: "python", Src: "src/mylib/"}, "mylib"},
		{API{Language: "python", Src: "src", Entry: "mylib"}, "mylib"},
		{API{Language: "typescript", Src: "src/index.ts"}, "index"},
		{API{Language: "typescript", Src: "packages/ui"}, "ui"},
		{API{Language: "rust", Src: "crates/core/"}, "core"},
		{API{Language: "openapi", Src: "api/widgets.openapi.yaml"}, "widgets"},
		{API{Language: "openapi", Src: "api/pets.swagger.json"}, "pets"},
		{API{Language: "openapi", Src: "api/openapi.yaml"}, "openapi"},
		{API{Language: "python", Src: "pypi:Torch-Match@1.0"}, "torch_match"},
		{API{Language: "python", Src: "pypi:torch-match@1.0", Entry: "tm"}, "tm"},
		{API{Language: "python", Src: "pypi:dist@1.0#src/pkg"}, "pkg"},
		{API{Language: "typescript", Src: "npm:@acme/widgets@2.1.0"}, "widgets"},
		{API{Language: "rust", Src: "crates:serde@1.0.200"}, "serde"},
		{API{Language: "rust", Src: "git+https://github.com/org/repo.git@v1"}, "repo"},
		{API{Language: "rust", Src: "git+https://github.com/org/repo@v1#crates/core"}, "core"},
		{API{Language: "openapi", Src: "https://example.com/v1/pets.openapi.yaml"}, "pets"},
		{API{Language: "openapi", Src: "https://api.example.com/openapi?format=yaml"}, "openapi"},
	}
	for _, tc := range cases {
		if got := tc.api.EffectiveName(); got != tc.want {
			t.Errorf("EffectiveName(%+v) = %q, want %q", tc.api, got, tc.want)
		}
	}
}

func TestDuplicateAPINamesAreRejected(t *testing.T) {
	got := namesProblems(t,
		API{Language: "python", Name: "core", Src: "a"},
		API{Language: "rust", Name: "core", Src: "b"},
	)
	if !strings.Contains(got, `api[1].name: "core" is already the name of api[0]`) {
		t.Errorf("duplicate explicit names: got %q", got)
	}
}

func TestDerivedNameCollisionIsRejected(t *testing.T) {
	got := namesProblems(t,
		API{Language: "python", Src: "one/lib"},
		API{Language: "typescript", Src: "two/lib.ts"},
	)
	if !strings.Contains(got, `api[1].name: "lib" is already the name of api[0]`) {
		t.Errorf("derived names: got %q", got)
	}
}

func TestNamesCollideAfterCaseFolding(t *testing.T) {
	got := namesProblems(t,
		API{Language: "python", Name: "Widgets", Src: "a"},
		API{Language: "openapi", Name: "widgets", Src: "b.yaml"},
	)
	if !strings.Contains(got, "same file and URL once case is ignored") {
		t.Errorf("case collision: got %q", got)
	}
}

func TestUnusableAPINamesAreRejected(t *testing.T) {
	for _, name := range []string{"a/b", `a\b`, ".", ".."} {
		got := namesProblems(t, API{Language: "python", Name: name, Src: "a"})
		if !strings.Contains(got, "not a usable API name") {
			t.Errorf("name %q: got %q", name, got)
		}
	}
	// A source that yields no name must say so instead of writing ".docs.json".
	got := namesProblems(t, API{Language: "python", Src: "."})
	if !strings.Contains(got, "derived from the source path") {
		t.Errorf("derived dot name: got %q", got)
	}
}

func TestDistinctAPINamesPass(t *testing.T) {
	if got := namesProblems(t,
		API{Language: "python", Name: "a", Src: "x"},
		API{Language: "python", Name: "b", Src: "x"},
	); got != "" {
		t.Errorf("distinct names: got %q", got)
	}
}
