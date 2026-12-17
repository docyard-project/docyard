package cli

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/build"
)

func newDesignCmd() *cobra.Command {
	group := &cobra.Command{
		Use:   "design",
		Short: "Develop a design",
	}
	var s build.Specimen
	var o build.Options
	preview := &cobra.Command{
		Use:   "preview [design]",
		Short: "Show a design on a specimen site of every page type",
		Long: `Shows a design on a specimen: a small site with every page type, element, and
component, and an API reference for each language. The design is a DESIGN.md,
a directory holding one (default: the current directory), or a built-in preset.
Editing the DESIGN.md or the extra.css beside it, or the presets it extends,
restarts the server with the change. No docyard.toml is needed.

With --check the specimen is built instead of served, and the command fails
when the design is rejected or a page is missing from the result. --output
keeps the built site, for taking screenshots of it.

--sample shows the design on the sample instead: one page with every element
and component, a guide and a small API reference around it, so the navigation
and the API layout show too. It is small enough to host one per design. --url
builds either specimen for the address it is served at.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			s.Dir = dir
			if len(args) == 1 {
				s.Design = args[0]
			}
			return build.PreviewDesign(s, streams(cmd, o))
		},
	}
	preview.Flags().IntVar(&s.Port, "port", 0, "Port (default: dev.port)")
	preview.Flags().StringVar(&s.Host, "host", "", "Address to listen on, e.g. a tailnet address (default: this machine only)")
	preview.Flags().BoolVar(&s.Check, "check", false, "Build the specimen and check every page came out, instead of serving it")
	preview.Flags().StringVar(&s.Output, "output", "", "With --check, copy the built site to this directory")
	preview.Flags().BoolVar(&s.Sample, "sample", false, "Show the design on the sample: one page of every element, with a small site around it")
	preview.Flags().StringVar(&s.URL, "url", "", "Address the specimen is built for, such as https://example.org/themes/chart/specimen/ (default: the root of a host)")
	preview.Flags().BoolVar(&o.NoInstall, "no-install", false, "The application's dependencies are already installed")
	group.AddCommand(preview)
	return group
}
