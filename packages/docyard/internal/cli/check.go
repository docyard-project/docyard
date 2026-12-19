package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/build"
	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/deps"
	"github.com/docyard-project/docyard/packages/docyard/internal/landing"
	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/site"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

// minimumNode is the oldest Node.js the site application runs on.
const minimumNode = 24

func newCheckCmd(opts *options) *cobra.Command {
	var skipTools bool
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Check docyard.toml, the files it names, and the tools it needs",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			project, err := opts.project()
			var problems []error
			// A route rule that does not fit the project's files is one
			// problem among the others.
			var routes *config.RouteRulesError
			switch {
			case errors.As(err, &routes) && project != nil:
				problems = append(problems, routes)
			case err != nil:
				return err
			}
			// A lock problem, or a --source that does not fit, is one of the
			// problems, so the report lists the others too.
			var res *deps.Result
			var resolveErr error
			if do, err := opts.depsOptions(cmd, opts.buildMode()); err != nil {
				resolveErr = err
			} else {
				res, resolveErr = deps.Resolve(project, do)
			}
			if resolveErr != nil {
				problems = append(problems, resolveErr)
			}
			problems = append(problems, checkPaths(project)...)
			// A git design that did not resolve is still its src, not a file;
			// the lock's problem already covers it.
			if resolveErr == nil || !strings.HasPrefix(project.Config.Site.Design, "git+") {
				if _, err := site.Env(project, site.DefaultWorkspace(project.Root), nil, os.Getenv); err != nil {
					problems = append(problems, err)
				}
			}
			if !skipTools {
				problems = append(problems, checkTools(project.Config)...)
			}
			if len(problems) > 0 {
				return fmt.Errorf("%s:\n%w", project.ConfigPath, errors.Join(problems...))
			}
			printOrigins(cmd.OutOrStdout(), res.Origins)
			fmt.Fprintf(cmd.OutOrStdout(), "ok: %s\n", project.ConfigPath)
			return nil
		},
	}
	cmd.Flags().BoolVar(&skipTools, "skip-tools", false, "Do not look for the programs a build needs")
	return cmd
}

// checkPaths reports the files and directories the configuration names that do
// not exist in the project.
func checkPaths(p *config.Project) []error {
	var problems []error
	need := func(key, rel string, dir bool) {
		if rel == "" {
			return
		}
		path := rel
		if !filepath.IsAbs(path) {
			path = filepath.Join(p.Root, rel)
		}
		info, err := os.Stat(path)
		switch {
		case err != nil:
			problems = append(problems, fmt.Errorf("%s: %q does not exist", key, rel))
		case dir && !info.IsDir():
			problems = append(problems, fmt.Errorf("%s: %q is not a directory", key, rel))
		}
	}

	c := p.Config
	if c.Site.NuxtProject == "" {
		// An application of the project's own decides where its content is.
		need("site.content", c.Site.Content, true)
		if err := landing.Check(filepath.Join(p.Root, c.Site.Content)); err != nil {
			problems = append(problems, err)
		}
	}
	need("site.assets", c.Site.Assets, true)
	need("site.components", c.Site.Components, true)
	for i, file := range c.Site.CSS {
		need(fmt.Sprintf("site.css[%d]", i), file, false)
	}
	need("site.nuxt_project", c.Site.NuxtProject, true)
	for i, api := range c.APIs {
		// A remote source is checked when it is fetched.
		if spec, err := source.Parse(api.Src); err == nil && !spec.Remote() {
			need(fmt.Sprintf("api[%d].src", i), api.Src, api.Language == "rust")
		}
	}
	for i, pkg := range c.Python.Packages {
		need(fmt.Sprintf("python.packages[%d].src", i), pkg.Src, true)
	}
	return problems
}

// checkTools reports the programs this project's build needs and cannot find.
func checkTools(c *config.Config) []error {
	var problems []error
	missing := func(program, why string) bool {
		if _, err := tools.Look(program); err != nil {
			problems = append(problems, fmt.Errorf("%s: not found on PATH (%s)", program, why))
			return true
		}
		return false
	}

	if _, _, err := build.Installer(tools.Look); err != nil {
		problems = append(problems, errors.New("bun or npm: neither found on PATH (one of them installs the site's dependencies; npm comes with Node, Bun is at https://bun.sh)"))
	}
	if !missing("node", fmt.Sprintf("builds the site; version %d or newer", minimumNode)) {
		out, err := proc.Command(tools.Path("node"), "--version").Output("node --version")
		version := strings.TrimSpace(string(out))
		major, _ := strconv.Atoi(strings.Split(strings.TrimPrefix(version, "v"), ".")[0])
		if err != nil || major < minimumNode {
			problems = append(problems, fmt.Errorf("node: version %d or newer is needed, found %q", minimumNode, version))
		}
	}

	languages := map[string]bool{}
	for _, api := range c.APIs {
		languages[api.Language] = true
	}
	if languages["python"] && !pythonImports("griffe") {
		problems = append(problems, errors.New("griffe: no python3 that can import it (extracts Python APIs; install the griffe package)"))
	}
	if languages["rust"] {
		missing("cargo", "extracts Rust APIs; a nightly toolchain is needed")
	}
	if c.Versions != nil {
		missing("git", "reads past versions from tags")
	}
	for _, pkg := range c.Python.Packages {
		if pkg.Src != "" {
			missing("uv", "builds the packages for the Python index")
			break
		}
	}
	return problems
}

func pythonImports(module string) bool {
	path, err := tools.Look(tools.Python())
	if err != nil {
		return false
	}
	return proc.Command(path, "-c", "import "+module).Run("python") == nil
}

// printOrigins writes where each remote source that supplied settings came
// from, and the settings it supplied, one per indented line:
// the first 12 hex digits of its locked commit,
// or the directory --source put in its place.
func printOrigins(w io.Writer, origins []deps.Origin) {
	for _, o := range origins {
		if o.Dir != "" {
			fmt.Fprintf(w, "%s: %s from %s\n", o.Role, o.Src, o.Dir)
		} else {
			fmt.Fprintf(w, "%s: %s at %s\n", o.Role, o.Src, o.Commit[:12])
		}
		for _, key := range o.Keys {
			fmt.Fprintf(w, "  %s\n", key)
		}
	}
}
