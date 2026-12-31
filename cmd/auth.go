package cmd

import (
	"fmt"
	"os"

	"github.com/ricequant/rqdata-cli/internal/auth"
	"github.com/ricequant/rqdata-cli/internal/configs"
	"github.com/spf13/cobra"
)

func newAuthCommand() *cobra.Command {
	command := &cobra.Command{Use: "auth", Short: "认证管理"}
	var base string
	command.PersistentFlags().StringVar(&base, "base-url", "", "本次认证操作的服务地址，默认使用 RQDATAH_BASE_URL 或官方地址")
	command.PersistentPreRunE = func(c *cobra.Command, args []string) error {
		var err error
		if c.Flags().Changed("base-url") {
			base, err = configs.ServiceURL(base)
		} else {
			base, err = configs.BaseURL()
		}
		return err
	}
	var key string
	login := &cobra.Command{
		Use: "login", Short: "登录或保存当前服务的 API Key", Args: cobra.ExactArgs(0),
		Example: "  RQDATAH_USE_APIKEY=1 rqdata auth login\n  rqdata auth login --apikey KEY --base-url https://rqdata.example.com",
		RunE: func(c *cobra.Command, args []string) error {
			explicit := c.Flags().Changed("apikey")
			if !explicit && !configs.UseAPIKey() {
				if err := auth.Login(base); err != nil {
					return err
				}
				_, err := fmt.Fprintln(c.OutOrStdout(), "登录成功")
				return err
			}
			if err := auth.SaveAPIKey(base, key, !explicit); err != nil {
				return err
			}
			if !configs.UseAPIKey() {
				fmt.Fprintln(c.ErrOrStderr(), "当前使用 token 认证。请设置 RQDATAH_USE_APIKEY=1 后再使用或清除此密钥。")
			}
			warnAPIKeyOverride(c)
			_, err := fmt.Fprintf(c.OutOrStdout(), "已将 API Key 保存到系统 Keyring（%s）\n", base)
			return err
		},
	}
	login.Flags().StringVar(&key, "apikey", "", "保存指定密钥。启用 API Key 模式后，省略此选项可隐藏输入")

	logout := &cobra.Command{
		Use: "logout", Short: "按当前认证模式清除指定服务的本地凭证", Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			if !configs.UseAPIKey() {
				if err := auth.Logout(base); err != nil {
					return err
				}
				_, err := fmt.Fprintf(c.OutOrStdout(), "已登出（%s）\n", base)
				return err
			}
			if err := auth.DeleteAPIKey(base); err != nil {
				return err
			}
			warnAPIKeyOverride(c)
			_, err := fmt.Fprintf(c.OutOrStdout(), "已清除当前服务的 Keyring API Key（%s）\n", base)
			return err
		},
	}
	status := &cobra.Command{
		Use: "status", Short: "查看认证状态", Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			result, err := auth.Status(base)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(c.OutOrStdout(), result)
			return err
		},
	}
	command.AddCommand(login, logout, status)
	return command
}

func warnAPIKeyOverride(c *cobra.Command) {
	if _, ok := os.LookupEnv("RQDATAH_APIKEY"); ok {
		fmt.Fprintln(c.ErrOrStderr(), "已设置 RQDATAH_APIKEY，API Key 模式下环境变量优先于 Keyring。可执行 unset RQDATAH_APIKEY 取消覆盖。")
	}
}
