package auth

import (
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/ricequant/rqdata-cli/internal/configs"
)

const (
	serviceName = "rqdata-cli"
	tokenFile   = "token.cache"
)

// Old, unqualified Keyring entries and files belong to the default service only.
func scopedName(name, base string) string {
	if base == configs.DefaultBaseURL {
		return name
	}
	return fmt.Sprintf("%s.%x", name, sha256.Sum256([]byte(base)))
}

type TokenCache struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Scope     string    `json:"scope"`
}

func (c credentials) scope(base string) string {
	// License users all share the username "license". Distinguish their licenses
	// without storing a copy in the token cache.
	identity := c.username
	if c.username == "license" {
		identity += "\x00" + c.password
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(base+"/auth\x00"+identity)))
}

func (cache TokenCache) validFor(c credentials, base string) bool {
	return cache.Token != "" && cache.Scope == c.scope(base) && time.Now().Before(cache.ExpiresAt)
}

func GetToken(base string) (string, error) {
	c := configuredCredentials(base)
	if cache, err := loadTokenCache(base); err == nil && cache.validFor(c, base) {
		return cache.Token, nil
	}
	return refresh(base, c)
}

func GetFreshToken(base string) (string, error) {
	// A failed refresh must not leave the rejected token available for the next call.
	_ = deleteLocal(base, tokenFile)
	return refresh(base, configuredCredentials(base))
}

func refresh(base string, c credentials) (string, error) {
	// A license entered for a single query isn't persisted. In that case scope
	// the token to the interactive session's service until credentials are configured.
	scope := c.scope(base)
	if c.source == "" {
		var err error
		c, err = promptCredentials(base)
		if err != nil {
			return "", err
		}
	}
	token, err := authenticate(base, c.username, c.password)
	if err != nil {
		return "", err
	}
	cacheToken(base, token, scope)
	return token, nil
}

func cacheToken(base, token, scope string) {
	// A read-only home directory must not prevent a query from succeeding.
	_ = saveLocal(base, tokenFile, TokenCache{Token: token, Scope: scope, ExpiresAt: time.Now().Add(24 * time.Hour)})
}
