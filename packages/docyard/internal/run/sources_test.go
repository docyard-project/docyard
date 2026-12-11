package run

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

func TestLatestIsTheNewestReleaseThatIsNoPreRelease(t *testing.T) {
	root, git := gitRepo(t)
	write(t, root, "api/pets.yaml", petsSpec)
	git("add", "-A")
	git("commit", "-qm", "one")
	git("tag", "v1.0.0")
	git("tag", "v2.0.0-rc.1")

	api := config.API{Language: "openapi", Name: "pets", Src: "api/pets.yaml", Versions: []string{"v*.*.*-*", "v*.*.*", "main"}}
	_, list, err := plan(api, root, t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, v := range list.Versions {
		got = append(got, v.Slug+map[bool]string{true: "/pre", false: ""}[v.Prerelease])
	}
	if strings.Join(got, " ") != "v2.0.0-rc.1/pre v1.0.0 main" || list.Latest != "v1.0.0" {
		t.Errorf("got %s, latest %s; want the pre-release marked and v1.0.0 latest", strings.Join(got, " "), list.Latest)
	}

	// Without the release, the newest pre-release is latest, before a branch.
	file := func() *schema.File { return &schema.File{Docyard: schema.Version, Name: "pets", Language: "openapi"} }
	report := &Report{
		Results: []Result{{Name: "pets", Version: "v2.0.0-rc.1", File: file()}, {Name: "pets", Version: "main", File: file()}},
		Lists:   []VersionList{*list},
	}
	out := t.TempDir()
	if _, err := report.Write(out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(out, "pets.versions.json"))
	if err != nil {
		t.Fatal(err)
	}
	var written VersionList
	if err := json.Unmarshal(data, &written); err != nil {
		t.Fatal(err)
	}
	if written.Latest != "v2.0.0-rc.1" || !strings.Contains(string(data), `"prerelease": true`) {
		t.Errorf("written list:\n%s\nwant latest v2.0.0-rc.1 and the prerelease field", data)
	}
}

func TestOneNameAcrossVersionsWhenTheNewestFails(t *testing.T) {
	root, git := gitRepo(t)
	write(t, root, "crate/Cargo.toml", "[package]\nname = \"mycrate\"\nversion = \"1.0.0\"\n")
	write(t, root, "crate/src/lib.rs", "//! A crate.\n")
	git("add", "-A")
	git("commit", "-qm", "crate")
	git("tag", "v1.0.0")
	git("rm", "-rq", "crate")
	git("commit", "-qm", "no crate")
	git("tag", "v2.0.0")

	api := config.API{Language: "rust", Src: "crate", Versions: []string{"v*.*.*"}}
	jobs, list, err := plan(api, root, t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if jobs[0].err == nil {
		t.Fatal("v2.0.0 has no crate and must fail")
	}
	var got []string
	for _, j := range jobs {
		got = append(got, j.name+" "+j.entry)
	}
	if list.Name != "mycrate" || strings.Join(got, ", ") != "mycrate mycrate@v2.0.0, mycrate mycrate@v1.0.0" {
		t.Errorf("list %q, jobs %q; want every version named mycrate", list.Name, got)
	}
}

func TestAFailedPlanKeepsTheAPIsCacheEntries(t *testing.T) {
	root, git := gitRepo(t)
	write(t, root, "api/pets.yaml", petsSpec)
	write(t, root, "good.yaml", petsSpec)
	git("add", "-A")
	git("commit", "-qm", "one")
	git("tag", "v1.0.0")

	apis := []config.API{
		{Language: "openapi", Name: "pets", Src: "api/pets.yaml", Versions: []string{"v*.*.*"}},
		petsAPI("good"),
	}
	cacheDir := t.TempDir()
	opts := Options{SourceDir: t.TempDir(), CacheDir: cacheDir}
	if err := ExtractAPIs(apis, root, opts).Err(); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(cacheDir, "api", "pets@v1.0.0")
	if _, err := os.Stat(entry); err != nil {
		t.Fatalf("the first run left no cache entry: %v", err)
	}
	// The versions can no longer be listed, so the plan fails.
	if err := os.Rename(filepath.Join(root, ".git"), filepath.Join(root, "git-away")); err != nil {
		t.Fatal(err)
	}
	if ExtractAPIs(apis, root, opts).Err() == nil {
		t.Fatal("listing the versions outside a repository must fail")
	}
	if _, err := os.Stat(entry); err != nil {
		t.Errorf("the cache entry of an API whose plan failed was pruned: %v", err)
	}
}

func TestPythonPackageDirSkipsToolModulesAndPrefersSrc(t *testing.T) {
	for name, tc := range map[string]struct {
		files   []string
		dir     string
		pkg     string
		wantErr []string
	}{
		"tool modules at the top": {
			files: []string{"noxfile.py", "tasks.py", "manage.py", "setup.py", "conftest.py", "fabfile.py", "tests/__init__.py", "test/__init__.py", "docs/conf.py", "docs/__init__.py", "examples/__init__.py", "src/pkg/__init__.py"},
			dir:   "src", pkg: "pkg",
		},
		"src before a stray module": {
			files: []string{"helper.py", "src/pkg/__init__.py"},
			dir:   "src", pkg: "pkg",
		},
		"package at the top beside tool modules": {
			files: []string{"noxfile.py", "tests/__init__.py", "mylib/__init__.py"},
			dir:   ".", pkg: "mylib",
		},
		"namespace package": {
			files:   []string{"google/cloud/storage/__init__.py", "google_cloud_storage-2.0.dist-info/METADATA"},
			wantErr: []string{"google", "namespace", "#path", "entry"},
		},
		"namespace package in src": {
			files:   []string{"src/google/cloud/storage/__init__.py", "noxfile.py"},
			wantErr: []string{"src/google", "namespace", "#path", "entry"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			for _, f := range tc.files {
				write(t, root, f, "")
			}
			dir, pkg, err := pythonPackageDir(root, "other")
			if tc.wantErr != nil {
				if err == nil {
					t.Fatalf("got %s in %s, want an error", pkg, dir)
				}
				for _, part := range tc.wantErr {
					if !strings.Contains(err.Error(), part) {
						t.Errorf("error %q does not contain %q", err, part)
					}
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if dir != filepath.Join(root, tc.dir) || pkg != tc.pkg {
				t.Errorf("got %s in %s, want %s in %s", pkg, dir, tc.pkg, tc.dir)
			}
		})
	}
}

// fetchedRepo makes a repository with files, tagged v1.0.0, to fetch through
// git+file://.
func fetchedRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root, git := gitRepo(t)
	for name, body := range files {
		write(t, root, name, body)
	}
	git("add", "-A")
	git("commit", "-qm", "one")
	git("tag", "v1.0.0")
	return root
}

func TestEntryIsFoundInSrc(t *testing.T) {
	repo := fetchedRepo(t, map[string]string{"src/mylib/__init__.py": "", "noxfile.py": ""})
	api := config.API{Language: "python", Src: "git+file://" + repo + "@v1.0.0", Entry: "mylib"}
	jobs, _, err := plan(api, t.TempDir(), t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if got := jobs[0].api; got.Src != filepath.Join(jobs[0].root, "src") || got.Entry != "mylib" {
		t.Errorf("got src %s entry %s, want src/ of the tree and mylib", got.Src, got.Entry)
	}
}

func TestTypeScriptInAPastVersionsTreeLooksForATsconfigInsideIt(t *testing.T) {
	parent := t.TempDir()
	// Above the tree: the cache directory, the home directory.
	write(t, parent, "tsconfig.json", "not json")
	top := filepath.Join(parent, "tree")
	root := filepath.Join(top, "docs")
	write(t, root, "lib/index.ts", "export const x = 1;\n")
	api := config.API{Language: "typescript", Src: "lib/index.ts"}

	jobs, _, err := plan(api, root, t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := limitTsconfigSearch(jobs, top); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(top, "tsconfig.docyard.json"); jobs[0].api.Tsconfig != want {
		t.Fatalf("tsconfig %q, want the generated %q", jobs[0].api.Tsconfig, want)
	}

	// A configuration in the tree, above the project, is the project's own.
	write(t, top, "tsconfig.json", "{}")
	jobs, _, err = plan(api, root, t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := limitTsconfigSearch(jobs, top); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(top, "tsconfig.json"); jobs[0].api.Tsconfig != want {
		t.Errorf("tsconfig %q, want the tree's %q", jobs[0].api.Tsconfig, want)
	}
}

func TestFetchedTypeScriptHasItsOwnTsconfig(t *testing.T) {
	parent := t.TempDir()
	// A stray configuration above the cache must not be read.
	write(t, parent, "tsconfig.json", "not json")
	repo := fetchedRepo(t, map[string]string{"package.json": `{"name": "lib", "types": "index.d.ts"}`, "index.d.ts": "export declare const x: number;\n"})
	api := config.API{Language: "typescript", Src: "git+file://" + repo + "@v1.0.0"}
	jobs, _, err := plan(api, t.TempDir(), filepath.Join(parent, "sources"), "")
	if err != nil {
		t.Fatal(err)
	}
	j := jobs[0]
	if j.api.Tsconfig != filepath.Join(j.root, "tsconfig.docyard.json") {
		t.Fatalf("tsconfig %q, want the generated one in the fetched tree", j.api.Tsconfig)
	}
	first, err := os.ReadFile(j.api.Tsconfig)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"strict": true`, `"skipLibCheck": true`, `"noEmit": true`} {
		if !strings.Contains(string(first), want) {
			t.Errorf("tsconfig.docyard.json lacks %s:\n%s", want, first)
		}
	}
	if _, err := cacheKey(j.api, j.root, j.rev); err != nil {
		t.Errorf("the cache key reads outside the fetched tree: %v", err)
	}
	again, _, err := plan(api, t.TempDir(), filepath.Join(parent, "sources"), "")
	if err != nil {
		t.Fatal(err)
	}
	if second, _ := os.ReadFile(again[0].api.Tsconfig); string(second) != string(first) {
		t.Errorf("the generated tsconfig changed between runs:\n%s\n%s", first, second)
	}

	own := fetchedRepo(t, map[string]string{"package.json": `{"name": "lib", "types": "dist/index.d.ts"}`, "dist/index.d.ts": "export {};\n", "tsconfig.json": "{}"})
	api.Src = "git+file://" + own + "@v1.0.0"
	jobs, _, err = plan(api, t.TempDir(), filepath.Join(parent, "sources"), "")
	if err != nil {
		t.Fatal(err)
	}
	if jobs[0].api.Tsconfig != filepath.Join(jobs[0].root, "tsconfig.json") {
		t.Errorf("tsconfig %q, want the package's own", jobs[0].api.Tsconfig)
	}
}

// countingGit makes git a wrapper that logs each invocation's arguments to
// the returned file before it runs the real git.
func countingGit(t *testing.T) string {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not in PATH")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	script := filepath.Join(dir, "git")
	body := "#!/bin/sh\necho \"$*\" >> " + log + "\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", os.Getenv("PATH"))
	if err := tools.Use("git", script); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tools.Reset)
	return log
}

func TestVersionedGitAPIListsTheRemoteOnce(t *testing.T) {
	root, git := gitRepo(t)
	write(t, root, "api/pets.yaml", petsSpec)
	git("add", "-A")
	git("commit", "-qm", "one")
	git("tag", "v1.0.0")
	git("commit", "--allow-empty", "-qm", "two")
	git("tag", "-a", "-m", "release", "v1.1.0")
	log := countingGit(t)

	api := config.API{Language: "openapi", Name: "pets", Src: "git+file://" + root + "#api/pets.yaml", Versions: []string{"v*.*.*", "main"}}
	jobs, _, err := plan(api, t.TempDir(), t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range jobs {
		if j.err != nil {
			t.Fatal(j.err)
		}
	}
	data, _ := os.ReadFile(log)
	if n := strings.Count(string(data), "ls-remote"); n != 1 {
		t.Errorf("git ls-remote ran %d times, want once for the listing:\n%s", n, data)
	}
}
