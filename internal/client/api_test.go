package client

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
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
		wantCalls    int
		wantRefresh  int
		wantError    bool
	}{
		{name: "success", statuses: []int{200}, wantCalls: 1},
		{name: "expired token", statuses: []int{401, 200}, wantCalls: 2, wantRefresh: 1},
		{name: "retry only once", statuses: []int{401, 401}, wantCalls: 2, wantRefresh: 1, wantError: true},
		{name: "bad request does not retry", statuses: []int{400}, wantCalls: 1, wantError: true},
		{name: "bad request after refresh stops retrying", statuses: []int{401, 400}, wantCalls: 2, wantRefresh: 1, wantError: true},
		{name: "server error", statuses: []int{500}, wantCalls: 1, wantError: true},
		{name: "token failure", tokenError: credentialError, wantError: true},
		{name: "refresh failure", statuses: []int{401}, refreshError: credentialError, wantCalls: 1, wantRefresh: 1, wantError: true},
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
			c.getToken = func() (string, error) { return "cached-token", tc.tokenError }
			c.getFreshToken = func() (string, error) { refreshes++; return "fresh-token", tc.refreshError }
			response, err := readResponse(c.CallAPI("some_api", nil))
			if (err != nil) != tc.wantError || calls != tc.wantCalls || refreshes != tc.wantRefresh {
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
		key     string
		status  int
		useKey  bool
	}{
		{"enabled", "1", "test-api-key", 200, true},
		{"bad request does not retry", "1", "test-api-key", 400, true},
		{"unauthorized does not refresh", "1", "test-api-key", 401, true},
		{"server error does not refresh", "1", "test-api-key", 500, true},
		{"empty key falls back to token", "1", "", 200, false},
		{"disabled", "0", "test-api-key", 200, false},
		{"flag absent", "", "test-api-key", 200, false},
		{"only literal one enables", "true", "test-api-key", 200, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("RQDATAH_BASE_URL", "https://example.com")
			t.Setenv("RQDATAH_USE_APIKEY", tc.enabled)
			t.Setenv("RQDATAH_APIKEY", tc.key)
			c := New()
			calls, tokenCalls := 0, 0
			c.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				if req.URL.Path != "/api" {
					t.Fatalf("unexpected endpoint: %s", req.URL)
				}
				if tc.useKey {
					if req.Header.Get("apikey") != tc.key || len(req.Header.Values("token")) != 0 {
						t.Fatal("expected only the apikey authentication header")
					}
				} else if req.Header.Get("token") != "test-token" || len(req.Header.Values("apikey")) != 0 {
					t.Fatal("expected only the token authentication header")
				}
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader("response"))}, nil
			})
			c.getToken = func() (string, error) {
				tokenCalls++
				if tc.useKey {
					t.Fatal("API key mode must skip token lookup and authentication")
				}
				return "test-token", nil
			}
			c.getFreshToken = func() (string, error) {
				t.Fatal("unexpected token refresh")
				return "", nil
			}
			response, err := readResponse(c.CallAPI("some_api", nil))
			if calls != 1 || (err != nil) != (tc.status != 200) {
				t.Fatalf("calls = %d, error = %v", calls, err)
			}
			if tc.useKey && tokenCalls != 0 || !tc.useKey && tokenCalls != 1 {
				t.Fatalf("unexpected token lookup count: %d", tokenCalls)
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
