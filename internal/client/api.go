package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/ricequant/rqdata-cli/internal/auth"
	"github.com/ricequant/rqdata-cli/internal/configs"
)

var ErrUnauthorized = errors.New("401 unauthorized")

// CallAPI selects API key or token authentication and handles token expiry.
func (c *Client) CallAPI(method string, params map[string]interface{}) (io.ReadCloser, error) {
	base, err := configs.BaseURL()
	if err != nil {
		return nil, err
	}
	if configs.UseAPIKey() {
		apiKey, err := auth.APIKey(base)
		if err != nil {
			return nil, err
		}
		return c.request(base, method, params, "apikey", apiKey)
	}

	token, err := c.getToken(base)
	if err != nil {
		return nil, err
	}
	response, err := c.request(base, method, params, "token", token)
	if !errors.Is(err, ErrUnauthorized) {
		return response, err
	}

	token, err = c.getFreshToken(base)
	if err != nil {
		return nil, err
	}
	return c.request(base, method, params, "token", token)
}

// request sends one HTTP request using the selected authentication header.
func (c *Client) request(base, method string, params map[string]interface{}, authHeader, credential string) (io.ReadCloser, error) {
	payload := make(map[string]interface{}, len(params)+1)
	for k, v := range params {
		payload[k] = v
	}
	// Keep the routing field separate from Python API parameters such as method.
	payload["m"] = method

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("编码 API 请求失败: %w", err)
	}
	req, err := http.NewRequest("POST", base+"/api", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("创建 API 请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(authHeader, credential)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusOK {
		return resp.Body, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, ErrUnauthorized
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("API 错误: HTTP %d, 读取响应失败: %w", resp.StatusCode, err)
	}
	return nil, fmt.Errorf("API 错误: HTTP %d, %s", resp.StatusCode, data)
}

// CallAPI returns the response stream. The caller must close it.
func CallAPI(method string, params map[string]interface{}) (io.ReadCloser, error) {
	return New().CallAPI(method, params)
}
