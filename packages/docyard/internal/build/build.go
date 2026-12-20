// Package build runs the steps between a project and its site: hooks, the
// application, API extraction, past versions, the package index, dependencies,
// and Nuxt.
package build

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
	"github.com/docyard-project/docyard/packages/docyard/internal/landing"
	"github.com/docyard-project/docyard/packages/docyard/internal/legal"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/pypi"
	"github.com/docyard-project/docyard/packages/docyard/internal/run"
	"github.com/docyard-project/docyard/packages/docyard/internal/site"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
	"github.com/docyard-project/docyard/packages/docyard/internal/versions"
)

// Options adjust a run. The zero value builds from the project alone.
type Options struct {
	Workspace string // directory for the managed application
	APIDir    string // already-extracted API files, instead of extracting
	NoInstall bool   // the dependencies are already installed
	NoHooks   bool
	Strict    bool // an API that reports warnings or errors fails the build
	NoCache   bool // extract every API even when it is unchanged
	// Pins holds the docyard.lock entries of remote APIs
	// (deps.Result.APIPins); each API with one is extracted at what it pins.
	Pins map[string]lock.Entry

	Stdin          io.Reader
	Stdout, Stderr io.Writer
}

// imageSecretEnv names the secret nuxt-og-image signs the addresses of images
// rendered on request with. Read from the build's environment, it is the same
// in the pages and the server of the build.
const imageSecretEnv = "NUXT_OG_IMAGE_SECRET"

// application is a prepared Nuxt application and the environment it runs in.
type application struct {
	dir     string
	managed bool
	env     []string
}

// Export writes the managed application without running anything, for callers
// that install its dependencies themselves.
func Export(p *config.Project, o Options) (string, error) {
	if p.Config.Site.NuxtProject != "" {
		return "", errors.New("site.nuxt_project is set; there is no managed application to export")
	}
	dir, err := site.Materialize(p, o.Workspace)
	if err != nil {
		return "", err
	}
	if o.APIDir != "" {
		if err := fsutil.CopyTree(o.APIDir, filepath.Join(dir, "public", "docyard")); err != nil {
			return "", fmt.Errorf("API files: %w", err)
		}
	}
	return dir, nil
}

// Build produces the site in the configured output directory. The previous
// output is replaced only once the build has succeeded.
func Build(p *config.Project, o Options) error {
	app, err := prepare(p, o, true)
	if err != nil {
		return err
	}
	c := p.Config
	if !p.Preview && c.Site.WantsSitemap() && c.Site.URL == "" {
		fmt.Fprintln(o.Stderr, "docyard: warning: site.url is not set, so the site has no sitemap.xml; set site.url, or site.sitemap = false")
	}
	if index, misses := robotsMissesTheIndex(p); misses {
		fmt.Fprintf(o.Stderr, "docyard: warning: site.assets/robots.txt does not name the family's sitemap index; add \"Sitemap: %s\"\n", index)
	}
	if c.RendersSocialImagesOnRequest() && os.Getenv(imageSecretEnv) == "" {
		fmt.Fprintln(o.Stderr, "docyard: warning: "+imageSecretEnv+" is not set, so the addresses of social images rendered on request are signed with a secret made for this build, and those of an earlier build answer 403; set it to a fixed secret for every build")
	}
	command := "build"
	if c.Render.Mode == "static" {
		command = "generate"
	}
	if err := app.nuxt(o, command); err != nil {
		return err
	}

	// The tree Nitro leaves the deployable site in.
	tree := filepath.Join(app.dir, ".output")
	switch {
	case c.Render.Mode == "static":
		tree = filepath.Join(tree, "public")
	case c.Render.Target == "cloudflare-pages":
		tree = filepath.Join(app.dir, "dist")
	}
	if info, err := os.Stat(tree); err != nil || !info.IsDir() {
		return fmt.Errorf("the build succeeded but wrote nothing to %s", tree)
	}

	output := filepath.Join(p.Root, c.Site.Output)
	if err := os.RemoveAll(output); err != nil {
		return err
	}
	if err := fsutil.CopyTree(tree, output); err != nil {
		return fmt.Errorf("copy the site to %s: %w", c.Site.Output, err)
	}
	if c.Render.Target == "cloudflare-workers" {
		if err := writeWrangler(c, output); err != nil {
			return err
		}
	}
	fmt.Fprintf(o.Stderr, "docyard: site written to %s (%s, %s)\n", c.Site.Output, c.Render.Mode, c.Render.Target)
	return nil
}

