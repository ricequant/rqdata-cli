package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/ricequant/rqdata-cli/internal/loader"
	"github.com/zalando/go-keyring"
)

func runCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := newRootCommand(loader.Config{Groups: []loader.Group{{Name: "stock", Commands: []loader.Command{{Name: "list", APIMethod: "all_instruments"}}}}})
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func TestAPIKeyLogin(t *testing.T) {
	keyring.MockInit()
	t.Setenv("RQDATAH_USE_APIKEY", "1")
	t.Setenv("RQDATAH_APIKEY", "")
	if err := os.Unsetenv("RQDATAH_APIKEY"); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("token") != "" || !strings.HasSuffix(r.URL.Path, "/api") {
			t.Error("unexpected authentication request")
		}
		fmt.Fprint(w, "ok\n1\n")
		expected := map[string]string{"/a/api": "secret-a", "/b/api": "secret-b", "/env/api": "secret-env"}
		if key := r.Header.Get("apikey"); key == "" || key != expected[r.URL.Path] {
			t.Errorf("wrong key for %s", r.URL.Path)
		}
	}))
	defer server.Close()
	base := server.URL
	t.Setenv("RQDATAH_BASE_URL", base+"/a")
	run := func(args ...string) string {
		t.Helper()
		out, err := runCLI(t, args...)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(out, "secret-") {
			t.Fatal("secret in command output")
		}
		return out
	}
	run("auth", "login", "--apikey", "secret-a")
	run("auth", "login", "--base-url", base+"/b/", "--apikey=secret-b")
	run("call", "get_price")
	t.Setenv("RQDATAH_BASE_URL", base+"/b")
	run("stock", "list", "--payload", "{}")
	run("auth", "logout", "--base-url", base+"/a")
	run("call", "get_price")
	run("auth", "logout")
	if _, err := runCLI(t, "call", "get_price"); err == nil || !strings.Contains(err.Error(), "未配置") {
		t.Fatal("logout should remove the current key", err)
	}
	var status struct {
		Configured bool   `json:"apikey_configured"`
		Base       string `json:"base_url"`
	}
	if err := json.Unmarshal([]byte(run("auth", "status", "--base-url", base+"/a")), &status); err != nil || status.Configured || status.Base != base+"/a" {
		t.Fatal(status, err)
	}
	t.Setenv("RQDATAH_BASE_URL", base+"/a")
	if _, err := runCLI(t, "call", "get_price"); err == nil || !strings.Contains(err.Error(), "未配置") {
		t.Fatal("missing key should fail", err)
	}
	t.Setenv("RQDATAH_APIKEY", "secret-env")
	t.Setenv("RQDATAH_BASE_URL", base+"/env")
	run("call", "get_price")
	if err := os.Unsetenv("RQDATAH_APIKEY"); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLI(t, "call", "get_price"); err == nil || !strings.Contains(err.Error(), "未配置") {
		t.Fatal("environment key must not persist", err)
	}
}

func TestAPIKeyFlagOnlyOnLogin(t *testing.T) {
	keyring.MockInit()
	t.Setenv("RQDATAH_BASE_URL", "https://example.com")
	t.Setenv("RQDATAH_USE_APIKEY", "1")
	t.Setenv("RQDATAH_APIKEY", "")
	for _, args := range [][]string{
		{"call", "get_price"}, {"stock", "list", "--payload", "{}"},
		{"auth", "status"}, {"auth", "logout"},
	} {
		out, err := runCLI(t, append(args, "--apikey", "secret-key")...)
		if err == nil || !strings.Contains(err.Error(), "unknown flag: --apikey") || strings.Contains(out+err.Error(), "secret-key") {
			t.Fatalf("%v should reject --apikey without echoing its value", args)
		}
	}
}

func TestAPIKeyLoginErrors(t *testing.T) {
	keyring.MockInit()
	t.Setenv("RQDATAH_BASE_URL", "https://example.com")
	for _, args := range [][]string{
		{"auth", "login", "--apikey="}, {"auth", "login", "--apikey", " "},
		{"auth", "login", "--apikey", "secret-key", "--base-url", "bad"},
		{"auth", "login", "--apikey", "secret-key", "--base-url", "https://user:secret-key@example.com"},
	} {
		out, err := runCLI(t, args...)
		if err == nil || strings.Contains(out+err.Error(), "secret-key") {
			t.Fatal("expected error without key disclosure")
		}
	}
	keyring.MockInitWithError(errors.New("unavailable"))
	t.Cleanup(keyring.MockInit)
	if _, err := runCLI(t, "auth", "login", "--apikey", "secret-key"); err == nil || !strings.Contains(err.Error(), "Keyring") {
		t.Fatal("expected keyring failure", err)
	}
}

