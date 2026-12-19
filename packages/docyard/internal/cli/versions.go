package cli

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/versions"
)

func newVersionsCmd(opts *options) *cobra.Command {
	var o versions.Options
	var extract bool
	var out, content string
	cmd := &cobra.Command{
		Use:   "versions",
		Short: "Discover versioned documentation slots from git tags",
		Long: `Reads git tags from the project's repository (--root, else the directory of
docyard.toml, else the current directory), applies a filter regex,
groups by granularity, and picks the highest patch release per group.
With --extract, archives content from each tag into --out/<slug>/ (a
relative --out is in the project directory) and emits each slot's
contentDir. Without it, emits only each slot's slug and tag.

docyard dev and docyard build do this themselves from [versions].`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir, err := opts.projectDir()
			if err != nil {
				return err
			}
			o.Dir = dir
			slots, err := versions.Discover(o)
			if err != nil {
				return err
			}
			if extract {
				if out == "" {
					return fmt.Errorf("--out is required when --extract is set")
				}
				if !filepath.IsAbs(out) {
					out = filepath.Join(dir, out)
				}
				if slots, err = versions.Extract(dir, slots, content, out, cmd.ErrOrStderr()); err != nil {
					return err
				}
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(slots)
		},
	}
	f := cmd.Flags()
	f.StringVar(&o.Filter, "filter", config.DefaultVersionFilter, "Regex applied to git tags (default excludes pre-releases)")
	f.StringVar(&o.Granularity, "granularity", "minor", "Group tags by major, minor, or patch release")
	f.BoolVar(&extract, "extract", false, "Extract each tag's content with git archive into --out/<slug>/")
	f.StringVar(&out, "out", "", "Parent directory for extracted content trees, relative to the project directory (required with --extract)")
	f.StringVar(&content, "content", "docs", "Path of the content directory within the tagged tree")
	f.StringArrayVar(&o.Exclude, "disable", nil, "Version slugs to exclude from output (repeatable)")
	return cmd
}
