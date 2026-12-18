package cli

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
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

// docyard lock and docyard update write the file even when a build would be locked.
func TestLockAndUpdateIgnoreLockedMode(t *testing.T) {
	t.Setenv("CI", "true")
	for _, command := range []string{"lock", "update"} {
		t.Run(command, func(t *testing.T) {
			root := checkedProject(t)
			code, _, errOut := docyard(t, command, "--root", root, "--locked")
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
	// whatever --lock or DOCYARD_LOCK say.
	elsewhere := filepath.Join(t.TempDir(), "elsewhere.lock")
	t.Setenv("DOCYARD_LOCK", elsewhere)
	code, _, errOut := docyard(t, "init", dir, "--lock", elsewhere)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !exists(t, filepath.Join(dir, "docyard.lock")) {
		t.Fatal("no docyard.lock in the new project")
	}
	if exists(t, elsewhere) {
		t.Fatal("init wrote the lock --lock names")
	}
	want := "docyard: this is a development build, so docyard.lock names no Docyard version; " +
		"CI fails until a release runs docyard update docyard\n"
	if !strings.Contains(errOut, want) {
		t.Errorf("stderr lacks %q:\n%s", want, errOut)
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
