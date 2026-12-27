package cli

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/deps"
	"github.com/docyard-project/docyard/packages/docyard/internal/gittest"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/run"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
	"github.com/docyard-project/docyard/packages/docyard/internal/source/sourcetest"
)

// putLock writes an empty, current docyard.lock into root.
func putLock(t *testing.T, root string) {
	t.Helper()
	if err := lock.Write(filepath.Join(root, lock.FileName), lock.New()); err != nil {
		t.Fatal(err)
	}
}

// checkedProject makes a project that passes check --skip-tools and has no lock.
func checkedProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	put(t, root, "docyard.toml", "")
	put(t, root, "docs/index.md", "# Hi\n")
	return root
}

func exists(t *testing.T, path string) bool {
	t.Helper()
	_, err := os.Stat(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return err == nil
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestLockWritesTheFile(t *testing.T) {
	root := checkedProject(t)
	code, _, errOut := docyard(t, "lock", "--root", root)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if data := readFile(t, filepath.Join(root, "docyard.lock")); !strings.Contains(string(data), `"lockVersion": 1`) {
		t.Errorf("lock:\n%s", data)
	}
	for _, want := range []string{"docyard: wrote docyard.lock\n", "development build"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr lacks %q:\n%s", want, errOut)
		}
	}
}

// docyard lock and docyard update write the file even when CI would make a
// build locked; they refuse an explicit --locked (see
// TestCommandsRefuseLockFlagsTheyDoNotUse).
func TestLockAndUpdateIgnoreLockedMode(t *testing.T) {
	t.Setenv("CI", "true")
	for _, command := range []string{"lock", "update"} {
		t.Run(command, func(t *testing.T) {
			root := checkedProject(t)
			code, _, errOut := docyard(t, command, "--root", root)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, errOut)
			}
			if !exists(t, filepath.Join(root, "docyard.lock")) {
				t.Fatal("no lock written")
			}
		})
	}
}

func TestLockedCheckNeedsTheLock(t *testing.T) {
	root := checkedProject(t)
	code, _, errOut := docyard(t, "check", "--root", root, "--skip-tools", "--locked")
	if code != 1 || !strings.Contains(errOut, "run docyard lock") {
		t.Fatalf("exit %d, want 1 and an error naming docyard lock:\n%s", code, errOut)
	}
	if exists(t, filepath.Join(root, "docyard.lock")) {
		t.Fatal("a locked check wrote the lock")
	}

	putLock(t, root)
	code, _, errOut = docyard(t, "check", "--root", root, "--skip-tools", "--locked")
	if code != 0 {
		t.Fatalf("exit %d with a lock: %s", code, errOut)
	}
	if !strings.Contains(errOut, "development build does not check the Docyard version") {
		t.Errorf("no development-build warning:\n%s", errOut)
	}
}

// A route rule that does not fit the project's files and a lock problem are
// both reported by one run.
func TestCheckReportsRouteRulesAndTheLockTogether(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", "[render.route_rules.\"/guide/**\"]\nprerender = false\n")
	put(t, root, "docs/guide.md", "# Guide\n")
	code, _, errOut := docyard(t, "check", "--root", root, "--skip-tools", "--locked")
	if code != 1 {
		t.Fatalf("exit %d, want 1:\n%s", code, errOut)
	}
	for _, want := range []string{`render.route_rules: "/guide/**"`, "run docyard lock"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("report does not mention %s:\n%s", want, errOut)
		}
	}
}

// A --source that does not fit is a problem of the lock too, so it does not
// hide a route rule problem.
func TestCheckReportsRouteRulesAndABadSourceTogether(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", "[render.route_rules.\"/guide/**\"]\nprerender = false\n")
	put(t, root, "docs/guide.md", "# Guide\n")
	code, _, errOut := docyard(t, "check", "--root", root, "--skip-tools", "--source", "nope")
	if code != 1 {
		t.Fatalf("exit %d, want 1:\n%s", code, errOut)
	}
	for _, want := range []string{`render.route_rules: "/guide/**"`, "--source nope"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("report does not mention %s:\n%s", want, errOut)
		}
	}
}

func TestCIEnvironmentLocks(t *testing.T) {
	for _, tt := range []struct {
		name, value string
		locked      bool
	}{
		{"CI=true", "true", true},
		{"CI=false", "false", false},
		{"CI unset", "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.value != "" {
				t.Setenv("CI", tt.value)
			}
			root := checkedProject(t)
			code, _, errOut := docyard(t, "check", "--root", root, "--skip-tools")
			wrote := exists(t, filepath.Join(root, "docyard.lock"))
			switch {
			case tt.locked && (code != 1 || !strings.Contains(errOut, "run docyard lock") || wrote):
				t.Fatalf("exit %d, wrote %v, want a failure naming docyard lock:\n%s", code, wrote, errOut)
			case !tt.locked && (code != 0 || !wrote):
				t.Fatalf("exit %d, wrote %v, want success and a lock:\n%s", code, wrote, errOut)
			}
		})
	}
}

