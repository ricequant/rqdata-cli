package client

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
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
			t.Setenv("RQDATA_BASE_URL", tc.base)
			for _, path := range []string{"/auth", "/api"} {
				if got := endpointURL(path); got != tc.want+path {
					t.Errorf("endpointURL(%q) = %q, want %q", path, got, tc.want+path)
				}
			}
		})
	}
	t.Run("unset uses default", func(t *testing.T) {
		t.Setenv("RQDATA_BASE_URL", "")
		if err := os.Unsetenv("RQDATA_BASE_URL"); err != nil {
			t.Fatal(err)
		}
		if got := endpointURL("/api"); got != defaultBaseURL+"/api" {
			t.Fatalf("unexpected default endpoint: %s", got)
		}
	})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRequestsUseBaseURL(t *testing.T) {
	t.Setenv("RQDATA_BASE_URL", "https://example.com/rqdata/")
	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost || req.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("unexpected request: %s %v", req.Method, req.Header)
		}
		var payload map[string]interface{}
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		var response string
		switch req.URL.String() {
		case "https://example.com/rqdata/auth":
			if payload["user_name"] != "test-user" || payload["password"] != "test-password" {
				t.Fatalf("unexpected auth payload: %v", payload)
			}
			response = "test-token"
		case "https://example.com/rqdata/api":
			if req.Header.Get("token") != "test-token" || payload["method"] != "test_method" || payload["value"] != "test-value" {
				t.Fatalf("unexpected API request: %v %v", req.Header, payload)
			}
			response = `{"ok":true}`
		default:
			t.Fatalf("unexpected URL: %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(response))}, nil
	})
	original := http.DefaultTransport
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = original })

	token, err := Authenticate("test-user", "test-password")
	if err != nil || token != "test-token" {
		t.Fatalf("Authenticate() = %q, %v", token, err)
	}
	result, err := CallAPI(token, "test_method", map[string]interface{}{"value": "test-value"})
	if err != nil || result != `{"ok":true}` {
		t.Fatalf("CallAPI() = %q, %v", result, err)
	}
}

func TestCallAPIInvalidBaseURL(t *testing.T) {
	t.Setenv("RQDATA_BASE_URL", "://invalid")
	if _, err := New().CallAPI("token", "method", nil); err == nil {
		t.Fatal("expected an error for an invalid base URL")
	}
}
