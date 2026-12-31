package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ricequant/rqdata-cli/internal/configs"
)

func Login(base string) error {
	c := configuredCredentials(base)
	if c.source == "" {
		var err error
		c, err = promptCredentials(base)
		if err != nil {
			return err
		}
	}
	token, err := authenticate(base, c.username, c.password)
	if err != nil {
		return err
	}
	if err := saveToKeyring(base, c.username, c.password); err != nil {
		if err := saveLocal(base, "credentials", credentialsFile{Username: c.username, Password: c.password}); err != nil {
			return fmt.Errorf("保存凭证失败: %w", err)
		}
	}
	cacheToken(base, token, c.scope(base))
	return nil
}

func Logout(base string) error {
	return errors.Join(deleteFromKeyring(base), deleteLocal(base, "credentials"), deleteLocal(base, tokenFile))
}

func Status(base string) (string, error) {
	status := map[string]any{"base_url": base, "credentials": "none", "token_cached": false}
	if configs.UseAPIKey() {
		key, source, err := resolveAPIKey(base)
		if err != nil {
			return "", err
		}
		status["credentials"] = source
		status["apikey_configured"] = key != ""
	} else {
		c := configuredCredentials(base)
		if c.source != "" {
			status["credentials"] = c.source
			status["username"] = c.username
		}
		if cache, err := loadTokenCache(base); err == nil && cache.Scope == c.scope(base) {
			status["token_cached"] = true
			status["token_valid"] = cache.validFor(c, base)
			status["expires_at"] = cache.ExpiresAt.Format(time.RFC3339)
		}
	}
	data, err := json.MarshalIndent(status, "", "  ")
	return string(data), err
}
