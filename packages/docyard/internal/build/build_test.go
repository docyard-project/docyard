package build

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

// fakeNuxt records how it was run, then writes the tree Nitro would for the
// render settings in its environment.
const fakeNuxt = `#!/bin/sh
echo "nuxt $* base=$NUXT_APP_BASE_URL mode=$DOCYARD_RENDER_MODE" >> "$FAKE_LOG"
[ -n "$FAKE_NUXT_FAILS" ] && exit 3
case "$1" in
  generate) mkdir -p .output/public && ls public/docyard > .output/public/apis.txt 2>/dev/null; echo ok > .output/public/index.html ;;
  build)
    if [ "$DOCYARD_RENDER_TARGET" = cloudflare-pages ]; then mkdir -p dist/_worker.js; echo ok > dist/index.html
    else mkdir -p .output/server .output/public; echo ok > .output/server/index.mjs; fi ;;
esac
`

const fakeBun = `#!/bin/sh
echo "bun $*" >> "$FAKE_LOG"
mkdir -p node_modules/.bin && cp "$FAKE_NUXT" node_modules/.bin/nuxt && chmod +x node_modules/.bin/nuxt
`

type fixture struct {
	p   *config.Project
	log string
	out bytes.Buffer
}

func newFixture(t *testing.T, toml string, files ...string) *fixture {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("stand-in tools are shell scripts")
	}
	root := t.TempDir()
	write := func(path, body string, mode os.FileMode) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, "docyard.toml"), toml, 0o644)
	write(filepath.Join(root, "docs", "index.md"), "# Hi", 0o644)
	for i := 0; i+1 < len(files); i += 2 {
		write(filepath.Join(root, files[i]), files[i+1], 0o644)
	}

	tools := t.TempDir()
	write(filepath.Join(tools, "bun"), fakeBun, 0o755)
	write(filepath.Join(tools, "nuxt"), fakeNuxt, 0o755)
	log := filepath.Join(tools, "log")
	t.Setenv("PATH", tools+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_LOG", log)
	t.Setenv("FAKE_NUXT", filepath.Join(tools, "nuxt"))
	t.Setenv("NODE_OPTIONS", "")

	p, err := config.Resolve(config.Source{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{p: p, log: log}
}

func (f *fixture) options() Options { return Options{Stdout: &f.out, Stderr: &f.out} }

func (f *fixture) calls(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(f.log)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(b)
}

func (f *fixture) path(parts ...string) string {
	return filepath.Join(append([]string{f.p.Root}, parts...)...)
}

const pets = `openapi: "3.0.0"
info: { title: Pets, version: "1.0.0" }
paths: {}
`

func TestBuildStaticSite(t *testing.T) {
	f := newFixture(t, `[site]
url = "https://example.org/pets"
[[api]]
language = "openapi"
name = "pets"
src = "pets.yaml"
[hooks]
before_build = "echo hook-ran > hook.txt"
`, "pets.yaml", pets, "dist/stale.html", "old")

	if err := Build(f.p, f.options()); err != nil {
		t.Fatalf("Build: %v\n%s", err, f.out.String())
	}
	calls := f.calls(t)
	if !strings.Contains(calls, "bun install --frozen-lockfile") {
		t.Errorf("dependencies must come from the shipped lockfile:\n%s", calls)
	}
	if !strings.Contains(calls, "nuxt generate base=/pets/ mode=static") {
		t.Errorf("nuxt calls:\n%s", calls)
	}
	if _, err := os.Stat(f.path("hook.txt")); err != nil {
		t.Error("before_build did not run in the project root")
	}
	apis, err := os.ReadFile(f.path("dist", "apis.txt"))
	if err != nil || !strings.Contains(string(apis), "pets.docs.json") || !strings.Contains(string(apis), "pets.openapi.yaml") {
		t.Errorf("API files were not in place for the build: %v %q", err, apis)
	}
	if _, err := os.Stat(f.path("dist", "stale.html")); err == nil {
		t.Error("a file from an earlier build survived in the output")
	}
}

func TestBuildWarnsWithoutASiteURL(t *testing.T) {
	for _, c := range []struct {
		name, toml string
		preview    bool
		want       int
	}{
		{"no url", "[site]\n", false, 1},
		{"url", "[site]\nurl = \"https://example.org\"\n", false, 0},
		{"opted out", "[site]\nsitemap = false\n", false, 0},
		// A design preview has no sitemap, so a missing URL is no loss.
		{"preview", "[site]\n", true, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t, c.toml)
			f.p.Preview = c.preview
			if err := Build(f.p, f.options()); err != nil {
				t.Fatalf("Build: %v\n%s", err, f.out.String())
			}
			out := f.out.String()
			if got := strings.Count(out, "warning: site.url is not set"); got != c.want {
				t.Errorf("warning count = %d, want %d\n%s", got, c.want, out)
			}
		})
	}
}

