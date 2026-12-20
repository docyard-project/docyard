// Package gittest makes local git repositories for tests: a work tree that
// pushes to a bare repository, which tests reach at a file:// address, and
// fake git programs that record what the code under test runs.
//
// The repositories run the git found on PATH when the test binary starts,
// through proc, with a fixed identity and no user or system configuration.
// A fake installed with tools.Use, or a GIT_CONFIG_GLOBAL a test sets for the
// code under test, does not reach them. Only test files import this package.
package gittest

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

// realGit is git as found before any test puts a fake first on PATH.
var realGit, errGit = exec.LookPath("git")

// Repo is a work tree whose commits, branches, and tags are pushed to a bare
// repository.
type Repo struct {
	work, bare, branch, head string
}

// New makes a repository whose default branch is main, with one commit
// holding files.
func New(t testing.TB, files map[string]string) *Repo {
	t.Helper()
	return NewOnBranch(t, "main", files)
}

// NewOnBranch makes a repository whose default branch is branch, with one
// commit holding files.
func NewOnBranch(t testing.TB, branch string, files map[string]string) *Repo {
	t.Helper()
	if errGit != nil {
		t.Skip("git not in PATH")
	}
	root := t.TempDir()
	r := &Repo{work: filepath.Join(root, "work"), bare: filepath.Join(root, "repo.git"), branch: branch}
	run(t, root, "init", "-q", "--bare", "--initial-branch="+branch, r.bare)
	run(t, root, "init", "-q", "--initial-branch="+branch, r.work)
	run(t, r.work, "remote", "add", "origin", r.bare)
	r.Commit(t, files)
	return r
}

// Src is the repository as a git source: "git+file://<bare>".
func (r *Repo) Src() string { return "git+" + r.URL() }

// URL is the address of the bare repository: "file://<bare>".
func (r *Repo) URL() string { return "file://" + filepath.ToSlash(r.bare) }

// Head is the last commit made.
func (r *Repo) Head() string { return r.head }

// Commit writes files (a name holds "/" between directories), commits them on
// the default branch, pushes the branch, and returns the commit. With no
// files the commit is empty.
func (r *Repo) Commit(t testing.TB, files map[string]string) string {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(r.work, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run(t, r.work, "add", "-A")
	run(t, r.work, "commit", "-q", "--allow-empty", "-m", "commit")
	run(t, r.work, "push", "-q", "origin", "HEAD:refs/heads/"+r.branch)
	r.head = run(t, r.work, "rev-parse", "HEAD")
	return r.head
}

// Tag makes an annotated tag name at Head and pushes it. An existing tag of
// that name moves.
func (r *Repo) Tag(t testing.TB, name string) {
	t.Helper()
	run(t, r.work, "tag", "-f", "-a", "-m", name, name)
	run(t, r.work, "push", "-q", "-f", "origin", "refs/tags/"+name)
}

// Branch makes a branch name at Head and pushes it. Commits stay on the
// default branch.
func (r *Repo) Branch(t testing.TB, name string) {
	t.Helper()
	run(t, r.work, "push", "-q", "-f", "origin", "HEAD:refs/heads/"+name)
}

// run runs the real git in dir and returns its trimmed output.
func run(t testing.TB, dir string, args ...string) string {
	t.Helper()
	fixed := []string{"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false",
		// Git reads these from XDG_CONFIG_HOME even without a global configuration.
		"-c", "core.excludesFile=/dev/null", "-c", "core.attributesFile=/dev/null"}
	cmd := proc.Command(realGit, append(fixed, args...)...)
	cmd.Dir = dir
	cmd.Env = environment()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run("git " + args[0]); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSpace(stdout.String())
}

// environment is the test's environment without git's own variables (a
// hook that runs the tests sets GIT_DIR and GIT_INDEX_FILE), and without
// the user's and the system's configuration.
func environment() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			env = append(env, kv)
		}
	}
	return append(env, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
}

// Recorder makes git, for the rest of the test, a program that appends its
// arguments to the returned log, one call per line, and then runs the real
// git.
func Recorder(t testing.TB) string {
	t.Helper()
	if errGit != nil {
		t.Skip("git not in PATH")
	}
	return install(t, "exec "+quote(realGit)+" \"$@\"\n")
}

// Failing makes git, for the rest of the test, a program that appends its
// arguments to the returned log, one call per line, and exits with 1.
func Failing(t testing.TB) string {
	t.Helper()
	return install(t, "echo 'git is unavailable in this test' >&2\nexit 1\n")
}

// Slow makes git, for the rest of the test, a program that waits delay
// seconds before it runs a command named in commands (the first argument
// after any -c options), or hangs until it is stopped when delay is 0, and
// then runs the real git. It returns the log, as Recorder does.
func Slow(t testing.TB, delay int, commands ...string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the git wrapper is a shell script")
	}
	if errGit != nil {
		t.Skip("git not in PATH")
	}
	wait := fmt.Sprintf("sleep %d", delay)
	if delay == 0 {
		wait = "exec sleep 600"
	}
	return install(t, fmt.Sprintf(`command=
skip=
for arg in "$@"; do
	if [ -n "$skip" ]; then skip=; continue; fi
	if [ "$arg" = -c ]; then skip=1; continue; fi
	command=$arg
	break
done
case ' %s ' in
*" $command "*) %s ;;
esac
exec %s "$@"
`, strings.Join(commands, " "), wait, quote(realGit)))
}

// Calls reads the log of Recorder or Failing: one entry per call, none when
// git was not run.
func Calls(t testing.TB, log string) []string {
	t.Helper()
	b, err := os.ReadFile(log)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	text := strings.TrimSuffix(string(b), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// install writes a git script that logs its arguments and then runs rest,
// and makes it the git of the code under test until the test ends.
func install(t testing.TB, rest string) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	script := filepath.Join(dir, "git")
	body := fmt.Sprintf("#!/bin/sh\nprintf '%%s\\n' \"$*\" >> %s\n%s", quote(log), rest)
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	// tools.Use puts the script's directory first on PATH; Setenv restores
	// PATH when the test ends.
	t.Setenv("PATH", os.Getenv("PATH"))
	if err := tools.Use("git", script); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tools.Reset)
	return log
}

// quote writes s as a single-quoted shell word.
func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