// build, dev, and deploy fail on a missing lock before they build anything.
func TestBuildCommandsNeedTheLockWhenLocked(t *testing.T) {
	for _, command := range []string{"build", "dev", "deploy"} {
		t.Run(command, func(t *testing.T) {
			root := checkedProject(t)
			// deploy first rejects a project it could not publish.
			put(t, root, "docyard.toml", "[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"\n")
			code, _, errOut := docyard(t, command, "--root", root, "--locked")
			if code != 1 || !strings.Contains(errOut, "docyard.lock is missing; run docyard lock") {
				t.Fatalf("exit %d:\n%s", code, errOut)
			}
		})
	}
}

func TestLockFlagNamesTheFile(t *testing.T) {
	root := checkedProject(t)
	elsewhere := filepath.Join(t.TempDir(), "elsewhere.lock")
	code, _, errOut := docyard(t, "lock", "--root", root, "--lock", elsewhere)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !exists(t, elsewhere) {
		t.Fatal("no lock at the path --lock names")
	}
	if exists(t, filepath.Join(root, "docyard.lock")) {
		t.Fatal("a lock was written beside docyard.toml")
	}
	if !strings.Contains(errOut, "docyard: wrote "+elsewhere+"\n") {
		t.Errorf("stderr does not name the file:\n%s", errOut)
	}

	// DOCYARD_LOCK names the file too, and --lock wins over it.
	absent := filepath.Join(t.TempDir(), "absent.lock")
	t.Setenv("DOCYARD_LOCK", absent)
	code, _, errOut = docyard(t, "check", "--root", root, "--skip-tools", "--locked")
	if code != 1 || !strings.Contains(errOut, absent+" is missing") {
		t.Errorf("DOCYARD_LOCK not used: exit %d:\n%s", code, errOut)
	}
	code, _, errOut = docyard(t, "check", "--root", root, "--skip-tools", "--locked", "--lock", elsewhere)
	if code != 0 {
		t.Errorf("--lock did not override DOCYARD_LOCK: exit %d:\n%s", code, errOut)
	}
}

func TestUpdateNamesTheEntries(t *testing.T) {
	root := checkedProject(t)
	code, _, errOut := docyard(t, "update", "nope", "--root", root)
	if code != 1 || !strings.Contains(errOut, `unknown name "nope"`) {
		t.Fatalf("exit %d:\n%s", code, errOut)
	}
	if exists(t, filepath.Join(root, "docyard.lock")) {
		t.Fatal("a failed update wrote the lock")
	}
}

func TestInitWritesTheLock(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "site")
	// init writes the lock beside the configuration it creates,
	// whatever DOCYARD_LOCK, which names the lock of another project, says.
	ambient := filepath.Join(t.TempDir(), "ambient.lock")
	t.Setenv("DOCYARD_LOCK", ambient)
	code, _, errOut := docyard(t, "init", dir)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !exists(t, filepath.Join(dir, "docyard.lock")) {
		t.Fatal("no docyard.lock in the new project")
	}
	if exists(t, ambient) {
		t.Fatal("init wrote the lock DOCYARD_LOCK names")
	}
	want := "docyard: this is a development build, so docyard.lock names no Docyard version; " +
		"CI fails until a release runs docyard update docyard\n"
	if !strings.Contains(errOut, want) {
		t.Errorf("stderr lacks %q:\n%s", want, errOut)
	}
}

// --lock names the file init writes.
func TestInitWritesTheLockTheFlagNames(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "site")
	elsewhere := filepath.Join(t.TempDir(), "elsewhere.lock")
	code, _, errOut := docyard(t, "init", dir, "--lock", elsewhere)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !exists(t, elsewhere) {
		t.Fatal("no lock at the path --lock names")
	}
	if exists(t, filepath.Join(dir, "docyard.lock")) {
		t.Fatal("init wrote the lock beside docyard.toml")
	}

	// A lock that exists there stays as it is.
	before := readFile(t, elsewhere)
	other := filepath.Join(t.TempDir(), "other")
	if code, _, errOut := docyard(t, "init", other, "--lock", elsewhere); code != 0 {
		t.Fatalf("second init: exit %d: %s", code, errOut)
	}
	if !bytes.Equal(readFile(t, elsewhere), before) {
		t.Fatal("init changed an existing lock")
	}
}

func TestInitWithCIWritesAMissingLock(t *testing.T) {
	root := checkedProject(t)
	code, _, errOut := docyard(t, "init", root, "--ci", "github-pages")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !exists(t, filepath.Join(root, "docyard.lock")) {
		t.Fatal("no docyard.lock written for the workflow")
	}

	// A lock the project has is left as it is.
	root = checkedProject(t)
	f := lock.New()
	f.Docyard = "1.0.0"
	f.Sources["design"] = lock.Entry{Src: "git+https://example.org/d"}
	path := filepath.Join(root, "docyard.lock")
	if err := lock.Write(path, f); err != nil {
		t.Fatal(err)
	}
	before := readFile(t, path)
	code, _, errOut = docyard(t, "init", root, "--ci", "github-pages")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !bytes.Equal(readFile(t, path), before) {
		t.Fatal("init --ci changed an existing lock")
	}
}

// extract all reads past a missing or out-of-date lock, but fails on one it
// cannot read, as the Python and Rust packages do (run.ExtractAll).
func TestExtractAllFailsOnALockItCannotRead(t *testing.T) {
	for _, tt := range []struct{ name, body, want string }{
		{"garbled", "{", "docyard.lock cannot be read: "},
		{"newer", `{"lockVersion": 99, "sources": {}}`, "; upgrade Docyard to read it"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			put(t, root, "pets.yaml", spec)
			put(t, root, "docyard.toml", "[[api]]\nlanguage = \"openapi\"\nname = \"pets\"\nsrc = \"pets.yaml\"\n")
			put(t, root, "docyard.lock", tt.body)
			code, _, errOut := docyard(t, "extract", "all", "--root", root, "--out", t.TempDir())
			if code != 1 || !strings.Contains(errOut, tt.want) {
				t.Fatalf("exit %d, want 1 and %q:\n%s", code, tt.want, errOut)
			}
			cfg := filepath.Join(root, "docyard.toml")
			if _, err := run.ExtractAll(cfg); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("run.ExtractAll: %v, want %q like the command", err, tt.want)
			}
		})
	}
}

func TestSiteExportNeedsTheLock(t *testing.T) {
	// Export is offline: it never writes the lock, even outside CI.
	root := checkedProject(t)
	code, _, errOut := docyard(t, "site", "export", filepath.Join(t.TempDir(), "app"), "--root", root)
	if code != 1 || !strings.Contains(errOut, "run docyard lock") {
		t.Fatalf("exit %d:\n%s", code, errOut)
	}
	if exists(t, filepath.Join(root, "docyard.lock")) {
		t.Fatal("export wrote the lock")
	}
}

// Commands that need no lock run in CI without one and write none.
func TestCommandsWithoutALockIgnoreCI(t *testing.T) {
	t.Setenv("CI", "true")
	t.Run("extract all", func(t *testing.T) {
		root := t.TempDir()
		put(t, root, "pets.yaml", spec)
		put(t, root, "docyard.toml", "[[api]]\nlanguage = \"openapi\"\nname = \"pets\"\nsrc = \"pets.yaml\"\n")
		code, _, errOut := docyard(t, "extract", "all", "--root", root)
		if code != 0 {
			t.Fatalf("exit %d: %s", code, errOut)
		}
		if exists(t, filepath.Join(root, "docyard.lock")) {
			t.Fatal("extract all wrote the lock")
		}
	})
	t.Run("pypi build", func(t *testing.T) {
		root := t.TempDir()
		put(t, root, "docyard.toml", `[python]
packages = [{ name = "mylib", prebuilt = [{ filename = "mylib-1.0.0-py3-none-any.whl", url = "https://example.org/w.whl", sha256 = "`+strings.Repeat("ab", 32)+`" }] }]
`)
		code, _, errOut := docyard(t, "pypi", "build", "--root", root)
		if code != 0 {
			t.Fatalf("exit %d: %s", code, errOut)
		}
		if exists(t, filepath.Join(root, "docyard.lock")) {
			t.Fatal("pypi build wrote the lock")
		}
	})
}

