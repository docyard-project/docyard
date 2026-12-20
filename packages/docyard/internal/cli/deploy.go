package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/build"
	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/deploy"
	"github.com/docyard-project/docyard/packages/docyard/internal/deps"
	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

func newDeployCmd(opts *options) *cobra.Command {
	var o build.Options
	var noBuild, force bool
	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Build the site and publish it where [deploy] says",
		Long: `Builds the site and publishes it. Cloudflare uses the wrangler installed with
the site and its usual credentials (CLOUDFLARE_API_TOKEN and
CLOUDFLARE_ACCOUNT_ID, or "wrangler login"). Publishing to another repository
uses git's own access, such as a deploy key.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			project, err := opts.project()
			if err != nil {
				return err
			}
			if err := deployable(project.Config); err != nil {
				return err
			}
			do, err := opts.depsOptions(cmd, opts.buildMode())
			if err != nil {
				return err
			}
			// Publishing reads no design, so a deploy-only job needs no
			// access to the repositories the lock pins.
			do.LockOnly = noBuild
			res, err := deps.Resolve(project, do)
			if err != nil {
				return err
			}
			o.Pins = res.APIPins
			if !noBuild {
				if err := build.Build(project, streams(cmd, o)); err != nil {
					return err
				}
			}
			return publish(cmd, project, force)
		},
	}
	cmd.Flags().BoolVar(&noBuild, "no-build", false, "Publish the site already in site.output")
	cmd.Flags().BoolVar(&force, "force", false, "Replace a branch that does not hold a published site")
	buildFlags(cmd, &o)
	return cmd
}

// deployable fails before a build that could not be published.
func deployable(c *config.Config) error {
	switch {
	case c.Deploy.Provider == "none":
		return errors.New("deploy.provider is \"none\"; set it in [deploy]")
	case c.Deploy.Provider == "github-pages" && c.Deploy.Repository == "":
		return errors.New("GitHub only lets a repository publish itself from inside Actions: run `docyard init --ci github-pages` to write that workflow, or set deploy.repository to publish to another repository")
	}
	return nil
}

func publish(cmd *cobra.Command, p *config.Project, force bool) error {
	c := p.Config
	d := c.Deploy
	output := filepath.Join(p.Root, c.Site.Output)
	if _, err := os.Stat(output); err != nil {
		return fmt.Errorf("%s does not exist; build the site first", c.Site.Output)
	}

	if d.Provider == "github-pages" {
		repository := d.Repository
		if strings.HasPrefix(repository, ".") {
			repository = filepath.Join(p.Root, repository)
		}
		return deploy.Pages{
			Repository: repository,
			Branch:     d.Branch,
			Path:       d.Path,
			Keep:       d.Keep,
			Source:     output,
			Message:    message(p),
			Force:      force,
			Log:        cmd.ErrOrStderr(),
		}.Publish()
	}

	wrangler, err := installedWrangler(p)
	if err != nil {
		return err
	}
	relative := filepath.ToSlash(filepath.Clean(c.Site.Output))
	var args []string
	if d.Provider == "cloudflare-pages" {
		args = []string{"pages", "deploy", relative, "--project-name=" + d.ProjectName}
		if d.Branch != "" {
			args = append(args, "--branch="+d.Branch)
		}
	} else {
		if c.Render.Target != "cloudflare-workers" {
			return errors.New("render.target must be \"cloudflare-workers\" to deploy a Worker")
		}
		args = []string{"deploy", "--config", relative + "/wrangler.toml"}
	}
	run := proc.Untimed(wrangler, args...)
	run.Dir = p.Root
	run.Stdin, run.Stdout, run.Stderr = cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()
	return run.Run("wrangler " + args[0])
}

// message names what is published, with the source commit when there is one.
func message(p *config.Project) string {
	out, err := proc.Command(tools.Path("git"), "-C", p.Root, "rev-parse", "--short", "HEAD").Output("git rev-parse")
	if err != nil {
		return "Deploy " + p.Config.Site.Title
	}
	return fmt.Sprintf("Deploy %s from %s", p.Config.Site.Title, strings.TrimSpace(string(out)))
}
