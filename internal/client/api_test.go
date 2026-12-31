package client

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestCallAPIWithAuth(t *testing.T) {
	t.Setenv("RQDATAH_USE_APIKEY", "")
	t.Setenv("RQDATAH_APIKEY", "")
	credentialError := errors.New("credentials unavailable")
	for _, tc := range []struct {
		name         string
		statuses     []int
		tokenError   error
		refreshError error
		wantRefresh  int
		wantError    bool
	}{
		{name: "success", statuses: []int{200}},
		{name: "expired token", statuses: []int{401, 200}, wantRefresh: 1},
		{name: "retry only once", statuses: []int{401, 401}, wantRefresh: 1, wantError: true},
		{name: "bad request does not retry", statuses: []int{400}, wantError: true},
		{name: "bad request after refresh stops retrying", statuses: []int{401, 400}, wantRefresh: 1, wantError: true},
		{name: "server error", statuses: []int{500}, wantError: true},
		{name: "token failure", tokenError: credentialError, wantError: true},
		{name: "refresh failure", statuses: []int{401}, refreshError: credentialError, wantRefresh: 1, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("RQDATAH_BASE_URL", "https://example.com")
			c := New()
			calls, refreshes := 0, 0
			c.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				wantToken := "cached-token"
				if calls > 0 {
					wantToken = "fresh-token"
				}
				if req.Header.Get("token") != wantToken || calls >= len(tc.statuses) {
					t.Fatalf("unexpected API call %d: %v", calls, req.Header)
				}
				status := tc.statuses[calls]
				calls++
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("response"))}, nil
			})
			c.getToken = func(string) (string, error) { return "cached-token", tc.tokenError }
			c.getFreshToken = func(string) (string, error) { refreshes++; return "fresh-token", tc.refreshError }
			response, err := readResponse(c.CallAPI("some_api", nil))
			if (err != nil) != tc.wantError || calls != len(tc.statuses) || refreshes != tc.wantRefresh {
				t.Fatalf("error = %v, calls = %d, refreshes = %d", err, calls, refreshes)
			}
			if tc.tokenError != nil && !errors.Is(err, tc.tokenError) || tc.refreshError != nil && !errors.Is(err, tc.refreshError) {
				t.Fatalf("credential error was lost: %v", err)
			}
			if !tc.wantError && response != "response" {
				t.Fatalf("unexpected response: %q", response)
			}
		})
	}
}

func TestAPIKeyMode(t *testing.T) {
	for _, tc := range []struct {
		name    string
		enabled string
		status  int
		useKey  bool
	}{
		{"enabled", "1", 200, true},
		{"bad request does not retry", "1", 400, true},
		{"unauthorized does not refresh", "1", 401, true},
		{"server error does not refresh", "1", 500, true},
		{"disabled", "0", 200, false},
		{"flag absent", "", 200, false},
		{"only literal one enables", "true", 200, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("RQDATAH_BASE_URL", "https://example.com")
			t.Setenv("RQDATAH_USE_APIKEY", tc.enabled)
			t.Setenv("RQDATAH_APIKEY", "test-api-key")
			c := New()
			calls := 0
			c.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				if req.URL.Path != "/api" {
					t.Fatalf("unexpected endpoint: %s", req.URL)
				}
				if tc.useKey {
					if req.Header.Get("apikey") != "test-api-key" || len(req.Header.Values("token")) != 0 {
						t.Fatal("expected only the apikey authentication header")
					}
				} else if req.Header.Get("token") != "test-token" || len(req.Header.Values("apikey")) != 0 {
					t.Fatal("expected only the token authentication header")
				}
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader("response"))}, nil
			})
			c.getToken = func(string) (string, error) {
				if tc.useKey {
					t.Fatal("API key mode must skip token lookup and authentication")
				}
				return "test-token", nil
			}
			c.getFreshToken = func(string) (string, error) {
				t.Fatal("unexpected token refresh")
				return "", nil
			}
			response, err := readResponse(c.CallAPI("some_api", nil))
			if calls != 1 || (err != nil) != (tc.status != 200) {
				t.Fatalf("calls = %d, error = %v", calls, err)
			}
			if tc.status == 401 && !errors.Is(err, ErrUnauthorized) {
				t.Fatalf("expected unauthorized error, got %v", err)
			}
			if tc.status == 200 && response != "response" {
				t.Fatalf("unexpected response: %q", response)
			}

		})
	}
}

func TestMissingAPIKeyStopsBeforeAuthentication(t *testing.T) {
	keyring.MockInit()
	t.Setenv("RQDATAH_BASE_URL", "https://example.com")
	t.Setenv("RQDATAH_USE_APIKEY", "1")

	for name, value := range map[string]string{"unset": "", "empty": "", "whitespace": " \t "} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("RQDATAH_APIKEY", value)
			if name == "unset" {
				if err := os.Unsetenv("RQDATAH_APIKEY"); err != nil {
					t.Fatal(err)
				}
			}
			c := New()
			c.getToken = func(string) (string, error) { t.Fatal("unexpected token lookup"); return "", nil }
			c.getFreshToken = c.getToken
			c.httpClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
				t.Fatal("unexpected HTTP request")
				return nil, nil
			})
			if _, err := c.CallAPI("get_price", nil); err == nil || !strings.Contains(err.Error(), "RQDATAH_APIKEY") {
				t.Fatalf("expected API key configuration error, got %v", err)
			}
		})
	}
}
