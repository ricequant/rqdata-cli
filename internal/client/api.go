package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/ricequant/rqdata-cli/internal/configs"
)

var ErrUnauthorized = errors.New("401 unauthorized")

func configuredAPIKey() string {
	if os.Getenv("RQDATAH_USE_APIKEY") == "1" {
		return os.Getenv("RQDATAH_APIKEY")
	}
	return ""
}

// CallAPI selects API key or token authentication and handles token expiry.
func (c *Client) CallAPI(method string, params map[string]interface{}) (string, error) {
	if apiKey := configuredAPIKey(); apiKey != "" {
		return c.request(method, params, "apikey", apiKey)
	}

	token, err := c.getToken()
	if err != nil {
		return "", err
	}
	response, err := c.request(method, params, "token", token)
	if !errors.Is(err, ErrUnauthorized) {
		return response, err
	}

	token, err = c.getFreshToken()
	if err != nil {
		return "", err
	}
	return c.request(method, params, "token", token)
}

// request sends one HTTP request using the selected authentication header.
func (c *Client) request(method string, params map[string]interface{}, authHeader, credential string) (string, error) {
	payload := make(map[string]interface{}, len(params)+1)
	for k, v := range params {
		payload[k] = v
	}
	// Keep the routing field separate from Python API parameters such as method.
	payload["m"] = method

	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", configs.EndpointURL("/api"), bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("创建 API 请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(authHeader, credential)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == 401 {
		return "", ErrUnauthorized
	}
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("API 错误: HTTP %d, %s", resp.StatusCode, string(data))
	}

	return string(data), nil
}

// CallAPI calls an API using the default client.
func CallAPI(method string, params map[string]interface{}) (string, error) {
	return New().CallAPI(method, params)
}
