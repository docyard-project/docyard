package cli

import (
	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

func newSchemaCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "schema",
		Short: "Print the JSON Schema of docyard.toml, or of the extracted docs files",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			docs, _ := cmd.Flags().GetBool("docs")
			out := config.Schema()
			if docs {
				out = schema.JSONSchema()
			}
			_, err := cmd.OutOrStdout().Write(out)
			return err
		},
	}
	cmd.Flags().Bool("docs", false, "Print the schema of the <name>.docs.json files instead")
	return cmd
}
