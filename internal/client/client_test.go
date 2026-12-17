package client

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRequestsUseBaseURL(t *testing.T) {
	t.Setenv("RQDATAH_USE_APIKEY", "")
	t.Setenv("RQDATAH_BASE_URL", "https://example.com/rqdata/")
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
		case "https://example.com/rqdata/api":
			if req.Header.Get("token") != "test-token" || payload["m"] != "test_method" || payload["method"] != "parameter-method" || payload["value"] != "test-value" {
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

	params := map[string]interface{}{"value": "test-value", "method": "parameter-method", "m": "must-not-override-api-name"}
	c := New()
	c.getToken = func() (string, error) { return "test-token", nil }
	result, err := readResponse(c.CallAPI("test_method", params))
	if err != nil || result != `{"ok":true}` {
		t.Fatalf("CallAPI() = %q, %v", result, err)
	}
	if params["m"] != "must-not-override-api-name" {
		t.Fatal("CallAPI must not modify the caller's parameters")
	}
}

func TestCallAPIInvalidBaseURL(t *testing.T) {
	t.Setenv("RQDATAH_BASE_URL", "://invalid")
	t.Setenv("RQDATAH_USE_APIKEY", "1")
	t.Setenv("RQDATAH_APIKEY", "test-api-key")
	if _, err := New().CallAPI("method", nil); err == nil {
		t.Fatal("expected an error for an invalid base URL")
	}
}

func readResponse(body io.ReadCloser, err error) (string, error) {
	if err != nil {
		return "", err
	}
	defer body.Close()
	b, err := io.ReadAll(body)
	return string(b), err
}
