package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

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

// isRun matches the step whose whole command is want.
func isRun(want string) func(map[string]any) bool {
	return func(step map[string]any) bool {
		run, _ := step["run"].(string)
		return strings.TrimSuffix(run, "\n") == want
	}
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
			// The comment names the secret, says public sites need nothing,
			// and says where the token stays after the step.
			for _, want := range []string{"DOCYARD_GIT_TOKEN", "fine-grained", "family root", "Public sites need nothing", tokenStays} {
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

// updateSteps are the steps of the update workflow of a configuration.
func updateSteps(t *testing.T, s string) []map[string]any {
	t.Helper()
	return jobSteps(t, s, "update")
}

// named matches the step with the given name.
func named(name string) func(map[string]any) bool {
	return func(step map[string]any) bool { return step["name"] == name }
}

const movedCond = "steps.lock.outputs.moved == 'true'"

func TestUpdateWorkflowOfARootInstallsTheLatest(t *testing.T) {
	root := standalone + "[family]\n[[family.sites]]\nurl = \"https://x.example/a/\"\nlabel = \"A\"\n"
	for name, toml := range map[string]string{"standalone": standalone, "root": root} {
		t.Run(name, func(t *testing.T) {
			s := updateWorkflowFor(configOf(t, toml), "github-pages")
			doc := parsed(t, s)
			for _, want := range []string{
				"bun add --global docyard@latest",
				"docyard update",
				`cron: "17 5 * * 1"`,
				"pull-requests: write",
				`"Allow GitHub Actions to create and approve pull requests"`,
				"# The workflow replaces the branch docyard-update on every run; do not commit to it.\n",
				"(Settings, Actions, General, Workflow permissions)",
				"A pull request opened with GITHUB_TOKEN starts no other workflow",
			} {
				if !strings.Contains(s, want) {
					t.Errorf("the update workflow lacks %q:\n%s", want, s)
				}
			}
			on, _ := doc["on"].(map[string]any)
			if _, ok := on["workflow_dispatch"]; !ok {
				t.Errorf("the update workflow cannot be run by hand: %v", on)
			}
			perms, _ := doc["permissions"].(map[string]any)
			if perms["contents"] != "write" || perms["pull-requests"] != "write" {
				t.Errorf("permissions are %v", perms)
			}
			steps := updateSteps(t, s)
			latest := stepIndex(steps, runs("docyard@latest"))
			update := stepIndex(steps, isRun("docyard update"))
			if latest < 0 || update < 0 || latest > update {
				t.Errorf("the latest release (%d) is not installed before docyard update (%d)", latest, update)
			}
			if stepIndex(steps, runs(`jq -r '.docyard // empty' docyard.lock`)) < update {
				t.Errorf("the update workflow reads the lock's version before docyard update:\n%s", s)
			}
		})
	}
}

func TestUpdateWorkflowOfAMemberFollowsItsLock(t *testing.T) {
	s := updateWorkflowFor(configOf(t, member), "github-pages")
	if strings.Contains(s, "docyard@latest") {
		t.Errorf("a member installs the latest release:\n%s", s)
	}
	steps := updateSteps(t, s)
	read := stepIndex(steps, runs(`jq -r '.docyard // empty' docyard.lock`))
	update := stepIndex(steps, isRun("docyard update"))
	if read < 0 || update < 0 || read > update {
		t.Errorf("the member does not install its locked version (%d) before docyard update (%d):\n%s", read, update, s)
	}
	if !strings.Contains(s, "run docyard update docyard in the root with a release, push it, run docyard update family, and commit the lock") {
		t.Errorf("the member's install step names another fix:\n%s", s)
	}
}

func TestUpdateWorkflowBuildsBeforeItOpensThePullRequest(t *testing.T) {
	for name, toml := range map[string]string{"standalone": standalone, "member": member} {
		t.Run(name, func(t *testing.T) {
			s := updateWorkflowFor(configOf(t, toml), "github-pages")
			steps := updateSteps(t, s)
			update := stepIndex(steps, isRun("docyard update"))
			check := stepIndex(steps, runs("git diff --quiet docyard.lock"))
			reinstall := stepIndex(steps, named("Install the Docyard version the moved docyard.lock names"))
			build := stepIndex(steps, runs("docyard build"))
			pr := stepIndex(steps, runs("gh pr"))
			fail := stepIndex(steps, named("Fail when the build failed"))
			if !(update >= 0 && update < check && check < reinstall && reinstall < build && build < pr && pr < fail) {
				t.Fatalf("steps out of order: update %d, check %d, install %d, build %d, gh pr %d, fail %d:\n%s",
					update, check, reinstall, build, pr, fail, s)
			}
			if fail != len(steps)-1 {
				t.Errorf("the failing step is not the last:\n%s", s)
			}
			if steps[check]["id"] != "lock" {
				t.Errorf("the check's id is %v", steps[check]["id"])
			}
			// Nothing after the check runs when nothing moved.
			for _, step := range steps[check+1:] {
				cond, _ := step["if"].(string)
				if !strings.HasPrefix(cond, movedCond) {
					t.Errorf("a step runs when nothing moved: %v", step)
				}
			}
			b := steps[build]
			// The outcome, not the conclusion, is failure under continue-on-error.
			if b["id"] != "build" || b["continue-on-error"] != true || b["shell"] != "bash" {
				t.Errorf("the build step is %v", b)
			}
			run, _ := b["run"].(string)
			if run != "set -o pipefail\ndocyard build 2>&1 | tee \"$RUNNER_TEMP/build.log\"\n" {
				t.Errorf("the build step runs %q", run)
			}
			if steps[fail]["if"] != movedCond+" && steps.build.outcome != 'success'" {
				t.Errorf("the failing step's condition is %v", steps[fail]["if"])
			}
			body, _ := steps[pr]["run"].(string)
			for _, want := range []string{
				`if [ "$BUILD" = success ]; then`,
				"the build passed",
				"the build failed. The last 50 lines of its log:",
				`tail -n 50 "$RUNNER_TEMP/build.log"`,
				`gh pr edit "$number" --body-file "$body"`,
				`gh pr create --base "$GITHUB_REF_NAME" --head docyard-update --title "Update docyard.lock" --body-file "$body"`,
				"$RUN_URL",
			} {
				if !strings.Contains(body, want) {
					t.Errorf("the pull request step lacks %q:\n%s", want, body)
				}
			}
			env, _ := steps[pr]["env"].(map[string]any)
			if env["BUILD"] != "${{ steps.build.outcome }}" || env["GH_TOKEN"] != "${{ github.token }}" ||
				env["RUN_URL"] != "${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }}" {
				t.Errorf("the pull request step's env is %v", env)
			}
		})
	}
}

func TestUpdateWorkflowPushesWithoutTheReadToken(t *testing.T) {
	s := updateWorkflowFor(configOf(t, standalone), "github-pages")
	noTokenInJobEnv(t, s)
	steps := updateSteps(t, s)
	give := stepIndex(steps, named("Give Git read access to private sources"))
	update := stepIndex(steps, isRun("docyard update"))
	build := stepIndex(steps, runs("docyard build"))
	take := stepIndex(steps, runs("--remove-section"))
	push := stepIndex(steps, runs("push --force origin HEAD:refs/heads/docyard-update"))
	if !(give >= 0 && give < update && build >= 0 && build < take && take < push) {
		t.Fatalf("steps out of order: token %d, update %d, build %d, remove %d, push %d:\n%s", give, update, build, take, push, s)
	}
	env, _ := steps[take]["env"].(map[string]any)
	if env["DOCYARD_GIT_TOKEN"] != "${{ secrets.DOCYARD_GIT_TOKEN }}" {
		t.Errorf("the removing step's env is %v", env)
	}
	run, _ := steps[take]["run"].(string)
	want := "if [ -n \"$DOCYARD_GIT_TOKEN\" ]; then\n" +
		`  git config --global --remove-section url."https://x-access-token:${DOCYARD_GIT_TOKEN}@github.com/"` + "\n" +
		"fi\n"
	if run != want {
		t.Errorf("the removing step runs %q, want %q", run, want)
	}
	commit, _ := steps[push]["run"].(string)
	for _, want := range []string{
		`git config user.name "github-actions[bot]"`,
		`git config user.email "41898282+github-actions[bot]@users.noreply.github.com"`,
		"git add docyard.lock\n",
		" push --force origin HEAD:refs/heads/docyard-update\n",
	} {
		if !strings.Contains(commit, want) {
			t.Errorf("the commit step lacks %q:\n%s", want, commit)
		}
	}
	if strings.Contains(commit, "git add .") || strings.Contains(commit, "git add -A") {
		t.Errorf("the commit step adds more than the lock:\n%s", commit)
	}
}

// A manual run and the schedule do not push the branch at the same time.
func TestUpdateWorkflowRunsOneAtATime(t *testing.T) {
	s := updateWorkflowFor(configOf(t, standalone), "github-pages")
	jobs, _ := parsed(t, s)["jobs"].(map[string]any)
	update, _ := jobs["update"].(map[string]any)
	c, _ := update["concurrency"].(map[string]any)
	if c["group"] != "docyard-update" || c["cancel-in-progress"] != false {
		t.Errorf("the update job's concurrency is %v", c)
	}
}

// The update's build signs social images as the build workflow does.
func TestUpdateWorkflowSignsSocialImagesAsTheBuildDoes(t *testing.T) {
	signing := "[site]\nurl = \"https://x.example/\"\n[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-pages\"\nog_images = true\n[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"\n"
	cases := []struct {
		name, toml, ci string
	}{
		{"cloudflare rendering social images on request", signing, "cloudflare-pages"},
		{"static cloudflare", standalone + "[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"\n", "cloudflare-pages"},
		{"github pages", standalone, "github-pages"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conf := configOf(t, c.toml)
			builds := strings.Contains(workflowFor(conf, c.ci), "NUXT_OG_IMAGE_SECRET: ${{ secrets.NUXT_OG_IMAGE_SECRET }}")
			s := updateWorkflowFor(conf, c.ci)
			steps := updateSteps(t, s)
			build := stepIndex(steps, runs("docyard build"))
			env, _ := steps[build]["env"].(map[string]any)
			updates := env["NUXT_OG_IMAGE_SECRET"] == "${{ secrets.NUXT_OG_IMAGE_SECRET }}"
			if builds != updates || (c.name == cases[0].name) != updates {
				t.Errorf("the build workflow passes the secret: %v; the update's build: %v\n%s", builds, updates, s)
			}
		})
	}
}

func TestUpdateWorkflowParsesForEveryProvider(t *testing.T) {
	cases := []struct{ name, toml, ci string }{
		{"github pages", standalone, "github-pages"},
		{"versions and python", "[[api]]\nlanguage = \"python\"\nsrc = \"x\"\n[versions]\n" + standalone, "github-pages"},
		{"cloudflare workers", standalone + "[deploy]\nprovider = \"cloudflare-workers\"\nproject_name = \"p\"\n", "cloudflare-workers"},
		{"member", member, "github-pages"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := updateWorkflowFor(configOf(t, c.toml), c.ci)
			noTokenInJobEnv(t, s)
			steps := updateSteps(t, s)
			if c.name == "versions and python" {
				with, _ := steps[0]["with"].(map[string]any)
				if with["fetch-depth"] != 0 || stepIndex(steps, runs("griffe")) < 0 {
					t.Errorf("the update workflow lacks the build's setup:\n%s", s)
				}
			}
		})
	}
}

func TestInitUpdateScheduleNeedsCI(t *testing.T) {
	root := t.TempDir()
	code, _, errOut := docyard(t, "init", root, "--update-schedule")
	if code != 1 || !strings.Contains(errOut, "--update-schedule needs --ci") {
		t.Fatalf("exit %d, want 1 and an error naming --ci:\n%s", code, errOut)
	}
	if entries, _ := os.ReadDir(root); len(entries) != 0 {
		t.Errorf("init wrote %v before failing", entries)
	}
}

func TestInitWritesBothWorkflows(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", standalone)
	code, _, errOut := docyard(t, "init", root, "--ci", "github-pages", "--update-schedule")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	docs := string(readFile(t, filepath.Join(root, ".github/workflows/docs.yml")))
	update := string(readFile(t, filepath.Join(root, ".github/workflows/docyard-update.yml")))
	if docs != workflowFor(configOf(t, standalone), "github-pages") {
		t.Errorf("docs.yml is not the build workflow:\n%s", docs)
	}
	if update != updateWorkflowFor(configOf(t, standalone), "github-pages") {
		t.Errorf("docyard-update.yml is not the update workflow:\n%s", update)
	}
	if !strings.Contains(errOut, "wrote .github/workflows/docyard-update.yml") {
		t.Errorf("init does not report the update workflow:\n%s", errOut)
	}
}

// An update workflow that exists fails init before it writes anything.
func TestInitWithUpdateScheduleRefusesAnExistingUpdateWorkflowFirst(t *testing.T) {
	root := checkedProject(t)
	put(t, root, ".github/workflows/docyard-update.yml", "on: push\n")
	code, _, errOut := docyard(t, "init", root, "--ci", "github-pages", "--update-schedule")
	if code != 1 || !strings.Contains(errOut, "docyard-update.yml already exists") {
		t.Fatalf("exit %d, want 1 and an error naming the workflow:\n%s", code, errOut)
	}
	if strings.Contains(errOut, "wrote") {
		t.Errorf("init wrote a file before failing on the update workflow:\n%s", errOut)
	}
	for _, name := range []string{"docyard.lock", ".github/workflows/docs.yml"} {
		if exists(t, filepath.Join(root, name)) {
			t.Errorf("init wrote %s before failing on the update workflow", name)
		}
	}
}

// When the update workflow cannot be written, init takes back the build
// workflow and the lock it wrote. The lock here is written where the update
// workflow goes, which passes the check before the lock exists and fails the
// write after it.
func TestInitTakesBackBothWhenTheUpdateWorkflowFails(t *testing.T) {
	root := checkedProject(t)
	workflows := filepath.Join(root, ".github", "workflows")
	if err := os.MkdirAll(workflows, 0o755); err != nil {
		t.Fatal(err)
	}
	update := filepath.Join(workflows, "docyard-update.yml")
	code, _, errOut := docyard(t, "init", root, "--ci", "github-pages", "--update-schedule", "--lock", update)
	if code != 1 || !strings.Contains(errOut, "docyard-update.yml already exists") {
		t.Fatalf("exit %d, want 1 and an error naming the update workflow:\n%s", code, errOut)
	}
	for _, path := range []string{filepath.Join(workflows, "docs.yml"), update} {
		if exists(t, path) {
			t.Errorf("init left %s behind", path)
		}
	}
}

// tokenStays is what the credential step's comment says of the token after the step.
const tokenStays = `      # Only this step, and a later step that removes the setting where there is
      # one, have the secret in their environment. This step writes it into
      # Git's global configuration, where every later step can read it until a
      # step removes it or the job ends and its runner is discarded.
`

func TestUpdateWorkflowSaysWhereTheTokenStays(t *testing.T) {
	s := updateWorkflowFor(configOf(t, standalone), "github-pages")
	if !strings.Contains(s, tokenStays) {
		t.Errorf("the update workflow does not say where the token stays:\n%s", s)
	}
	if strings.Contains(s, "install scripts do not") {
		t.Errorf("the update workflow claims install scripts cannot see the token:\n%s", s)
	}
}

// A manual run from another branch would put that branch's commits into the
// pull request against the default branch.
func TestUpdateWorkflowRunsOnTheDefaultBranchOnly(t *testing.T) {
	s := updateWorkflowFor(configOf(t, standalone), "github-pages")
	jobs, _ := parsed(t, s)["jobs"].(map[string]any)
	update, _ := jobs["update"].(map[string]any)
	// A scheduled run is on the default branch, and its event carries no repository.
	want := "github.event_name == 'schedule' || github.ref_name == github.event.repository.default_branch"
	if update["if"] != want {
		t.Errorf("the update job's condition is %v, want %q", update["if"], want)
	}
}

// The token that can write to the repository reaches only the steps that push
// and open the pull request; the install and the build never have it.
func TestUpdateWorkflowGivesTheWriteTokenOnlyToThePushAndThePullRequest(t *testing.T) {
	for name, toml := range map[string]string{"standalone": standalone, "member": member} {
		t.Run(name, func(t *testing.T) {
			s := updateWorkflowFor(configOf(t, toml), "github-pages")
			steps := updateSteps(t, s)
			with, _ := steps[0]["with"].(map[string]any)
			if steps[0]["uses"] != "actions/checkout@v7" || with["persist-credentials"] != false {
				t.Errorf("the checkout keeps its credential: %v", steps[0])
			}
			push := stepIndex(steps, runs("push --force origin HEAD:refs/heads/docyard-update"))
			pr := stepIndex(steps, runs("gh pr"))
			if push < 0 || pr < 0 {
				t.Fatalf("no push (%d) or pull request (%d) step:\n%s", push, pr, s)
			}
			for i, step := range steps {
				text, err := yaml.Marshal(step)
				if err != nil {
					t.Fatal(err)
				}
				has := strings.Contains(string(text), "github.token") || strings.Contains(string(text), "secrets.GITHUB_TOKEN")
				if has != (i == push || i == pr) {
					t.Errorf("step %d has the write token: %v; want %v:\n%s", i, has, i == push || i == pr, text)
				}
			}
			penv, _ := steps[push]["env"].(map[string]any)
			if penv["GITHUB_TOKEN"] != "${{ github.token }}" {
				t.Errorf("the push step's env is %v", penv)
			}
			run, _ := steps[push]["run"].(string)
			for _, want := range []string{
				`auth="$(printf 'x-access-token:%s' "$GITHUB_TOKEN" | base64 -w0)"`,
				`git -c "http.$GITHUB_SERVER_URL/.extraheader=AUTHORIZATION: basic $auth" push --force origin HEAD:refs/heads/docyard-update`,
			} {
				if !strings.Contains(run, want) {
					t.Errorf("the push step lacks %q:\n%s", want, run)
				}
			}
			for _, bad := range []string{"echo", "set -x", "git remote set-url", "git config http", "--global"} {
				if strings.Contains(run, bad) {
					t.Errorf("the push step runs %q, which could show or keep the token:\n%s", bad, run)
				}
			}
		})
	}
}

// The log's tail in the pull request holds no credential from an address,
// and no line longer than 1000 characters, so the body stays under GitHub's
// limit.
func TestUpdateWorkflowScrubsAndCutsTheLog(t *testing.T) {
	s := updateWorkflowFor(configOf(t, standalone), "github-pages")
	steps := updateSteps(t, s)
	run, _ := steps[stepIndex(steps, runs("gh pr"))]["run"].(string)
	want := `tail -n 50 "$RUNNER_TEMP/build.log"` +
		` | { iconv -c -f UTF-8 -t UTF-8 2>/dev/null || true; }` +
		` | LC_ALL=C.UTF-8 sed` +
		` -e 's/x-access-token:[^@[:space:]]*/x-access-token:***/g'` +
		` -e 's#https://[^/@[:space:]]*@#https://***@#g'` +
		` -e 's/\x1b\[[0-9;]*[A-Za-z]//g'` +
		` -e 's/^\(.\{1000\}\).*/\1/' > "$RUNNER_TEMP/tail.log"`
	if !strings.Contains(run, want) {
		t.Errorf("the pull request step does not scrub and cut the log as %q:\n%s", want, run)
	}
	if strings.Index(run, want) > strings.Index(run, "fence=") {
		t.Errorf("the fence is built before the log is cut:\n%s", run)
	}
}

// tailScript is the part of the pull request step that writes the log's
// tail: the lines from the one after the build log is created to the one
// that writes tail.log, without comments.
func tailScript(t *testing.T) string {
	t.Helper()
	s := updateWorkflowFor(configOf(t, standalone), "github-pages")
	steps := updateSteps(t, s)
	run, _ := steps[stepIndex(steps, runs("gh pr"))]["run"].(string)
	var lines []string
	in := false
	for _, l := range strings.Split(run, "\n") {
		l = strings.TrimSpace(l)
		switch {
		case l == `touch "$RUNNER_TEMP/build.log"`:
			in = true
		case in && !strings.HasPrefix(l, "#"):
			lines = append(lines, l)
		}
		if in && strings.Contains(l, `> "$RUNNER_TEMP/tail.log"`) {
			return strings.Join(lines, "\n")
		}
	}
	t.Fatalf("the pull request step does not write the log's tail:\n%s", run)
	return ""
}

// A runner without iconv fails with a message rather than write a tail
// that the scrub could not clean.
func TestUpdateWorkflowTailFailsWithoutIconv(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not in PATH")
	}
	bin := t.TempDir()
	for _, tool := range []string{"tail", "sed"} {
		path, err := exec.LookPath(tool)
		if err != nil {
			t.Skipf("%s not in PATH", tool)
		}
		if err := os.Symlink(path, filepath.Join(bin, tool)); err != nil {
			t.Fatal(err)
		}
	}
	temp := t.TempDir()
	log := "fatal: could not read from https://x-access-token:SEC\xffRET@github.com/o/root.git\n"
	if err := os.WriteFile(filepath.Join(temp, "build.log"), []byte(log), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bash, "-e", "-c", tailScript(t))
	cmd.Env = []string{"PATH=" + bin, "RUNNER_TEMP=" + temp}
	out, err := cmd.CombinedOutput()
	if err == nil {
		b, _ := os.ReadFile(filepath.Join(temp, "tail.log"))
		t.Fatalf("the step went on without iconv, and wrote the tail %q", b)
	}
	if !strings.Contains(string(out), "::error::iconv is not on the runner") {
		t.Errorf("the step fails without naming iconv: %v: %s", err, out)
	}
}

