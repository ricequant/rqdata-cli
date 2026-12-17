package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/ricequant/rqdata-cli/internal/configs"
)

func authenticate(username, password string) (string, error) {
	payload := map[string]string{
		"user_name": username,
		"password":  password,
	}
	body, _ := json.Marshal(payload)

	resp, err := configs.NewHTTPClient().Post(configs.EndpointURL("/auth"), "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("认证失败: HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取认证响应失败: %w", err)
	}
	token := strings.TrimSpace(string(data))
	if token == "" {
		return "", fmt.Errorf("认证返回了空 token")
	}
	return token, nil
}
