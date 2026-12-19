package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/version"
	"gopkg.in/yaml.v3"
)

func workflow(t *testing.T, toml, ci string) string {
	t.Helper()
	root := t.TempDir()
	put(t, root, "docyard.toml", toml)
	code, _, errOut := docyard(t, "init", root, "--ci", ci)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	b, err := os.ReadFile(filepath.Join(root, ".github/workflows/docs.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestInitWritesWorkflows(t *testing.T) {
	has := func(t *testing.T, s string, wants ...string) {
		t.Helper()
		for _, want := range wants {
			if !strings.Contains(s, want) {
				t.Errorf("workflow lacks %q:\n%s", want, s)
			}
		}
	}
	t.Run("github pages of the same repository", func(t *testing.T) {
		s := workflow(t, "[site]\noutput = \"public\"\n", "github-pages")
		has(t, s, "actions/upload-pages-artifact", "path: public", "actions/deploy-pages", "docyard build")
		if strings.Contains(s, "docyard deploy") || strings.Contains(s, "fetch-depth") || strings.Contains(s, "griffe") {
			t.Errorf("unneeded steps:\n%s", s)
		}
	})
	t.Run("another repository", func(t *testing.T) {
		s := workflow(t, "[deploy]\nprovider = \"github-pages\"\nrepository = \"o/r\"\nbranch = \"main\"\n", "github-pages")
		has(t, s, "PAGES_DEPLOY_KEY", "docyard deploy")
		if strings.Contains(s, "upload-pages-artifact") {
			t.Errorf("uses the Pages actions for another repository:\n%s", s)
		}
	})
	t.Run("cloudflare with versions and python", func(t *testing.T) {
		s := workflow(t, "[[api]]\nlanguage = \"python\"\nsrc = \"x\"\n[versions]\n[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"\n", "cloudflare-pages")
		// Past versions come from tags, which a shallow checkout lacks.
		has(t, s, "CLOUDFLARE_API_TOKEN", "docyard deploy", "fetch-depth: 0", "griffe")
		// A static site renders its social images while building, and signs none.
		if strings.Contains(s, "NUXT_OG_IMAGE_SECRET") {
			t.Errorf("passes a signing secret a static site does not use:\n%s", s)
		}
	})
	t.Run("cloudflare rendering social images on request", func(t *testing.T) {
		s := workflow(t, "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-pages\"\nog_images = true\n[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"\n", "cloudflare-pages")
		has(t, s, "NUXT_OG_IMAGE_SECRET: ${{ secrets.NUXT_OG_IMAGE_SECRET }}")
	})
}

// GitHub runs actions that target Node.js 20 on Node.js 24 and warns about
// each one; these are the first releases of each action that target Node.js
// 24.
func TestInitWorkflowActionsTargetNode24(t *testing.T) {
	want := map[string]string{
		"actions/checkout":              "v7",
		"oven-sh/setup-bun":             "v2",
		"actions/setup-node":            "v7",
		"astral-sh/setup-uv":            "v10.4.2",
		"actions/upload-pages-artifact": "v5",
		"actions/deploy-pages":          "v5",
	}
	s := workflow(t, "[[python.packages]]\nname = \"p\"\nsrc = \"p\"\n", "github-pages")
	seen := map[string]bool{}
	for _, line := range strings.Split(s, "\n") {
		_, uses, ok := strings.Cut(line, "uses: ")
		if !ok {
			continue
		}
		name, version, _ := strings.Cut(strings.TrimSpace(uses), "@")
		seen[name] = true
		if want[name] != version {
			t.Errorf("%s@%s, want @%s", name, version, want[name])
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("the workflow does not use %s:\n%s", name, s)
		}
	}
}

// TypeScript 7 does not offer the compiler API the extractor reads.
func TestInitWorkflowPinsTypeScript5(t *testing.T) {
	s := workflow(t, "[[api]]\nlanguage = \"typescript\"\nsrc = \"x\"\n", "github-pages")
	if !strings.Contains(s, "npm install --global typescript@5") {
		t.Errorf("unpinned TypeScript:\n%s", s)
	}
}

// configOf loads a configuration from its TOML text.
func configOf(t *testing.T, toml string) *config.Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "docyard.toml")
	if err := os.WriteFile(path, []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// parsed is the YAML document of a workflow; the test fails when it is not
// YAML.
func parsed(t *testing.T, s string) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(s), &doc); err != nil {
		t.Fatalf("not YAML: %v\n%s", err, s)
	}
	return doc
}

// stepsOf are the steps of the build job of a workflow.
func stepsOf(t *testing.T, s string) []map[string]any {
	t.Helper()
	return jobSteps(t, s, "build")
}

// jobSteps are the steps of the named job of a workflow.
func jobSteps(t *testing.T, s, job string) []map[string]any {
	t.Helper()
	jobs, _ := parsed(t, s)["jobs"].(map[string]any)
	one, _ := jobs[job].(map[string]any)
	list, _ := one["steps"].([]any)
	if len(list) == 0 {
		t.Fatalf("the %s job has no steps:\n%s", job, s)
	}
	var steps []map[string]any
	for _, item := range list {
		step, _ := item.(map[string]any)
		steps = append(steps, step)
	}
	return steps
}

// stepIndex is where the first step satisfying match is, or -1.
func stepIndex(steps []map[string]any, match func(map[string]any) bool) int {
	for i, step := range steps {
		if match(step) {
			return i
		}
	}
	return -1
}

func runs(want string) func(map[string]any) bool {
	return func(step map[string]any) bool {
		run, _ := step["run"].(string)
		return strings.Contains(run, want)
	}
}

const standalone = "[site]\nurl = \"https://x.example/\"\n"
const member = standalone + "[family]\nroot = \"git+https://github.com/o/o.github.io\"\n"

func TestWorkflowInstallsTheLockedVersion(t *testing.T) {
	// A release build writes the same workflow as a development build: the
	// version comes from the lock when the workflow runs.
	old := version.Version
	version.Version = "9.8.7"
	t.Cleanup(func() { version.Version = old })
	s := workflowFor(configOf(t, standalone), "github-pages")
	for _, want := range []string{
		`jq -r '.docyard // empty' docyard.lock`,
		`bun add --global "docyard@$version"`,
		"::error::docyard.lock names no Docyard version; run docyard update docyard with a release and commit it",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("the workflow lacks %q:\n%s", want, s)
		}
	}
	if regexp.MustCompile(`docyard@\d`).MatchString(s) || strings.Contains(s, "9.8.7") {
		t.Errorf("the workflow names a version of its own:\n%s", s)
	}
	if strings.Contains(s, "repository:") {
		t.Errorf("the workflow checks out another repository:\n%s", s)
	}
	steps := stepsOf(t, s)
	install := stepIndex(steps, runs(`bun add --global "docyard@$version"`))
	if install < 0 {
		t.Fatalf("no install step:\n%s", s)
	}
	if steps[install]["name"] != "Install the Docyard version docyard.lock names" {
		t.Errorf("the install step is %v", steps[install])
	}
}

func TestWorkflowGivesGitATokenWhenOneExists(t *testing.T) {
	for _, ci := range []string{"github-pages", "cloudflare-pages"} {
		t.Run(ci, func(t *testing.T) {
			toml := standalone
			if ci == "cloudflare-pages" {
				toml += "[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"\n"
			}
			s := workflowFor(configOf(t, toml), ci)
			steps := stepsOf(t, s)
			give := stepIndex(steps, func(step map[string]any) bool {
				return step["name"] == "Give Git read access to private sources"
			})
			if give < 0 {
				t.Fatalf("no credential step:\n%s", s)
			}
			// Only this step sees the token. Its env is not visible to its
			// if:, so its script checks for the token itself.
			env, _ := steps[give]["env"].(map[string]any)
			if env["DOCYARD_GIT_TOKEN"] != "${{ secrets.DOCYARD_GIT_TOKEN }}" {
				t.Errorf("the credential step's env is %v", env)
			}
			if cond, ok := steps[give]["if"]; ok {
				t.Errorf("the credential step has the condition %v", cond)
			}
			run, _ := steps[give]["run"].(string)
			want := "if [ -n \"$DOCYARD_GIT_TOKEN\" ]; then\n" +
				`  git config --global url."https://x-access-token:${DOCYARD_GIT_TOKEN}@github.com/".insteadOf "https://github.com/"` + "\n" +
				"fi\n"
			if run != want {
				t.Errorf("the credential step runs %q, want %q", run, want)
			}
			build1 := stepIndex(steps, runs("docyard build"))
			if ci != "github-pages" {
				build1 = stepIndex(steps, runs("docyard deploy"))
			}
			if build1 < 0 || give > build1 {
				t.Errorf("the credential step (%d) does not come before the build or deploy step (%d)", give, build1)
			}
			// The comment names the secret and says public sites need nothing.
			for _, want := range []string{"DOCYARD_GIT_TOKEN", "fine-grained", "family root", "Public sites need nothing"} {
				if !strings.Contains(s, want) {
					t.Errorf("the workflow does not explain %q:\n%s", want, s)
				}
			}
		})
	}
}

func TestWorkflowParsesForEveryProvider(t *testing.T) {
	cases := []struct{ name, toml, ci string }{
		{"github pages", standalone, "github-pages"},
		{"github pages elsewhere", standalone + "[deploy]\nprovider = \"github-pages\"\nrepository = \"o/r\"\nbranch = \"main\"\n", "github-pages"},
		{"cloudflare pages", standalone + "[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"\n", "cloudflare-pages"},
		{"cloudflare workers", standalone + "[deploy]\nprovider = \"cloudflare-workers\"\nproject_name = \"p\"\n", "cloudflare-workers"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := workflowFor(configOf(t, c.toml), c.ci)
			parsed(t, s)
			if len(stepsOf(t, s)) < 4 {
				t.Errorf("too few steps:\n%s", s)
			}
		})
	}
}

// A member's workflow differs from a site's only in the fix its install step
// names for a lock without a version: the member's version is the root's, so
// docyard update docyard fails there.
func TestWorkflowOfAMemberIsTheSame(t *testing.T) {
	site := workflowFor(configOf(t, standalone), "github-pages")
	one := workflowFor(configOf(t, member), "github-pages")
	if strings.Contains(one, "run docyard update docyard with a release and commit it") {
		t.Errorf("the member is told to update its own version:\n%s", one)
	}
	want := `echo "::error::docyard.lock names no Docyard version; run docyard update docyard in the root with a release, push it, run docyard update family, and commit the lock"`
	if !strings.Contains(one, want) {
		t.Errorf("the member's workflow lacks %q:\n%s", want, one)
	}
	lines := func(s string) []string {
		var out []string
		for _, line := range strings.Split(s, "\n") {
			if !strings.Contains(line, "::error::") {
				out = append(out, line)
			}
		}
		return out
	}
	if a, b := strings.Join(lines(site), "\n"), strings.Join(lines(one), "\n"); a != b {
		t.Errorf("a member's workflow differs beyond the message:\n%s\n---\n%s", site, one)
	}
	parsed(t, one)
}

// No job hands the token to every step: third-party actions and package
// install scripts would see it in their environment.
func TestWorkflowKeepsTheTokenOutOfJobEnv(t *testing.T) {
	cases := []struct{ name, toml, ci string }{
		{"github pages", standalone, "github-pages"},
		{"github pages elsewhere", standalone + "[deploy]\nprovider = \"github-pages\"\nrepository = \"o/r\"\nbranch = \"main\"\n", "github-pages"},
		{"cloudflare pages", standalone + "[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"\n", "cloudflare-pages"},
		{"member", member, "github-pages"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			noTokenInJobEnv(t, workflowFor(configOf(t, c.toml), c.ci))
		})
	}
}

// noTokenInJobEnv fails the test when the workflow or one of its jobs sets
// DOCYARD_GIT_TOKEN in its env.
func noTokenInJobEnv(t *testing.T, s string) {
	t.Helper()
	doc := parsed(t, s)
	if env, _ := doc["env"].(map[string]any); env["DOCYARD_GIT_TOKEN"] != nil {
		t.Errorf("the workflow's env holds the token:\n%s", s)
	}
	jobs, _ := doc["jobs"].(map[string]any)
	for name, job := range jobs {
		env, _ := job.(map[string]any)["env"].(map[string]any)
		if env["DOCYARD_GIT_TOKEN"] != nil {
			t.Errorf("the %s job's env holds the token:\n%s", name, s)
		}
	}
}

// A lock that is missing or not JSON fails the install step with an error
// that names the file, before jq reads it.
func TestWorkflowNamesAMissingOrBrokenLock(t *testing.T) {
	s := workflowFor(configOf(t, standalone), "github-pages")
	steps := stepsOf(t, s)
	install := stepIndex(steps, runs(`bun add --global "docyard@$version"`))
	if install < 0 {
		t.Fatalf("no install step:\n%s", s)
	}
	run, _ := steps[install]["run"].(string)
	missing := strings.Index(run, `if [ ! -f docyard.lock ]; then`+"\n"+`  echo "::error::docyard.lock is missing; run docyard lock and commit it"`)
	broken := strings.Index(run, `if ! jq empty docyard.lock >/dev/null 2>&1; then`+"\n"+`  echo "::error::docyard.lock is not JSON; run docyard lock and commit it"`)
	read := strings.Index(run, `jq -r '.docyard // empty' docyard.lock`)
	if missing < 0 || broken < 0 || read < 0 || !(missing < broken && broken < read) {
		t.Errorf("the install step does not check for the lock, then its JSON, then read it:\n%s", run)
	}
}
