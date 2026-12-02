package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/ricequant/rqdata-cli/internal/converter"
	"github.com/spf13/cobra"
)

func newCallCommand(callAPI func(string, map[string]interface{}) (string, error)) *cobra.Command {
	var payload, format string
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
			switch format {
			case "raw", "csv", "json", "ndjson":
			default:
				return fmt.Errorf("unsupported format %q: use raw, csv, json or ndjson", format)
			}
			var params map[string]interface{}
			decoder := json.NewDecoder(strings.NewReader(payload))
			decoder.UseNumber()
			if err := decoder.Decode(&params); err != nil {
				return fmt.Errorf("invalid payload: %w", err)
			}
			if params == nil {
				return fmt.Errorf("payload must be a JSON object")
			}
			if err := decoder.Decode(new(interface{})); err != io.EOF {
				return fmt.Errorf("payload must contain a single JSON object")
			}
			response, err := callAPI(args[0], params)
			if err != nil {
				return err
			}
			if format == "raw" {
				_, err = io.WriteString(c.OutOrStdout(), response)
				return err
			}
			output, err := converter.Convert(response, format, nil)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(c.OutOrStdout(), output)
			return err
		},
	}
	command.Flags().StringVar(&payload, "payload", "{}", "API 参数（JSON 对象），默认无参数")
	command.Flags().StringVar(&format, "format", "ndjson", "输出格式：ndjson/json/csv/raw；raw 原样输出，其余用于 CSV 响应")
	return command
}
