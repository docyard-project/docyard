package cli

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/deps"
	"github.com/docyard-project/docyard/packages/docyard/internal/run"
)

func newExtractCmd(opts *options) *cobra.Command {
	extract := &cobra.Command{
		Use:   "extract",
		Short: "Extract API documentation from source code",
	}

	all := &cobra.Command{
		Use:   "all",
		Short: "Extract every [[api]] in docyard.toml",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// Extraction reads the lock's pins when they are current,
			// and never writes or fails on it,
			// so it takes --lock but not --locked.
			project, res, err := opts.load(cmd, deps.Peek)
			if err != nil {
				return err
			}
			out, _ := cmd.Flags().GetString("out")
			if !filepath.IsAbs(out) {
				out = filepath.Join(project.Root, out)
			}
			strict, _ := cmd.Flags().GetBool("strict")
			noCache, _ := cmd.Flags().GetBool("no-cache")
			strict = strict || project.Config.Extract.Strict
			runOpts := run.Options{Strict: strict, Log: cmd.ErrOrStderr(), Pins: res.APIPins}
			if !noCache {
				if runOpts.CacheDir, err = run.OpenCache(project.Root); err != nil {
					return err
				}
			}
			report := run.ExtractAPIs(project.Config.APIs, project.Root, runOpts)
			return finishExtract(cmd, report, out)
		},
	}
	all.Flags().String("out", "docyard", "Output directory, relative to the project root")
	all.Flags().Bool("strict", false, "Fail an API that reports warnings or errors (also [extract] strict)")
	all.Flags().Bool("no-cache", false, "Extract every API even when its sources and tools are unchanged")

	python := &cobra.Command{Use: "python", Short: "Extract a Python package's API", Args: cobra.NoArgs, RunE: runExtract(opts, config.LangPython)}
	python.Flags().String("src", "", "Directory containing the Python package, or a pypi: or git+ source (required)")
	python.Flags().String("name", "", "Override API name (default: package directory name)")
	python.Flags().String("entry", "", "Importable package name (default: the src directory name)")
	python.Flags().String("docstring-style", "", "Docstring style: auto, google, numpy, or sphinx (default: auto)")
	_ = python.MarkFlagRequired("src")

	typescriptCmd := &cobra.Command{Use: "typescript", Short: "Extract a TypeScript module's API", Args: cobra.NoArgs, RunE: runExtract(opts, config.LangTypeScript)}
	typescriptCmd.Flags().String("src", "", "Entry .ts or .d.ts file, a directory containing index.ts, or an npm: or git+ source (required)")
	typescriptCmd.Flags().String("name", "", "Override API name (default: entry basename)")
	typescriptCmd.Flags().String("entry", "", "Entry file below a src directory")
	typescriptCmd.Flags().String("tsconfig", "", "tsconfig.json to compile with")
	_ = typescriptCmd.MarkFlagRequired("src")

	rustCmd := &cobra.Command{Use: "rust", Short: "Extract a Rust crate's API", Args: cobra.NoArgs, RunE: runExtract(opts, config.LangRust)}
	rustCmd.Flags().String("src", "", "Directory containing Cargo.toml, or a crates: or git+ source (required)")
	rustCmd.Flags().String("name", "", "Override API name (default: crate package name)")
	rustCmd.Flags().StringSlice("features", nil, "Cargo features to enable")
	rustCmd.Flags().Bool("all-features", false, "Enable every cargo feature")
	_ = rustCmd.MarkFlagRequired("src")

	openapiCmd := &cobra.Command{Use: "openapi", Short: "Extract an OpenAPI 3.x spec as a docyard API", Args: cobra.NoArgs, RunE: runExtract(opts, config.LangOpenAPI)}
	openapiCmd.Flags().String("src", "", "OpenAPI 3.x spec file (.yaml, .yml, or .json), or its https:// address (required)")
	openapiCmd.Flags().String("name", "", "Override API name (default: spec file name without the extension and a trailing .openapi or .swagger)")
	_ = openapiCmd.MarkFlagRequired("src")

	for _, c := range []*cobra.Command{python, typescriptCmd, rustCmd, openapiCmd} {
		c.Flags().String("source-url", "", "URL template linking each item's source: {path}, {line}, {rev}")
		c.Flags().StringSlice("versions", nil, "Versions to extract: patterns such as v*.*.+, exact versions, and branch names")
		c.Flags().String("out", "docyard", "Output directory")
		c.Flags().Bool("strict", false, "Fail when the extraction reports warnings or errors")
	}

	extract.AddCommand(takes(all, "lock"), python, rustCmd, typescriptCmd, openapiCmd)
	return extract
}

// runExtract returns the handler of a single-language extract command: the
// flags become the [[api]] table a configuration file would hold, and the
// project root is --root, else DOCYARD_ROOT, else the working directory.
func runExtract(opts *options, language string) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, _ []string) error {
		str := func(name string) string {
			v, _ := cmd.Flags().GetString(name)
			return v
		}
		api := config.API{
			Language:  language,
			Name:      str("name"),
			SourceURL: str("source-url"),
		}
		for flag, dst := range map[string]*string{
			"src": &api.Src, "entry": &api.Entry,
			"docstring-style": &api.DocstringStyle, "tsconfig": &api.Tsconfig,
		} {
			if cmd.Flags().Lookup(flag) != nil {
				*dst = str(flag)
			}
		}
		if cmd.Flags().Changed("versions") {
			api.Versions, _ = cmd.Flags().GetStringSlice("versions")
		}
		if cmd.Flags().Lookup("features") != nil {
			api.Features, _ = cmd.Flags().GetStringSlice("features")
			api.AllFeatures, _ = cmd.Flags().GetBool("all-features")
		}
		if err := api.Validate(); err != nil {
			return err
		}
		root, err := opts.explicitRoot()
		if err != nil {
			return err
		}
		out := str("out")
		if !filepath.IsAbs(out) {
			out = filepath.Join(root, out)
		}
		strict, _ := cmd.Flags().GetBool("strict")
		// A single ad-hoc extraction has no project to hold a cache.
		report := run.ExtractAPIs([]config.API{api}, root, run.Options{Strict: strict})
		return finishExtract(cmd, report, out)
	}
}

// finishExtract writes every API that succeeded, so one failure does not cost
// the others, prints the summary, and fails when any API failed.
func finishExtract(cmd *cobra.Command, report *run.Report, out string) error {
	written, err := report.Write(out)
	for _, path := range written {
		fmt.Fprintf(cmd.ErrOrStderr(), "docyard: wrote %s\n", path)
	}
	report.WriteSummary(cmd.ErrOrStderr())
	if err != nil {
		return err
	}
	return report.Err()
}
