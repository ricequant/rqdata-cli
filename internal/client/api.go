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

func (c *Client) CallAPI(token, method string, params map[string]interface{}) (string, error) {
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
	req.Header.Set("token", token)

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

// CallAPI handles authentication and retries once after an unauthorized response.
func CallAPI(method string, params map[string]interface{}) (string, error) {
	return New().callAPIWithAuth(method, params, auth.GetToken, auth.GetFreshToken)
}

func (c *Client) callAPIWithAuth(method string, params map[string]interface{}, getToken, getFreshToken func() (string, error)) (string, error) {
	token, err := getToken()
	if err != nil {
		return "", err
	}
	response, err := c.CallAPI(token, method, params)
	if errors.Is(err, ErrUnauthorized) {
		token, err = getFreshToken()
		if err != nil {
			return "", err
		}
		return c.CallAPI(token, method, params)
	}
	return response, err
}
