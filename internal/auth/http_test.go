package auth

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type authTransport func(*http.Request) (*http.Response, error)

func (f authTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestAuthenticateUsesBaseURL(t *testing.T) {
	t.Setenv("RQDATAH_BASE_URL", "https://other.example.com")
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	http.DefaultTransport = authTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != "https://example.com/rqdata/auth" || req.Method != "POST" || req.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("unexpected authentication request: %v", req)
		}
		var payload map[string]string
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload["user_name"] != "test-user" || payload["password"] != "test-password" {
			t.Fatalf("unexpected credentials: %v", payload)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("test-token"))}, nil
	})
	if token, err := authenticate("https://example.com/rqdata", "test-user", "test-password"); err != nil || token != "test-token" {
		t.Fatalf("authenticate() = %q, %v", token, err)
	}
}