// A family root at the root of its host publishes a sitemap index, so a
// robots.txt it ships itself should name it.
func TestBuildWarnsWhenOwnRobotsMissesTheIndex(t *testing.T) {
	const warning = `docyard: warning: site.assets/robots.txt does not name the family's sitemap index; add "Sitemap: https://example.org/sitemap_index.xml"`
	const at = "[site]\nurl = \"https://example.org\"\nassets = \"assets\"\n"
	plain := "User-agent: *\nAllow: /\n"
	for _, c := range []struct {
		name, toml, robots string
		member, preview    bool
		want               int
	}{
		{"plain robots.txt", at, plain, false, false, 1},
		{"names the site's own sitemap only", at, plain + "Sitemap: https://example.org/sitemap.xml\n", false, false, 1},
		{"names the index", at, plain + "Sitemap: https://example.org/sitemap_index.xml\n", false, false, 0},
		{"names the index in other case and spacing", at, plain + "sitemap:https://Example.org:443/sitemap_index.xml # the family\n", false, false, 0},
		{"names the index in a comment only", at, plain + "# Sitemap: https://example.org/sitemap_index.xml\n", false, false, 1},
		{"a site.url with a trailing slash", "[site]\nurl = \"https://example.org/\"\nassets = \"assets\"\n", plain, false, false, 1},
		{"no robots.txt", at, "", false, false, 0},
		{"below a path", "[site]\nurl = \"https://example.org/docs\"\nassets = \"assets\"\n", plain, false, false, 0},
		{"no sitemap", at + "sitemap = false\n", plain, false, false, 0},
		{"a member", at, plain, true, false, 0},
		{"a preview", at, plain, false, true, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := []string{"assets/logo.svg", "<svg/>"}
			if c.robots != "" {
				files = append(files, "assets/robots.txt", c.robots)
			}
			f := newFixture(t, c.toml, files...)
			f.p.Family = &config.FamilyView{
				RootURL: f.p.Config.Site.URL,
				Sites:   []config.FamilySite{{Label: "A", URL: "https://example.org/a"}},
				Member:  c.member,
			}
			f.p.Preview = c.preview
			if err := Build(f.p, f.options()); err != nil {
				t.Fatalf("Build: %v\n%s", err, f.out.String())
			}
			if got := strings.Count(f.out.String(), warning); got != c.want {
				t.Errorf("warning count = %d, want %d\n%s", got, c.want, f.out.String())
			}
		})
	}
}

