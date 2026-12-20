package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/build"
	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/deps"
)

func newDesignCmd(opts *options) *cobra.Command {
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
a directory holding one (default: the current directory, or the project
directory that --root, --config, DOCYARD_ROOT, or DOCYARD_CONFIG names), or a
built-in preset.
Editing the DESIGN.md or the extra.css beside it, or the presets it extends,
restarts the server with the change. No docyard.toml is needed.

The specimen shows a family's bar and site menu. Inside a project with a
[family] table it shows that family's: a root's own, or a member's from its
root at the commit in docyard.lock (--lock), taken from --source
family=<dir>, the source cache, or a fetch of that commit. The lock is read
for that commit only and never written, also in CI. Elsewhere it shows a
sample family, whose sites are the specimen and its pages. A family that
cannot be shown is a warning, and the sample family is shown instead; a
--source with no tree to replace, or a --root or --config without a
configuration, is an error.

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
			switch {
			case len(args) == 1:
				s.Design = args[0]
			// The project --root or --config names holds the default design,
			// as it holds the family the specimen shows.
			case opts.namesProject():
				if s.Design, err = opts.projectDir(); err != nil {
					return err
				}
			}
			// FamilyView ignores the mode and never writes the lock.
			do, err := opts.depsOptions(cmd, deps.Write)
			if err != nil {
				return err
			}
			if s.Family, err = previewFamily(opts, do, cmd.ErrOrStderr()); err != nil {
				return err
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
	group.AddCommand(takes(preview, "lock", "source"))
	return group
}

// previewFamily is the family of the project the command runs in, for the
// specimen: nil, which shows the sample family, outside a project and in a
// project without [family].
// It reads the project's lock only for a member's root commit (deps.FamilyView).
//
// What the command line names and cannot be had is an error: a --root or
// --config without a configuration that loads, and a --source with no tree
// to replace. What it cannot show of a configuration found from the working
// directory is a warning to stderr, and the specimen shows the sample family.
func previewFamily(opts *options, do deps.Options, stderr io.Writer) (*config.FamilyView, error) {
	p, err := opts.project()
	if p == nil {
		switch {
		case opts.namesProject():
			return nil, err
		case errors.Is(err, config.ErrNotFound):
			return nil, deps.RefuseViewSources(nil, do)
		case len(do.Sources) > 0:
			return nil, err
		}
		// Nothing shows whether this project has a family.
		fmt.Fprintf(stderr, "docyard: warning: %s could not be read (%v); showing the sample family\n", foundName(), err)
		return nil, nil
	}
	// The project's route rules do not matter to its family.
	if err := deps.RefuseViewSources(p, do); err != nil {
		return nil, err
	}
	view, err := deps.FamilyView(p, do)
	if err != nil {
		fmt.Fprintf(stderr, "docyard: warning: the family's bar is not shown (%v); showing the sample family\n", err)
		return nil, nil
	}
	return view, nil
}

// foundName is the name of the configuration file found from the working
// directory upward, or docyard.toml when none is found.
func foundName() string {
	if wd, err := os.Getwd(); err == nil {
		if path, err := config.Find(wd); err == nil {
			return filepath.Base(path)
		}
	}
	return config.Filenames[0]
}
