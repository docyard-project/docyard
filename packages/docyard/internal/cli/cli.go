// Package cli is the docyard command line, shared by the Go program and the
// bindings that expose it as a command.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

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

// configPath is the configuration file --config, else DOCYARD_CONFIG,
// names; empty when neither does.
func (o *options) configPath() string { return first(o.config, os.Getenv("DOCYARD_CONFIG")) }

// rootDir is the project directory --root, else DOCYARD_ROOT, names, as
// given; empty when neither does.
func (o *options) rootDir() string { return first(o.root, os.Getenv("DOCYARD_ROOT")) }

// namesProject reports whether the flags or the environment name the
// project, rather than leaving it to be found from the working directory.
func (o *options) namesProject() bool { return o.configPath() != "" || o.rootDir() != "" }

// project loads the configuration named by the flags, or else by
// DOCYARD_CONFIG and DOCYARD_ROOT, or else found from the working directory.
func (o *options) project() (*config.Project, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	return config.Resolve(config.Source{
		ConfigPath: o.configPath(),
		Root:       o.rootDir(),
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
	root := o.rootDir()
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
	if o.rootDir() != "" {
		return o.explicitRoot()
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if path := o.configPath(); path != "" {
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

// lockFlags are the flags about docyard.lock and the trees it pins.
// A command takes only those that takes marks it with,
// so none is given and then ignored.
// DOCYARD_LOCK and CI are read only by the commands that use them.
var lockFlags = []string{"lock", "locked", "source"}

// takesAnnotation holds, space-separated, the lockFlags a command takes.
const takesAnnotation = "docyard.takes"

// takes marks cmd as taking flags, which are among lockFlags.
func takes(cmd *cobra.Command, flags ...string) *cobra.Command {
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations[takesAnnotation] = strings.Join(flags, " ")
	return cmd
}

func takesFlag(cmd *cobra.Command, flag string) bool {
	return slices.Contains(strings.Fields(cmd.Annotations[takesAnnotation]), flag)
}

// refuseUnusedLockFlags fails when cmd was given one of lockFlags it does
// not take, and names the commands that take it.
func refuseUnusedLockFlags(cmd *cobra.Command) error {
	for _, flag := range lockFlags {
		if !cmd.Flags().Changed(flag) || takesFlag(cmd, flag) {
			continue
		}
		var users []string
		var walk func(c *cobra.Command)
		walk = func(c *cobra.Command) {
			if takesFlag(c, flag) {
				users = append(users, strings.TrimPrefix(c.CommandPath(), c.Root().Name()+" "))
			}
			for _, sub := range c.Commands() {
				walk(sub)
			}
		}
		walk(cmd.Root())
		slices.Sort(users)
		list := strings.Join(users, ", ")
		if n := len(users); n > 1 {
			list = strings.Join(users[:n-1], ", ") + ", and " + users[n-1]
		}
		return fmt.Errorf("%s does not take --%s; %s do", cmd.CommandPath(), flag, list)
	}
	return nil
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
	root.PersistentFlags().StringVar(&opts.lock, "lock", "", "Path to docyard.lock (default: beside the configuration file; or $DOCYARD_LOCK, which init ignores)")
	root.PersistentFlags().BoolVar(&opts.locked, "locked", false, "Never write docyard.lock and fail when it is missing, out of date, or names another Docyard version; on when CI is set to anything but false or 0")
	root.PersistentFlags().StringArrayVar(&opts.sources, "source", nil, "Use this directory instead of the locked source <role> (family or design), given as role=dir; repeatable")
	// Where the programs docyard runs are. This differs per machine, so it is
	// given on the command line or in the environment, never in docyard.toml.
	located := map[string]*string{}
	for _, name := range tools.Names {
		located[name] = root.PersistentFlags().String(name, "", tools.Help(name))
	}
	root.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		if err := refuseUnusedLockFlags(cmd); err != nil {
			return err
		}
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
		takes(newBuildCmd(opts), lockFlags...),
		takes(newCheckCmd(opts), lockFlags...),
		takes(newDeployCmd(opts), lockFlags...),
		newDesignCmd(opts),
		takes(newDevCmd(opts), lockFlags...),
		newDiffCmd(),
		newExtractCmd(opts),
		takes(newInitCmd(opts), "lock"),
		takes(newLockCmd(opts), "lock", "source"),
		newPreviewCmd(opts),
		newPypiCmd(opts),
		newSchemaCmd(),
		newSiteCmd(opts),
		takes(newUpdateCmd(opts), "lock", "source"),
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
