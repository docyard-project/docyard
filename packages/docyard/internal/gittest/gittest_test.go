package gittest

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// refs reads `git ls-remote` of url into a map from ref name to object.
func refs(t *testing.T, url string) map[string]string {
	t.Helper()
	out := run(t, "", "ls-remote", "--end-of-options", url)
	m := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		object, name, ok := strings.Cut(line, "\t")
		if ok {
			m[name] = object
		}
	}
	return m
}

func TestRepoServesCommitsAndTags(t *testing.T) {
	r := New(t, map[string]string{"a.txt": "one"})
	r.Tag(t, "v1")
	got := refs(t, r.URL())
	if got["refs/heads/main"] != r.Head() {
		t.Errorf("refs/heads/main is %q, want %s; refs %v", got["refs/heads/main"], r.Head(), got)
	}
	if _, ok := got["refs/tags/v1"]; !ok {
		t.Errorf("refs/tags/v1 is not listed; refs %v", got)
	}
	if got["refs/tags/v1^{}"] != r.Head() {
		t.Errorf("refs/tags/v1 points at %q, want %s", got["refs/tags/v1^{}"], r.Head())
	}
	if r.Src() != "git+"+r.URL() || !strings.HasPrefix(r.URL(), "file://") {
		t.Errorf("Src %q, URL %q", r.Src(), r.URL())
	}
}

func TestRepoMovesBranchesAndTags(t *testing.T) {
	r := New(t, nil)
	first := r.Head()
	r.Tag(t, "v1")
	r.Branch(t, "feature/x")
	second := r.Commit(t, map[string]string{"dir/b.txt": "two"})
	if second == first || r.Head() != second {
		t.Fatalf("Commit returned %s after %s; Head %s", second, first, r.Head())
	}
	r.Tag(t, "v1")
	got := refs(t, r.URL())
	want := map[string]string{
		"refs/heads/main":      second,
		"refs/heads/feature/x": first,
		"refs/tags/v1^{}":      second,
	}
	for name, object := range want {
		if got[name] != object {
			t.Errorf("%s is %q, want %s", name, got[name], object)
		}
	}
}

func TestNewOnBranchSetsTheDefaultBranch(t *testing.T) {
	r := NewOnBranch(t, "master", nil)
	out := run(t, "", "ls-remote", "--symref", "--end-of-options", r.URL(), "HEAD")
	if !strings.HasPrefix(out, "ref: refs/heads/master\tHEAD\n") {
		t.Errorf("ls-remote --symref HEAD:\n%s", out)
	}
}

// The repository keeps working after a test installs a fake git.
func TestRepoIgnoresTheFakes(t *testing.T) {
	r := New(t, nil)
	log := Failing(t)
	r.Commit(t, map[string]string{"a": "a"})
	r.Tag(t, "v2")
	if calls := Calls(t, log); len(calls) != 0 {
		t.Errorf("the repository ran the fake: %q", calls)
	}
}

func TestFailingLogsAndFails(t *testing.T) {
	log := Failing(t)
	if calls := Calls(t, log); len(calls) != 0 {
		t.Errorf("calls before any: %q", calls)
	}
	path, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	if err := exec.Command(path, "ls-remote", "x").Run(); err == nil {
		t.Error("the failing git succeeded")
	}
	if calls := Calls(t, log); !slices.Equal(calls, []string{"ls-remote x"}) {
		t.Errorf("calls %q", calls)
	}
}

func TestRecorderLogsAndRunsGit(t *testing.T) {
	r := New(t, nil)
	log := Recorder(t)
	path, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(path, "ls-remote", "--heads", r.URL()).Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), r.Head()) {
		t.Errorf("the recorder did not run git: %s", out)
	}
	if calls := Calls(t, log); !slices.Equal(calls, []string{"ls-remote --heads " + r.URL()}) {
		t.Errorf("calls %q", calls)
	}
}

// Slow waits before the commands it names, also after -c options, runs
// git for every command, and logs each call.
func TestSlowWaitsBeforeTheNamedCommands(t *testing.T) {
	r := New(t, nil)
	log := Slow(t, 1, "ls-remote")
	path, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	timed := func(args ...string) (string, time.Duration) {
		t.Helper()
		start := time.Now()
		out, err := exec.Command(path, args...).Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return string(out), time.Since(start)
	}
	if out, took := timed("-c", "a.b=c", "ls-remote", "--heads", r.URL()); took < time.Second || !strings.Contains(out, r.Head()) {
		t.Errorf("ls-remote took %s and wrote %q; want at least 1s and the head", took, out)
	}
	if _, took := timed("--version"); took >= time.Second {
		t.Errorf("--version took %s; want no wait", took)
	}
	want := []string{"-c a.b=c ls-remote --heads " + r.URL(), "--version"}
	if calls := Calls(t, log); !slices.Equal(calls, want) {
		t.Errorf("calls %q, want %q", calls, want)
	}
}

// The user's ignore and attributes files, which git reads from
// XDG_CONFIG_HOME even without a global configuration, change nothing.
func TestRepoIgnoresTheUsersIgnoreAndAttributesFiles(t *testing.T) {
	config := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(config, "git", name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("ignore", "*.css\n")
	write("attributes", "* ident\n")
	t.Setenv("XDG_CONFIG_HOME", config)

	r := New(t, map[string]string{"brand/extra.css": "a {}\n", "id.txt": "$Id: kept $\n"})
	if got := run(t, r.bare, "show", "HEAD:brand/extra.css"); got != "a {}" {
		t.Errorf("brand/extra.css holds %q, want %q", got, "a {}")
	}
	if got := run(t, r.bare, "show", "HEAD:id.txt"); got != "$Id: kept $" {
		t.Errorf("id.txt holds %q, want %q", got, "$Id: kept $")
	}
}
