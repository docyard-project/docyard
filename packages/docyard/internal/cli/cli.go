// Package cli is the docyard command line, shared by the Go program and the
// bindings that expose it as a command.
package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
	"github.com/docyard-project/docyard/packages/docyard/internal/version"
)

// options are the flags every command that reads a project shares.
type options struct {
	config string
	root   string
}

// project loads the configuration named by the flags, or else by
// DOCYARD_CONFIG and DOCYARD_ROOT, or else found from the working directory.
func (o *options) project() (*config.Project, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	first := func(values ...string) string {
		for _, v := range values {
			if v != "" {
				return v
			}
		}
		return ""
	}
	return config.Resolve(config.Source{
		ConfigPath: first(o.config, os.Getenv("DOCYARD_CONFIG")),
		Root:       first(o.root, os.Getenv("DOCYARD_ROOT")),
		Dir:        wd,
	})
}

// New builds the command tree.
func New() *cobra.Command {
	opts := &options{}
	root := &cobra.Command{
		Use:     "docyard",
		Version: version.Version,
		Short:   "Documentation sites and API references for software projects",
		Long: `Docyard builds documentation sites from Markdown and from API references
extracted from Python, Rust, TypeScript, and OpenAPI sources. A docyard.toml
in a project's root describes the project.`,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.PersistentFlags().StringVar(&opts.config, "config", "", "Path to the configuration file (default: docyard.toml, searched upwards; or $DOCYARD_CONFIG)")
	root.PersistentFlags().StringVar(&opts.root, "root", "", "Project directory its paths refer to (default: the file's directory; or $DOCYARD_ROOT)")
	// Where the programs docyard runs are. This differs per machine, so it is
	// given on the command line or in the environment, never in docyard.toml.
	located := map[string]*string{}
	for _, name := range tools.Names {
		located[name] = root.PersistentFlags().String(name, "", tools.Help(name))
	}
	root.PersistentPreRunE = func(*cobra.Command, []string) error {
		tools.Reset()
		for _, name := range tools.Names {
			path := *located[name]
			if path == "" {
				path = os.Getenv(tools.EnvName(name))
			}
			if path == "" {
				continue
			}
			if err := tools.Use(name, path); err != nil {
				return err
			}
		}
		return nil
	}
	root.AddCommand(
		newBuildCmd(opts),
		newCheckCmd(opts),
		newDeployCmd(opts),
		newDesignCmd(),
		newDevCmd(opts),
		newDiffCmd(),
		newExtractCmd(opts),
		newInitCmd(),
		newPreviewCmd(opts),
		newPypiCmd(opts),
		newSchemaCmd(),
		newSiteCmd(opts),
		newVersionsCmd(),
	)
	return root
}

// Run executes one command line, without the program name, and returns the
// process exit status.
func Run(args []string, stdout, stderr io.Writer) int {
	cmd := New()
	cmd.SetArgs(args)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(stderr, "docyard:", err)
		return 1
	}
	return 0
}
