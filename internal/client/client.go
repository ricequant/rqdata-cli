package client

import (
	"net/http"
	"time"

	"github.com/ricequant/rqdata-cli/internal/auth"
)

type Client struct {
	httpClient    *http.Client
	getToken      func() (string, error)
	getFreshToken func() (string, error)
}

func New() *Client {
	return &Client{
		getToken:      auth.GetToken,
		getFreshToken: auth.GetFreshToken,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}
