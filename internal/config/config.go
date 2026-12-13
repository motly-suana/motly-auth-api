// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package config loads and validates runtime configuration from environment variables.
package config

import (
	"crypto/sha256"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Fixed project defaults baked into code (non-secret values only; any can still be overridden via env).
const (
	DefaultPort            = "8080"
	DefaultPublicBaseURL   = "https://motlysuana.org"
	DefaultAuthBaseURL     = "https://secure.soundcloud.com"
	DefaultAPIBaseURL      = "https://api.soundcloud.com"
	DefaultSessionTTLDays  = "90" // 90 days of inactivity (sliding window via Touch)
	MaxSessionTTLDays      = 365
	DefaultLoginTTLMinutes = "10"
)

// DefaultTrustedProxyCIDRs returns loopback and private/internal network ranges
// used when TRUST_PROXY=true without an explicit TRUSTED_PROXY_CIDRS override.
// Public internet peers are never trusted by default.
func DefaultTrustedProxyCIDRs() []netip.Prefix {
	raw := []string{
		"127.0.0.0/8",
		"::1/128",
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"100.64.0.0/10",
		"fc00::/7",
		"fe80::/10",
	}
	out := make([]netip.Prefix, 0, len(raw))
	for _, s := range raw {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}

// Config holds every setting the server needs. Secrets only ever come from the environment.
type Config struct {
	Addr               string
	PublicBaseURL      string
	ClientID           string
	ClientSecret       string
	WebClientID        string // optional SC_WEB_CLIENT_ID override for api-v2 Discover calls
	SessionSecret      string // empty when omitted (store will use DATA_DIR/.master.key or derived key)
	SessionKey         [32]byte
	DataDir            string
	UpstashURL         string
	UpstashToken       string
	SessionTTL         time.Duration
	LoginTTL           time.Duration
	TrustProxy         bool
	TrustedProxyHeader string         // optional explicit proxy IP header (e.g. CF-Connecting-IP, Fly-Client-IP)
	TrustedProxyCIDRs  []netip.Prefix // peer CIDRs allowed to supply forwarded client IP headers
	AuthBaseURL        string
	APIBaseURL         string
}

// IsTrustedProxy reports whether peer belongs to a configured trusted reverse-proxy CIDR.
// Fails closed when TrustProxy is false or TrustedProxyCIDRs is empty.
func (c *Config) IsTrustedProxy(peer netip.Addr) bool {
	if c == nil || !c.TrustProxy || !peer.IsValid() || len(c.TrustedProxyCIDRs) == 0 {
		return false
	}
	p := peer.Unmap()
	for _, prefix := range c.TrustedProxyCIDRs {
		if prefix.Contains(p) {
			return true
		}
	}
	return false
}

// RedirectURI is the OAuth callback that must be registered on the SoundCloud app.
func (c *Config) RedirectURI() string { return c.PublicBaseURL + "/auth/callback" }

// HasRemoteStore reports whether optional stateless-host Upstash Redis persistence is configured.
func (c *Config) HasRemoteStore() bool { return c.UpstashURL != "" && c.UpstashToken != "" }

// Load reads configuration through getenv (os.Getenv in production, a map in tests).
func Load(getenv func(string) string) (*Config, error) {
	get := func(key, def string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return def
	}

	c := &Config{
		Addr:               ":" + get("PORT", DefaultPort),
		ClientID:           get("SC_CLIENT_ID", ""),
		ClientSecret:       get("SC_CLIENT_SECRET", ""),
		WebClientID:        get("SC_WEB_CLIENT_ID", ""),
		SessionSecret:      get("SESSION_SECRET", ""),
		DataDir:            get("DATA_DIR", ""),
		UpstashURL:         strings.TrimRight(get("UPSTASH_REDIS_REST_URL", ""), "/"),
		UpstashToken:       get("UPSTASH_REDIS_REST_TOKEN", ""),
		AuthBaseURL:        strings.TrimRight(get("SC_AUTH_BASE_URL", DefaultAuthBaseURL), "/"),
		APIBaseURL:         strings.TrimRight(get("SC_API_BASE_URL", DefaultAPIBaseURL), "/"),
		TrustProxy:         strings.EqualFold(get("TRUST_PROXY", "false"), "true"),
		TrustedProxyHeader: get("TRUSTED_PROXY_HEADER", ""),
	}

	if rawCIDRs := get("TRUSTED_PROXY_CIDRS", ""); rawCIDRs != "" {
		cidrs, err := parseTrustedProxyCIDRs(rawCIDRs)
		if err != nil {
			return nil, err
		}
		c.TrustedProxyCIDRs = cidrs
	} else if c.TrustProxy {
		c.TrustedProxyCIDRs = DefaultTrustedProxyCIDRs()
	}

	// Only SoundCloud app credentials are strictly required on host env; all fixed settings have defaults.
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

	if (c.UpstashURL == "") != (c.UpstashToken == "") {
		return nil, fmt.Errorf("UPSTASH_REDIS_REST_URL and UPSTASH_REDIS_REST_TOKEN must both be set together")
	}
	if c.UpstashURL != "" {
		ru, err := url.Parse(c.UpstashURL)
		if err != nil || ru.Host == "" || (ru.Scheme != "https" && !isLoopback(ru.Hostname())) {
			return nil, fmt.Errorf("UPSTASH_REDIS_REST_URL must be a valid https URL")
		}
	}

	base := strings.TrimRight(get("PUBLIC_BASE_URL", DefaultPublicBaseURL), "/")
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

	// Auto-detect mounted /data volume when DATA_DIR is not explicitly set.
	if c.DataDir == "" {
		if info, statErr := os.Stat("/data"); statErr == nil && info.IsDir() {
			c.DataDir = "/data"
		}
	}

	// If SESSION_SECRET is set explicitly, validate length; otherwise derive from host secrets so
	// sessions still survive restarts on ephemeral/Redis hosts with minimal env setup.
	if c.SessionSecret != "" {
		if len(c.SessionSecret) < 32 {
			return nil, fmt.Errorf("SESSION_SECRET must be at least 32 characters (or leave unset for auto-managed key)")
		}
		c.SessionKey = sha256.Sum256([]byte(c.SessionSecret))
	} else {
		c.SessionKey = sha256.Sum256([]byte("motly-auth-api:v1:" + c.ClientSecret + ":" + c.UpstashToken))
	}

	days, err := strconv.Atoi(get("SESSION_TTL_DAYS", DefaultSessionTTLDays))
	if err != nil || days < 1 || days > MaxSessionTTLDays {
		return nil, fmt.Errorf("SESSION_TTL_DAYS must be an integer between 1 and %d", MaxSessionTTLDays)
	}
	c.SessionTTL = time.Duration(days) * 24 * time.Hour

	mins, err := strconv.Atoi(get("LOGIN_TTL_MINUTES", DefaultLoginTTLMinutes))
	if err != nil || mins < 1 || mins > 60 {
		return nil, fmt.Errorf("LOGIN_TTL_MINUTES must be an integer between 1 and 60")
	}
	c.LoginTTL = time.Duration(mins) * time.Minute

	return c, nil
}

func parseTrustedProxyCIDRs(raw string) ([]netip.Prefix, error) {
	parts := strings.Split(raw, ",")
	out := make([]netip.Prefix, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		var prefix netip.Prefix
		if strings.Contains(item, "/") {
			p, err := netip.ParsePrefix(item)
			if err != nil {
				return nil, fmt.Errorf("invalid TRUSTED_PROXY_CIDRS entry %q: %w", item, err)
			}
			prefix = p.Masked()
		} else {
			addr, err := netip.ParseAddr(item)
			if err != nil {
				return nil, fmt.Errorf("invalid TRUSTED_PROXY_CIDRS entry %q: %w", item, err)
			}
			addr = addr.Unmap()
			prefix = netip.PrefixFrom(addr, addr.BitLen())
		}
		if prefix.Bits() == 0 {
			return nil, fmt.Errorf("TRUSTED_PROXY_CIDRS must not contain wildcard prefix %q", item)
		}
		out = append(out, prefix)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("TRUSTED_PROXY_CIDRS must contain at least one valid IP or CIDR")
	}
	return out, nil
}

func isLoopback(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
