package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/diff"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

func newDiffCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "diff <before.docs.json> <after.docs.json>",
		Short: "Show API differences between two .docs.json snapshots",
		Long: `Shows API differences between two .docs.json snapshots written by docyard extract.

Each change falls into one of four classes:
  removed     the item no longer exists (breaking)
  breaking    a signature, parameter, or return type changed
  deprecated  the item is newly marked deprecated
  added       the item is new

Exits with status 1 when it finds a breaking change, so a CI step fails on one:

  docyard diff v1.docs.json v2.docs.json || echo "Breaking changes!"
`,
		Args: cobra.ExactArgs(2),
		RunE: runDiff,
	}
	cmd.Flags().Bool("json", false, "Print JSON instead of text")
	return cmd
}

func runDiff(cmd *cobra.Command, args []string) error {
	before, err := loadDocsFile(args[0])
	if err != nil {
		return fmt.Errorf("load %s: %w", args[0], err)
	}
	after, err := loadDocsFile(args[1])
	if err != nil {
		return fmt.Errorf("load %s: %w", args[1], err)
	}

	if before.Language != "" && after.Language != "" && before.Language != after.Language {
		return fmt.Errorf("cannot diff different languages: %s vs %s", before.Language, after.Language)
	}

	result := diff.Files(before, after)

	w := cmd.OutOrStdout()
	jsonOutput, err := cmd.Flags().GetBool("json")
	if err != nil {
		return err
	}
	if jsonOutput {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(result); err != nil {
			return err
		}
	} else {
		printDiffResult(w, result)
	}

	if result.HasBreaking() {
		return fmt.Errorf("breaking changes detected")
	}
	return nil
}

func loadDocsFile(path string) (schema.File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return schema.File{}, err
	}
	file, err := schema.Decode(data)
	if err != nil {
		return schema.File{}, fmt.Errorf("%s: %w", path, err)
	}
	return file, nil
}

func printDiffResult(w io.Writer, r diff.Result) {
	ver := func(s string) string {
		if s == "" {
			return "(unknown)"
		}
		return s
	}
	fmt.Fprintf(w, "%s  %s → %s\n\n", r.Before.Name, ver(r.Before.Version), ver(r.After.Version))

	if len(r.Changes) == 0 {
		fmt.Fprintln(w, "No changes.")
		return
	}

	order := []diff.ChangeKind{
		diff.KindRemoved,
		diff.KindBreaking,
		diff.KindDeprecated,
		diff.KindAdded,
		diff.KindChanged,
	}
	labels := map[diff.ChangeKind]string{
		diff.KindRemoved:    "REMOVED (breaking)",
		diff.KindBreaking:   "BREAKING",
		diff.KindDeprecated: "DEPRECATED",
		diff.KindAdded:      "ADDED",
		diff.KindChanged:    "CHANGED",
	}

	byKind := make(map[diff.ChangeKind][]diff.Change)
	maxPathLen := 20
	for _, c := range r.Changes {
		byKind[c.Kind] = append(byKind[c.Kind], c)
		if len(c.Path) > maxPathLen {
			maxPathLen = len(c.Path)
		}
	}
	if maxPathLen > 52 {
		maxPathLen = 52
	}

	for _, kind := range order {
		group := byKind[kind]
		if len(group) == 0 {
			continue
		}
		fmt.Fprintf(w, "%s\n", labels[kind])
		for _, c := range group {
			alignLen := maxPathLen
			if len(c.Path) > alignLen {
				alignLen = len(c.Path)
			}
			indent := "\n" + strings.Repeat(" ", alignLen+3)
			detail := strings.ReplaceAll(c.Detail, "\n", indent)
			fmt.Fprintf(w, "  %-*s %s\n", maxPathLen, c.Path, detail)
		}
		fmt.Fprintln(w)
	}

	counts := make(map[diff.ChangeKind]int)
	for _, c := range r.Changes {
		counts[c.Kind]++
	}
	parts := make([]string, 0, len(order))
	for _, kind := range order {
		if n := counts[kind]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, kind))
		}
	}
	fmt.Fprintf(w, "Summary: %s\n", strings.Join(parts, ", "))
	if r.HasBreaking() {
		fmt.Fprintln(w, "Status:  BREAKING CHANGES DETECTED")
	} else {
		fmt.Fprintln(w, "Status:  OK")
	}
}
