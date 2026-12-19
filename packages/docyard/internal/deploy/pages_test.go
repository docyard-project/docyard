package deploy

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

func gitEnv(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
	global := filepath.Join(t.TempDir(), "gitconfig")
	// A user's own ignore rules must not decide what gets published.
	ignore := filepath.Join(t.TempDir(), "ignore")
	write(t, ignore, "*.txt\n")
	write(t, global, "[core]\n\texcludesFile = "+filepath.ToSlash(ignore)+"\n[init]\n\tdefaultBranch = trunk\n")
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func remote(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q", "--bare")
	return dir
}

func site(t *testing.T, files ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range files {
		write(t, filepath.Join(dir, name), "new "+name)
	}
	return dir
}

// published lists the files on a branch of the remote.
func published(t *testing.T, repo, branch string) []string {
	t.Helper()
	return strings.Fields(git(t, repo, "ls-tree", "-r", "--name-only", branch))
}

func publish(t *testing.T, p Pages) (string, error) {
	t.Helper()
	var log bytes.Buffer
	p.Log = &log
	if p.Message == "" {
		p.Message = "Deploy"
	}
	err := p.Publish()
	return log.String(), err
}

func TestPublishCreatesTheBranch(t *testing.T) {
	gitEnv(t)
	repo := remote(t)
	if out, err := publish(t, Pages{Repository: repo, Branch: "gh-pages", Source: site(t, "index.html", "_nuxt/a.js", "robots.txt")}); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	want := []string{".nojekyll", "_nuxt/a.js", "index.html", "robots.txt"}
	if got := published(t, repo, "gh-pages"); !slices.Equal(got, want) {
		t.Errorf("published %v, want %v", got, want)
	}
}

// Two projects share a branch: each replaces only what it publishes.
func TestPublishLeavesTheOtherProjectsFiles(t *testing.T) {
	gitEnv(t)
	repo := remote(t)
	steps := []Pages{
		{Source: site(t, "index.html", "old.html")},
		{Source: site(t, "index.html", "app.js"), Path: "demo"},
		{Source: site(t, "index.html", "new.html"), Keep: []string{"demo/"}},
	}
	for _, step := range steps {
		step.Repository, step.Branch = repo, "main"
		if out, err := publish(t, step); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	want := []string{".nojekyll", "demo/app.js", "demo/index.html", "index.html", "new.html"}
	if got := published(t, repo, "main"); !slices.Equal(got, want) {
		t.Errorf("published %v, want %v", got, want)
	}
	if got := git(t, repo, "show", "main:demo/index.html"); got != "new index.html" {
		t.Errorf("demo index = %q", got)
	}
}

// Publishing replaces a branch, so a branch holding source code is refused.
func TestPublishRefusesABranchThatIsNotASite(t *testing.T) {
	gitEnv(t)
	repo, work := remote(t), t.TempDir()
	git(t, work, "init", "-q")
	write(t, filepath.Join(work, "main.go"), "package main")
	git(t, work, "add", "-A")
	git(t, work, "-c", "user.name=t", "-c", "user.email=t@example.org", "commit", "-qm", "source")
	git(t, work, "push", "-q", repo, "HEAD:main")

	_, err := publish(t, Pages{Repository: repo, Branch: "main", Source: site(t, "index.html")})
	if err == nil || !strings.Contains(err.Error(), ".nojekyll") {
		t.Fatalf("want a refusal naming .nojekyll, got %v", err)
	}
	if got := published(t, repo, "main"); !slices.Equal(got, []string{"main.go"}) {
		t.Errorf("source branch changed: %v", got)
	}
	if out, err := publish(t, Pages{Repository: repo, Branch: "main", Source: site(t, "index.html"), Force: true}); err != nil {
		t.Fatalf("--force: %v\n%s", err, out)
	}
}

func TestPublishDoesNothingWhenUnchanged(t *testing.T) {
	gitEnv(t)
	repo, dir := remote(t), site(t, "index.html")
	for range 2 {
		if out, err := publish(t, Pages{Repository: repo, Branch: "main", Source: dir}); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	if n := strings.TrimSpace(git(t, repo, "rev-list", "--count", "main")); n != "1" {
		t.Errorf("%s commits, want 1", n)
	}
}

func TestPublishRetriesARejectedPush(t *testing.T) {
	gitEnv(t)
	if runtime.GOOS == "windows" {
		t.Skip("hook is a shell script")
	}
	repo := remote(t)
	hook := filepath.Join(repo, "hooks", "pre-receive")
	write(t, hook, "#!/bin/sh\n[ -e once ] && exit 0\ntouch once\nexit 1\n")
	if err := os.Chmod(hook, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := publish(t, Pages{Repository: repo, Branch: "main", Source: site(t, "index.html")}); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := published(t, repo, "main"); !slices.Contains(got, "index.html") {
		t.Errorf("not published: %v", got)
	}
}

func TestPublishRefusesAnEmptySite(t *testing.T) {
	gitEnv(t)
	if _, err := publish(t, Pages{Repository: remote(t), Branch: "main", Source: t.TempDir()}); err == nil {
		t.Fatal("published an empty directory over the site")
	}
}

func TestRemoteURL(t *testing.T) {
	for in, want := range map[string]string{
		"org/org.github.io":         "git@github.com:org/org.github.io.git",
		"https://example.org/r.git": "https://example.org/r.git",
		"git@host:o/r.git":          "git@host:o/r.git",
		"/srv/git/site.git":         "/srv/git/site.git",
		"../site.git":               "../site.git",
	} {
		if got := remoteURL(in); got != want {
			t.Errorf("remoteURL(%q) = %q, want %q", in, got, want)
		}
	}
}

// slowGitScript stands in for git. Each command named in
// DOCYARD_TEST_GIT_SLOW waits DOCYARD_TEST_GIT_DELAY seconds before git
// runs it, or hangs until it is stopped when the delay is 0; then the git
// in DOCYARD_TEST_GIT runs.
const slowGitScript = `#!/bin/sh
for command in $DOCYARD_TEST_GIT_SLOW; do
	if [ "$1" = "$command" ]; then
		if [ "$DOCYARD_TEST_GIT_DELAY" = 0 ]; then exec sleep 600; fi
		sleep "$DOCYARD_TEST_GIT_DELAY"
	fi
done
exec "$DOCYARD_TEST_GIT" "$@"
`

// slowGit makes git, as Pages runs it, run the slow commands late (see
// slowGitScript), under proc's deadline of limit seconds.
func slowGit(t *testing.T, limit, delay int, slow ...string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the git wrapper is a shell script")
	}
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not in PATH")
	}
	wrapper := filepath.Join(t.TempDir(), "git")
	write(t, wrapper, slowGitScript)
	if err := os.Chmod(wrapper, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOCYARD_TEST_GIT", real)
	t.Setenv("DOCYARD_TEST_GIT_SLOW", strings.Join(slow, " "))
	t.Setenv("DOCYARD_TEST_GIT_DELAY", strconv.Itoa(delay))
	t.Setenv("PATH", os.Getenv("PATH"))
	if err := tools.Use("git", wrapper); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tools.Reset)
	t.Setenv(proc.TimeoutEnv, strconv.Itoa(limit))
}

// Fetching and pushing the site take as long as the site is large, so they
// run without a deadline, as the upload to Cloudflare does. Each takes a
// second longer than the deadline; the other git commands have the whole
// deadline.
func TestPublishTransfersWithoutADeadline(t *testing.T) {
	gitEnv(t)
	repo := remote(t)
	if out, err := publish(t, Pages{Repository: repo, Branch: "main", Source: site(t, "index.html")}); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	slowGit(t, 3, 4, "fetch", "push")
	if out, err := publish(t, Pages{Repository: repo, Branch: "main", Source: site(t, "index.html", "guide.html")}); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := published(t, repo, "main"); !slices.Contains(got, "guide.html") {
		t.Errorf("not published: %v", got)
	}
}

// The other git commands are quick whatever the site, and keep the deadline.
func TestPublishStopsAStuckLocalCommand(t *testing.T) {
	gitEnv(t)
	slowGit(t, 2, 0, "add")
	_, err := publish(t, Pages{Repository: remote(t), Branch: "main", Source: site(t, "index.html")})
	if err == nil || !strings.Contains(err.Error(), "git add: timed out after 2s") {
		t.Errorf("Publish: got %v, want git add timed out", err)
	}
}
