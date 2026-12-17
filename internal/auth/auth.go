package auth

import (
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/ricequant/rqdata-cli/internal/configs"
)

const (
	serviceName = "rqdata-cli"
	tokenFile   = ".rqdata/token.cache"
)

type TokenCache struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Scope     string    `json:"scope"`
}

func (c credentials) scope() string {
	// License users all share the username "license". Distinguish their licenses
	// without storing a copy in the token cache.
	identity := c.username
	if c.username == "license" {
		identity += "\x00" + c.password
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(configs.EndpointURL("/auth")+"\x00"+identity)))
}

func (cache TokenCache) validFor(c credentials) bool {
	return cache.Token != "" && cache.Scope == c.scope() && time.Now().Before(cache.ExpiresAt)
}

func GetToken() (string, error) {
	c := configuredCredentials()
	if cache, err := loadTokenCache(); err == nil && cache.validFor(c) {
		return cache.Token, nil
	}
	return refresh(c)
}

func GetFreshToken() (string, error) {
	// A failed refresh must not leave the rejected token available for the next call.
	_ = clearTokenCache()
	return refresh(configuredCredentials())
}

func refresh(c credentials) (string, error) {
	// A license entered for a single query isn't persisted. In that case scope
	// the token to the interactive session's service until credentials are configured.
	scope := c.scope()
	if c.source == "" {
		var err error
		c, err = promptCredentials()
		if err != nil {
			return "", err
		}
	}
	token, err := authenticate(c.username, c.password)
	if err != nil {
		return "", err
	}
	cacheToken(token, scope)
	return token, nil
}

func cacheToken(token, scope string) {
	// A read-only home directory must not prevent a query from succeeding.
	_ = saveTokenCache(TokenCache{Token: token, Scope: scope, ExpiresAt: time.Now().Add(24 * time.Hour)})
}
