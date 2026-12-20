package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

const spec = `openapi: "3.0.0"
info: { title: Pets, version: "1.0.0" }
paths:
  /pets:
    get: { summary: List pets, responses: { "200": { description: ok } } }
`

// TestMain runs the tests the same under GitHub Actions as elsewhere:
// CI there would make every build command locked.
// HOME and XDG_CACHE_HOME point at a directory of the run,
// so no test reads or writes the user's caches.
func TestMain(m *testing.M) {
	os.Unsetenv("CI")
	os.Unsetenv("DOCYARD_LOCK")
	home, err := os.MkdirTemp("", "docyard-cli-home-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Setenv("HOME", home)
	os.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

func put(t *testing.T, root, name, body string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// docyard runs one command line the way the program does.
func docyard(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestHelpListsTheCommands(t *testing.T) {
	code, out, errOut := docyard(t, "--help")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	for _, name := range []string{"build", "check", "deploy", "dev", "diff", "extract", "init", "lock", "preview", "pypi", "schema", "site", "update", "versions"} {
		// Cobra lists each command on its own line, indented by two spaces;
		// "lock" alone would also match the --lock flag.
		if !strings.Contains(out, "\n  "+name+" ") {
			t.Errorf("help does not list %q:\n%s", name, out)
		}
	}
}

func TestSchemaPrintsTheSchema(t *testing.T) {
	code, out, errOut := docyard(t, "schema")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if strings.TrimSpace(out) != strings.TrimSpace(string(config.Schema())) {
		t.Error("schema output differs from the embedded schema")
	}
}

func TestSchemaDocsPrintsTheDocsFileSchema(t *testing.T) {
	code, out, errOut := docyard(t, "schema", "--docs")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if strings.TrimSpace(out) != strings.TrimSpace(string(schema.JSONSchema())) {
		t.Error("schema --docs output differs from the embedded docs schema")
	}
}

func TestExtractAllReadsTheProject(t *testing.T) {
	root := t.TempDir()
	put(t, root, "api/pets.yaml", spec)
	put(t, root, "docyard.toml", "[[api]]\nlanguage = \"openapi\"\nname = \"pets\"\nsrc = \"api/pets.yaml\"\n")
	out := filepath.Join(t.TempDir(), "json")

	code, _, errOut := docyard(t, "extract", "all", "--root", root, "--out", out)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(out, "pets.docs.json")); err != nil {
		t.Errorf("no extracted JSON: %v", err)
	}
	// The theme mounts the raw spec, so it travels with the JSON.
	if _, err := os.Stat(filepath.Join(out, "pets.openapi.yaml")); err != nil {
		t.Errorf("spec not written beside the JSON: %v", err)
	}
}

func TestExtractAllResolvesPathsAgainstTheRootNotTheFile(t *testing.T) {
	root, elsewhere := t.TempDir(), t.TempDir()
	put(t, root, "pets.yaml", spec)
	put(t, elsewhere, "settings.toml", "[[api]]\nlanguage = \"openapi\"\nsrc = \"pets.yaml\"\n")
	t.Setenv("DOCYARD_CONFIG", filepath.Join(elsewhere, "settings.toml"))
	t.Setenv("DOCYARD_ROOT", root)

	code, _, errOut := docyard(t, "extract", "all")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(root, "docyard", "pets.docs.json")); err != nil {
		t.Errorf("default output should be under the root: %v", err)
	}
}

func TestPypiBuildWritesTheIndexUnderTheRoot(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", `[python]
packages = [{ name = "mylib", prebuilt = [{ filename = "mylib-1.0.0-py3-none-any.whl", url = "https://example.org/w.whl", sha256 = "`+strings.Repeat("ab", 32)+`" }] }]
`)
	code, _, errOut := docyard(t, "pypi", "build", "--root", root)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	page, err := os.ReadFile(filepath.Join(root, "simple", "mylib", "index.html"))
	if err != nil || !strings.Contains(string(page), "https://example.org/w.whl") {
		t.Errorf("index page missing the artifact: %v\n%s", err, page)
	}
}

func TestCheckReportsMissingDirectoriesAndSources(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", `[site]
assets = "public"
[[api]]
language = "python"
src = "src/mypkg"
`)
	code, _, errOut := docyard(t, "check", "--root", root, "--skip-tools")
	if code == 0 {
		t.Fatal("check passed on a project with nothing in it")
	}
	for _, want := range []string{"site.content", "site.assets", "api[0].src"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("report does not mention %s:\n%s", want, errOut)
		}
	}
}

func TestCheckReportsRouteRulesAmongTheOtherProblems(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", `[site]
assets = "public"
[render.route_rules."/guide/**"]
prerender = false
`)
	put(t, root, "docs/guide.md", "# Guide\n")
	code, _, errOut := docyard(t, "check", "--root", root, "--skip-tools")
	if code == 0 {
		t.Fatal("check passed")
	}
	for _, want := range []string{`render.route_rules: "/guide/**"`, `matches the page "/guide"`, "site.assets"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("report does not mention %s:\n%s", want, errOut)
		}
	}
	if n := strings.Count(errOut, "docyard.toml"); n != 1 {
		t.Errorf("the file is named %d times:\n%s", n, errOut)
	}
}

func TestCheckRejectsTheRemovedCenteredHero(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", "")
	put(t, root, "docs/index.md", "---\nhero:\n  variant: centered\n---\n")
	code, _, errOut := docyard(t, "check", "--root", root, "--skip-tools")
	if code == 0 || !strings.Contains(errOut, `use "standard"`) {
		t.Fatalf("exit %d, want a report that names the standard layout:\n%s", code, errOut)
	}
}

func TestCheckPassesOnACompleteProject(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", "")
	put(t, root, "docs/index.md", "# Hi\n")
	code, out, errOut := docyard(t, "check", "--root", root, "--skip-tools")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !strings.Contains(out, "ok") {
		t.Errorf("no confirmation printed: %q", out)
	}
}

func TestErrorsArePrintedOnce(t *testing.T) {
	code, _, errOut := docyard(t, "check", "--root", t.TempDir())
	if code == 0 {
		t.Fatal("want failure without a config file")
	}
	if n := strings.Count(errOut, "docyard.toml"); n != 1 {
		t.Errorf("error printed %d times:\n%s", n, errOut)
	}
}

func TestSiteExportWritesTheApplication(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", "[site]\ntitle = \"Exported\"\n")
	put(t, root, "docs/index.md", "# Hi\n")
	putLock(t, root)
	dir := filepath.Join(t.TempDir(), "app")

	code, _, errOut := docyard(t, "site", "export", dir, "--root", root)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	for _, name := range []string{"package.json", "bun.lock", "theme/nuxt.config.ts", "app/app.config.ts"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("missing %s", name)
		}
	}
}

func TestCheckReportsMissingTools(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", "[[api]]\nlanguage = \"python\"\nsrc = \"docs\"\n")
	put(t, root, "docs/index.md", "# Hi\n")
	t.Setenv("PATH", t.TempDir())

	code, _, errOut := docyard(t, "check", "--root", root)
	if code == 0 {
		t.Fatal("check passed with no tools on PATH")
	}
	for _, want := range []string{"bun", "node", "griffe"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("report does not mention %s:\n%s", want, errOut)
		}
	}
}

// Node with npm is enough: npm fetches the Bun that installs the site's
// dependencies, so a missing bun is not a problem then.
func TestCheckAcceptsNpmInPlaceOfBun(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("stand-in tools are shell scripts")
	}
	root, tools := t.TempDir(), t.TempDir()
	put(t, root, "docyard.toml", "")
	put(t, root, "docs/index.md", "# Hi\n")
	for name, body := range map[string]string{"npm": "#!/bin/sh\necho 11.0.0\n", "node": "#!/bin/sh\necho v24.1.0\n"} {
		if err := os.WriteFile(filepath.Join(tools, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", tools)
	code, _, errOut := docyard(t, "check", "--root", root)
	if code != 0 {
		t.Errorf("exit %d: %s", code, errOut)
	}
}

// A program's location is given per machine: by a flag, or by an environment
// variable that the flag overrides.
func TestCheckUsesTheProgramsGivenByFlagAndEnvironment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("stand-in tools are shell scripts")
	}
	root, tools := t.TempDir(), t.TempDir()
	put(t, root, "docyard.toml", "")
	put(t, root, "docs/index.md", "# Hi\n")
	for name, body := range map[string]string{
		"my-npm":   "#!/bin/sh\necho 11.0.0\n",
		"node-new": "#!/bin/sh\necho v24.1.0\n",
		"node-old": "#!/bin/sh\necho v18.0.0\n",
	} {
		if err := os.WriteFile(filepath.Join(tools, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Nothing on PATH: every program has to come from a flag or a variable.
	t.Setenv("PATH", t.TempDir())
	t.Setenv("DOCYARD_NPM", filepath.Join(tools, "my-npm"))
	t.Setenv("DOCYARD_NODE", filepath.Join(tools, "node-old"))

	code, _, errOut := docyard(t, "check", "--root", root)
	if code == 0 || !strings.Contains(errOut, "v18.0.0") {
		t.Errorf("the environment's node was not used: exit %d: %s", code, errOut)
	}
	code, _, errOut = docyard(t, "check", "--root", root, "--node", filepath.Join(tools, "node-new"))
	if code != 0 {
		t.Errorf("the flag did not override the environment: exit %d: %s", code, errOut)
	}
	code, _, errOut = docyard(t, "check", "--root", root, "--node", filepath.Join(tools, "absent"))
	if code == 0 || !strings.Contains(errOut, "--node") {
		t.Errorf("a missing program was accepted: exit %d: %s", code, errOut)
	}
}

func TestCheckRejectsAnOldNode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("stand-in tools are shell scripts")
	}
	root, tools := t.TempDir(), t.TempDir()
	put(t, root, "docyard.toml", "")
	put(t, root, "docs/index.md", "# Hi\n")
	for name, body := range map[string]string{"bun": "#!/bin/sh\necho 1.3.0\n", "node": "#!/bin/sh\necho v18.20.0\n"} {
		if err := os.WriteFile(filepath.Join(tools, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", tools)
	code, _, errOut := docyard(t, "check", "--root", root)
	if code == 0 || !strings.Contains(errOut, "v18.20.0") {
		t.Errorf("exit %d: %s", code, errOut)
	}
}

func TestCheckReportsAMisspelledDesign(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", "[site]\ndesign = \"bouy\"\n")
	put(t, root, "docs/index.md", "# Hi\n")
	code, _, errOut := docyard(t, "check", "--root", root, "--skip-tools")
	if code == 0 || !strings.Contains(errOut, "site.design") {
		t.Errorf("exit %d: %s", code, errOut)
	}
}

// A project with its own Nuxt app at its root keeps its content there, so
// there need be no docs directory.
func TestCheckPassesForANuxtAppAtTheRoot(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", "[site]\nnuxt_project = \".\"\n")
	code, _, errOut := docyard(t, "check", "--root", root, "--skip-tools")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}

// chdir changes the working directory for the rest of the test. The working
// directory is shared by the whole process, so a test that uses it must not
// call t.Parallel.
func chdir(t *testing.T, dir string) {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
}
