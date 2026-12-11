package run

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

func cached(t *testing.T, root string, apis ...config.API) *Report {
	t.Helper()
	return ExtractAPIs(apis, root, Options{CacheDir: CacheDir(root)})
}

func TestUnchangedAPIComesFromTheCacheByteForByte(t *testing.T) {
	root := t.TempDir()
	write(t, root, "pets.yaml", petsSpec)
	api := petsAPI("pets")

	first := cached(t, root, api)
	if err := first.Err(); err != nil || first.Results[0].Cached {
		t.Fatalf("first run: err %v, cached %v", err, first.Results[0].Cached)
	}
	second := cached(t, root, api)
	if !second.Results[0].Cached {
		t.Fatal("second run with nothing changed was not served from the cache")
	}
	a, _ := schema.Marshal(*first.Results[0].File)
	b, _ := schema.Marshal(*second.Results[0].File)
	if !bytes.Equal(a, b) {
		t.Error("the cached file differs from the extracted one")
	}
	if !bytes.Equal(first.Results[0].File.SpecContent, second.Results[0].File.SpecContent) {
		t.Error("the cached spec copy differs from the extracted one")
	}
}

func TestCacheMissesWhenAnythingChanges(t *testing.T) {
	root := t.TempDir()
	write(t, root, "pets.yaml", petsSpec)
	api := petsAPI("pets")
	cached(t, root, api)

	t.Run("source file", func(t *testing.T) {
		write(t, root, "pets.yaml", petsSpec+"# changed\n")
		if cached(t, root, api).Results[0].Cached {
			t.Error("a changed spec was served from the cache")
		}
		if !cached(t, root, api).Results[0].Cached {
			t.Error("the run after a miss should be cached again")
		}
	})
	t.Run("api option", func(t *testing.T) {
		changed := api
		changed.SourceURL = "https://example.com/{path}"
		if cached(t, root, changed).Results[0].Cached {
			t.Error("a changed [[api]] option was served from the cache")
		}
	})
	t.Run("neighboring spec file", func(t *testing.T) {
		cached(t, root, api)
		write(t, root, "shared.yaml", "a: 1\n")
		if cached(t, root, api).Results[0].Cached {
			t.Error("a new neighbor of the spec, which it may reference, was ignored")
		}
	})
}

func TestNoCacheDirNeverCaches(t *testing.T) {
	root := t.TempDir()
	write(t, root, "pets.yaml", petsSpec)
	api := petsAPI("pets")
	for i := 0; i < 2; i++ {
		report := ExtractAPIs([]config.API{api}, root, Options{})
		if report.Results[0].Cached {
			t.Fatal("extraction without a cache directory used a cache")
		}
	}
	if _, err := os.Stat(CacheDir(root)); err == nil {
		t.Error("extraction without a cache directory wrote one")
	}
}

func TestDamagedCacheEntryIsAMiss(t *testing.T) {
	root := t.TempDir()
	write(t, root, "pets.yaml", petsSpec)
	api := petsAPI("pets")
	cached(t, root, api)
	entry := filepath.Join(CacheDir(root), "api", "pets")

	for name, damage := range map[string]func(){
		"truncated docs file": func() {
			p := filepath.Join(entry, "pets.docs.json")
			b, _ := os.ReadFile(p)
			os.WriteFile(p, b[:len(b)/2], 0o644)
		},
		"edited docs file": func() {
			p := filepath.Join(entry, "pets.docs.json")
			b, _ := os.ReadFile(p)
			if !bytes.Contains(b, []byte(`"version": "1.0.0"`)) {
				t.Fatalf("the test needs the spec version in the file:\n%s", b)
			}
			// A file that still parses and checks, but is not what was saved,
			// must not be trusted: the key file vouches for the saved bytes.
			os.WriteFile(p, bytes.Replace(b, []byte(`"version": "1.0.0"`), []byte(`"version": "1.0.1"`), 1), 0o644)
		},
		"edited spec copy": func() {
			os.WriteFile(filepath.Join(entry, "pets.openapi.yaml"), []byte("changed"), 0o644)
		},
		"missing spec copy": func() {
			os.Remove(filepath.Join(entry, "pets.openapi.yaml"))
		},
		"wrong key": func() {
			os.WriteFile(filepath.Join(entry, "key"), []byte("0000\n"), 0o644)
		},
	} {
		t.Run(name, func(t *testing.T) {
			cached(t, root, api) // restore a good entry
			damage()
			res := cached(t, root, api).Results[0]
			if res.Failed() {
				t.Fatal(res.Err)
			}
			if res.Cached {
				t.Error("a damaged entry was served from the cache")
			}
		})
	}
}