func TestLoginModeAndOverrideWarnings(t *testing.T) {
	keyring.MockInit()
	t.Setenv("RQDATAH_USE_APIKEY", "0")
	t.Setenv("RQDATAH_BASE_URL", "")
	t.Setenv("RQDATAH_APIKEY", "env-secret")
	out, err := runCLI(t, "auth", "login", "--apikey", "--secret-value")
	if err != nil || !strings.Contains(out, "RQDATAH_USE_APIKEY=1") || !strings.Contains(out, "unset RQDATAH_APIKEY") || strings.Contains(out, "secret") {
		t.Fatalf("unexpected login response %q: %v", out, err)
	}
	t.Setenv("RQDATAH_USE_APIKEY", "1")
	out, err = runCLI(t, "auth", "logout")
	if err != nil || !strings.Contains(out, "unset RQDATAH_APIKEY") || strings.Contains(out, "env-secret") {
		t.Fatalf("unexpected logout response %q: %v", out, err)
	}
	if _, err := runCLI(t, "auth", "login", "--apikey"); err == nil {
		t.Fatal("missing --apikey value must fail")
	}
}

func TestAPIKeyIsScopedByScheme(t *testing.T) {
	keyring.MockInit()
	t.Setenv("RQDATAH_USE_APIKEY", "1")
	t.Setenv("RQDATAH_BASE_URL", "https://example.com")
	t.Setenv("RQDATAH_APIKEY", "")
	if err := os.Unsetenv("RQDATAH_APIKEY"); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLI(t, "auth", "login", "--apikey", "test-key", "--base-url", "http://example.com"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		base string
		want bool
	}{
		{"https://example.com", false},
		{"http://example.com", true},
	} {
		t.Setenv("RQDATAH_BASE_URL", tc.base)
		out, err := runCLI(t, "auth", "status")
		var status struct {
			Configured *bool `json:"apikey_configured"`
		}
		if err != nil || json.Unmarshal([]byte(out), &status) != nil || status.Configured == nil || *status.Configured != tc.want {
			t.Fatalf("%s: unexpected status %s, %v", tc.base, out, err)
		}
	}
}

func TestRejectUnsupportedSchemeBeforeAuthentication(t *testing.T) {
	t.Setenv("RQDATAH_BASE_URL", "ftp://example.com")
	t.Setenv("RQDATAH_APIKEY", "env-secret")
	for _, mode := range []string{"0", "1"} {
		t.Setenv("RQDATAH_USE_APIKEY", mode)
		for _, args := range [][]string{
			{"auth", "login"}, {"auth", "login", "--apikey", "secret"},
			{"call", "get_price"}, {"stock", "list", "--payload", "{}"},
		} {
			if _, err := runCLI(t, args...); err == nil || !strings.Contains(err.Error(), "HTTP 或 HTTPS") {
				t.Errorf("%s: expected unsupported scheme error, got %v", args[0], err)
			}
		}
	}
}

func TestTokenLoginWithBaseURL(t *testing.T) {
	keyring.MockInit()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("RQDATAH_USE_APIKEY", "0")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if r.URL.Path != "/custom/auth" || json.NewDecoder(r.Body).Decode(&body) != nil || body["password"] != "custom-license" {
			t.Error("wrong service or credentials")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		fmt.Fprint(w, "custom-token")
	}))
	defer server.Close()
	base := server.URL + "/custom"
	t.Setenv("RQDATAH_BASE_URL", base)
	t.Setenv("RQDATAC_CONF", "tcp://license:custom-license@example.com")
	if _, err := runCLI(t, "auth", "login"); err != nil {
		t.Fatal(err)
	}
	// The explicit address must use its saved license even with another license in the environment.
	t.Setenv("RQDATAH_BASE_URL", "")
	t.Setenv("RQDATAC_CONF", "tcp://license:default-license@example.com")
	run := func(action string) string {
		t.Helper()
		out, err := runCLI(t, "auth", action, "--base-url", base+"/")
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	run("login")
	if out := run("status"); !strings.Contains(out, `"credentials": "keyring"`) || !strings.Contains(out, `"token_valid": true`) {
		t.Fatal(out)
	}
	run("logout")
	if out := run("status"); !strings.Contains(out, `"credentials": "none"`) || !strings.Contains(out, `"token_cached": false`) {
		t.Fatal(out)
	}
}
