package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDeployWithoutAProvider(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", "")
	code, _, errOut := docyard(t, "deploy", "--root", root)
	if code == 0 || !strings.Contains(errOut, "deploy.provider") {
		t.Errorf("exit %d: %s", code, errOut)
	}
}

// GitHub only lets a repository publish itself from inside Actions.
func TestDeployToTheSameRepositoryExplainsTheWorkflow(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docyard.toml", "[deploy]\nprovider = \"github-pages\"\n")
	code, _, errOut := docyard(t, "deploy", "--root", root)
	if code == 0 || !strings.Contains(errOut, "docyard init --ci github-pages") {
		t.Errorf("exit %d: %s", code, errOut)
	}
}

func TestDeployPushesToAnotherRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	root, remote := t.TempDir(), t.TempDir()
	if out, err := exec.Command("git", "init", "-q", "--bare", remote).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	put(t, root, "docyard.toml", "[deploy]\nprovider = \"github-pages\"\nbranch = \"main\"\nrepository = \""+filepath.ToSlash(remote)+"\"\n")
	put(t, root, "dist/index.html", "built")

	code, _, errOut := docyard(t, "deploy", "--root", root, "--no-build")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	out, err := exec.Command("git", "-C", remote, "show", "main:index.html").CombinedOutput()
	if err != nil || string(out) != "built" {
		t.Errorf("published index = %q %v", out, err)
	}
}

func TestDeployToCloudflareRunsTheSitesWrangler(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("stand-in tools are shell scripts")
	}
	for _, c := range []struct{ toml, want string }{
		{"[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"pets\"\nbranch = \"live\"\n", "pages deploy dist --project-name=pets --branch=live"},
		{"[render]\ntarget = \"cloudflare-workers\"\n[deploy]\nprovider = \"cloudflare-workers\"\nproject_name = \"pets\"\n", "deploy --config dist/wrangler.toml"},
	} {
		root := t.TempDir()
		put(t, root, "docyard.toml", c.toml)
		put(t, root, "dist/index.html", "built")
		put(t, root, ".docyard/site/node_modules/.bin/wrangler", "#!/bin/sh\necho \"$*\" > \""+filepath.Join(root, "args")+"\"\n")
		if err := os.Chmod(filepath.Join(root, ".docyard/site/node_modules/.bin/wrangler"), 0o755); err != nil {
			t.Fatal(err)
		}
		code, _, errOut := docyard(t, "deploy", "--root", root, "--no-build")
		if code != 0 {
			t.Fatalf("exit %d: %s", code, errOut)
		}
		got, err := os.ReadFile(filepath.Join(root, "args"))
		if err != nil || strings.TrimSpace(string(got)) != c.want {
			t.Errorf("wrangler %q %v, want %q", got, err, c.want)
		}
	}
}

func TestInitCreatesAProjectThatChecks(t *testing.T) {
	root := filepath.Join(t.TempDir(), "my-library")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	put(t, root, ".gitignore", "node_modules/\n")
	code, _, errOut := docyard(t, "init", root)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	config, err := os.ReadFile(filepath.Join(root, "docyard.toml"))
	if err != nil || !strings.Contains(string(config), `title = "my-library"`) {
		t.Errorf("config: %v\n%s", err, config)
	}
	ignore, _ := os.ReadFile(filepath.Join(root, ".gitignore"))
	if string(ignore) != "node_modules/\ndist/\n" {
		t.Errorf(".gitignore = %q", ignore)
	}
	if code, _, errOut := docyard(t, "check", "--root", root, "--skip-tools"); code != 0 {
		t.Errorf("a new project does not pass check: %s", errOut)
	}
	if code, _, errOut := docyard(t, "init", root); code == 0 || !strings.Contains(errOut, "already") {
		t.Errorf("init overwrote a project: %s", errOut)
	}
}

func TestInitKeepsExistingPages(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docs/index.md", "mine")
	if code, _, errOut := docyard(t, "init", root); code != 0 {
		t.Fatal(errOut)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "docs/index.md")); string(b) != "mine" {
		t.Errorf("page replaced: %q", b)
	}
}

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