func TestEntriesOfRemovedAPIsArePruned(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a.yaml", petsSpec)
	write(t, root, "b.yaml", petsSpec)
	cached(t, root, petsAPI("a"), petsAPI("b"))
	cached(t, root, petsAPI("a"))
	if _, err := os.Stat(filepath.Join(CacheDir(root), "api", "b")); err == nil {
		t.Error("the entry of an API no longer configured was kept")
	}
}

func TestCacheKeyFollowsPythonSources(t *testing.T) {
	root := t.TempDir()
	write(t, root, "src/lib/__init__.py", "x = 1\n")
	api := config.API{Language: "python", Name: "lib", Src: "src/lib"}
	key := func() string {
		t.Helper()
		k, err := cacheKey(api, root, "")
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	base := key()
	if key() != base {
		t.Fatal("the key is not stable")
	}
	write(t, root, "src/lib/__pycache__/x.pyc", "noise")
	if key() != base {
		t.Error("bytecode caches must not change the key")
	}
	write(t, root, "src/lib/__init__.py", "x = 2\n")
	changed := key()
	if changed == base {
		t.Error("an edited source file did not change the key")
	}
	write(t, root, "src/lib/extra.py", "")
	if key() == changed {
		t.Error("a new source file did not change the key")
	}
	write(t, root, "pyproject.toml", "[project]\nname='lib'\nversion='1'\n")
	withProject := key()
	write(t, root, "pyproject.toml", "[project]\nname='lib'\nversion='2'\n")
	if key() == withProject {
		t.Error("an edited pyproject.toml did not change the key")
	}
	api.DocstringStyle = "google"
	if key() == withProject {
		t.Error("a changed docstring style did not change the key")
	}
}

func TestCacheKeyFollowsRustPathDependencies(t *testing.T) {
	root := t.TempDir()
	write(t, root, "crates/app/Cargo.toml", "[package]\nname='app'\nversion='0.1.0'\n[dependencies]\nshared = { path = \"../shared\" }\n")
	write(t, root, "crates/app/src/lib.rs", "")
	write(t, root, "crates/shared/src/lib.rs", "pub fn f() {}\n")
	write(t, root, "crates/app/target/debug/noise", "1")
	api := config.API{Language: "rust", Name: "app", Src: "crates/app"}
	k1, err := cacheKey(api, root, "")
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, "crates/app/target/debug/noise", "2")
	if k, _ := cacheKey(api, root, ""); k != k1 {
		t.Error("build products under target must not change the key")
	}
	write(t, root, "crates/shared/src/lib.rs", "pub fn g() {}\n")
	if k, _ := cacheKey(api, root, ""); k == k1 {
		t.Error("a change in a path dependency outside the crate did not change the key")
	}
}

func TestCacheKeyRefusesTypeScriptWithUntrackedImports(t *testing.T) {
	root := t.TempDir()
	write(t, root, "lib/index.ts", "export * from '../shared/util';\n")
	write(t, root, "shared/util.ts", "export const x = 1;\n")
	api := config.API{Language: "typescript", Name: "lib", Src: "lib/index.ts"}
	_, err := cacheKey(api, root, "")
	if err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("expected the key to be refused for an import that leaves the tracked tree, got %v", err)
	}

	write(t, root, "lib/index.ts", "export * from './util';\n")
	write(t, root, "lib/util.ts", "export const y = 1;\n")
	k1, err := cacheKey(api, root, "")
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, "lib/util.ts", "export const y = 2;\n")
	if k2, _ := cacheKey(api, root, ""); k2 == k1 {
		t.Error("an imported file changed without changing the key")
	}
}

func tsKey(t *testing.T, root string, api config.API) (string, error) {
	t.Helper()
	return cacheKey(api, root, "")
}

func TestCacheKeyFollowsTheTsconfigChain(t *testing.T) {
	root := t.TempDir()
	write(t, root, "lib/index.ts", "export const x = 1;\n")
	write(t, root, "lib/tsconfig.json", `{
  // comments and trailing commas are allowed in a tsconfig
  "extends": "../base.json",
  "compilerOptions": { "strict": true, },
}`)
	write(t, root, "base.json", `{"compilerOptions":{"target":"es2020"}}`)
	api := config.API{Language: "typescript", Name: "lib", Src: "lib/index.ts"}

	k1, err := tsKey(t, root, api)
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, "base.json", `{"compilerOptions":{"target":"es2022"}}`)
	if k2, _ := tsKey(t, root, api); k2 == k1 {
		t.Error("a change in an extended configuration did not change the key")
	}
}