func TestBuildWarnsWithoutAnImageSigningSecret(t *testing.T) {
	for _, c := range []struct {
		name, toml string
		secret     string
		want       int
	}{
		// Images rendered while building are not signed.
		{"static", "", "", 0},
		{"ssr on node", "[render]\nmode = \"ssr\"\n", "", 1},
		{"ssr on node with the secret", "[render]\nmode = \"ssr\"\n", "s3cret", 0},
		{"hybrid on node without social cards", "[site]\nog_image = { enabled = false }\n[render]\nmode = \"hybrid\"\n", "", 0},
		{"hybrid on cloudflare", "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-pages\"\n", "", 0},
		{"hybrid on cloudflare with og_images", "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-pages\"\nog_images = true\n", "", 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("NUXT_OG_IMAGE_SECRET", c.secret)
			f := newFixture(t, c.toml)
			if err := Build(f.p, f.options()); err != nil {
				t.Fatalf("Build: %v\n%s", err, f.out.String())
			}
			out := f.out.String()
			if got := strings.Count(out, "warning: NUXT_OG_IMAGE_SECRET is not set"); got != c.want {
				t.Errorf("warning count = %d, want %d\n%s", got, c.want, out)
			}
		})
	}
}

func TestBuildKeepsThePreviousOutputWhenNuxtFails(t *testing.T) {
	f := newFixture(t, "", "dist/index.html", "last good build")
	t.Setenv("FAKE_NUXT_FAILS", "1")
	if err := Build(f.p, f.options()); err == nil {
		t.Fatal("want the nuxt failure")
	}
	if b, err := os.ReadFile(f.path("dist", "index.html")); err != nil || string(b) != "last good build" {
		t.Errorf("previous output lost: %q %v", b, err)
	}
}

func TestBuildServerSites(t *testing.T) {
	for _, c := range []struct{ name, toml, want string }{
		{"node", "[render]\nmode = \"hybrid\"", "server/index.mjs"},
		{"pages", "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-pages\"", "_worker.js"},
		{"workers", "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-workers\"\n[deploy]\nproject_name = \"p\"", "wrangler.toml"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t, c.toml)
			if err := Build(f.p, f.options()); err != nil {
				t.Fatalf("Build: %v\n%s", err, f.out.String())
			}
			if !strings.Contains(f.calls(t), "nuxt build") {
				t.Errorf("server rendering needs nuxt build:\n%s", f.calls(t))
			}
			if _, err := os.Stat(f.path("dist", c.want)); err != nil {
				t.Errorf("output lacks %s: %v", c.want, err)
			}
		})
	}
}

