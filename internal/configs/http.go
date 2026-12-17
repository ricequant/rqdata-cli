package configs

import (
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

func APIKey() string {
	if os.Getenv("RQDATAH_USE_APIKEY") == "1" {
		return os.Getenv("RQDATAH_APIKEY")
	}
	return ""
}

func NewHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		// Never forward credentials to a redirect target.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
