package configs

import (
	"os"
	"testing"
)

func TestEndpointURL(t *testing.T) {
	for _, tc := range []struct {
		name string
		base string
		want string
	}{
		{"empty uses default", "", "https://rqdata.ricequant.com"},
		{"custom host", "http://localhost:8080", "http://localhost:8080"},
		{"trailing slash", "https://example.com/", "https://example.com"},
		{"path prefix", "https://example.com/rqdata///", "https://example.com/rqdata"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("RQDATAH_BASE_URL", tc.base)
			for _, path := range []string{"/auth", "/api"} {
				if got := EndpointURL(path); got != tc.want+path {
					t.Errorf("EndpointURL(%q) = %q, want %q", path, got, tc.want+path)
				}
			}
		})
	}
	t.Run("unset uses default", func(t *testing.T) {
		t.Setenv("RQDATAH_BASE_URL", "")
		if err := os.Unsetenv("RQDATAH_BASE_URL"); err != nil {
			t.Fatal(err)
		}
		if got := EndpointURL("/api"); got != DefaultBaseURL+"/api" {
			t.Fatalf("unexpected default endpoint: %s", got)
		}
	})
}
