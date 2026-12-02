package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/ricequant/rqdata-cli/internal/configs"
)

func authenticate(username, password string) (string, error) {
	payload := map[string]string{
		"user_name": username,
		"password":  password,
	}
	body, _ := json.Marshal(payload)

	resp, err := http.Post(configs.EndpointURL("/auth"), "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("认证失败: HTTP %d", resp.StatusCode)
	}

	token, _ := io.ReadAll(resp.Body)
	return string(token), nil
}
