package client

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCallAPIWithAuth(t *testing.T) {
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
		{name: "server error", statuses: []int{500}, wantCalls: 1, wantError: true},
		{name: "token failure", tokenError: credentialError, wantError: true},
		{name: "refresh failure", statuses: []int{401}, refreshError: credentialError, wantCalls: 1, wantRefresh: 1, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("RQDATA_BASE_URL", "https://example.com")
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
			response, err := c.callAPIWithAuth("some_api", nil,
				func() (string, error) { return "cached-token", tc.tokenError },
				func() (string, error) { refreshes++; return "fresh-token", tc.refreshError })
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