// The scrub and the cut of the log's tail, run as the runner's bash runs
// them: no credential is left in an address, whether it holds a user and a
// password or a token alone, and every line is valid UTF-8 of at most 1000
// characters, invalid bytes included.
func TestUpdateWorkflowScrubRunsOnALog(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not in PATH")
	}
	for _, tool := range []string{"tail", "sed", "iconv"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not in PATH", tool)
		}
	}
	script := tailScript(t)
	temp := t.TempDir()
	log := strings.Join([]string{
		"fatal: could not read from https://x-access-token:SECRET1@github.com/o/root.git",
		"fatal: unable to access 'https://bot:SECRET2@example.com/o/x.git/': 403",
		"fatal: unable to access 'https://SECRET3@example.com/o/x.git/': 403",
		"token without an address: x-access-token:SECRET4 is invalid",
		"split by a bad byte: https://SEC\xffRET5@example.com/",
		"bytes: " + strings.Repeat("\xff", 3000),
		"mixed: " + strings.Repeat("a\xfe", 2000),
		"wide: " + strings.Repeat("é", 1500),
		"cut inside a character: \xc3",
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(temp, "build.log"), []byte(log), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bash, "-e", "-c", script)
	cmd.Env = append(os.Environ(), "RUNNER_TEMP="+temp)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	b, err := os.ReadFile(filepath.Join(temp, "tail.log"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	if !utf8.ValidString(got) {
		t.Errorf("the tail is not valid UTF-8:\n%.300q", got)
	}
	for _, secret := range []string{"SECRET", "RET5"} {
		if strings.Contains(got, secret) {
			t.Errorf("the tail holds %s:\n%s", secret, got)
		}
	}
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	if len(lines) != 9 {
		t.Errorf("the tail has %d lines, want 9:\n%s", len(lines), got)
	}
	for _, l := range lines {
		if n := utf8.RuneCountInString(l); n > 1000 {
			t.Errorf("a line of %d characters, more than 1000: %.40q", n, l)
		}
	}
	if want := "wide: " + strings.Repeat("é", 994); !slices.Contains(lines, want) {
		t.Errorf("the line of wide characters is not cut to 1000 characters:\n%s", got)
	}
}
