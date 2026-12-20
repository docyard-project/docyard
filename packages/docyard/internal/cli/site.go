package cli

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/build"
	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/deps"
	"github.com/docyard-project/docyard/packages/docyard/internal/preview"
	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

// buildFlags adds the flags that adjust the build steps to cmd.
func buildFlags(cmd *cobra.Command, o *build.Options) {
	cmd.Flags().StringVar(&o.Workspace, "workspace", "", "Directory for the managed application (default: .docyard/site)")
	cmd.Flags().StringVar(&o.APIDir, "api-dir", "", "Use these extracted API files instead of extracting")
	cmd.Flags().BoolVar(&o.NoInstall, "no-install", false, "The application's dependencies are already installed")
	cmd.Flags().BoolVar(&o.NoHooks, "no-hooks", false, "Do not run [hooks]")
	cmd.Flags().BoolVar(&o.Strict, "strict", false, "Fail when an API extraction reports warnings or errors")
	cmd.Flags().BoolVar(&o.NoCache, "no-cache", false, "Extract every API even when its sources and tools are unchanged")
}

func streams(cmd *cobra.Command, o build.Options) build.Options {
	o.Stdin, o.Stdout, o.Stderr = cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()
	return o
}

func newBuildCmd(opts *options) *cobra.Command {
	var o build.Options
	cmd := &cobra.Command{
		Use:   "build",
		Short: "Build the site into site.output",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			project, res, err := opts.load(cmd, opts.buildMode())
			if err != nil {
				return err
			}
			o.Pins = res.APIPins
			return build.Build(project, streams(cmd, o))
		},
	}
	buildFlags(cmd, &o)
	return cmd
}

func newDevCmd(opts *options) *cobra.Command {
	var o build.Options
	var port int
	var host string
	cmd := &cobra.Command{
		Use:   "dev [-- nuxt flags]",
		Short: "Serve the site while you edit it",
		RunE: func(cmd *cobra.Command, args []string) error {
			project, res, err := opts.load(cmd, opts.buildMode())
			if err != nil {
				return err
			}
			o.Pins = res.APIPins
			if port != 0 {
				project.Config.Dev.Port = port
			}
			if host != "" {
				args = append([]string{"--host", host}, args...)
			}
			return build.Dev(project, streams(cmd, o), args)
		},
	}
	cmd.Flags().IntVar(&port, "port", 0, "Port (default: dev.port)")
	cmd.Flags().StringVar(&host, "host", "", "Address to listen on, e.g. 0.0.0.0")
	buildFlags(cmd, &o)
	return cmd
}

func newSiteCmd(opts *options) *cobra.Command {
	group := &cobra.Command{
		Use:   "site",
		Short: "Work with the managed site application",
	}
	var o build.Options
	export := &cobra.Command{
		Use:   "export <directory>",
		Short: "Write the application without installing or building it",
		Long: `Writes the application into a new or previously exported directory. It needs
no network. Install its dependencies there with "bun install --frozen-lockfile",
then run "docyard build --workspace <directory> --no-install".`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Export runs where nothing may be fetched, such as a Nix build,
			// so it needs a current lock and never writes one.
			project, _, err := opts.load(cmd, deps.Offline)
			if err != nil {
				return err
			}
			o.Workspace = args[0]
			dir, err := build.Export(project, streams(cmd, o))
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "docyard: application written to %s\n", dir)
			return nil
		},
	}
	export.Flags().StringVar(&o.APIDir, "api-dir", "", "Include these extracted API files")
	group.AddCommand(takes(export, lockFlags...))
	return group
}

func newPreviewCmd(opts *options) *cobra.Command {
	var port int
	var host string
	cmd := &cobra.Command{
		Use:   "preview",
		Short: "Serve the built site from site.output",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			project, err := opts.project()
			if err != nil {
				return err
			}
			if port == 0 {
				port = project.Config.Dev.Port
			}
			return servePreview(cmd, project, host, port)
		},
	}
	cmd.Flags().IntVar(&port, "port", 0, "Port (default: dev.port)")
	cmd.Flags().StringVar(&host, "host", "127.0.0.1", "Address to listen on")
	return cmd
}

func servePreview(cmd *cobra.Command, p *config.Project, host string, port int) error {
	c := p.Config
	output := filepath.Join(p.Root, c.Site.Output)
	if _, err := os.Stat(output); err != nil {
		return fmt.Errorf("%s does not exist; run `docyard build` first", c.Site.Output)
	}
	address := net.JoinHostPort(host, strconv.Itoa(port))

	var runner *proc.Cmd
	// A Cloudflare target is served by Cloudflare's local runtime, which also
	// reads the generated wrangler.toml. It serves from the root only.
	cloudflare := c.Render.IsCloudflare() && c.Site.BasePath() == "/"
	switch {
	case c.Render.Mode == "static" && !cloudflare:
		fmt.Fprintf(cmd.ErrOrStderr(), "docyard: serving %s at http://%s%s\n", c.Site.Output, address, c.Site.BasePath())
		return http.ListenAndServe(address, preview.Handler(output, c.Site.BasePath()))
	case c.Render.Target == "node":
		runner = proc.Untimed(tools.Path("node"), filepath.Join(output, "server", "index.mjs"))
		runner.Env = append(os.Environ(), "HOST="+host, "PORT="+strconv.Itoa(port), "NUXT_APP_BASE_URL="+c.Site.BasePath())
	default:
		wrangler, err := installedWrangler(p)
		if err != nil {
			return err
		}
		args := []string{"dev", "--config", filepath.Join(output, "wrangler.toml"), "--ip", host, "--port", strconv.Itoa(port)}
		if c.Render.Target == "cloudflare-pages" {
			args = []string{"pages", "dev", output, "--ip", host, "--port", strconv.Itoa(port), "--compatibility-flags", "nodejs_compat", "--compatibility-date", "2025-01-01"}
			if c.Render.ContentRuntime == "d1" {
				args = append(args, "--d1", "DB="+c.Deploy.D1DatabaseID)
			}
		}
		runner = proc.Untimed(wrangler, args...)
		runner.Env = os.Environ()
	}
	runner.Dir = p.Root
	runner.Stdin, runner.Stdout, runner.Stderr = cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()
	err := runner.Run(filepath.Base(runner.Args[0]))
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("%s was not found on PATH; run `docyard check`", runner.Args[0])
	}
	return err
}

// installedWrangler finds the wrangler that came with the site's dependencies.
func installedWrangler(p *config.Project) (string, error) {
	dir := build.ApplicationDir(p)
	return build.Bin(dir, "wrangler")
}
