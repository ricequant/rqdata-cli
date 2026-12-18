package auth

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ricequant/rqdata-cli/internal/configs"
)

func Login() error {
	c := configuredCredentials()
	if c.source == "" {
		var err error
		c, err = promptCredentials()
		if err != nil {
			return err
		}
	}
	token, err := authenticate(c.username, c.password)
	if err != nil {
		return err
	}
	if err := saveToKeyring(c.username, c.password); err != nil {
		if err := saveToFile(c.username, c.password); err != nil {
			return fmt.Errorf("保存凭证失败: %w", err)
		}
	}
	cacheToken(token, c.scope())
	fmt.Println("登录成功")
	return nil
}

func Logout() error {
	deleteFromKeyring()
	deleteFromFile()
	clearTokenCache()
	fmt.Println("已登出")
	return nil
}

func Status() (string, error) {
	status := map[string]any{"credentials": "none", "token_cached": false}
	apiKey, err := configs.APIKey()
	if err != nil {
		return "", err
	}
	if apiKey != "" {
		status["credentials"] = "RQDATAH_APIKEY"
	} else {
		c := configuredCredentials()
		if c.source != "" {
			status["credentials"] = c.source
			status["username"] = c.username
		}
		if cache, err := loadTokenCache(); err == nil && cache.Scope == c.scope() {
			status["token_cached"] = true
			status["token_valid"] = cache.validFor(c)
			status["expires_at"] = cache.ExpiresAt.Format(time.RFC3339)
		}
	}
	data, err := json.MarshalIndent(status, "", "  ")
	return string(data), err
}