func TestCacheKeyRefusesWhatItCannotFollow(t *testing.T) {
	cases := map[string]string{
		"paths":      `{"compilerOptions":{"paths":{"@/*":["./src/*"]}}}`,
		"baseUrl":    `{"compilerOptions":{"baseUrl":"."}}`,
		"references": `{"references":[{"path":"../other"}]}`,
		"include":    `{"include":["../shared/**/*.ts"]}`,
		"extends":    `{"extends":"./missing.json"}`,
	}
	for name, config_ := range cases {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			write(t, root, "lib/index.ts", "export const x = 1;\n")
			write(t, root, "lib/tsconfig.json", config_)
			api := config.API{Language: "typescript", Name: "lib", Src: "lib/index.ts"}
			if _, err := tsKey(t, root, api); err == nil {
				t.Errorf("a tsconfig with %s was given a key", name)
			}
		})
	}
}

func TestCacheKeyIgnoresTheFilesTheExtractionWrites(t *testing.T) {
	root := t.TempDir()
	write(t, root, "package.json", `{"name":"site"}`)
	write(t, root, "tsconfig.json", `{}`)
	write(t, root, "lib/index.ts", "export const x = 1;\n")
	write(t, root, "public/docyard/lib.docs.json", "{}")
	write(t, root, "content/page.md", "text")
	api := config.API{Language: "typescript", Name: "lib", Src: "lib/index.ts"}
	k1, err := tsKey(t, root, api)
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, "public/docyard/lib.docs.json", `{"changed":true}`)
	write(t, root, "content/page.md", "other text")
	if k2, _ := tsKey(t, root, api); k2 != k1 {
		t.Error("output files and Markdown pages must not change a TypeScript key")
	}
}

func TestCacheKeyRefusesLinkedWorkspacePackages(t *testing.T) {
	root := t.TempDir()
	write(t, root, "packages/shared/index.ts", "export const s = 1;\n")
	write(t, root, "app/index.ts", "import { s } from 'shared';\nexport const x = s;\n")
	if err := os.MkdirAll(filepath.Join(root, "app", "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "packages", "shared"), filepath.Join(root, "app", "node_modules", "shared")); err != nil {
		t.Skipf("symbolic links are not available: %v", err)
	}
	api := config.API{Language: "typescript", Name: "app", Src: "app/index.ts"}
	_, err := tsKey(t, root, api)
	if err == nil || !strings.Contains(err.Error(), "linked package") {
		t.Fatalf("got %v, want a refusal for the workspace link", err)
	}
}

func TestCacheKeyRefusesRustFilesItCannotHash(t *testing.T) {
	cases := map[string]struct{ file, body string }{
		"build script":     {"crates/app/build.rs", "fn main() {}\n"},
		"outside include":  {"crates/app/src/lib.rs", "pub const S: &str = include_str!(\"../../../README.md\");\n"},
		"computed include": {"crates/app/src/lib.rs", "pub const S: &str = include_str!(concat!(env!(\"CARGO_MANIFEST_DIR\"), \"/x\"));\n"},
		"outside path":     {"crates/app/src/lib.rs", "#[path = \"../../../elsewhere.rs\"]\nmod m;\n"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			write(t, root, "crates/app/Cargo.toml", "[package]\nname='app'\nversion='0.1.0'\n")
			write(t, root, "crates/app/src/lib.rs", "")
			write(t, root, tc.file, tc.body)
			api := config.API{Language: "rust", Name: "app", Src: "crates/app"}
			if _, err := cacheKey(api, root, ""); err == nil {
				t.Errorf("a crate with a %s was given a key", name)
			}
		})
	}

	// An include inside the crate is hashed with it and stays cacheable.
	root := t.TempDir()
	write(t, root, "crates/app/Cargo.toml", "[package]\nname='app'\nversion='0.1.0'\n")
	write(t, root, "crates/app/README.md", "docs")
	write(t, root, "crates/app/src/lib.rs", "#![doc = include_str!(\"../README.md\")]\n")
	api := config.API{Language: "rust", Name: "app", Src: "crates/app"}
	k1, err := cacheKey(api, root, "")
	if err != nil {
		t.Fatalf("an include inside the crate was refused: %v", err)
	}
	write(t, root, "crates/app/README.md", "changed docs")
	if k2, _ := cacheKey(api, root, ""); k2 == k1 {
		t.Error("a change in an included file did not change the key")
	}
}
