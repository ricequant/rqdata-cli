package auth

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ricequant/rqdata-cli/internal/configs"
	"github.com/zalando/go-keyring"
)

func TestLegacyCredentialsBelongToDefaultService(t *testing.T) {
	const other = "https://example.com/data"
	const official = configs.DefaultBaseURL
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, name := range []string{"RQDATAH_BASE_URL", "RQDATAC_CONF", "RQDATAC2_CONF", "RQDATA_USERNAME", "RQDATA_PASSWORD"} {
		t.Setenv(name, "")
	}
	keyring.MockInit()
	// Seed the pre-upgrade entries directly so a change to the naming scheme is detected.
	if err := keyring.Set("rqdata-cli", "username", "license"); err != nil {
		t.Fatal(err)
	}
	if err := keyring.Set("rqdata-cli", "license", "old-keyring"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(home, ".rqdata")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "credentials"), []byte(`{"username":"license","password":"old-file"}`), 0600); err != nil {
		t.Fatal(err)
	}
	check := func(base, source, password string) {
		t.Helper()
		c := configuredCredentials(base)
		if c.source != source || c.password != password {
			t.Fatalf("%s: unexpected credentials from %q", base, c.source)
		}
	}
	check(official, "keyring", "old-keyring")
	check(other, "", "")
	if err := deleteFromKeyring(official); err != nil {
		t.Fatal(err)
	}
	check(official, "file", "old-file")
	t.Setenv("RQDATAH_BASE_URL", other)
	check(other, "", "")
	if err := saveToKeyring(other, "license", "alternate"); err != nil {
		t.Fatal(err)
	}
	check(other, "keyring", "alternate")
	check(official, "file", "old-file")
	if err := saveLocal(other, "credentials", credentialsFile{"license", "other-file"}); err != nil {
		t.Fatal(err)
	}
	if err := deleteFromKeyring(other); err != nil {
		t.Fatal(err)
	}
	check(other, "file", "other-file")
	cacheToken(official, "old-token", configuredCredentials(official).scope(official))
	cacheToken(other, "other-token", configuredCredentials(other).scope(other))
	if err := Logout(other); err != nil {
		t.Fatal(err)
	}
	check(other, "", "")
	check(official, "file", "old-file")
	if _, err := loadTokenCache(other); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("custom cache still exists", err)
	}
	if cache, err := loadTokenCache(official); err != nil || cache.Token != "old-token" || !cache.validFor(configuredCredentials(official), official) {
		t.Fatal("default cache was affected", err)
	}
}

func TestBaseURLFlagDoesNotRedirectEnvironmentCredentials(t *testing.T) {
	keyring.MockInit()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("RQDATAH_BASE_URL", "")
	t.Setenv("RQDATAC_CONF", "tcp://license:test@example.com")
	t.Setenv("RQDATAH_APIKEY", "test-key")
	const override = "https://example.com/custom"
	if c := configuredCredentials(override); c.source != "" {
		t.Fatalf("unexpected credentials: %s", c.source)
	}
	if key, _, err := resolveAPIKey(override); key != "" || err != nil {
		t.Fatalf("unexpected API key lookup: %v", err)
	}
}
