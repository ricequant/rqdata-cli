package client

import (
	"net/http"

	"github.com/ricequant/rqdata-cli/internal/auth"
	"github.com/ricequant/rqdata-cli/internal/configs"
)

type Client struct {
	httpClient    *http.Client
	getToken      func(string) (string, error)
	getFreshToken func(string) (string, error)
}

func New() *Client {
	return &Client{
		getToken:      auth.GetToken,
		getFreshToken: auth.GetFreshToken,
		httpClient:    configs.NewHTTPClient(),
	}
}
