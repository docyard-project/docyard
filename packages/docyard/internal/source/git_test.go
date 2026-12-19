package source

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/docyard-project/docyard/packages/docyard/internal/gittest"
	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

// upstream makes a repository with a lightweight tag v1.0.0, an annotated
// tag v2.0.0, and branches main and dev.
func upstream(t *testing.T) (dir, c1, c2, c3 string) {
	dir = newRepo(t)
	c1 = commit(t, dir, map[string]string{"lib/a.py": "one"}, "one")
	gitRun(t, dir, "tag", "v1.0.0")
	c2 = commit(t, dir, map[string]string{"lib/a.py": "two"}, "two")
	gitRun(t, dir, "tag", "-a", "-m", "release", "v2.0.0")
	gitRun(t, dir, "checkout", "-q", "-b", "dev")
	c3 = commit(t, dir, map[string]string{"lib/a.py": "three"}, "three")
	gitRun(t, dir, "checkout", "-q", "main")
	return
}

func wantRefs(t *testing.T, got []Ref, want []Ref) {
	t.Helper()
	slices.SortFunc(got, func(a, b Ref) int { return cmpRef(a, b) })
	if !slices.Equal(got, want) {
		t.Errorf("refs:\n got %+v\nwant %+v", got, want)
	}
}

func cmpRef(a, b Ref) int {
	if a.Name < b.Name {
		return -1
	}
	if a.Name > b.Name {
		return 1
	}
	return 0
}

func TestRefsGitRemote(t *testing.T) {
	dir, c1, c2, c3 := upstream(t)
	got, err := Refs(Spec{Kind: KindGit, URL: "file://" + dir}, "")
	if err != nil {
		t.Fatal(err)
	}
	wantRefs(t, got, []Ref{
		{Name: "dev", Commit: c3, Branch: true},
		{Name: "main", Commit: c2, Branch: true},
		{Name: "v1.0.0", Commit: c1},
		{Name: "v2.0.0", Commit: c2},
	})
}

func TestRefsLocalPath(t *testing.T) {
	dir, c1, c2, c3 := upstream(t)
	got, err := Refs(Spec{Kind: KindPath, Path: "lib"}, dir)
	if err != nil {
		t.Fatal(err)
	}
	wantRefs(t, got, []Ref{
		{Name: "dev", Commit: c3, Branch: true},
		{Name: "main", Commit: c2, Branch: true},
		{Name: "v1.0.0", Commit: c1},
		{Name: "v2.0.0", Commit: c2},
	})
}

func TestRefsHTTPS(t *testing.T) {
	_, err := Refs(Spec{Kind: KindHTTPS, URL: "https://example.com/a.json"}, "")
	wantErr(t, err, "https", "no versions")
}

func TestFetchGit(t *testing.T) {
	dir, c1, c2, c3 := upstream(t)
	url := "file://" + dir
	cache := t.TempDir()
	for _, tc := range []struct{ version, commit, body string }{
		{"v1.0.0", c1, "one"},
		{"v2.0.0", c2, "two"},
		{"dev", c3, "three"},
		{c1, c1, "one"},
	} {
		f, err := Fetch(Spec{Kind: KindGit, URL: url, Sub: "lib"}, tc.version, "python", "", cache)
		if err != nil {
			t.Fatalf("%s: %v", tc.version, err)
		}
		if f.Rev != tc.commit || f.Checksum != "" {
			t.Errorf("%s: Rev %s and Checksum %q, want %s and none", tc.version, f.Rev, f.Checksum, tc.commit)
		}
		if f.Path != filepath.Join(f.Root, "lib") {
			t.Errorf("%s: Path %s, want Root/lib", tc.version, f.Path)
		}
		if got := read(t, filepath.Join(f.Path, "a.py")); got != tc.body {
			t.Errorf("%s: a.py %q, want %q", tc.version, got, tc.body)
		}
		if _, err := os.Stat(filepath.Join(f.Root, ".git")); err == nil {
			t.Errorf("%s: the fetched tree holds .git", tc.version)
		}
	}
	noTemp(t, cache)

	// A pinned version in the spec stands in for an empty version.
	f, err := Fetch(Spec{Kind: KindGit, URL: url, Version: "v1.0.0"}, "", "python", "", cache)
	if err != nil || f.Rev != c1 {
		t.Errorf("spec version: got %+v, %v", f, err)
	}

	// The branch moves: the next fetch has its new commit.
	gitRun(t, dir, "checkout", "-q", "dev")
	c4 := commit(t, dir, map[string]string{"lib/a.py": "four"}, "four")
	f, err = Fetch(Spec{Kind: KindGit, URL: url, Sub: "lib"}, "dev", "python", "", cache)
	if err != nil || f.Rev != c4 || read(t, filepath.Join(f.Path, "a.py")) != "four" {
		t.Errorf("moved branch: got %+v, %v", f, err)
	}
}