// The help of --locked says which values of CI leave locked mode off.
func TestLockedHelpNamesTheCIValues(t *testing.T) {
	code, out, errOut := docyard(t, "--help")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if want := "on when CI is set to anything but false or 0"; !strings.Contains(out, want) {
		t.Errorf("help lacks %q:\n%s", want, out)
	}
}

// The help of design preview names every way of naming the project whose
// DESIGN.md is the default design.
func TestPreviewDesignHelpNamesWhereTheDefaultDesignComesFrom(t *testing.T) {
	code, out, errOut := docyard(t, "design", "preview", "--help")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if want := "directory that --root, --config, DOCYARD_ROOT, or DOCYARD_CONFIG names"; !strings.Contains(out, want) {
		t.Errorf("help lacks %q:\n%s", want, out)
	}
}

// The help of --lock says that init does not read DOCYARD_LOCK.
func TestLockHelpSaysInitIgnoresTheEnvironment(t *testing.T) {
	code, out, errOut := docyard(t, "--help")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if want := "Path to docyard.lock (default: beside the configuration file; or $DOCYARD_LOCK, which init ignores)"; !strings.Contains(out, want) {
		t.Errorf("help lacks %q:\n%s", want, out)
	}
}

// init --ci on a project whose workflow exists fails before it writes anything.
func TestInitWithCIRefusesAnExistingWorkflowFirst(t *testing.T) {
	root := checkedProject(t)
	workflow := "on: push\n"
	put(t, root, ".github/workflows/docs.yml", workflow)
	code, _, errOut := docyard(t, "init", root, "--ci", "github-pages")
	if code != 1 || !strings.Contains(errOut, "docs.yml already exists") {
		t.Fatalf("exit %d, want 1 and an error naming the workflow:\n%s", code, errOut)
	}
	if exists(t, filepath.Join(root, "docyard.lock")) {
		t.Fatal("init --ci wrote the lock before failing on the workflow")
	}
	if got := string(readFile(t, filepath.Join(root, ".github", "workflows", "docs.yml"))); got != workflow {
		t.Fatalf("workflow changed:\n%s", got)
	}
}

// check lists a lock problem with the others instead of stopping at it.
func TestCheckListsALockProblemWithTheOthers(t *testing.T) {
	t.Setenv("CI", "true")
	root := t.TempDir()
	put(t, root, "docyard.toml", "[site]\nassets = \"public\"\n")
	code, _, errOut := docyard(t, "check", "--root", root, "--skip-tools")
	if code != 1 {
		t.Fatalf("exit %d, want 1:\n%s", code, errOut)
	}
	for _, want := range []string{"run docyard lock", "site.content", "site.assets"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("report does not mention %s:\n%s", want, errOut)
		}
	}
}

// A file where the workflow's directory belongs fails init --ci the same way.
func TestInitWithCIRefusesAnUnwritableWorkflowFirst(t *testing.T) {
	root := checkedProject(t)
	put(t, root, ".github", "not a directory\n")
	code, _, errOut := docyard(t, "init", root, "--ci", "github-pages")
	if code != 1 || !strings.Contains(errOut, ".github is not a directory") {
		t.Fatalf("exit %d, want 1 and an error naming .github:\n%s", code, errOut)
	}
	if exists(t, filepath.Join(root, "docyard.lock")) {
		t.Fatal("init --ci wrote the lock before failing on the workflow")
	}
}

// A workflow that cannot be written for any other reason takes back the lock init wrote.
func TestInitWithCILeavesNoLockWhenTheWorkflowFails(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes into any directory")
	}
	root := checkedProject(t)
	workflows := filepath.Join(root, ".github", "workflows")
	if err := os.MkdirAll(workflows, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(workflows, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(workflows, 0o755) })
	code, _, errOut := docyard(t, "init", root, "--ci", "github-pages")
	if code != 1 || !strings.Contains(errOut, "permission denied") {
		t.Fatalf("exit %d, want 1 and a permission error:\n%s", code, errOut)
	}
	if exists(t, filepath.Join(root, "docyard.lock")) {
		t.Fatal("init --ci left the lock behind after the workflow failed")
	}
}

// designFiles are the files of a design repository.
var designFiles = map[string]string{
	"brand/DESIGN.md": "# Brand\n",
	"brand/extra.css": "a { color: red }\n",
}

// privateCache gives the test a source cache of its own,
// through the user cache directory, and returns it.
func privateCache(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	return dir
}

// gitDesignProject makes a design repository tagged design-v1
// and a project whose site.design is in it, and returns the project,
// the design's src, and the repository.
func gitDesignProject(t *testing.T) (root, src string, r *gittest.Repo) {
	t.Helper()
	r = gittest.New(t, designFiles)
	r.Tag(t, "design-v1")
	src = r.Src() + "@design-v1#brand/DESIGN.md"
	root = checkedProject(t)
	put(t, root, "docyard.toml", "[site]\ndesign = \""+src+"\"\n")
	return root, src, r
}

// workTree writes the design's files into a new directory,
// as a working copy of the repository.
func workTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range designFiles {
		put(t, dir, name, body)
	}
	return dir
}

// failingGit makes git a program that logs each call and fails,
// and returns the flag that names it and the log.
func failingGit(t *testing.T) (flag, log string) {
	t.Helper()
	log = gittest.Failing(t)
	return "--git=" + filepath.Join(filepath.Dir(log), "git"), log
}

func noGitCalls(t *testing.T, log string) {
	t.Helper()
	if calls := gittest.Calls(t, log); len(calls) != 0 {
		t.Errorf("git ran: %q", calls)
	}
}

