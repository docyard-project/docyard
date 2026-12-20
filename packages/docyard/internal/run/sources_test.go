package run

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/gittest"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
	"github.com/docyard-project/docyard/packages/docyard/internal/source/sourcetest"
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
	_, list, err := plan(api, root, t.TempDir(), "", nil)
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
	jobs, list, err := plan(api, root, t.TempDir(), "", nil)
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
	jobs, _, err := plan(api, t.TempDir(), t.TempDir(), "", nil)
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

	jobs, _, err := plan(api, root, t.TempDir(), "", nil)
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
	jobs, _, err = plan(api, root, t.TempDir(), "", nil)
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
	jobs, _, err := plan(api, t.TempDir(), filepath.Join(parent, "sources"), "", nil)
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
	again, _, err := plan(api, t.TempDir(), filepath.Join(parent, "sources"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if second, _ := os.ReadFile(again[0].api.Tsconfig); string(second) != string(first) {
		t.Errorf("the generated tsconfig changed between runs:\n%s\n%s", first, second)
	}

	own := fetchedRepo(t, map[string]string{"package.json": `{"name": "lib", "types": "dist/index.d.ts"}`, "dist/index.d.ts": "export {};\n", "tsconfig.json": "{}"})
	api.Src = "git+file://" + own + "@v1.0.0"
	jobs, _, err = plan(api, t.TempDir(), filepath.Join(parent, "sources"), "", nil)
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
	jobs, _, err := plan(api, t.TempDir(), t.TempDir(), "", nil)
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

// pinnedRepo makes a repository holding the pets spec, for git sources read
// through #pets.yaml.
func pinnedRepo(t *testing.T) *gittest.Repo {
	t.Helper()
	return gittest.New(t, map[string]string{"pets.yaml": petsSpec})
}

func TestResolveAPIGit(t *testing.T) {
	r := pinnedRepo(t)
	r.Tag(t, "v1")
	tagged := r.Head()
	r.Commit(t, map[string]string{"later.txt": ""})
	api := config.API{Language: "openapi", Name: "pets", Src: r.Src() + "@v1#pets.yaml"}
	got, err := ResolveAPI(api, t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sources := t.TempDir()
	got, err = ResolveAPI(api, t.TempDir(), sources)
	if err != nil {
		t.Fatal(err)
	}
	want := lock.Entry{Src: api.Src, URL: r.URL(), Ref: "refs/tags/v1", Commit: tagged}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	// The pinned tree is fetched, so the build finds it in the cache.
	spec, _ := source.Parse(api.Src)
	if _, ok := source.CachedGit(spec, tagged, sources); !ok {
		t.Error("the pinned tree is not in the source cache")
	}
}

func TestResolveAPIRegistry(t *testing.T) {
	reg := sourcetest.New(t)
	reg.Point(t, &source.PyPIURL)
	sum := reg.PyPIWheel(t, "demo", "1.0", map[string]string{"demo/__init__.py": ""})
	api := config.API{Language: "python", Src: "pypi:demo@1.0"}
	got, err := ResolveAPI(api, t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	want := lock.Entry{Src: "pypi:demo@1.0", Version: "1.0", Checksum: sum}
	if !reflect.DeepEqual(got, want) || !strings.HasPrefix(got.Checksum, "sha256:") {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestResolveAPIVersioned(t *testing.T) {
	r := pinnedRepo(t)
	r.Tag(t, "v1.0.0")
	r.Commit(t, nil)
	r.Tag(t, "v1.0.1")
	v101 := r.Head()
	r.Commit(t, nil)
	r.Tag(t, "v1.1.0")
	v110 := r.Head()
	api := config.API{Language: "openapi", Name: "pets", Src: r.Src() + "#pets.yaml", Versions: []string{"v*.*.+"}}
	got, err := ResolveAPI(api, t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	want := lock.Entry{Src: api.Src, Versions: []string{"v*.*.+"}, Selected: []lock.Selected{
		{Slug: "v1.1", Name: "v1.1.0", Commit: v110},
		{Slug: "v1.0", Name: "v1.0.1", Commit: v101},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestResolveAPIHTTPS(t *testing.T) {
	api := config.API{Language: "openapi", Name: "pets", Src: "https://example.invalid/pets.yaml"}
	sources := t.TempDir()
	got, err := ResolveAPI(api, t.TempDir(), sources)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, lock.Entry{Src: api.Src}) {
		t.Errorf("got %+v, want the address alone", got)
	}
	if entries, _ := os.ReadDir(sources); len(entries) != 0 {
		t.Errorf("the source cache holds %v; want nothing downloaded", entries)
	}
}

// A local src has no lock entry.
func TestResolveAPIRefusesALocalSource(t *testing.T) {
	_, err := ResolveAPI(petsAPI("pets"), t.TempDir(), t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "pets.yaml") {
		t.Errorf("got %v, want an error naming the local src", err)
	}
}

func TestPinnedGitIgnoresAMovedTag(t *testing.T) {
	r := pinnedRepo(t)
	r.Tag(t, "v1")
	api := config.API{Language: "openapi", Name: "pets", Src: r.Src() + "@v1#pets.yaml"}
	pin, err := ResolveAPI(api, t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	moved := r.Commit(t, map[string]string{"pets.yaml": strings.Replace(petsSpec, "List pets", "List cats", 1)})
	r.Tag(t, "v1")

	jobs, _, err := plan(api, t.TempDir(), t.TempDir(), "", &pin)
	if err != nil {
		t.Fatal(err)
	}
	if jobs[0].rev != pin.Commit {
		t.Errorf("pinned: read %s, want the pinned %s", jobs[0].rev, pin.Commit)
	}
	if body, _ := os.ReadFile(jobs[0].api.Src); !strings.Contains(string(body), "List pets") {
		t.Errorf("pinned: the tree read holds\n%s", body)
	}
	// Without the pin the tag is looked up again.
	jobs, _, err = plan(api, t.TempDir(), t.TempDir(), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if jobs[0].rev != moved {
		t.Errorf("unpinned: read %s, want the moved tag's %s", jobs[0].rev, moved)
	}
}

func TestPinnedVersionsDoNotList(t *testing.T) {
	t.Run("registry", func(t *testing.T) {
		reg := sourcetest.New(t)
		reg.Point(t, &source.PyPIURL)
		pkg := map[string]string{"demo/__init__.py": ""}
		sum10 := reg.PyPIWheel(t, "demo", "1.0", pkg)
		sum11 := reg.PyPIWheel(t, "demo", "1.1", pkg)
		api := config.API{Language: "python", Src: "pypi:demo", Versions: []string{"*.*"}}
		pin, err := ResolveAPI(api, t.TempDir(), t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		want := []lock.Selected{
			{Slug: "v1.1", Name: "1.1", Version: "1.1", Checksum: sum11},
			{Slug: "v1.0", Name: "1.0", Version: "1.0", Checksum: sum10},
		}
		if !reflect.DeepEqual(pin.Selected, want) {
			t.Fatalf("selected %+v, want %+v", pin.Selected, want)
		}

		reg.Fail(sourcetest.PyPIListing("demo"))
		before := len(reg.Requests())
		jobs, list := pinnedPlan(t, api, &pin)
		wantVersions(t, jobs, list, "v1.1 1.1, v1.0 1.0")
		if got := reg.Requests()[before:]; slices.Contains(got, sourcetest.PyPIListing("demo")) {
			t.Errorf("requested %q; a pinned API lists no versions", got)
		}
	})
	t.Run("git", func(t *testing.T) {
		r := pinnedRepo(t)
		r.Tag(t, "v1.0.0")
		r.Commit(t, nil)
		r.Tag(t, "v1.1.0")
		api := config.API{Language: "openapi", Name: "pets", Src: r.Src() + "#pets.yaml", Versions: []string{"v*.*.*"}}
		pin, err := ResolveAPI(api, t.TempDir(), t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		log := gittest.Recorder(t)
		jobs, list := pinnedPlan(t, api, &pin)
		wantVersions(t, jobs, list, "v1.1.0 v1.1.0, v1.0.0 v1.0.0")
		for _, call := range gittest.Calls(t, log) {
			if strings.Contains(call, "ls-remote") {
				t.Errorf("git ran %q; a pinned API lists no versions", call)
			}
		}
	})
}

// pinnedPlan plans api at pin with a new source cache, and fails on any
// version that could not be made local.
func pinnedPlan(t *testing.T, api config.API, pin *lock.Entry) ([]job, *VersionList) {
	t.Helper()
	jobs, list, err := plan(api, t.TempDir(), t.TempDir(), "", pin)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range jobs {
		if j.err != nil {
			t.Fatal(j.err)
		}
	}
	return jobs, list
}

// wantVersions checks the slug and version of each entry of list, and that
// jobs extract them in that order.
func wantVersions(t *testing.T, jobs []job, list *VersionList, want string) {
	t.Helper()
	var got []string
	for i, v := range list.Versions {
		got = append(got, v.Slug+" "+v.Version)
		if jobs[i].slug != v.Slug {
			t.Errorf("job %d is %s, want %s", i, jobs[i].slug, v.Slug)
		}
	}
	if strings.Join(got, ", ") != want {
		t.Errorf("versions %q, want %s", got, want)
	}
}

func TestPinnedChecksumMismatch(t *testing.T) {
	reg := sourcetest.New(t)
	reg.Point(t, &source.PyPIURL)
	pkg := map[string]string{"demo/__init__.py": ""}
	sum := reg.PyPIWheel(t, "demo", "1.0", pkg)
	reg.PyPIWheel(t, "demo", "1.1", pkg)
	other := "sha256:" + strings.Repeat("0", 64)

	api := config.API{Language: "python", Src: "pypi:demo@1.0"}
	pin, err := ResolveAPI(api, t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pin.Checksum = other
	_, _, err = plan(api, t.TempDir(), t.TempDir(), "", &pin)
	wantError(t, err, "pypi:demo@1.0", sum, other, "docyard update api:demo")

	versioned := config.API{Language: "python", Src: "pypi:demo", Versions: []string{"*.*"}}
	pin, err = ResolveAPI(versioned, t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pin.Selected[1].Checksum = other
	jobs, _, err := plan(versioned, t.TempDir(), t.TempDir(), "", &pin)
	if err != nil {
		t.Fatal(err)
	}
	if jobs[0].err != nil {
		t.Errorf("v1.1 matches its pin: %v", jobs[0].err)
	}
	wantError(t, jobs[1].err, "pypi:demo@1.0", sum, other, "docyard update api:demo")
}

// A PyPI release can gain files after it was locked: a wheel added beside the
// sdist is the file PyPI serves first, so the release has changed. A build
// whose cache holds the locked sdist reads it; a build without it fails
// before downloading anything, even when the new wheel could not be read.
func TestPinnedPyPIReleaseThatGainedAWheel(t *testing.T) {
	reg := sourcetest.New(t)
	reg.Point(t, &source.PyPIURL)
	sdist := reg.PyPISdist(t, "demo", "1.0", map[string]string{"demo/__init__.py": ""})
	api := config.API{Language: "python", Src: "pypi:demo@1.0"}
	warm := t.TempDir()
	pin, err := ResolveAPI(api, t.TempDir(), warm)
	if err != nil {
		t.Fatal(err)
	}
	if pin.Checksum != sdist {
		t.Fatalf("locked %s, want the sdist's %s", pin.Checksum, sdist)
	}
	wheel := reg.PyPICompiledWheel(t, "demo", "1.0", map[string]string{"demo/__init__.py": "", "demo/_c.cpython-312-x86_64-linux-gnu.so": ""})

	if _, _, err := plan(api, t.TempDir(), warm, "", &pin); err != nil {
		t.Errorf("with the locked sdist cached: %v", err)
	}
	cold := t.TempDir()
	_, _, err = plan(api, t.TempDir(), cold, "", &pin)
	wantError(t, err, "pypi:demo@1.0", "changed on PyPI", wheel, sdist, "docyard update api:demo")
	if _, statErr := os.Stat(filepath.Join(cold, "pypi", "demo", "1.0")); statErr == nil {
		t.Error("a file docyard.lock does not record was kept in the cache")
	}
}

// Locking again after a PyPI release gained a wheel records the wheel, also
// when the cache holds the sdist locked before.
func TestResolveAPIRecordsThePyPIFileChosenNow(t *testing.T) {
	reg := sourcetest.New(t)
	reg.Point(t, &source.PyPIURL)
	sdist := reg.PyPISdist(t, "demo", "1.0", map[string]string{"demo/__init__.py": ""})
	api := config.API{Language: "python", Src: "pypi:demo@1.0"}
	cache := t.TempDir()
	first, err := ResolveAPI(api, t.TempDir(), cache)
	if err != nil {
		t.Fatal(err)
	}
	wheel := reg.PyPIWheel(t, "demo", "1.0", map[string]string{"demo/__init__.py": ""})
	second, err := ResolveAPI(api, t.TempDir(), cache)
	if err != nil {
		t.Fatal(err)
	}
	if first.Checksum != sdist || second.Checksum != wheel {
		t.Errorf("locked %s, then %s; want the sdist's %s, then the wheel's %s", first.Checksum, second.Checksum, sdist, wheel)
	}
}

// Other registries publish one file per release, so the message names the
// registry's file.
func TestChecksumMismatchMessage(t *testing.T) {
	spec := source.Spec{Kind: source.KindCrates, Name: "demo", Sub: "src"}
	err := checksumMismatch(spec, "1.0.0", "api:demo", "sha256:aa", "sha256:bb")
	want := "crates:demo@1.0.0: the registry's file has checksum sha256:aa, and docyard.lock records sha256:bb; run docyard update api:demo to accept it"
	if err.Error() != want {
		t.Errorf("got  %s\nwant %s", err, want)
	}
}

func TestCurrentPins(t *testing.T) {
	f := lock.New()
	f.Sources = map[string]lock.Entry{
		"api:a":  {Src: "pypi:a@1.0", Version: "1.0", Checksum: "sha256:aa"},
		"api:b":  {Src: "pypi:b@1.0", Version: "1.0", Checksum: "sha256:bb"},
		"api:c":  {Src: "git+https://x/c", Versions: []string{"v*.*.*"}},
		"api:d":  {Src: "git+https://x/d", Versions: []string{"v*.*.*"}},
		"design": {Src: "git+https://x/design#DESIGN.md"},
		// A commit edited by hand to a branch pins nothing.
		"api:e": {Src: "git+https://x/e@v1", URL: "https://x/e", Commit: "main"},
		"api:f": {Src: "git+https://x/f@v1", URL: "https://x/f", Commit: strings.Repeat("f", 40)},
		"api:g": {Src: "git+https://x/g", Versions: []string{"v*"}, Selected: []lock.Selected{{Commit: "v1.0.0"}}},
		// A url edited by hand pins nothing either, as lock.Problems says.
		"api:h": {Src: "git+https://x/h@v1", URL: "https://x/elsewhere", Commit: strings.Repeat("f", 40)},
	}
	apis := []config.API{
		{Language: "python", Src: "pypi:a@1.0"},
		{Language: "python", Src: "pypi:b@2.0"},
		{Language: "openapi", Name: "c", Src: "git+https://x/c", Versions: []string{"v*.*"}},
		{Language: "openapi", Name: "d", Src: "git+https://x/d", Versions: []string{"v*.*.*"}},
		{Language: "openapi", Name: "e", Src: "git+https://x/e@v1"},
		{Language: "openapi", Name: "f", Src: "git+https://x/f@v1"},
		{Language: "openapi", Name: "g", Src: "git+https://x/g", Versions: []string{"v*"}},
		{Language: "openapi", Name: "h", Src: "git+https://x/h@v1"},
		petsAPI("local"),
	}
	got := CurrentPins(f, apis)
	want := map[string]lock.Entry{"api:a": f.Sources["api:a"], "api:d": f.Sources["api:d"], "api:f": f.Sources["api:f"]}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got := CurrentPins(nil, apis); got != nil {
		t.Errorf("without a lock: got %+v, want nil", got)
	}
	if got := PinKey(apis[0]); got != "api:a" {
		t.Errorf("PinKey %q, want api:a", got)
	}
}

func wantError(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("got no error, want one containing %q", parts)
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("error %q does not contain %q", err, p)
		}
	}
}

// A versioned entry without its selected versions, as a hand-edited lock
// may hold, fails the API instead of extracting nothing.
func TestPinWithoutVersionsFailsTheAPI(t *testing.T) {
	api := config.API{Language: "openapi", Name: "pets", Src: "git+https://example.invalid/pets#pets.yaml", Versions: []string{"v*.*.*"}}
	for _, selected := range [][]lock.Selected{nil, {}} {
		pins := map[string]lock.Entry{"api:pets": {Src: api.Src, Versions: api.Versions, Selected: selected}}
		report := ExtractAPIs([]config.API{api}, t.TempDir(), Options{SourceDir: t.TempDir(), Pins: pins})
		wantError(t, report.Err(), "api:pets", "docyard update api:pets")
	}
}

// Locking a git source reads its tree at the commit it pins, so a #path that
// is missing there, or does not suit the language, fails at lock time.
func TestResolveAPIGitChecksThePath(t *testing.T) {
	r := gittest.New(t, map[string]string{"api/pets.yaml": petsSpec, "crate/src/lib.rs": ""})
	r.Tag(t, "v1")
	for _, tc := range []struct {
		api  config.API
		want []string
	}{
		{config.API{Language: "openapi", Name: "pets", Src: r.Src() + "@v1#pets.yaml"}, []string{"pets.yaml", r.Head()}},
		{config.API{Language: "openapi", Name: "pets", Src: r.Src() + "@v1#api"}, []string{"api", r.Head(), "not a file"}},
		{config.API{Language: "rust", Name: "crate", Src: r.Src() + "@v1#crate"}, []string{"crate", r.Head(), "Cargo.toml"}},
	} {
		_, err := ResolveAPI(tc.api, t.TempDir(), t.TempDir())
		wantError(t, err, tc.want...)
	}
}

// One version that cannot be made local keeps the whole entry from being
// locked, and the message names the version and both ways out.
func TestResolveAPIVersionThatFailsFailsTheEntry(t *testing.T) {
	t.Run("registry", func(t *testing.T) {
		reg := sourcetest.New(t)
		reg.Point(t, &source.PyPIURL)
		pkg := map[string]string{"demo/__init__.py": ""}
		reg.PyPIWheel(t, "demo", "1.0", pkg)
		reg.PyPIWheel(t, "demo", "1.1", pkg)
		reg.Fail("/pypi/demo/1.1/json")
		api := config.API{Language: "python", Src: "pypi:demo", Versions: []string{"*.*"}}
		_, err := ResolveAPI(api, t.TempDir(), t.TempDir())
		wantError(t, err, "version 1.1", "could not be downloaded", "api:demo cannot be locked", "narrow the API's versions to leave it out, or try again")
	})
	t.Run("git", func(t *testing.T) {
		r := gittest.New(t, map[string]string{"other.txt": ""})
		r.Tag(t, "v1.0.0")
		old := r.Head()
		r.Commit(t, map[string]string{"pets.yaml": petsSpec})
		r.Tag(t, "v1.1.0")
		api := config.API{Language: "openapi", Name: "pets", Src: r.Src() + "#pets.yaml", Versions: []string{"v*.*.*"}}
		_, err := ResolveAPI(api, t.TempDir(), t.TempDir())
		wantError(t, err, "version v1.0.0", old, "pets.yaml", "api:pets cannot be locked", "narrow the API's versions to leave it out")
	})
}

// A pinned git source that cannot be read at its commit names the command
// that pins it again.
func TestPinnedGitFailureNamesUpdate(t *testing.T) {
	r := pinnedRepo(t)
	missing := strings.Repeat("0", 40)
	api := config.API{Language: "openapi", Name: "pets", Src: r.Src() + "#pets.yaml"}
	pin := lock.Entry{Src: api.Src, URL: r.URL(), Commit: missing}
	_, _, err := plan(api, t.TempDir(), t.TempDir(), "", &pin)
	wantError(t, err, missing, "docyard update api:pets")

	versioned := api
	versioned.Versions = []string{"v*.*.*"}
	pin = lock.Entry{Src: api.Src, Versions: versioned.Versions, Selected: []lock.Selected{{Slug: "v1.0.0", Name: "v1.0.0", Commit: missing}}}
	jobs, _, err := plan(versioned, t.TempDir(), t.TempDir(), "", &pin)
	if err != nil {
		t.Fatal(err)
	}
	wantError(t, jobs[0].err, "v1.0.0", "docyard update api:pets")
}

// Only a pinned API is told to run docyard update: an unpinned git source
// that cannot be fetched names no pin, and a pinned one whose extractor fails
// on the fetched tree names the update as its fetch failure does.
func TestPinHintOnlyForPinnedAPIs(t *testing.T) {
	r := gittest.New(t, map[string]string{"pets.yaml": "not: an openapi document\n"})
	r.Tag(t, "v1")
	missing := config.API{Language: "openapi", Name: "pets", Src: r.Src() + "@absent#pets.yaml"}
	_, _, err := plan(missing, t.TempDir(), t.TempDir(), "", nil)
	if err == nil || strings.Contains(err.Error(), "docyard.lock") {
		t.Errorf("unpinned: got %v, want a fetch error that names no pin", err)
	}

	api := config.API{Language: "openapi", Name: "pets", Src: r.Src() + "@v1#pets.yaml"}
	pin, err := ResolveAPI(api, t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	opts := Options{SourceDir: t.TempDir()}
	if err := ExtractAPIs([]config.API{api}, t.TempDir(), opts).Err(); err == nil || strings.Contains(err.Error(), "docyard.lock") {
		t.Errorf("unpinned extraction: got %v, want an extractor error that names no pin", err)
	}
	opts.Pins = map[string]lock.Entry{"api:pets": pin}
	wantError(t, ExtractAPIs([]config.API{api}, t.TempDir(), opts).Err(), pin.Commit, "docyard update api:pets")
}

// An https entry pins nothing docyard update could change, so a failed
// extraction of it names no pin.
func TestHTTPSPinNamesNoPin(t *testing.T) {
	reg := sourcetest.NewTLS(t, &source.HTTPClient)
	reg.Handle("/pets.yaml", []byte("not: an openapi document\n"))
	api := config.API{Language: "openapi", Name: "pets", Src: reg.URL + "/pets.yaml"}
	opts := Options{SourceDir: t.TempDir(), Pins: map[string]lock.Entry{"api:pets": {Src: api.Src}}}
	err := ExtractAPIs([]config.API{api}, t.TempDir(), opts).Err()
	if err == nil || !strings.Contains(err.Error(), "not an OpenAPI 3 document") || strings.Contains(err.Error(), "docyard.lock") {
		t.Errorf("got %v, want the extractor's error naming no pin", err)
	}
}

// withDiagnostic makes the extractor add d to every file it returns.
func withDiagnostic(t *testing.T, d schema.Diagnostic) {
	t.Helper()
	real := extractJob
	extractJob = func(api config.API, root, buildDir, rev string) (*schema.File, error) {
		f, err := real(api, root, buildDir, rev)
		if f != nil {
			f.Diagnostics = append(f.Diagnostics, d)
		}
		return f, err
	}
	t.Cleanup(func() { extractJob = real })
}

// Error diagnostics in a pinned tree fail the API with the pin's hint, as an
// extractor failure does; warnings that fail it only in strict mode do not.
func TestPinHintOnDiagnostics(t *testing.T) {
	r := pinnedRepo(t)
	r.Tag(t, "v1")
	api := config.API{Language: "openapi", Name: "pets", Src: r.Src() + "@v1#pets.yaml"}
	pin, err := ResolveAPI(api, t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pins := map[string]lock.Entry{"api:pets": pin}

	withDiagnostic(t, schema.Diagnostic{Level: schema.LevelWarning, Message: "a warning"})
	err = ExtractAPIs([]config.API{api}, t.TempDir(), Options{SourceDir: t.TempDir(), Pins: pins, Strict: true}).Err()
	if err == nil || !strings.Contains(err.Error(), "strict mode") || strings.Contains(err.Error(), "docyard.lock") {
		t.Errorf("strict warning: got %v, want a failure that names no pin", err)
	}

	withDiagnostic(t, schema.Diagnostic{Level: schema.LevelError, Message: "cannot read"})
	err = ExtractAPIs([]config.API{api}, t.TempDir(), Options{SourceDir: t.TempDir(), Pins: pins}).Err()
	wantError(t, err, "cannot read", "docyard.lock pins api:pets at "+pin.Commit, "docyard update api:pets")
}

// A registry release is checksum-verified, so pinning it again changes
// nothing: the hint says a newer release may fix it.
func TestRegistryPinHintNamesANewerRelease(t *testing.T) {
	reg := sourcetest.New(t)
	reg.Point(t, &source.PyPIURL)
	reg.PyPIWheel(t, "demo", "1.0", map[string]string{"demo/__init__.py": ""})
	api := config.API{Language: "python", Src: "pypi:demo@1.0"}
	pin, err := ResolveAPI(api, t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	real := extractJob
	extractJob = func(config.API, string, string, string) (*schema.File, error) {
		return nil, errors.New("the extractor failed")
	}
	t.Cleanup(func() { extractJob = real })
	err = ExtractAPIs([]config.API{api}, t.TempDir(), Options{SourceDir: t.TempDir(), Pins: map[string]lock.Entry{"api:demo": pin}}).Err()
	wantError(t, err, "the extractor failed", "docyard.lock pins api:demo to release 1.0", "a newer release may fix it: name the newer release in src", "docyard update api:demo")
	if strings.Contains(err.Error(), "pin it again") {
		t.Errorf("%v: pinning the same release again changes nothing", err)
	}
}
