package configs

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"time"
)

const DefaultBaseURL = "https://rqdata.ricequant.com"

func EndpointURL(path string) string {
	baseURL := os.Getenv("RQDATAH_BASE_URL")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	return strings.TrimRight(baseURL, "/") + path
}

// APIKey returns an empty key without an error only in token mode.
func APIKey() (string, error) {
	if os.Getenv("RQDATAH_USE_APIKEY") != "1" {
		return "", nil
	}
	key := os.Getenv("RQDATAH_APIKEY")
	if strings.TrimSpace(key) == "" {
		return "", errors.New("RQDATAH_USE_APIKEY=1 时必须设置非空的 RQDATAH_APIKEY")
	}
	return key, nil
}

func NewHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		// Never forward credentials to a redirect target.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
