package auth

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/ricequant/rqdata-cli/internal/configs"
	"github.com/zalando/go-keyring"
)

const apiKeyService = serviceName + "-apikey"

func validateAPIKey(key string) error {
	if strings.TrimSpace(key) == "" || strings.ContainsAny(key, "\r\n") {
		return errors.New("API Key 不能为空或包含换行符")
	}
	return nil
}

func SaveAPIKey(base string, key string, prompt bool) error {
	if prompt {
		var err error
		key, err = promptSecret("API Key (" + base + ")")
		if err != nil {
			return err
		}
	}
	if err := validateAPIKey(key); err != nil {
		return err
	}
	if err := keyring.Set(apiKeyService, base, key); err != nil {
		return fmt.Errorf("无法将 API Key 写入系统 Keyring: %w", err)
	}
	return nil
}

// An explicitly empty environment variable is a configuration error.
func resolveAPIKey(base string) (key, source string, err error) {
	current, _ := configs.BaseURL()
	if key, ok := os.LookupEnv("RQDATAH_APIKEY"); ok && base == current {
		if err := validateAPIKey(key); err != nil {
			return "", "", fmt.Errorf("RQDATAH_APIKEY: %w", err)
		}
		return key, "RQDATAH_APIKEY", nil
	}
	key, err = keyring.Get(apiKeyService, base)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", "none", nil
	}
	if err != nil {
		return "", "", fmt.Errorf("无法读取系统 Keyring: %w", err)
	}
	if err := validateAPIKey(key); err != nil {
		return "", "", err
	}
	return key, "keyring", nil
}

func APIKey(base string) (string, error) {
	key, _, err := resolveAPIKey(base)
	if err == nil && key == "" {
		return "", fmt.Errorf("%s 未配置 API Key，请运行 rqdata auth login 或设置 RQDATAH_APIKEY", base)
	}
	return key, err
}

func DeleteAPIKey(base string) error {
	err := keyring.Delete(apiKeyService, base)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("无法删除 Keyring 中的 API Key: %w", err)
	}
	return nil
}
