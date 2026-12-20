package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/deps"
	"github.com/docyard-project/docyard/packages/docyard/internal/version"
)

var ciProviders = []string{"github-pages", "cloudflare-pages", "cloudflare-workers"}

func newInitCmd(opts *options) *cobra.Command {
	var ci string
	var updateSchedule bool
	cmd := &cobra.Command{
		Use:   "init [directory]",
		Short: "Start a documentation site, and optionally its CI workflow",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := "."
			if len(args) > 0 {
				dir = args[0]
			}
			root, err := filepath.Abs(dir)
			if err != nil {
				return err
			}
			if ci != "" && !slices.Contains(ciProviders, ci) {
				return fmt.Errorf("--ci: %q is not one of %s", ci, strings.Join(ciProviders, ", "))
			}
			if updateSchedule && ci == "" {
				return errors.New("--update-schedule needs --ci; it writes a second workflow beside the one --ci writes")
			}
			existing := slices.ContainsFunc(config.Filenames, func(name string) bool {
				_, err := os.Stat(filepath.Join(root, name))
				return err == nil
			})
			if existing && ci == "" {
				return fmt.Errorf("%s already has a configuration; add --ci to write a workflow for it", root)
			}
			// The workflows are written last; a workflow that exists, or whose
			// directory is a file, fails here, before any other file is written.
			workflow := filepath.Join(root, ".github", "workflows", "docs.yml")
			update := filepath.Join(root, ".github", "workflows", "docyard-update.yml")
			var workflows []string
			if ci != "" {
				workflows = append(workflows, workflow)
			}
			if updateSchedule {
				workflows = append(workflows, update)
			}
			for _, path := range workflows {
				if err := writable(path); err != nil {
					return err
				}
			}
			if !existing {
				if err := scaffold(cmd.ErrOrStderr(), root, ci); err != nil {
					return err
				}
			}
			project, err := config.Resolve(config.Source{Root: root})
			if err != nil {
				return err
			}
			// The new project's lock goes beside its configuration, or where
			// --lock says; DOCYARD_LOCK names the lock of another project.
			lockPath := opts.lock
			if lockPath == "" {
				lockPath = deps.DefaultLockPath(project.ConfigPath)
			}
			wrote, err := initLock(cmd.ErrOrStderr(), project, lockPath)
			if err != nil {
				return err
			}
			if ci == "" {
				return nil
			}
			// The lock goes with the workflows it was written for, and the
			// first workflow with the second.
			takeBack := func(err error, paths ...string) error {
				if wrote {
					paths = append(paths, lockPath)
				}
				for _, path := range paths {
					err = errors.Join(err, os.Remove(path))
				}
				return err
			}
			if err := create(cmd.ErrOrStderr(), root, workflow, workflowFor(project.Config, ci)); err != nil {
				return takeBack(err)
			}
			if !updateSchedule {
				return nil
			}
			if err := create(cmd.ErrOrStderr(), root, update, updateWorkflowFor(project.Config, ci)); err != nil {
				return takeBack(err, workflow)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&ci, "ci", "", "Write .github/workflows/docs.yml for "+strings.Join(ciProviders, ", "))
	cmd.Flags().BoolVar(&updateSchedule, "update-schedule", false, "With --ci, also write .github/workflows/docyard-update.yml, which runs docyard update every week and opens a pull request when docyard.lock moved")
	return cmd
}

// initLock writes the lock at path when there is none there.
// A lock the project has stays as it is.
// wrote reports whether it wrote the file.
func initLock(log io.Writer, p *config.Project, path string) (wrote bool, err error) {
	_, err = os.Stat(path)
	if err == nil || !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	res, err := deps.Lock(p, deps.Options{LockPath: path, Version: version.Version, Log: log})
	if err != nil {
		return false, err
	}
	noteUnversioned(log, res)
	return true, nil
}

// scaffold writes a configuration, a first page, and the ignore rule for the
// build output. Existing files are kept.
func scaffold(log io.Writer, root, ci string) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	toml := fmt.Sprintf(`# Documentation settings. See `+"`docyard schema`"+` for every key.
[site]
title = %s
content = "docs"
output = "dist"
`, strconv.Quote(filepath.Base(root)))
	if ci != "" && ci != "github-pages" {
		toml += fmt.Sprintf("\n[deploy]\nprovider = %q\nproject_name = %q\n", ci, filepath.Base(root))
		if ci == "cloudflare-workers" {
			toml += "\n[render]\ntarget = \"cloudflare-workers\"\n"
		}
	}
	if err := create(log, root, filepath.Join(root, config.Filenames[0]), toml); err != nil {
		return err
	}
	index := filepath.Join(root, "docs", "index.md")
	if _, err := os.Stat(index); errors.Is(err, fs.ErrNotExist) {
		page := fmt.Sprintf("---\ntitle: %s\n---\n\nWrite your documentation in the `docs` directory.\n", strconv.Quote(filepath.Base(root)))
		if err := create(log, root, index, page); err != nil {
			return err
		}
	}
	return ignore(filepath.Join(root, ".gitignore"), "dist/")
}

// writable reports why create could not write path:
// the file exists, or the nearest existing directory above it is a file.
func writable(path string) error {
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("%s already exists; remove it to write a new one", path)
	}
	for dir := filepath.Dir(path); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		info, err := os.Stat(dir)
		switch {
		case err != nil:
			continue
		case !info.IsDir():
			return fmt.Errorf("%s is not a directory; %s cannot be written", dir, path)
		default:
			return nil
		}
	}
	return nil
}

func create(log io.Writer, root, path, body string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s already exists; remove it to write a new one", path)
	}
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := io.WriteString(f, body); err != nil {
		return err
	}
	rel, _ := filepath.Rel(root, path)
	fmt.Fprintf(log, "docyard: wrote %s\n", rel)
	return nil
}

func ignore(path, rule string) error {
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	text := string(b)
	if slices.Contains(strings.Split(text, "\n"), rule) {
		return nil
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return os.WriteFile(path, []byte(text+rule+"\n"), 0o644)
}
