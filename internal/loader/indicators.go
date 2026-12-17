package loader

import (
	_ "embed"
	"strings"

	"github.com/ricequant/rqdata-cli/internal/converter"
	"github.com/spf13/cobra"
)

//go:embed econ_factors.txt
var econFactors string

func registerIndicatorsCommand(parent *cobra.Command) {
	var format string
	var columns []string
	cmdObj := &cobra.Command{
		Use:   "indicators",
		Short: "宏观指标列表",
		RunE: func(c *cobra.Command, args []string) error {
			return converter.WriteColumn(c.OutOrStdout(), "indicator", strings.NewReader(econFactors), format, columns...)
		},
	}
	cmdObj.Flags().StringSliceVar(&columns, "select", nil, "本地筛选输出列，多个列名用逗号分隔")
	cmdObj.Flags().StringVar(&format, "format", "ndjson", "输出格式：ndjson/json/csv")
	parent.AddCommand(cmdObj)
}