// robotsMissesTheIndex reports whether a family root at the root of its host
// publishes a sitemap index, index, and ships a robots.txt of its own in
// site.assets without a Sitemap line naming it. Crawlers read robots.txt
// only at the root of a host, so a root below a path has none to check.
func robotsMissesTheIndex(p *config.Project) (index string, misses bool) {
	c := p.Config
	if !site.PublishesSitemapIndex(p) || c.Site.BasePath() != "/" || c.Site.Assets == "" {
		return "", false
	}
	b, err := os.ReadFile(filepath.Join(p.Root, c.Site.Assets, "robots.txt"))
	if err != nil {
		return "", false
	}
	index = c.Site.Origin() + "/sitemap_index.xml"
	want := config.NormalizeSiteURL(index)
	for _, line := range strings.Split(string(b), "\n") {
		line, _, _ = strings.Cut(line, "#")
		// Field names are case-insensitive, and a value may follow the
		// colon without a space.
		key, value, ok := strings.Cut(line, ":")
		if ok && strings.EqualFold(strings.TrimSpace(key), "sitemap") && config.NormalizeSiteURL(strings.TrimSpace(value)) == want {
			return index, false
		}
	}
	return index, true
}

func writeWrangler(c *config.Config, output string) error {
	if err := fsutil.WriteFile(filepath.Join(output, "wrangler.toml"), strings.NewReader(site.WranglerConfig(c))); err != nil {
		return err
	}
	if c.Render.Mode != "static" {
		return nil
	}
	// The whole directory is served, and this file names the database.
	return fsutil.WriteFile(filepath.Join(output, ".assetsignore"), strings.NewReader("wrangler.toml\n"))
}

// Dev runs the development server, passing args on to `nuxt dev`.
func Dev(p *config.Project, o Options, args []string) error {
	app, err := prepare(p, o, false)
	if err != nil {
		return err
	}
	if app.managed {
		stop := mirror(p, app.dir, o.Stderr)
		defer stop()
	}
	return app.nuxt(o, append([]string{"dev", "--port", fmt.Sprint(p.Config.Dev.Port)}, args...)...)
}

// mirror copies edits to the project's components and static files into the
// application while the development server runs. Content needs no copying: the
// application reads it where it is.
func mirror(p *config.Project, dir string, warn io.Writer) (stop func()) {
	sync := mirrorPass(p, dir, warn)
	sync()
	done := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				sync()
			}
		}
	}()
	return func() { close(done); <-finished }
}

// mirrorPass returns the function that brings the application up to date
// with the files mirror watches, reporting what it leaves out to warn.
func mirrorPass(p *config.Project, dir string, warn io.Writer) (sync func()) {
	var mirrors []*fsutil.Mirror
	add := func(src, dst string, reject func(string, fs.FileInfo) error) {
		if src != "" {
			mirrors = append(mirrors, fsutil.NewMirror(filepath.Join(p.Root, src), filepath.Join(dir, dst), reject))
		}
	}
	add(p.Config.Site.Components, filepath.Join("app", "components", "content"), nil)
	// A static file added while the server runs gets the checks the build
	// gives it (site.CheckNames, and the files the family owns); one that
	// fails them is reported, not copied.
	assets := p.Config.Site.Assets
	add(assets, "public", func(rel string, info fs.FileInfo) error {
		if err := site.NameError("site.assets", filepath.ToSlash(filepath.Join(assets, rel)), info.IsDir()); err != nil {
			return err
		}
		if err := site.FamilyFileError(p.Family, assets, filepath.ToSlash(rel), filepath.Join(p.Root, assets, rel), info.IsDir()); err != nil {
			return err
		}
		// The favicon is in the application with the family's bytes, which
		// this file repeats, so the mirror neither copies nor removes it.
		if site.IsFamilyFavicon(p.Family, filepath.ToSlash(rel)) {
			return fsutil.ErrSkip
		}
		return nil
	})

	return func() {
		for _, m := range mirrors {
			if err := m.Sync(); err != nil {
				fmt.Fprintln(warn, "docyard:", err)
			}
		}
	}
}

