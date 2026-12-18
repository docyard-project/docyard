// Package cli is the docyard command line, shared by the Go program and the
// bindings that expose it as a command.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/deps"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
	"github.com/docyard-project/docyard/packages/docyard/internal/version"
)

// options are the flags every command that reads a project shares.
type options struct {
	config  string
	root    string
	lock    string
	locked  bool
	sources []string
}

func first(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// project loads the configuration named by the flags, or else by
// DOCYARD_CONFIG and DOCYARD_ROOT, or else found from the working directory.
func (o *options) project() (*config.Project, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	return config.Resolve(config.Source{
		ConfigPath: first(o.config, os.Getenv("DOCYARD_CONFIG")),
		Root:       first(o.root, os.Getenv("DOCYARD_ROOT")),
		Dir:        wd,
	})
}

// depsOptions is how the flags, or else DOCYARD_LOCK, ask deps to treat the lock:
// its path, the directories --source puts in place of locked trees,
// the running Docyard, and where messages go.
func (o *options) depsOptions(cmd *cobra.Command, mode deps.Mode) (deps.Options, error) {
	sources, err := deps.ParseSources(o.sources)
	if err != nil {
		return deps.Options{}, err
	}
	return deps.Options{
		LockPath: first(o.lock, os.Getenv("DOCYARD_LOCK")),
		Mode:     mode,
		Sources:  sources,
		Version:  version.Version,
		Log:      cmd.ErrOrStderr(),
	}, nil
}

// buildMode is the lock mode of build, dev, deploy, and check:
// Locked with --locked or in CI, else Write.
func (o *options) buildMode() deps.Mode {
	if o.locked || deps.LockedByEnv(os.Getenv) {
		return deps.Locked
	}
	return deps.Write
}

// load resolves the project, as project does, and then its lock in mode.
func (o *options) load(cmd *cobra.Command, mode deps.Mode) (*config.Project, *deps.Result, error) {
	p, err := o.project()
	if err != nil {
		return nil, nil, err
	}
	do, err := o.depsOptions(cmd, mode)
	if err != nil {
		return nil, nil, err
	}
	res, err := deps.Resolve(p, do)
	if err != nil {
		return nil, nil, err
	}
	return p, res, nil
}

// explicitRoot is the directory --root or DOCYARD_ROOT names, as an absolute
// path, or the working directory when neither is set. A command that needs
// no configuration file takes its project directory from it.
func (o *options) explicitRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root := first(o.root, os.Getenv("DOCYARD_ROOT"))
	switch {
	case root == "":
		return wd, nil
	case filepath.IsAbs(root):
		return filepath.Clean(root), nil
	default:
		return filepath.Join(wd, root), nil
	}
}

// projectDir is the project directory of a command that reads no
// configuration but still belongs to a project: --root, else DOCYARD_ROOT,
// else the directory of the configuration file named by --config or
// DOCYARD_CONFIG or found from the working directory, else the working
// directory when no configuration file exists. Any other failure of the
// search, such as two configuration files in one directory, is an error.
func (o *options) projectDir() (string, error) {
	if first(o.root, os.Getenv("DOCYARD_ROOT")) != "" {
		return o.explicitRoot()
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if path := first(o.config, os.Getenv("DOCYARD_CONFIG")); path != "" {
		if !filepath.IsAbs(path) {
			path = filepath.Join(wd, path)
		}
		return filepath.Dir(path), nil
	}
	path, err := config.Find(wd)
	switch {
	case err == nil:
		return filepath.Dir(path), nil
	case errors.Is(err, config.ErrNotFound):
		return wd, nil
	default:
		return "", err
	}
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
	root.PersistentFlags().StringVar(&opts.lock, "lock", "", "Path to docyard.lock (default: beside the configuration file; or $DOCYARD_LOCK)")
	root.PersistentFlags().BoolVar(&opts.locked, "locked", false, "Never write docyard.lock and fail when it is missing, out of date, or names another Docyard version; on when CI is set to anything but false or 0")
	root.PersistentFlags().StringArrayVar(&opts.sources, "source", nil, "Use this directory instead of the locked source <role> (design), given as role=dir; repeatable")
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
		newLockCmd(opts),
		newPreviewCmd(opts),
		newPypiCmd(opts),
		newSchemaCmd(),
		newSiteCmd(opts),
		newUpdateCmd(opts),
		newVersionsCmd(opts),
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
