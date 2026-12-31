package configs

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const DefaultBaseURL = "https://rqdata.ricequant.com"

func BaseURL() (string, error) {
	base := os.Getenv("RQDATAH_BASE_URL")
	if base == "" {
		return DefaultBaseURL, nil
	}
	return ServiceURL(base)
}

func UseAPIKey() bool {
	return os.Getenv("RQDATAH_USE_APIKEY") == "1"
}

// ServiceURL returns the same address for credential lookup and HTTP requests.
func ServiceURL(base string) (string, error) {
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || u.User != nil || strings.ContainsAny(base, "?#") {
		return "", errors.New("服务地址无效，不能包含凭证、查询参数或片段")
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return "", errors.New("服务地址仅支持 HTTP 或 HTTPS")
	}
	return strings.TrimRight(u.String(), "/"), nil
}

func NewHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		// Never forward credentials to a redirect target.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