// prepare brings the application to the point where Nuxt can run.
func prepare(p *config.Project, o Options, publish bool) (*application, error) {
	c := p.Config
	if !o.NoHooks && c.Hooks.BeforeBuild != "" {
		if err := hook(p, o, c.Hooks.BeforeBuild); err != nil {
			return nil, fmt.Errorf("hooks.before_build: %w", err)
		}
	}

	app := &application{managed: c.Site.NuxtProject == ""}
	if app.managed {
		if err := landing.Check(filepath.Join(p.Root, c.Site.Content)); err != nil {
			return nil, err
		}
		dir, err := Export(p, o)
		if err != nil {
			return nil, err
		}
		app.dir = dir
	} else {
		if o.Workspace != "" {
			return nil, errors.New("--workspace applies to the managed application, and site.nuxt_project is set")
		}
		app.dir = filepath.Join(p.Root, c.Site.NuxtProject)
		// The application's public folder, where the API files go, is served
		// as it is, so its names get the check site.assets gets.
		public := filepath.Join(app.dir, "public")
		if _, err := os.Stat(public); err == nil {
			if err := site.CheckNames("site.nuxt_project", public, filepath.ToSlash(filepath.Join(c.Site.NuxtProject, "public"))); err != nil {
				return nil, err
			}
		}
		if o.APIDir != "" {
			if err := fsutil.CopyTree(o.APIDir, filepath.Join(app.dir, "public", "docyard")); err != nil {
				return nil, fmt.Errorf("API files: %w", err)
			}
		}
	}

	var apiNames []string
	if o.APIDir == "" && len(c.APIs) > 0 {
		names, err := extractNamed(p, o, filepath.Join(app.dir, "public", "docyard"))
		if err != nil {
			return nil, err
		}
		apiNames = names
	}

	slots, err := pastVersions(p, o)
	if err != nil {
		return nil, err
	}
	if o.APIDir == "" {
		if err := siteVersionAPIs(p, o, slots, filepath.Join(app.dir, "public", "docyard"), apiNames); err != nil {
			return nil, fmt.Errorf("versions: %w", err)
		}
	}
	env, err := site.Env(p, app.dir, slots, os.Getenv)
	if err != nil {
		return nil, err
	}
	app.env = environ(env)
	if err := writeLegal(p, o); err != nil {
		return nil, err
	}

	if publish && len(c.Python.Packages) > 0 {
		if err := index(p, filepath.Join(app.dir, "public", c.Python.IndexPath)); err != nil {
			return nil, err
		}
	}

	if !o.NoInstall {
		name, args, err := Installer(tools.Look)
		if err != nil {
			return nil, fmt.Errorf("install dependencies: %w", err)
		}
		if app.managed {
			// The release ships the dependency versions it was tested with.
			args = append(args, "--frozen-lockfile")
		}
		dir := app.dir
		if name == "npm" {
			// npm reads the package.json of the directory it runs in, and
			// refuses the application's (its overrides are Bun's). It runs
			// elsewhere, and Bun is told where the application is.
			args = append(args, "--cwd", app.dir)
			dir = os.TempDir()
		}
		if err := app.commandIn(o, dir, tools.Path(name), args...); err != nil {
			return nil, fmt.Errorf("install dependencies: %w", err)
		}
	}
	return app, nil
}

