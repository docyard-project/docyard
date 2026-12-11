package cli

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/pypi"
)

func newPypiCmd(opts *options) *cobra.Command {
	group := &cobra.Command{
		Use:   "pypi",
		Short: "Build and host Python distributions at a PEP 503 index",
	}
	build := &cobra.Command{
		Use:   "build",
		Short: "Build the [python] packages and write a PEP 503 simple index",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			project, err := opts.project()
			if err != nil {
				return err
			}
			cfg := project.Config.Python
			if len(cfg.Packages) == 0 {
				fmt.Fprintln(cmd.ErrOrStderr(), "docyard: no packages configured; nothing to build")
				return nil
			}
			out, _ := cmd.Flags().GetString("out")
			if out == "" {
				out = cfg.IndexPath
			}
			if !filepath.IsAbs(out) {
				out = filepath.Join(project.Root, out)
			}
			projects, err := pypi.BuildAll(cfg.Packages, project.Root, out)
			if err != nil {
				return err
			}
			if err := pypi.WriteIndex(out, projects); err != nil {
				return fmt.Errorf("write index: %w", err)
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "docyard: wrote simple index for %d project(s) to %s\n", len(projects), out)
			return nil
		},
	}
	build.Flags().String("out", "", "Output directory, relative to the project root (default: python.index_path)")
	group.AddCommand(build)
	return group
}
