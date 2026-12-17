package loader

import (
	"fmt"

	"github.com/ricequant/rqdata-cli/internal/client"
	"github.com/spf13/cobra"
)

func registerCommand(parent *cobra.Command, cmd Command) {
	var payload string
	var format string
	var columns []string
	var showSchema bool

	cmdObj := &cobra.Command{
		Use:   cmd.Name,
		Short: cmd.Description,
		RunE: func(c *cobra.Command, args []string) error {
			if showSchema {
				return writeSchema(c.OutOrStdout(), cmd.APIMethod)
			}

			if payload == "" {
				return fmt.Errorf(`{"error":{"message":"--payload is required"}}`)
			}

			return executeCommand(c.OutOrStdout(), client.CallAPI, cmd, payload, format, columns...)
		},
	}

	cmdObj.Flags().StringVar(&payload, "payload", "", "JSON payload")
	cmdObj.Flags().StringSliceVar(&columns, "select", nil, "本地筛选输出列，多个列名用逗号分隔")
	cmdObj.Flags().StringVar(&format, "format", "ndjson", "输出格式：ndjson/json/csv")
	cmdObj.Flags().BoolVar(&showSchema, "schema", false, "显示命令 Schema")

	parent.AddCommand(cmdObj)
}