// BunVersion is the Bun that npm fetches on a machine without one.
const BunVersion = "1.3.13"

// Installer is the command that installs the site's dependencies, up to and
// including "install". Bun does it, from the lockfile a release ships. On a
// machine with Node and npm but no Bun, npm fetches that Bun as a package
// and runs it, so the same lockfile applies and nothing else needs
// installing. lookPath finds a program (tools.Look).
func Installer(lookPath func(string) (string, error)) (string, []string, error) {
	if _, err := lookPath("bun"); err == nil {
		return "bun", []string{"install"}, nil
	}
	if _, err := lookPath("npm"); err == nil {
		return "npm", []string{"exec", "--yes", "--package=bun@" + BunVersion, "--", "bun", "install"}, nil
	}
	return "", nil, errors.New("neither bun nor npm was found on PATH; run `docyard check`")
}

func extract(p *config.Project, o Options, dest string) error {
	_, err := extractNamed(p, o, dest)
	return err
}

// extractNamed is extract that also returns the name each [[api]] table was
// written under, in configuration order.
func extractNamed(p *config.Project, o Options, dest string) ([]string, error) {
	runOpts := run.Options{Strict: o.Strict || p.Config.Extract.Strict, Log: o.Stderr, Pins: o.Pins}
	if !o.NoCache {
		dir, err := run.OpenCache(p.Root)
		if err != nil {
			return nil, err
		}
		runOpts.CacheDir = dir
	}
	report := run.ExtractAPIs(p.Config.APIs, p.Root, runOpts)
	if o.Stderr != nil {
		report.WriteSummary(o.Stderr)
	}
	if err := report.Err(); err != nil {
		return nil, err
	}
	written, err := report.Write(dest)
	if err != nil {
		return nil, err
	}
	// The directory is filled on every run; an API removed from the
	// configuration must not stay in it.
	return report.Names, run.PruneStale(dest, written)
}

func pastVersions(p *config.Project, o Options) ([]versions.Slot, error) {
	v := p.Config.Versions
	if v == nil {
		return nil, nil
	}
	slots, err := versions.Discover(versions.Options{Dir: p.Root, Filter: v.Filter, Granularity: v.Granularity, Exclude: v.Exclude})
	if err != nil {
		return nil, fmt.Errorf("versions: %w", err)
	}
	content := v.ContentPath
	if content == "" {
		content = p.Config.Site.Content
	}
	out := filepath.Join(p.Root, config.WorkspaceDir, "versions")
	if err := os.RemoveAll(out); err != nil {
		return nil, err
	}
	return versions.Extract(p.Root, slots, content, out, o.Stderr)
}

func index(p *config.Project, out string) error {
	projects, err := pypi.BuildAll(p.Config.Python.Packages, p.Root, out)
	if err != nil {
		return err
	}
	return pypi.WriteIndex(out, projects)
}

// environ merges the application's variables into the caller's.
func environ(extra map[string]string) []string {
	keys := make([]string, 0, len(extra))
	for k := range extra {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	env := os.Environ()
	for _, k := range keys {
		// A later entry wins over an inherited one.
		env = append(env, k+"="+extra[k])
	}
	return env
}

func hook(p *config.Project, o Options, script string) error {
	shell := []string{"sh", "-c", script}
	if runtime.GOOS == "windows" {
		shell = []string{"cmd", "/C", script}
	}
	cmd := proc.Untimed(shell[0], shell[1:]...)
	cmd.Dir = p.Root
	cmd.Env = environ(p.Config.Env)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = o.Stdin, o.Stdout, o.Stderr
	return cmd.Run(shell[0])
}

func (a *application) command(o Options, name string, args ...string) error {
	return a.commandIn(o, a.dir, name, args...)
}

// commandIn runs a program with the application's environment in dir.
func (a *application) commandIn(o Options, dir, name string, args ...string) error {
	cmd := proc.Untimed(name, args...)
	cmd.Dir = dir
	cmd.Env = a.env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = o.Stdin, o.Stdout, o.Stderr
	err := cmd.Run(filepath.Base(name) + " " + strings.Join(args, " "))
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("%s was not found on PATH; run `docyard check`", name)
	}
	return err
}

