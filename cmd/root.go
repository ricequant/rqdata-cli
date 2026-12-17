package cmd

import (
	"github.com/ricequant/rqdata-cli/internal/client"
	"github.com/ricequant/rqdata-cli/internal/loader"
	"github.com/spf13/cobra"
)

func newRootCommand(config loader.Config) *cobra.Command {
	root := &cobra.Command{
		Use:     "rqdata",
		Short:   "RQData CLI - 面向 AI Agent 的金融数据工具",
		Version: Version,
		// main prints returned errors once; runtime failures should not display usage.
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.AddCommand(
		newAuthCommand(),
		newSchemaCommand(config),
		newCallCommand(client.CallAPI),
	)
	config.RegisterAll(root)
	return root
}

func Execute() error {
	config, err := loader.Load()
	if err != nil {
		return err
	}
	return newRootCommand(config).Execute()
}
