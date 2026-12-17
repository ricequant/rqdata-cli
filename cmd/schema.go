package cmd

import (
	"encoding/json"

	"github.com/ricequant/rqdata-cli/internal/loader"
	"github.com/spf13/cobra"
)

func newSchemaCommand(config loader.Config) *cobra.Command {
	schema := &cobra.Command{Use: "schema", Short: "Schema 自省"}
	schema.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "列出所有命令",
		RunE: func(cmd *cobra.Command, args []string) error {
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			return enc.Encode(config.ListCommands())
		},
	})
	return schema
}