// Bin finds an installed program of the application, looking in the directory's
// node_modules and its parents', as a workspace install may hoist it.
func Bin(dir, name string) (string, error) {
	suffixes := []string{""}
	if runtime.GOOS == "windows" {
		suffixes = []string{".exe", ".cmd"}
	}
	for current := dir; ; current = filepath.Dir(current) {
		for _, suffix := range suffixes {
			path := filepath.Join(current, "node_modules", ".bin", name+suffix)
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				return path, nil
			}
		}
		if filepath.Dir(current) == current {
			return "", fmt.Errorf("%s is not installed in %s; run without --no-install", name, dir)
		}
	}
}

func (a *application) nuxt(o Options, args ...string) error {
	// Never through bunx, which retries forever when offline and a program
	// is missing.
	nuxt, err := Bin(a.dir, "nuxt")
	if err != nil {
		return err
	}
	return a.command(o, nuxt, args...)
}

// ApplicationDir is the directory of a project's Nuxt application.
func ApplicationDir(p *config.Project) string {
	if p.Config.Site.NuxtProject != "" {
		return filepath.Join(p.Root, p.Config.Site.NuxtProject)
	}
	return site.DefaultWorkspace(p.Root)
}

// writeLegal writes the license page and the cookie policy the configuration
// asks for into the generated content directory, which the site reads as a
// content source. It always runs, so a page turned off since the last build is
// removed. A project's own Nuxt application reads the directory when its
// content configuration adds the source, as the site template does.
func writeLegal(p *config.Project, o Options) error {
	c := p.Config
	written, warnings, err := legal.Generate(p.Root, filepath.Join(p.Root, c.Site.Content), legal.Options{
		LicensePage:          c.Legal.License.Page,
		SoftwareLicense:      c.Legal.License.Software,
		DocumentationLicense: c.Legal.License.Documentation,
		Files:                c.Legal.License.Files,
		Repo:                 c.Site.Repo,
		SiteTitle:            c.Site.Title,
		CookiePolicy:         c.Legal.Cookies.Policy,
		Contact:              c.Legal.Cookies.Contact,
		Input: legal.CookieInput{
			RenderMode:    c.Render.Mode,
			RenderTarget:  c.Render.Target,
			SearchBackend: c.Search.Backend,
			FontsHost:     fontsHost(c),
		},
	}, site.GeneratedContentDir(p.Root))
	if err != nil {
		return fmt.Errorf("legal pages: %w", err)
	}
	if o.Stderr != nil {
		for _, path := range written {
			fmt.Fprintf(o.Stderr, "docyard: wrote %s\n", path)
		}
		for _, w := range warnings {
			fmt.Fprintf(o.Stderr, "docyard: warning: %s\n", w)
		}
	}
	return nil
}

// themeFontsHost is where the theme loads its typefaces from unless
// DOCYARD_THEME_FONTS_LINK points elsewhere (see the theme's nuxt.config.ts).
const themeFontsHost = "fonts.googleapis.com"

// fontsHost is the host the site's typefaces load from, or "" when the site
// serves them itself (a link without a host).
func fontsHost(c *config.Config) string {
	link := c.Env["DOCYARD_THEME_FONTS_LINK"]
	if link == "" {
		link = os.Getenv("DOCYARD_THEME_FONTS_LINK")
	}
	if link == "" {
		return themeFontsHost
	}
	u, err := url.Parse(link)
	if err != nil {
		return themeFontsHost
	}
	return u.Hostname()
}