// Nix installs the dependencies and extracts the APIs itself, offline.
func TestBuildFromPreparedInputs(t *testing.T) {
	f := newFixture(t, "[[api]]\nlanguage = \"python\"\nsrc = \"nowhere\"\n[hooks]\nbefore_build = \"exit 9\"")
	apis := t.TempDir()
	if err := os.WriteFile(filepath.Join(apis, "ready.docs.json"), []byte("{}"), 0o444); err != nil {
		t.Fatal(err)
	}
	workspace := filepath.Join(t.TempDir(), "export")
	opts := f.options()
	opts.Workspace, opts.APIDir, opts.NoHooks = workspace, apis, true

	if _, err := Export(f.p, opts); err != nil {
		t.Fatalf("Export: %v", err)
	}
	if f.calls(t) != "" {
		t.Fatalf("export must not run tools:\n%s", f.calls(t))
	}
	// Whoever installs the dependencies puts nuxt here.
	if err := os.MkdirAll(filepath.Join(workspace, "node_modules", ".bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(os.Getenv("FAKE_NUXT"), filepath.Join(workspace, "node_modules", ".bin", "nuxt")); err != nil {
		t.Fatal(err)
	}
	opts.NoInstall = true
	if err := Build(f.p, opts); err != nil {
		t.Fatalf("Build: %v\n%s", err, f.out.String())
	}
	if strings.Contains(f.calls(t), "bun") {
		t.Errorf("--no-install ran bun:\n%s", f.calls(t))
	}
	got, err := os.ReadFile(f.path("dist", "apis.txt"))
	if err != nil || strings.TrimSpace(string(got)) != "ready.docs.json" {
		t.Errorf("provided API JSON not used: %q %v", got, err)
	}
}

func TestBuildOwnNuxtProject(t *testing.T) {
	f := newFixture(t, "[site]\nnuxt_project = \"web\"", "web/nuxt.config.ts", "export default {}")
	if err := Build(f.p, f.options()); err != nil {
		t.Fatalf("Build: %v\n%s", err, f.out.String())
	}
	if !strings.Contains(f.calls(t), "bun install\n") {
		t.Errorf("the project's own lockfile decides its dependencies:\n%s", f.calls(t))
	}
	if _, err := os.Stat(f.path(".docyard", "site")); err == nil {
		t.Error("wrote a managed application for a project with its own")
	}
	if _, err := os.Stat(f.path("web", "nuxt.config.ts")); err != nil {
		t.Error("the project's application was touched")
	}
	if _, err := os.Stat(f.path("dist", "index.html")); err != nil {
		t.Errorf("no output: %v", err)
	}
}

func TestDevRunsTheDevelopmentServer(t *testing.T) {
	f := newFixture(t, "[dev]\nport = 4321")
	if err := Dev(f.p, f.options(), []string{"--host", "0.0.0.0"}); err != nil {
		t.Fatalf("Dev: %v\n%s", err, f.out.String())
	}
	if !strings.Contains(f.calls(t), "nuxt dev --port 4321 --host 0.0.0.0") {
		t.Errorf("calls:\n%s", f.calls(t))
	}
}

// systemTools returns a directory holding links to the named programs, found
// on the current PATH. Listing it alone on PATH hides everything else, such as
// Bun, without assuming where the host keeps its programs.
func systemTools(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		found, err := exec.LookPath(name)
		if err != nil {
			t.Fatalf("the test needs %s on PATH: %v", name, err)
		}
		if err := os.Symlink(found, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// A machine with Node and npm but no Bun still installs from the shipped
// lockfile: npm fetches the pinned Bun and runs the same install with it.
func TestBuildInstallsThroughNpmWhenBunIsMissing(t *testing.T) {
	// A Bun given for the run (--bun, or DOCYARD_BUN, which the command line
	// reads into the same place) would be found without PATH.
	tools.Reset()
	t.Cleanup(tools.Reset)
	f := newFixture(t, "")
	tools := filepath.Dir(f.log)
	if err := os.Remove(filepath.Join(tools, "bun")); err != nil {
		t.Fatal(err)
	}
	// The stand-in installs into the directory after --cwd, as Bun does, and
	// records where npm itself ran.
	npm := "#!/bin/sh\necho \"npm $* (in $(pwd))\" >> \"$FAKE_LOG\"\n" +
		"for last; do :; done\n" +
		"mkdir -p \"$last/node_modules/.bin\" && cp \"$FAKE_NUXT\" \"$last/node_modules/.bin/nuxt\" && chmod +x \"$last/node_modules/.bin/nuxt\"\n"
	if err := os.WriteFile(filepath.Join(tools, "npm"), []byte(npm), 0o755); err != nil {
		t.Fatal(err)
	}
	// Only the stand-in tools and the programs they and the build run: no
	// real Bun, wherever the host keeps its programs.
	t.Setenv("PATH", tools+string(os.PathListSeparator)+systemTools(t, "sh", "mkdir", "cp", "chmod", "ls"))

	if err := Build(f.p, f.options()); err != nil {
		t.Fatalf("Build: %v\n%s", err, f.out.String())
	}
	app := ApplicationDir(f.p)
	want := "npm exec --yes --package=bun@" + BunVersion + " -- bun install --frozen-lockfile --cwd " + app
	calls := f.calls(t)
	if !strings.Contains(calls, want) {
		t.Errorf("want %q in:\n%s", want, calls)
	}
	// npm refuses the application's package.json, so it must run elsewhere.
	if strings.Contains(calls, "(in "+app+")") {
		t.Errorf("npm ran inside the application directory:\n%s", calls)
	}
}

func TestInstallerNeedsBunOrNpm(t *testing.T) {
	none := func(string) (string, error) { return "", exec.ErrNotFound }
	if _, _, err := Installer(none); err == nil || !strings.Contains(err.Error(), "bun") || !strings.Contains(err.Error(), "npm") {
		t.Errorf("want an error naming bun and npm, got %v", err)
	}
	only := func(have string) func(string) (string, error) {
		return func(name string) (string, error) {
			if name == have {
				return "/x/" + name, nil
			}
			return "", exec.ErrNotFound
		}
	}
	if name, args, err := Installer(only("bun")); err != nil || name != "bun" || len(args) != 1 || args[0] != "install" {
		t.Errorf("bun: %q %v %v", name, args, err)
	}
	if name, _, err := Installer(only("npm")); err != nil || name != "npm" {
		t.Errorf("npm: %q %v", name, err)
	}
}

// docyard dev copies a static file added while it runs with the check the
// build gives it: a name with "%" is reported and not copied, and the
// server goes on.
func TestDevMirrorLeavesOutAPercentInAnAssetName(t *testing.T) {
	f := newFixture(t, "[site]\nassets = \"assets\"\n",
		"assets/ok.txt", "ok",
		"assets/100%.txt", "x",
	)
	dir := t.TempDir()
	var warn strings.Builder
	stop := mirror(f.p, dir, &warn)
	stop()
	if _, err := os.Stat(filepath.Join(dir, "public", "ok.txt")); err != nil {
		t.Errorf("the accepted file was not copied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "public", "100%.txt")); err == nil {
		t.Error("the file with a percent sign was copied")
	}
	want := `site.assets: the file assets/100%.txt has "%" in its name, which addresses read as the start of a percent escape; rename it without "%"`
	if !strings.Contains(warn.String(), want) {
		t.Errorf("output lacks %q:\n%s", want, warn.String())
	}
}

// docyard dev refuses the files the family owns the address of with the
// messages the build gives, so the server serves what the build would.
func TestDevMirrorRefusesTheFamilysFiles(t *testing.T) {
	root := &config.FamilyView{}
	member := func(t *testing.T) *config.FamilyView {
		source := filepath.Join(t.TempDir(), "favicon.svg")
		if err := os.WriteFile(source, []byte("<svg id=\"root\"/>"), 0o644); err != nil {
			t.Fatal(err)
		}
		return &config.FamilyView{Member: true, Favicon: &config.InheritedFile{Public: "/favicon.svg", Source: source}}
	}
	for _, c := range []struct {
		name   string
		family func(t *testing.T) *config.FamilyView
		files  []string
		copied []string
		left   []string // not copied
		want   []string
	}{
		{"a favicon with other bytes", member, []string{"assets/favicon.svg", "<svg id=\"own\"/>", "assets/ok.txt", "ok"},
			[]string{"ok.txt"}, []string{"favicon.svg"},
			[]string{"site.favicon: the family's favicon /favicon.svg and site.assets/favicon.svg differ; set site.favicon to use your own, or remove the file"}},
		// The application already has the family's favicon, so the mirror
		// leaves the same file alone, and says nothing.
		{"the favicon's own bytes", member, []string{"assets/favicon.svg", "<svg id=\"root\"/>"},
			nil, []string{"favicon.svg"}, nil},
		{"the root's files", func(*testing.T) *config.FamilyView { return root },
			[]string{"assets/sites.json", "{}", "assets/sitemap_index.xml", "<x/>", "assets/docs/sites.json", "{}", "assets/ok.txt", "ok"},
			[]string{"docs/sites.json", "ok.txt"}, []string{"sites.json", "sitemap_index.xml"},
			[]string{"site.assets: assets/sites.json is written by the family root; remove it",
				"site.assets: assets/sitemap_index.xml is written by the family root; remove it"}},
		{"a member's sites.json", member, []string{"assets/sites.json", "{}"}, []string{"sites.json"}, nil, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t, "[site]\nassets = \"assets\"\n", c.files...)
			f.p.Family = c.family(t)
			dir := t.TempDir()
			var warn strings.Builder
			stop := mirror(f.p, dir, &warn)
			stop()
			for _, name := range c.copied {
				if _, err := os.Stat(filepath.Join(dir, "public", filepath.FromSlash(name))); err != nil {
					t.Errorf("%s was not copied: %v", name, err)
				}
			}
			for _, name := range c.left {
				if _, err := os.Stat(filepath.Join(dir, "public", name)); err == nil {
					t.Errorf("%s was copied", name)
				}
			}
			for _, want := range c.want {
				if !strings.Contains(warn.String(), want) {
					t.Errorf("output lacks %q:\n%s", want, warn.String())
				}
			}
			if len(c.want) == 0 && warn.Len() > 0 {
				t.Errorf("output %q, want none", warn.String())
			}
		})
	}
}

// The favicon a member takes from its root stays in the application while
// the member's own file at its address is removed, or edited to other bytes
// (which is reported, as the build would).
func TestDevMirrorKeepsTheFamilysFavicon(t *testing.T) {
	const root = "<svg id=\"root\"/>"
	source := filepath.Join(t.TempDir(), "favicon.svg")
	if err := os.WriteFile(source, []byte(root), 0o644); err != nil {
		t.Fatal(err)
	}
	f := newFixture(t, "[site]\nassets = \"assets\"\n", "assets/favicon.svg", root, "assets/ok.txt", "ok")
	f.p.Family = &config.FamilyView{Member: true, Favicon: &config.InheritedFile{Public: "/favicon.svg", Source: source}}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "public"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Export wrote the family's favicon into the application.
	if err := os.WriteFile(filepath.Join(dir, "public", "favicon.svg"), []byte(root), 0o644); err != nil {
		t.Fatal(err)
	}
	asset := filepath.Join(f.p.Root, "assets", "favicon.svg")
	check := func(step string) {
		t.Helper()
		if got, err := os.ReadFile(filepath.Join(dir, "public", "favicon.svg")); err != nil || string(got) != root {
			t.Errorf("%s: public/favicon.svg = %q, %v; want the family's favicon", step, got, err)
		}
	}

	var warn strings.Builder
	sync := mirrorPass(f.p, dir, &warn)
	sync()
	check("with the identical file")

	if err := os.Remove(asset); err != nil {
		t.Fatal(err)
	}
	sync()
	check("after the identical file was removed")

	if err := os.WriteFile(asset, []byte("<svg id=\"own\"/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	sync()
	check("after the file was edited to other bytes")
	if !strings.Contains(warn.String(), "site.favicon: the family's favicon /favicon.svg and site.assets/favicon.svg differ") {
		t.Errorf("the edit to other bytes was not reported:\n%s", warn.String())
	}
}

// An application of the project's own serves its public folder as it is, so
// its names get the check site.assets gets, before Nuxt runs, in a build and
// when the development server starts.
func TestOwnNuxtProjectRejectsAPercentInAPublicName(t *testing.T) {
	want := `site.nuxt_project: the file web/public/api/total%24.md has "%" in its name, which addresses read as the start of a percent escape; rename it without "%"`
	for _, c := range []struct {
		name string
		run  func(f *fixture) error
	}{
		{"build", func(f *fixture) error { return Build(f.p, f.options()) }},
		{"dev", func(f *fixture) error { return Dev(f.p, f.options(), nil) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t, "[site]\nnuxt_project = \"web\"",
				"web/nuxt.config.ts", "export default {}",
				"web/public/logo.svg", "<svg/>",
				"web/public/api/total%24.md", "x",
			)
			err := c.run(f)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("error = %v, want %q", err, want)
			}
			if calls := f.calls(t); calls != "" {
				t.Errorf("ran tools before the check:\n%s", calls)
			}
		})
	}
}