func TestCheckNamesTheDesignsCommit(t *testing.T) {
	privateCache(t)
	root, src, r := gitDesignProject(t)
	code, out, errOut := docyard(t, "check", "--root", root, "--skip-tools")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	want := "design: " + src + " at " + r.Head()[:12] + "\n  site.design\nok: "
	if !strings.Contains(out, want) {
		t.Errorf("stdout lacks %q:\n%s", want, out)
	}
}

// check names the directory --source put in place of the locked tree,
// not the locked commit.
func TestCheckNamesTheSourceDirectory(t *testing.T) {
	privateCache(t)
	root, src, _ := gitDesignProject(t)
	work := workTree(t)
	code, out, errOut := docyard(t, "check", "--root", root, "--skip-tools", "--source", "design="+work)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	want := "design: " + src + " from " + work + "\n  site.design\nok: "
	if !strings.Contains(out, want) {
		t.Errorf("stdout lacks %q:\n%s", want, out)
	}
}

// A git design whose lock is out of date is reported once, by the lock,
// and not again as a design that is not a file.
func TestCheckReportsAStaleGitDesignOnce(t *testing.T) {
	privateCache(t)
	t.Setenv("CI", "true")
	root, _, _ := gitDesignProject(t)
	code, _, errOut := docyard(t, "check", "--root", root, "--skip-tools")
	if code != 1 || !strings.Contains(errOut, "docyard.lock is missing; run docyard lock") {
		t.Fatalf("exit %d, want 1 and an error naming docyard lock:\n%s", code, errOut)
	}
	if strings.Contains(errOut, "is neither a file") {
		t.Errorf("check reports the design a second time:\n%s", errOut)
	}
}

func TestSiteExportReadsTheCache(t *testing.T) {
	privateCache(t)
	root, _, _ := gitDesignProject(t)
	if code, _, errOut := docyard(t, "lock", "--root", root); code != 0 {
		t.Fatalf("lock: exit %d: %s", code, errOut)
	}
	git, log := failingGit(t)
	code, _, errOut := docyard(t, "site", "export", filepath.Join(t.TempDir(), "app"), "--root", root, git)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	noGitCalls(t, log)
}

// The site serves the files of site.assets under their own names, so a "%"
// in one is rejected. A git design reaches the site only through its
// DESIGN.md and the extra.css beside it, so the other files of its tree,
// in the source cache, may have any name.
func TestSiteExportAcceptsAPercentNameBesideAGitDesign(t *testing.T) {
	cache := privateCache(t)
	files := map[string]string{"brand/100%.svg": "<svg/>\n", "brand/50%off/a.txt": "a\n"}
	for name, body := range designFiles {
		files[name] = body
	}
	r := gittest.New(t, files)
	r.Tag(t, "design-v1")
	root := checkedProject(t)
	put(t, root, "docyard.toml", "[site]\ndesign = \""+r.Src()+"@design-v1#brand/DESIGN.md\"\n")
	if code, _, errOut := docyard(t, "lock", "--root", root); code != 0 {
		t.Fatalf("lock: exit %d: %s", code, errOut)
	}
	// The cache tree holds the names, so the export passes over them
	// instead of the repository lacking them.
	var cached []string
	err := filepath.WalkDir(cache, func(path string, d fs.DirEntry, err error) error {
		if err == nil && strings.Contains(d.Name(), "%") {
			cached = append(cached, d.Name())
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(cached)
	if want := []string{"100%.svg", "50%off"}; !slices.Equal(cached, want) {
		t.Fatalf("the source cache holds the names %q, want %q", cached, want)
	}
	app := filepath.Join(t.TempDir(), "app")
	if code, _, errOut := docyard(t, "site", "export", app, "--root", root); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}

func TestSiteExportWithASourceDirectory(t *testing.T) {
	privateCache(t)
	root, _, _ := gitDesignProject(t)
	if code, _, errOut := docyard(t, "lock", "--root", root); code != 0 {
		t.Fatalf("lock: exit %d: %s", code, errOut)
	}
	// Another machine, whose cache does not hold the design.
	privateCache(t)
	git, log := failingGit(t)
	app := filepath.Join(t.TempDir(), "app")
	code, _, errOut := docyard(t, "site", "export", app, "--root", root, git)
	if code != 1 || !strings.Contains(errOut, "--source design=") {
		t.Fatalf("without --source: exit %d, want 1 and an error naming --source design=:\n%s", code, errOut)
	}
	code, _, errOut = docyard(t, "site", "export", app, "--root", root, git, "--source", "design="+workTree(t))
	if code != 0 {
		t.Fatalf("with --source: exit %d: %s", code, errOut)
	}
	noGitCalls(t, log)
}

func TestSourceFlagNamesABadValue(t *testing.T) {
	root := checkedProject(t)
	code, _, errOut := docyard(t, "check", "--root", root, "--skip-tools", "--source", "nope")
	if code != 1 || !strings.Contains(errOut, "--source nope: write role=dir") {
		t.Fatalf("exit %d:\n%s", code, errOut)
	}
}

func TestSourceFlagHelp(t *testing.T) {
	code, out, errOut := docyard(t, "--help")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if want := "Use this directory instead of the locked source <role> (family or design), given as role=dir; repeatable"; !strings.Contains(out, want) {
		t.Errorf("help lacks %q:\n%s", want, out)
	}
}

func TestUpdateHelpNamesTheEntries(t *testing.T) {
	code, out, errOut := docyard(t, "--help")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if want := "Move the named entries of docyard.lock (docyard, family, design, api:<name>)"; !strings.Contains(out, want) {
		t.Errorf("help lacks %q:\n%s", want, out)
	}
}

// A member's lock copies the root's version, so a lock without one is the
// root's to fix, whatever build wrote it.
func TestNoteUnversionedOnAMemberNamesTheRoot(t *testing.T) {
	var log bytes.Buffer
	noteUnversioned(&log, &deps.Result{Wrote: true, Lock: &lock.File{DocyardFollows: "family"}})
	if want := "run docyard update docyard in the root, push it, and run docyard update family"; !strings.Contains(log.String(), want) {
		t.Errorf("note %q lacks %q", log.String(), want)
	}
	log.Reset()
	noteUnversioned(&log, &deps.Result{Wrote: true, Lock: &lock.File{Docyard: "1.1.0", DocyardFollows: "family"}})
	if log.Len() != 0 {
		t.Errorf("note %q for a member's lock with a version", log.String())
	}
}

// A command that reads no lock refuses the flags about it,
// instead of ignoring them.
func TestCommandsRefuseLockFlagsTheyDoNotUse(t *testing.T) {
	root := checkedProject(t)
	dir := t.TempDir()
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"preview", "--source", "design=" + dir}, "docyard preview does not take --source; build, check, deploy, design preview, dev, lock, site export, and update do"},
		{[]string{"preview", "--lock", "x.lock"}, "docyard preview does not take --lock; build, check, deploy, design preview, dev, extract all, init, lock, site export, and update do"},
		{[]string{"preview", "--locked"}, "docyard preview does not take --locked; build, check, deploy, dev, and site export do"},
		// lock and update write the lock, so --locked would contradict them.
		{[]string{"lock", "--locked"}, "docyard lock does not take --locked; build, check, deploy, dev, and site export do"},
		{[]string{"update", "--locked"}, "docyard update does not take --locked; "},
		{[]string{"update", "family", "--locked"}, "docyard update does not take --locked; "},
		{[]string{"extract", "all", "--locked"}, "docyard extract all does not take --locked; "},
		{[]string{"design", "preview", "--locked"}, "docyard design preview does not take --locked"},
		{[]string{"extract", "python", "--lock", "x.lock"}, "docyard extract python does not take --lock"},
		{[]string{"extract", "all", "--source", "design=" + dir}, "docyard extract all does not take --source"},
		{[]string{"pypi", "build", "--locked"}, "docyard pypi build does not take --locked"},
		{[]string{"init", t.TempDir(), "--locked"}, "docyard init does not take --locked"},
		{[]string{"init", t.TempDir(), "--source", "design=" + dir}, "docyard init does not take --source"},
		{[]string{"schema", "--lock", "x.lock"}, "docyard schema does not take --lock"},
		{[]string{"versions", "--locked"}, "docyard versions does not take --locked"},
		{[]string{"diff", "a.json", "b.json", "--locked"}, "docyard diff does not take --locked"},
	} {
		args := append(tt.args, "--root", root)
		code, _, errOut := docyard(t, args...)
		if code != 1 || !strings.Contains(errOut, tt.want) {
			t.Errorf("%q: exit %d, want 1 and %q:\n%s", tt.args, code, tt.want, errOut)
		}
	}
}

