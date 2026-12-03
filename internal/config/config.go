// Package config loads and validates runtime configuration from environment variables.
package config

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Config holds every setting the server needs. Secrets only ever come from the environment.
type Config struct {
	Addr          string
	PublicBaseURL string
	ClientID      string
	ClientSecret  string
	SessionKey    [32]byte
	DataDir       string
	SessionTTL    time.Duration
	LoginTTL      time.Duration
	TrustProxy    bool
	AuthBaseURL   string
	APIBaseURL    string
}

// RedirectURI is the OAuth callback that must be registered on the SoundCloud app.
func (c *Config) RedirectURI() string { return c.PublicBaseURL + "/auth/callback" }

// Load reads configuration through getenv (os.Getenv in production, a map in tests).
func Load(getenv func(string) string) (*Config, error) {
	get := func(key, def string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return def
	}

	c := &Config{
		Addr:         ":" + get("PORT", "8080"),
		ClientID:     get("SC_CLIENT_ID", ""),
		ClientSecret: get("SC_CLIENT_SECRET", ""),
		DataDir:      get("DATA_DIR", ""),
		AuthBaseURL:  strings.TrimRight(get("SC_AUTH_BASE_URL", "https://secure.soundcloud.com"), "/"),
		APIBaseURL:   strings.TrimRight(get("SC_API_BASE_URL", "https://api.soundcloud.com"), "/"),
		TrustProxy:   strings.EqualFold(get("TRUST_PROXY", "true"), "true"),
	}

	var missing []string
	if c.ClientID == "" {
		missing = append(missing, "SC_CLIENT_ID")
	}
	if c.ClientSecret == "" {
		missing = append(missing, "SC_CLIENT_SECRET")
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	base := strings.TrimRight(get("PUBLIC_BASE_URL", ""), "/")
	if base == "" {
		return nil, fmt.Errorf("missing required environment variable: PUBLIC_BASE_URL")
	}
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, fmt.Errorf("PUBLIC_BASE_URL must be an absolute http(s) URL, got %q", base)
	}
	if u.Scheme != "https" && !isLoopback(u.Hostname()) {
		return nil, fmt.Errorf("PUBLIC_BASE_URL must use https (plain http is only allowed for localhost)")
	}
	if u.Path != "" || u.RawQuery != "" {
		return nil, fmt.Errorf("PUBLIC_BASE_URL must not contain a path or query, got %q", base)
	}
	c.PublicBaseURL = base

	secret := get("SESSION_SECRET", "")
	if len(secret) < 32 {
		return nil, fmt.Errorf("SESSION_SECRET must be at least 32 characters (try: openssl rand -hex 32)")
	}
	c.SessionKey = sha256.Sum256([]byte(secret))

	days, err := strconv.Atoi(get("SESSION_TTL_DAYS", "90"))
	if err != nil || days < 1 || days > 3650 {
		return nil, fmt.Errorf("SESSION_TTL_DAYS must be an integer between 1 and 3650")
	}
	c.SessionTTL = time.Duration(days) * 24 * time.Hour

	mins, err := strconv.Atoi(get("LOGIN_TTL_MINUTES", "10"))
	if err != nil || mins < 1 || mins > 60 {
		return nil, fmt.Errorf("LOGIN_TTL_MINUTES must be an integer between 1 and 60")
	}
	c.LoginTTL = time.Duration(mins) * time.Minute

	return c, nil
}

func isLoopback(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