func TestFetchGitErrors(t *testing.T) {
	dir, c1, _, _ := upstream(t)
	url := "file://" + dir
	cache := t.TempDir()
	_, err := Fetch(Spec{Kind: KindGit, URL: url}, "v9", "python", "", cache)
	wantErr(t, err, url, "v9", "no tag or branch")
	_, err = Fetch(Spec{Kind: KindGit, URL: url}, c1[:10], "python", "", cache)
	wantErr(t, err, c1[:10], "40")
	_, err = Fetch(Spec{Kind: KindGit, URL: url, Sub: "missing"}, "v1.0.0", "python", "", cache)
	wantErr(t, err, url, "v1.0.0", "missing")
	_, err = Fetch(Spec{Kind: KindGit, URL: url}, "", "python", "", cache)
	wantErr(t, err, url, "version")
}

func TestFetchLocalPath(t *testing.T) {
	dir, c1, _, _ := upstream(t)
	// The project root is a subdirectory of the repository.
	commit(t, dir, map[string]string{"docs/docyard.toml": ""}, "docs")
	project := filepath.Join(dir, "docs")
	cache := t.TempDir()

	f, err := Fetch(Spec{Kind: KindPath, Path: "../lib"}, "", "python", project, cache)
	if err != nil {
		t.Fatal(err)
	}
	if f.Root != project || f.Path != filepath.Join(dir, "lib") || f.Rev != "" {
		t.Errorf("unversioned: got %+v", f)
	}

	f, err = Fetch(Spec{Kind: KindPath, Path: "../lib"}, "v1.0.0", "python", project, cache)
	if err != nil {
		t.Fatal(err)
	}
	if f.Rev != c1 || read(t, filepath.Join(f.Path, "a.py")) != "one" {
		t.Errorf("at v1.0.0: got %+v", f)
	}
	if filepath.Base(f.Root) != "docs" || f.Path != filepath.Join(filepath.Dir(f.Root), "lib") {
		t.Errorf("at v1.0.0: Root %s, Path %s; want the tree's docs and lib", f.Root, f.Path)
	}

	_, err = Fetch(Spec{Kind: KindPath, Path: "../lib"}, "nope", "python", project, cache)
	wantErr(t, err, "nope")
	_, err = Fetch(Spec{Kind: KindPath, Path: "../../outside"}, "v1.0.0", "python", project, cache)
	wantErr(t, err, "outside")
}