// deploy --no-build outside locked mode completes the lock:
// it resolves a missing entry, and still makes no tree local.
func TestDeployWithoutBuildingWritesAMissingEntry(t *testing.T) {
	privateCache(t)
	root, src, r := gitDesignProject(t)
	put(t, root, "docyard.toml", "[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"\n")
	if code, _, errOut := docyard(t, "lock", "--root", root); code != 0 {
		t.Fatalf("lock: exit %d: %s", code, errOut)
	}
	put(t, root, "docyard.toml", "[site]\ndesign = \""+src+"\"\n[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"\n")
	cache := privateCache(t)
	code, _, errOut := docyard(t, "deploy", "--no-build", "--root", root)
	// It gets as far as publishing, which needs the built site.
	if code != 1 || !strings.Contains(errOut, "does not exist; build the site first") {
		t.Fatalf("exit %d, want the publish step's error:\n%s", code, errOut)
	}
	f, err := lock.Read(filepath.Join(root, lock.FileName))
	if err != nil {
		t.Fatal(err)
	}
	if e := f.Sources["design"]; e.Src != src || e.Commit != r.Head() {
		t.Errorf("the design entry is %+v, want %s at %s", e, src, r.Head())
	}
	if sources := filepath.Join(cache, "docyard", "sources"); exists(t, sources) {
		t.Errorf("deploy wrote %s", sources)
	}
}

// deploy --no-build publishes what is built: it checks the lock,
// but neither reads nor fetches the design's tree.
func TestDeployWithoutBuildingReadsNoTree(t *testing.T) {
	privateCache(t)
	root, src, _ := gitDesignProject(t)
	// Remote APIs from git and from a registry are pinned too,
	// and publishing fetches neither.
	api := gittest.New(t, map[string]string{"pets.yaml": spec})
	api.Tag(t, "v1")
	reg := sourcetest.New(t)
	reg.Point(t, &source.PyPIURL)
	reg.PyPIWheel(t, "demo", "1.0", map[string]string{"demo/__init__.py": ""})
	put(t, root, "docyard.toml", "[site]\ndesign = \""+src+"\"\n[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"\n\n"+
		"[[api]]\nlanguage = \"openapi\"\nname = \"pets\"\nsrc = \""+api.Src()+"@v1#pets.yaml\"\n\n"+
		"[[api]]\nlanguage = \"python\"\nsrc = \"pypi:demo@1.0\"\n")
	if code, _, errOut := docyard(t, "lock", "--root", root); code != 0 {
		t.Fatalf("lock: exit %d: %s", code, errOut)
	}
	if data := string(readFile(t, filepath.Join(root, "docyard.lock"))); !strings.Contains(data, `"api:pets"`) || !strings.Contains(data, `"api:demo"`) {
		t.Fatalf("the lock does not pin both APIs:\n%s", data)
	}
	requests := len(reg.Requests())
	cache := privateCache(t)
	git, log := failingGit(t)
	for _, extra := range [][]string{nil, {"--locked"}} {
		args := append([]string{"deploy", "--no-build", "--root", root, git}, extra...)
		code, _, errOut := docyard(t, args...)
		// It gets as far as publishing, which needs the built site.
		if code != 1 || !strings.Contains(errOut, "does not exist; build the site first") {
			t.Fatalf("%q: exit %d, want the publish step's error:\n%s", extra, code, errOut)
		}
	}
	noGitCalls(t, log)
	if sources := filepath.Join(cache, "docyard", "sources"); exists(t, sources) {
		t.Errorf("deploy wrote %s", sources)
	}
	if got := reg.Requests()[requests:]; len(got) != 0 {
		t.Errorf("deploy asked the registry for %q", got)
	}
}

// docyard lock pins a remote API, and extract all reads it at the pin
// after its tag moved.
func TestExtractAllReadsTheAPIPin(t *testing.T) {
	privateCache(t)
	r := gittest.New(t, map[string]string{"pets.yaml": strings.Replace(spec, "Pets", "Pinned pets", 1)})
	r.Tag(t, "v1")
	root := t.TempDir()
	put(t, root, "docyard.toml", "[[api]]\nlanguage = \"openapi\"\nname = \"pets\"\nsrc = \""+r.Src()+"@v1#pets.yaml\"\n")
	if code, _, errOut := docyard(t, "lock", "--root", root); code != 0 {
		t.Fatalf("lock: exit %d: %s", code, errOut)
	}
	if data := readFile(t, filepath.Join(root, "docyard.lock")); !strings.Contains(string(data), `"api:pets"`) {
		t.Fatalf("the lock does not pin api:pets:\n%s", data)
	}
	r.Commit(t, map[string]string{"pets.yaml": strings.Replace(spec, "Pets", "Moved pets", 1)})
	r.Tag(t, "v1")

	out := filepath.Join(t.TempDir(), "out")
	code, _, errOut := docyard(t, "extract", "all", "--root", root, "--out", out, "--no-cache")
	if code != 0 {
		t.Fatalf("extract all: exit %d: %s", code, errOut)
	}
	if data := string(readFile(t, filepath.Join(out, "pets.docs.json"))); !strings.Contains(data, "Pinned pets") || strings.Contains(data, "Moved pets") {
		t.Errorf("extract all did not read the pinned commit:\n%s", data)
	}
	if strings.Contains(errOut, "does not pin") {
		t.Errorf("extract all warned about a current pin:\n%s", errOut)
	}
}

// build, dev, and deploy extract a remote API at its pin: here the pinned
// commit holds no OpenAPI document, and the tag moved to one that does.
// Extraction comes before any Node work; a bun that fails at once keeps
// a build that got past extraction from installing anything.
func TestBuildCommandsExtractAtThePin(t *testing.T) {
	privateCache(t)
	bun := filepath.Join(t.TempDir(), "bun")
	if err := os.WriteFile(bun, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOCYARD_BUN", bun)
	r := gittest.New(t, map[string]string{"pets.yaml": "not: an openapi document\n"})
	r.Tag(t, "v1")
	pinned := r.Head()
	root := checkedProject(t)
	put(t, root, "docyard.toml", "[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"\n\n"+
		"[[api]]\nlanguage = \"openapi\"\nname = \"pets\"\nsrc = \""+r.Src()+"@v1#pets.yaml\"\n")
	if code, _, errOut := docyard(t, "lock", "--root", root); code != 0 {
		t.Fatalf("lock: exit %d: %s", code, errOut)
	}
	r.Commit(t, map[string]string{"pets.yaml": spec})
	r.Tag(t, "v1")

	for _, command := range []string{"build", "dev", "deploy"} {
		t.Run(command, func(t *testing.T) {
			code, _, errOut := docyard(t, command, "--root", root)
			if want := "docyard.lock pins api:pets at " + pinned; code != 1 || !strings.Contains(errOut, want) {
				t.Fatalf("exit %d, want a failure naming %q:\n%s", code, want, errOut)
			}
		})
	}
}

const (
	familyFavicon = "<svg id=\"root\"/>\n"
	familyMember  = "https://tue-p8n.github.io/deformops"
)

// familyProject makes a root repository, tagged root-v1, and a member of it
// at familyMember, and returns the member's directory, the root's src, and
// the repository.
func familyProject(t *testing.T) (root, src string, r *gittest.Repo) {
	t.Helper()
	files := map[string]string{
		"docyard.toml": "[site]\ntitle = \"P8N\"\nurl = \"https://tue-p8n.github.io\"\n" +
			"design = \"brand/DESIGN.md\"\nassets = \"public\"\nfavicon = \"/favicon.svg\"\n\n" +
			"[family]\nswitcher = true\n\n[family.bar]\nmark = \"P8N\"\nlabel = \"documentation\"\nsites = true\n\n" +
			"[[family.sites]]\nlabel = \"DeformOps\"\nurl = \"" + familyMember + "/\"\n",
		"docyard.lock":       "{\n  \"lockVersion\": 1,\n  \"sources\": {}\n}\n",
		"public/favicon.svg": familyFavicon,
	}
	for name, body := range designFiles {
		files[name] = body
	}
	r = gittest.New(t, files)
	r.Tag(t, "root-v1")
	src = r.Src() + "@root-v1"
	root = checkedProject(t)
	put(t, root, "docyard.toml", "[site]\ntitle = \"DeformOps\"\nurl = \""+familyMember+"\"\n\n[family]\nroot = \""+src+"\"\n")
	return root, src, r
}

func TestCheckPrintsWhatTheFamilyGave(t *testing.T) {
	privateCache(t)
	root, src, r := familyProject(t)
	code, out, errOut := docyard(t, "check", "--root", root, "--skip-tools")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	want := "family: " + src + " at " + r.Head()[:12] + "\n  site.design\n  site.favicon\n"
	if !strings.Contains(out, want) || !strings.Contains(out, "\n  family.bar\n") {
		t.Errorf("stdout lacks %q and a line for family.bar:\n%s", want, out)
	}
}

// A member's export holds the root's bar and favicon, taken from the source
// cache without running git.
func TestSiteExportOfAMember(t *testing.T) {
	privateCache(t)
	root, _, _ := familyProject(t)
	if code, _, errOut := docyard(t, "lock", "--root", root); code != 0 {
		t.Fatalf("lock: exit %d: %s", code, errOut)
	}
	git, log := failingGit(t)
	app := filepath.Join(t.TempDir(), "app")
	if code, _, errOut := docyard(t, "site", "export", app, "--root", root, git); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	noGitCalls(t, log)
	cfg := string(readFile(t, filepath.Join(app, "app", "app.config.ts")))
	for _, want := range []string{`"mark": "P8N"`, `"label": "documentation"`, `"url": "https://tue-p8n.github.io"`, `"to": "` + familyMember + `/"`} {
		if !strings.Contains(cfg, want) {
			t.Errorf("app.config.ts lacks %s:\n%s", want, cfg)
		}
	}
	if got := string(readFile(t, filepath.Join(app, "public", "favicon.svg"))); got != familyFavicon {
		t.Errorf("public/favicon.svg = %q, want the root's %q", got, familyFavicon)
	}
}

// A member's file at the root's favicon address, with other contents, stops
// the export; a site.favicon of the member's own leaves the root's alone.
func TestSiteExportRefusesAFaviconClash(t *testing.T) {
	privateCache(t)
	root, _, _ := familyProject(t)
	body := string(readFile(t, filepath.Join(root, "docyard.toml")))
	put(t, root, "docyard.toml", "[site]\nassets = \"assets\"\n"+strings.TrimPrefix(body, "[site]\n"))
	put(t, root, "assets/favicon.svg", "<svg id=\"own\"/>\n")
	if code, _, errOut := docyard(t, "lock", "--root", root); code != 0 {
		t.Fatalf("lock: exit %d: %s", code, errOut)
	}
	app := filepath.Join(t.TempDir(), "app")
	code, _, errOut := docyard(t, "site", "export", app, "--root", root)
	want := "site.favicon: the family's favicon /favicon.svg and site.assets/favicon.svg differ; " +
		"set site.favicon to use your own, or remove the file"
	if code != 1 || !strings.Contains(errOut, want) {
		t.Fatalf("exit %d, want 1 and %q:\n%s", code, want, errOut)
	}

	put(t, root, "docyard.toml", strings.Replace(string(readFile(t, filepath.Join(root, "docyard.toml"))),
		"assets = \"assets\"\n", "assets = \"assets\"\nfavicon = \"/favicon.svg\"\n", 1))
	if code, _, errOut := docyard(t, "site", "export", app, "--root", root); code != 0 {
		t.Fatalf("with its own site.favicon: exit %d: %s", code, errOut)
	}
	if got := string(readFile(t, filepath.Join(app, "public", "favicon.svg"))); got != "<svg id=\"own\"/>\n" {
		t.Errorf("public/favicon.svg = %q, want the member's own file", got)
	}
}

// failingBun makes bun a program that fails at once, so design preview
// --check stops at installing the application's dependencies, after it has
// written the application.
func failingBun(t *testing.T) {
	t.Helper()
	bun := filepath.Join(t.TempDir(), "bun")
	if err := os.WriteFile(bun, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOCYARD_BUN", bun)
}

// previewIn runs design preview --check of a preset in dir, with a bun that
// fails, and returns what it printed and the app.config.ts it wrote.
func previewIn(t *testing.T, dir string, args ...string) (errOut, appConfig string) {
	t.Helper()
	failingBun(t)
	chdir(t, dir)
	code, _, errOut := docyard(t, append([]string{"design", "preview", "chart", "--check"}, args...)...)
	if code != 1 || !strings.Contains(errOut, "install dependencies") {
		t.Fatalf("exit %d, want the install step to fail:\n%s", code, errOut)
	}
	cfg := readFile(t, filepath.Join(dir, ".docyard", "design-site", "app", "app.config.ts"))
	return errOut, string(cfg)
}

// design preview builds the specimen without the project's lock, also in
// CI: in a root, which shows its own family, it neither needs nor writes one.
func TestPreviewDesignIgnoresTheLock(t *testing.T) {
	privateCache(t)
	t.Setenv("CI", "true")
	root := checkedProject(t)
	put(t, root, "docyard.toml", "[site]\ntitle = \"P8N\"\nurl = \"https://tue-p8n.github.io\"\n\n"+
		"[family]\nswitcher = true\n\n[family.bar]\nmark = \"P8N\"\nlabel = \"documentation\"\nsites = true\n\n"+
		"[[family.sites]]\nlabel = \"DeformOps\"\nurl = \""+familyMember+"/\"\n")
	errOut, cfg := previewIn(t, root)
	if strings.Contains(errOut, "docyard.lock") {
		t.Errorf("it mentions the lock:\n%s", errOut)
	}
	if exists(t, filepath.Join(root, lock.FileName)) {
		t.Error("it wrote docyard.lock")
	}
	if !strings.Contains(cfg, `"mark": "P8N"`) {
		t.Errorf("app.config.ts lacks the root's bar:\n%s", cfg)
	}
}

// In a member, the specimen shows the root's bar and menu at the locked
// commit, from the source cache: no git runs and the lock stays as it is.
func TestPreviewDesignShowsTheMembersFamily(t *testing.T) {
	privateCache(t)
	root, _, _ := familyProject(t)
	if code, _, errOut := docyard(t, "lock", "--root", root); code != 0 {
		t.Fatalf("lock: exit %d: %s", code, errOut)
	}
	before := readFile(t, filepath.Join(root, lock.FileName))
	t.Setenv("CI", "true")
	git, log := failingGit(t)
	errOut, cfg := previewIn(t, root, git)
	if strings.Contains(errOut, "warning") {
		t.Errorf("it warned:\n%s", errOut)
	}
	for _, want := range []string{`"mark": "P8N"`, `"label": "documentation"`, `"to": "` + familyMember + `/"`} {
		if !strings.Contains(cfg, want) {
			t.Errorf("app.config.ts lacks %s:\n%s", want, cfg)
		}
	}
	noGitCalls(t, log)
	if after := readFile(t, filepath.Join(root, lock.FileName)); string(after) != string(before) {
		t.Errorf("the lock changed:\n%s", after)
	}
}

// --lock names the lock the member's view reads.
func TestPreviewDesignReadsTheLockTheFlagNames(t *testing.T) {
	privateCache(t)
	root, _, _ := familyProject(t)
	other := filepath.Join(t.TempDir(), "other.lock")
	if code, _, errOut := docyard(t, "lock", "--root", root, "--lock", other); code != 0 {
		t.Fatalf("lock: exit %d: %s", code, errOut)
	}
	_, cfg := previewIn(t, root, "--lock", other)
	if !strings.Contains(cfg, `"mark": "P8N"`) {
		t.Errorf("app.config.ts lacks the root's bar:\n%s", cfg)
	}
}

// A member whose family cannot be shown still gets its specimen, as a
// standalone site, and a warning that says why, and its lock is not written.
func TestPreviewDesignWarnsWhenTheFamilyCannotBeShown(t *testing.T) {
	privateCache(t)
	root, _, _ := familyProject(t)
	errOut, cfg := previewIn(t, root)
	want := "docyard: warning: the family's bar is not shown (docyard.lock is missing; run docyard lock); showing no family\n"
	if !strings.Contains(errOut, want) {
		t.Errorf("stderr lacks %q:\n%s", want, errOut)
	}
	if strings.Contains(cfg, `"network"`) || strings.Contains(cfg, `"sites"`) {
		t.Errorf("app.config.ts has a family's bar or menu:\n%s", cfg)
	}
	if exists(t, filepath.Join(root, lock.FileName)) {
		t.Error("it wrote docyard.lock")
	}
}

// Outside any project, design preview shows no family and warns of nothing.
func TestPreviewDesignOutsideAProject(t *testing.T) {
	dir := t.TempDir()
	errOut, cfg := previewIn(t, dir)
	if strings.Contains(errOut, "warning") {
		t.Errorf("it warned:\n%s", errOut)
	}
	if strings.Contains(cfg, `"network"`) || strings.Contains(cfg, `"sites"`) {
		t.Errorf("app.config.ts has a family's bar or menu:\n%s", cfg)
	}
}

// In a project without [family], design preview shows no family.
func TestPreviewDesignOfAProjectWithoutAFamily(t *testing.T) {
	root := checkedProject(t)
	put(t, root, "docyard.toml", "[site]\ntitle = \"Alone\"\n")
	errOut, cfg := previewIn(t, root)
	if strings.Contains(errOut, "warning") {
		t.Errorf("it warned:\n%s", errOut)
	}
	if strings.Contains(cfg, `"network"`) || strings.Contains(cfg, `"sites"`) {
		t.Errorf("app.config.ts has a family's bar or menu:\n%s", cfg)
	}
}

// previewFails runs design preview --check of a preset in dir, with a bun
// that fails, and wants it to fail with want before the install step.
func previewFails(t *testing.T, dir, want string, args ...string) {
	t.Helper()
	failingBun(t)
	chdir(t, dir)
	code, _, errOut := docyard(t, append([]string{"design", "preview", "chart", "--check"}, args...)...)
	if code != 1 || !strings.Contains(errOut, want) || strings.Contains(errOut, "install dependencies") {
		t.Fatalf("exit %d, want 1 and %q before the install step:\n%s", code, want, errOut)
	}
}

// A --source with no tree to replace is an error, as in build and dev,
// not a warning over a specimen built without it.
func TestPreviewDesignRefusesASourceWithoutATree(t *testing.T) {
	privateCache(t)
	dir := t.TempDir()
	t.Run("design", func(t *testing.T) {
		root, _, _ := familyProject(t)
		if code, _, errOut := docyard(t, "lock", "--root", root); code != 0 {
			t.Fatalf("lock: exit %d: %s", code, errOut)
		}
		previewFails(t, root, "--source design: design preview shows the design it is given, not site.design, so there is no tree to replace",
			"--source", "design="+dir)
	})
	t.Run("family of a root", func(t *testing.T) {
		root := checkedProject(t)
		put(t, root, "docyard.toml", "[site]\ntitle = \"P8N\"\nurl = \"https://tue-p8n.github.io\"\n\n"+
			"[family.bar]\nmark = \"P8N\"\n\n[[family.sites]]\nlabel = \"DeformOps\"\nurl = \""+familyMember+"/\"\n")
		previewFails(t, root, "--source family: the site names no family.root, so there is no tree to replace",
			"--source", "family="+dir)
	})
	t.Run("family outside a project", func(t *testing.T) {
		previewFails(t, t.TempDir(), "--source family: no docyard.toml was found, so there is no tree to replace",
			"--source", "family="+dir)
	})
}

// A --root or --config that names no configuration is an error.
func TestPreviewDesignNeedsTheProjectItIsGiven(t *testing.T) {
	empty := t.TempDir()
	previewFails(t, t.TempDir(), "no docyard.toml in "+empty, "--root", empty)
	missing := filepath.Join(t.TempDir(), "docyard.toml")
	previewFails(t, t.TempDir(), missing, "--config", missing)
}

// A docyard.toml found from the working directory that cannot be read is a
// warning that says nothing of the project's family, which nothing shows it
// has; the specimen shows no family.
func TestPreviewDesignWarnsWhenItCannotReadTheProject(t *testing.T) {
	root := checkedProject(t)
	put(t, root, "docyard.toml", "[site]\nnot_a_key = 1\n")
	errOut, cfg := previewIn(t, root)
	if !strings.Contains(errOut, "docyard: warning: docyard.toml could not be read (") ||
		!strings.Contains(errOut, "not_a_key") || !strings.Contains(errOut, "); showing no family\n") {
		t.Errorf("stderr lacks the warning:\n%s", errOut)
	}
	if strings.Contains(errOut, "family's bar") {
		t.Errorf("the warning speaks of the family's bar:\n%s", errOut)
	}
	if strings.Contains(cfg, `"network"`) || strings.Contains(cfg, `"sites"`) {
		t.Errorf("app.config.ts has a family's bar or menu:\n%s", cfg)
	}
}

// A project whose route rules do not fit its files still shows its family:
// the rules do not matter to the specimen.
func TestPreviewDesignShowsTheFamilyDespiteTheRouteRules(t *testing.T) {
	root := checkedProject(t)
	put(t, root, "docyard.toml", "[site]\ntitle = \"P8N\"\nurl = \"https://tue-p8n.github.io\"\n\n"+
		"[render.route_rules.\"/guide/**\"]\nprerender = false\n\n"+
		"[family.bar]\nmark = \"P8N\"\n\n[[family.sites]]\nlabel = \"DeformOps\"\nurl = \""+familyMember+"/\"\n")
	put(t, root, "docs/guide.md", "# Guide\n")
	errOut, cfg := previewIn(t, root)
	if strings.Contains(errOut, "warning") {
		t.Errorf("it warned:\n%s", errOut)
	}
	if !strings.Contains(cfg, `"mark": "P8N"`) {
		t.Errorf("app.config.ts lacks the root's bar:\n%s", cfg)
	}
}

// A --config that names a file which fails to load is an error, as one
// that names no file is.
func TestPreviewDesignNeedsTheConfigurationItIsGivenToLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "docyard.toml")
	put(t, filepath.Dir(path), "docyard.toml", "[site]\nnot_a_key = 1\n")
	previewFails(t, t.TempDir(), "not_a_key", "--config", path)
}

// Without a design argument, --root takes the design from the project it
// names, as it takes the family, not from the working directory.
func TestPreviewDesignTakesTheDefaultDesignFromTheRoot(t *testing.T) {
	root := checkedProject(t)
	put(t, root, "DESIGN.md", "# Brand\n")
	failingBun(t)
	chdir(t, t.TempDir())
	code, _, errOut := docyard(t, "design", "preview", "--check", "--root", root)
	if code != 1 || !strings.Contains(errOut, "install dependencies") {
		t.Fatalf("exit %d, want the install step to fail:\n%s", code, errOut)
	}
}
