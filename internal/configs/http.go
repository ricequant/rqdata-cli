package configs

import (
	"os"
	"strings"
)

const DefaultBaseURL = "https://rqdata.ricequant.com"

func EndpointURL(path string) string {
	baseURL := os.Getenv("RQDATAH_BASE_URL")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	return strings.TrimRight(baseURL, "/") + path
}