// fakeGit makes git a script that records the GIT_SSH_COMMAND it sees and its
// arguments, one invocation per line, in the returned file, and prints
// nothing.
func fakeGit(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	script := filepath.Join(dir, "git")
	// `git config --get core.sshCommand` answers FAKE_SSH_COMMAND; every
	// other call is logged with the ssh command it was given.
	body := "#!/bin/sh\nif [ \"$1\" = config ]; then [ -n \"$FAKE_SSH_COMMAND\" ] || exit 1; echo \"$FAKE_SSH_COMMAND\"; exit 0; fi\n" +
		"printf '%s|%s\\n' \"${GIT_SSH_COMMAND-unset}\" \"$*\" >> " + log + "\n"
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

func TestGitNeverPromptsOverSSH(t *testing.T) {
	log := fakeGit(t)
	t.Setenv("GIT_SSH_COMMAND", "")
	os.Unsetenv("GIT_SSH_COMMAND")
	t.Setenv("GIT_SSH", "")
	os.Unsetenv("GIT_SSH")
	if _, err := git("", "version"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_SSH_COMMAND", "ssh -i key")
	if _, err := git("", "version"); err != nil {
		t.Fatal(err)
	}
	os.Unsetenv("GIT_SSH_COMMAND")
	t.Setenv("GIT_SSH", "/usr/bin/myssh")
	if _, err := git("", "version"); err != nil {
		t.Fatal(err)
	}
	os.Unsetenv("GIT_SSH")
	// A core.sshCommand in the git configuration is the user's choice too.
	t.Setenv("FAKE_SSH_COMMAND", "ssh -i configured")
	if _, err := git("", "version"); err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSpace(read(t, log)), "\n")
	want := []string{"ssh -o BatchMode=yes|version", "ssh -i key|version", "unset|version", "unset|version"}
	if !slices.Equal(got, want) {
		t.Errorf("git saw\n%q\nwant\n%q", got, want)
	}
}

func TestGitTakesRevisionsAfterEndOfOptions(t *testing.T) {
	log := fakeGit(t)
	_, err := Fetch(Spec{Kind: KindPath, Path: "lib"}, "--output=x", "python", t.TempDir(), t.TempDir())
	wantErr(t, err, "--output=x")
	if !strings.Contains(read(t, log), "--end-of-options --output=x^{commit}") {
		t.Errorf("git rev-parse read the version as an option:\n%s", read(t, log))
	}
}

func TestPinnedGitTagBuildsOffline(t *testing.T) {
	dir, c1, c2, _ := upstream(t)
	url := "file://" + dir
	cache := t.TempDir()
	for _, version := range []string{"v1.0.0", "v2.0.0", "dev", c1} {
		if _, err := Fetch(Spec{Kind: KindGit, URL: url}, version, "python", "", cache); err != nil {
			t.Fatalf("%s: %v", version, err)
		}
	}
	// The repository is out of reach.
	if err := os.Rename(dir, dir+"-away"); err != nil {
		t.Fatal(err)
	}
	for version, want := range map[string]string{"v1.0.0": c1, "v2.0.0": c2, c1: c1} {
		f, err := Fetch(Spec{Kind: KindGit, URL: url}, version, "python", "", cache)
		if err != nil || f.Rev != want || read(t, filepath.Join(f.Path, "lib/a.py")) == "" {
			t.Errorf("%s offline: got %+v, %v; want commit %s from the cache", version, f, err, want)
		}
	}
	_, err := Fetch(Spec{Kind: KindGit, URL: url}, "dev", "python", "", cache)
	wantErr(t, err, url)
	noTemp(t, cache)
}

func TestTagRecordIsTrustedOnlyForACachedCommit(t *testing.T) {
	dir, c1, _, _ := upstream(t)
	url := "file://" + dir
	cache := t.TempDir()
	if _, err := Fetch(Spec{Kind: KindGit, URL: url}, "v1.0.0", "python", "", cache); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(cache, "git", shortHash(url))
	// The tree of the recorded commit is gone, so the tag is looked up again.
	if err := os.RemoveAll(filepath.Join(base, c1)); err != nil {
		t.Fatal(err)
	}
	f, err := Fetch(Spec{Kind: KindGit, URL: url}, "v1.0.0", "python", "", cache)
	if err != nil || f.Rev != c1 {
		t.Errorf("got %+v, %v", f, err)
	}
	// A record that does not name a commit is ignored.
	writeTagRecord(base, "v1.0.0", "../../escape")
	if c, ok := readTagRecord(base, "v1.0.0"); ok {
		t.Errorf("a record of %q was trusted", c)
	}
}

// mustParse parses a src string the test wrote.
func mustParse(t *testing.T, src string) Spec {
	t.Helper()
	s, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func resolveGit(t *testing.T, src string) (string, string) {
	t.Helper()
	commit, ref, err := ResolveGit(mustParse(t, src))
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	return commit, ref
}

func TestResolveGitDefaultBranch(t *testing.T) {
	// The machine's default for new repositories must not decide.
	global := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(global, []byte("[init]\n\tdefaultBranch = trunk\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", global)

	r := gittest.New(t, map[string]string{"a.txt": "one"})
	if commit, ref := resolveGit(t, r.Src()); commit != r.Head() || ref != "refs/heads/main" {
		t.Errorf("main: got %s %q, want %s refs/heads/main", commit, ref, r.Head())
	}
	m := gittest.NewOnBranch(t, "master", map[string]string{"a.txt": "one"})
	if commit, ref := resolveGit(t, m.Src()+"#a.txt"); commit != m.Head() || ref != "refs/heads/master" {
		t.Errorf("master: got %s %q, want %s refs/heads/master", commit, ref, m.Head())
	}
}

func TestResolveGitWithoutADefaultBranch(t *testing.T) {
	needGit(t)
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "--bare")
	_, _, err := ResolveGit(mustParse(t, "git+file://"+dir))
	wantErr(t, err, "file://"+dir, "no default branch")
}

func TestResolveGitTagAndBranch(t *testing.T) {
	r := gittest.New(t, map[string]string{"a.txt": "one"})
	first := r.Head()
	r.Tag(t, "v1")
	r.Branch(t, "feature/x")
	second := r.Commit(t, map[string]string{"a.txt": "two"})
	// A branch with a tag's name: the tag wins.
	r.Branch(t, "v1")
	for _, tc := range []struct{ version, commit, ref string }{
		{"v1", first, "refs/tags/v1"},
		{"feature/x", first, "refs/heads/feature/x"},
		{"main", second, "refs/heads/main"},
	} {
		if commit, ref := resolveGit(t, r.Src()+"@"+tc.version); commit != tc.commit || ref != tc.ref {
			t.Errorf("@%s: got %s %q, want %s %q", tc.version, commit, ref, tc.commit, tc.ref)
		}
	}
}

func TestResolveGitFullCommit(t *testing.T) {
	log := gittest.Failing(t)
	commit := strings.Repeat("0f", 20)
	got, ref, err := ResolveGit(mustParse(t, "git+file:///nowhere/repo.git@"+commit))
	if err != nil || got != commit || ref != "" {
		t.Errorf("got %s %q, %v; want %s and no ref", got, ref, err, commit)
	}
	if calls := gittest.Calls(t, log); len(calls) != 0 {
		t.Errorf("git ran for a full commit: %q", calls)
	}
}

func TestResolveGitLightweightTag(t *testing.T) {
	dir, c1, _, _ := upstream(t)
	if commit, ref := resolveGit(t, "git+file://"+dir+"@v1.0.0"); commit != c1 || ref != "refs/tags/v1.0.0" {
		t.Errorf("got %s %q, want %s refs/tags/v1.0.0", commit, ref, c1)
	}
}

// A repository whose HEAD is detached names no default branch.
func TestResolveGitDetachedHead(t *testing.T) {
	dir, _, _, _ := upstream(t)
	gitRun(t, dir, "checkout", "-q", "--detach")
	_, _, err := ResolveGit(mustParse(t, "git+file://"+dir))
	wantErr(t, err, "file://"+dir, "no default branch", "name a tag, branch, or commit after @")
}

func TestResolveGitMissingRef(t *testing.T) {
	r := gittest.New(t, nil)
	_, _, err := ResolveGit(mustParse(t, r.Src()+"@nope"))
	wantErr(t, err, r.URL(), `has no tag or branch "nope"`)
}

func TestCachedGit(t *testing.T) {
	r := gittest.New(t, map[string]string{"lib/a.py": "one"})
	spec := mustParse(t, r.Src()+"#lib")
	commit := r.Head()
	cache := t.TempDir()
	if f, ok := CachedGit(spec, commit, cache); ok {
		t.Fatalf("an empty cache holds %+v", f)
	}
	f, err := Fetch(spec, commit, "", "", cache)
	if err != nil {
		t.Fatal(err)
	}

	log := gittest.Failing(t)
	got, ok := CachedGit(spec, commit, cache)
	if !ok || got != f {
		t.Errorf("got %+v, %v; want %+v", got, ok, f)
	}
	if read(t, filepath.Join(got.Path, "a.py")) != "one" {
		t.Errorf("Path %s does not hold the tree's lib", got.Path)
	}
	if calls := gittest.Calls(t, log); len(calls) != 0 {
		t.Errorf("git ran for a cached tree: %q", calls)
	}

	// The #path is joined, not checked: Fetch and the callers name a
	// missing one.
	if got, ok := CachedGit(mustParse(t, r.Src()+"#docs"), commit, cache); !ok || got.Path != filepath.Join(f.Root, "docs") {
		t.Errorf("another #path: got %+v, %v; want Root/docs", got, ok)
	}

	// Another commit, another repository, and a commit that is not 40 hex
	// digits are not cached.
	for _, tc := range []struct {
		name   string
		spec   Spec
		commit string
	}{
		{"another commit", spec, strings.Repeat("0f", 20)},
		{"another repository", mustParse(t, r.Src()+"-other#lib"), commit},
		{"a short commit", spec, commit[:12]},
		{"a path for a commit", spec, "../" + filepath.Base(filepath.Dir(f.Top)) + "/" + commit},
	} {
		if f, ok := CachedGit(tc.spec, tc.commit, cache); ok {
			t.Errorf("%s: cached as %+v", tc.name, f)
		}
	}
}

// The user's attributes file, which git reads from XDG_CONFIG_HOME, does not
// change a fetched tree.
func TestFetchGitIgnoresTheUsersAttributes(t *testing.T) {
	r := gittest.New(t, map[string]string{"id.txt": "$Id$\n", "extra.css": "a {}\n"})
	config := t.TempDir()
	if err := os.MkdirAll(filepath.Join(config, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "git", "attributes"), []byte("* ident\n*.css export-ignore\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")

	f, err := Fetch(Spec{Kind: KindGit, URL: r.URL()}, r.Head(), "", "", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(f.Top, "id.txt")); got != "$Id$\n" {
		t.Errorf("id.txt holds %q, want %q", got, "$Id$\n")
	}
	if _, err := os.Stat(filepath.Join(f.Top, "extra.css")); err != nil {
		t.Errorf("extra.css: %v", err)
	}
}

// An error of git run with -c options names the git command, not the option.
func TestGitErrorNamesTheCommand(t *testing.T) {
	r := gittest.New(t, map[string]string{"a.txt": "a\n"})
	dir := t.TempDir()
	err := archiveTree(strings.TrimPrefix(r.URL(), "file://"), strings.Repeat("0", 40), dir, filepath.Join(dir, "out"))
	wantErr(t, err, "git archive: ")
}

// writeConfig writes a git configuration file holding body, and returns it.
func writeConfig(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// The user's and the system's line-ending settings do not change a fetched tree.
func TestFetchGitIgnoresLineEndingSettings(t *testing.T) {
	r := gittest.New(t, map[string]string{".gitattributes": "marked.txt text\n", "plain.txt": "a\nb\n", "marked.txt": "a\nb\n"})
	t.Setenv("GIT_CONFIG_NOSYSTEM", "0")
	for _, tt := range []struct{ name, global, system string }{
		{"global autocrlf", "[core]\n\tautocrlf = true\n", ""},
		{"system eol", "", "[core]\n\teol = crlf\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("GIT_CONFIG_GLOBAL", writeConfig(t, tt.global))
			t.Setenv("GIT_CONFIG_SYSTEM", writeConfig(t, tt.system))
			f, err := Fetch(Spec{Kind: KindGit, URL: r.URL()}, r.Head(), "", "", t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"plain.txt", "marked.txt"} {
				if got := read(t, filepath.Join(f.Top, name)); got != "a\nb\n" {
					t.Errorf("%s holds %q, want %q", name, got, "a\nb\n")
				}
			}
		})
	}
}

// A template directory the user's configuration names gives the cache's
// repository no attributes.
func TestFetchGitIgnoresTheUsersTemplate(t *testing.T) {
	r := gittest.New(t, map[string]string{"id.txt": "$Id$\n"})
	template := t.TempDir()
	if err := os.MkdirAll(filepath.Join(template, "info"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(template, "info", "attributes"), []byte("* ident\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", writeConfig(t, "[init]\n\ttemplateDir = "+template+"\n"))
	t.Setenv("GIT_TEMPLATE_DIR", template)
	f, err := Fetch(Spec{Kind: KindGit, URL: r.URL()}, r.Head(), "", "", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(f.Top, "id.txt")); got != "$Id$\n" {
		t.Errorf("id.txt holds %q, want %q", got, "$Id$\n")
	}
}

// git archive runs without the system's attributes file, whose place is
// fixed when git is built, so the test looks at the environment git gets.
func TestArchiveSkipsTheSystemAttributes(t *testing.T) {
	r := gittest.New(t, map[string]string{"a.txt": "a\n"})
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not in PATH")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	script := filepath.Join(dir, "git")
	body := "#!/bin/sh\nprintf '%s|%s\\n' \"${GIT_ATTR_NOSYSTEM-unset}\" \"$*\" >> '" + log + "'\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", os.Getenv("PATH"))
	if err := tools.Use("git", script); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tools.Reset)
	if _, err := Fetch(Spec{Kind: KindGit, URL: r.URL()}, r.Head(), "", "", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, line := range strings.Split(read(t, log), "\n") {
		env, args, _ := strings.Cut(line, "|")
		if slices.Contains(strings.Fields(args), "archive") {
			found = true
			if env != "1" {
				t.Errorf("git archive ran with GIT_ATTR_NOSYSTEM=%s: %s", env, args)
			}
		}
	}
	if !found {
		t.Errorf("no git archive call:\n%s", read(t, log))
	}
}

// Fetching a tree takes as long as the repository is large, so the fetch has
// no deadline, as the fetch of a Pages deploy has none. Here it takes a
// second longer than the deadline.
func TestFetchGitFetchesWithoutADeadline(t *testing.T) {
	r := gittest.New(t, map[string]string{"a.txt": "a\n"})
	gittest.Slow(t, 3, "fetch")
	t.Setenv(proc.TimeoutEnv, "2")
	f, err := Fetch(Spec{Kind: KindGit, URL: r.URL()}, r.Head(), "", "", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(f.Top, "a.txt")); got != "a\n" {
		t.Errorf("a.txt holds %q", got)
	}
}

// The other git commands of a fetch are quick whatever the repository, and
// keep the deadline.
func TestFetchGitStopsAStuckLocalCommand(t *testing.T) {
	r := gittest.New(t, map[string]string{"a.txt": "a\n"})
	for _, command := range []string{"init", "archive"} {
		t.Run(command, func(t *testing.T) {
			gittest.Slow(t, 0, command)
			t.Setenv(proc.TimeoutEnv, "1")
			_, err := Fetch(Spec{Kind: KindGit, URL: r.URL()}, r.Head(), "", "", t.TempDir())
			wantErr(t, err, "git "+command+": timed out after 1s")
		})
	}
}

// A fetch without a deadline can outlast staleAge, so it keeps its temporary
// directories fresh: another run that cleans the cache meanwhile does not
// take them for a killed run's leftovers.
//
// The test does not wait for time to pass: while the transfer runs, it ages
// the directories past staleAge and waits, as long as the machine needs, for
// keepFresh to touch them, and only then cleans as another run would.
func TestFetchGitKeepsItsDirectoriesFresh(t *testing.T) {
	r := gittest.New(t, map[string]string{"a.txt": "a\n"})
	cache := t.TempDir()
	base := gitBase(cache, r.URL())
	every := freshEvery
	freshEvery = 10 * time.Millisecond
	t.Cleanup(func() { freshEvery = every })
	transfer := gitTransfer
	t.Cleanup(func() { gitTransfer = transfer })
	kept := -1
	gitTransfer = func(dir string, args ...string) (string, error) {
		entries, _ := os.ReadDir(base)
		old := time.Now().Add(-2 * staleAge())
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".tmp-") {
				_ = os.Chtimes(filepath.Join(base, e.Name()), old, old)
			}
		}
		// Fresh again means keepFresh ran after the directories aged.
		deadline := time.Now().Add(time.Minute)
		for stale(base, staleAge()) > 0 && time.Now().Before(deadline) {
			time.Sleep(5 * time.Millisecond)
		}
		removeStale(base)
		kept = 0
		after, _ := os.ReadDir(base)
		for _, e := range after {
			if strings.HasPrefix(e.Name(), ".tmp-") {
				kept++
			}
		}
		return transfer(dir, args...)
	}
	f, err := Fetch(Spec{Kind: KindGit, URL: r.URL()}, r.Head(), "", "", cache)
	if kept < 2 {
		t.Fatalf("%d temporary directories survived the cleaning, want the work and tree directories", kept)
	}
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(f.Top, "a.txt")); got != "a\n" {
		t.Errorf("a.txt holds %q", got)
	}
}

// stale counts the temporary entries of dir that removeStale would remove.
func stale(dir string, age time.Duration) int {
	entries, _ := os.ReadDir(dir)
	n := 0
	for _, e := range entries {
		if info, err := e.Info(); err == nil && strings.HasPrefix(e.Name(), ".tmp-") && info.ModTime().Before(time.Now().Add(-age)) {
			n++
		}
	}
	return n
}

// A panic during the transfer must not leave the goroutine that keeps the
// directories fresh running.
func TestFetchGitStopsKeepingFreshWhenTheTransferPanics(t *testing.T) {
	r := gittest.New(t, map[string]string{"a.txt": "a\n"})
	transfer := gitTransfer
	t.Cleanup(func() { gitTransfer = transfer })
	gitTransfer = func(string, ...string) (string, error) { panic("transfer") }
	func() {
		defer func() {
			if got := recover(); got != "transfer" {
				t.Fatalf("recovered %v, want the transfer's panic", got)
			}
		}()
		_, _ = Fetch(Spec{Kind: KindGit, URL: r.URL()}, r.Head(), "", "", t.TempDir())
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		buf := make([]byte, 1<<20)
		buf = buf[:runtime.Stack(buf, true)]
		if !strings.Contains(string(buf), "source.keepFresh") {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("keepFresh still runs after the panic:\n%s", buf)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
