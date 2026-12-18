package auth

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

func TestCacheScope(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("RQDATAC_CONF", "")
	t.Setenv("RQDATAC2_CONF", "")
	t.Setenv("RQDATA_USERNAME", "alice")
	t.Setenv("RQDATA_PASSWORD", "dummy")
	t.Setenv("RQDATAH_USE_APIKEY", "")
	t.Setenv("RQDATAH_BASE_URL", "https://example.com/a/")
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	calls := 0
	http.DefaultTransport = authTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(fmt.Sprintf("token-%d", calls)))}, nil
	})
	check := func(want int) {
		t.Helper()
		got, err := GetToken()
		if err != nil || got != fmt.Sprintf("token-%d", want) || calls != want {
			t.Fatalf("got %q after %d auth requests: %v", got, calls, err)
		}
	}
	if err := saveTokenCache(TokenCache{Token: "legacy", ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	check(1)
	t.Setenv("RQDATAH_BASE_URL", "https://example.com/a")
	check(1)
	t.Setenv("RQDATAH_BASE_URL", "https://example.com/b")
	check(2)
	t.Setenv("RQDATA_USERNAME", "bob")
	check(3)
	t.Setenv("RQDATAC_CONF", "tcp://license:one@example.com")
	check(4)
	t.Setenv("RQDATAC_CONF", "tcp://license:two@example.com")
	check(5)
	check(5)
	status, err := Status()
	if err != nil || !strings.Contains(status, `"token_valid": true`) || !strings.Contains(status, "RQDATAC_CONF") {
		t.Fatal(status, err)
	}
	http.DefaultTransport = authTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusUnauthorized, Body: http.NoBody}, nil
	})
	if _, err := GetFreshToken(); err == nil {
		t.Fatal("expected failed refresh")
	}
	if _, err := loadTokenCache(); err == nil {
		t.Fatal("rejected token still cached")
	}
}

func TestAPIKeyStatus(t *testing.T) {
	t.Setenv("RQDATAC_CONF", "tcp://license:one@example.com")
	t.Setenv("RQDATAH_USE_APIKEY", "1")
	t.Setenv("RQDATAH_APIKEY", "")
	if _, err := Status(); err == nil || !strings.Contains(err.Error(), "RQDATAH_APIKEY") {
		t.Fatalf("expected API key configuration error, got %v", err)
	}
	t.Setenv("RQDATAH_APIKEY", "secret-value")
	status, err := Status()
	if err != nil || !strings.Contains(status, "RQDATAH_APIKEY") || strings.Contains(status, "secret-value") || strings.Contains(status, "license") {
		t.Fatal(status, err)
	}
}

func TestInvalidTokenResponse(t *testing.T) {
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	t.Setenv("RQDATAH_BASE_URL", "https://example.com")
	for _, body := range []io.Reader{strings.NewReader("  "), io.MultiReader(strings.NewReader("partial"), iotest.ErrReader(io.ErrUnexpectedEOF))} {
		http.DefaultTransport = authTransport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(body)}, nil
		})
		if token, err := authenticate("alice", "dummy"); err == nil || token != "" {
			t.Errorf("token=%q err=%v", token, err)
		}
	}
}

func TestRedirectDoesNotForwardCredentials(t *testing.T) {
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	t.Setenv("RQDATAH_BASE_URL", "https://example.com")
	calls := 0
	http.DefaultTransport = authTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if calls > 1 {
			return nil, errors.New("unexpected redirect")
		}
		return &http.Response{StatusCode: 307, Header: http.Header{"Location": {"https://other.example.com/auth"}}, Body: http.NoBody}, nil
	})
	if _, err := authenticate("alice", "dummy"); err == nil || calls != 1 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}
