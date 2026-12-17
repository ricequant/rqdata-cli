package cmd

import (
	"fmt"
	"strings"

	"github.com/ricequant/rqdata-cli/internal/converter"
	"github.com/ricequant/rqdata-cli/internal/query"
	"github.com/spf13/cobra"
)

func newCallCommand(callAPI query.CallAPI) *cobra.Command {
	var payload, format string
	var columns []string
	command := &cobra.Command{
		Use:   "call <method>",
		Short: "通过 HTTP 接口直接调用任意 RQData API",
		Long: "直接调用 RQData API 方法，参数原样传递，不进行命令 Schema 校验、日期转换或默认值注入。\n" +
			"默认将 CSV 响应转换为 ndjson；使用 --format raw 原样输出响应体。",
		Example: `  rqdata call get_trading_dates --payload '{"start_date":"20260101","end_date":"20260131"}'
  rqdata call get_trading_dates --payload '{"start_date":"20260101","end_date":"20260131"}' --format json`,
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if strings.TrimSpace(args[0]) == "" {
				return fmt.Errorf("API method must not be empty")
			}
			if format == "raw" && c.Flags().Changed("select") {
				return fmt.Errorf("--select cannot be used with --format raw")
			}
			if format != "raw" {
				if err := converter.ValidateFormat(format); err != nil {
					return err
				}
			}
			params, err := query.ParsePayload(payload)
			if err != nil {
				return err
			}
			return query.Run(c.OutOrStdout(), callAPI, args[0], params, format, columns...)
		},
	}
	command.Flags().StringVar(&payload, "payload", "{}", "API 参数（JSON 对象），默认无参数")
	command.Flags().StringSliceVar(&columns, "select", nil, "本地筛选输出列，多个列名用逗号分隔")
	command.Flags().StringVar(&format, "format", "ndjson", "输出格式：ndjson/json/csv/raw；raw 原样输出，其余用于 CSV 响应")
	return command
}
