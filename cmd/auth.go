package cmd

import (
	"fmt"

	"github.com/ricequant/rqdata-cli/internal/auth"
	"github.com/spf13/cobra"
)

func newAuthCommand() *cobra.Command {
	command := &cobra.Command{Use: "auth", Short: "认证管理"}
	command.AddCommand(
		&cobra.Command{
			Use:   "login",
			Short: "交互式登录",
			RunE: func(cmd *cobra.Command, args []string) error {
				return auth.Login()
			},
		},
		&cobra.Command{
			Use:   "logout",
			Short: "登出并清除凭证",
			RunE: func(cmd *cobra.Command, args []string) error {
				return auth.Logout()
			},
		},
		&cobra.Command{
			Use:   "status",
			Short: "查看认证状态",
			RunE: func(cmd *cobra.Command, args []string) error {
				status, err := auth.Status()
				if err != nil {
					return err
				}
				_, err = fmt.Fprintln(cmd.OutOrStdout(), status)
				return err
			},
		},
	)
	return command
}
