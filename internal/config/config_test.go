// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"net/netip"
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func minimalEnv() map[string]string {
	return map[string]string{
		"SC_CLIENT_ID":     "id",
		"SC_CLIENT_SECRET": "secret",
	}
}

func TestLoadMinimalOnlyNeedsCredentials(t *testing.T) {
	c, err := Load(env(minimalEnv()))
	if err != nil {
		t.Fatal(err)
	}
	if c.PublicBaseURL != DefaultPublicBaseURL {
		t.Fatalf("public base = %q, want %q", c.PublicBaseURL, DefaultPublicBaseURL)
	}
	if c.RedirectURI() != "https://motlysuana.org/auth/callback" {
		t.Fatalf("redirect uri = %q", c.RedirectURI())
	}
	if c.Addr != ":8080" || c.SessionTTL != 90*24*time.Hour || c.LoginTTL != 10*time.Minute || c.TrustProxy || len(c.TrustedProxyCIDRs) != 0 {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if c.SessionKey == ([32]byte{}) {
		t.Fatal("auto-derived session key must be non-zero")
	}
}

func TestLoadExplicitSessionSecretOverridesDerivedKey(t *testing.T) {
	m1 := minimalEnv()
	c1, _ := Load(env(m1))

	m2 := minimalEnv()
	m2["SESSION_SECRET"] = strings.Repeat("x", 32)
	c2, err := Load(env(m2))
	if err != nil {
		t.Fatal(err)
	}
	if c1.SessionKey == c2.SessionKey {
		t.Fatal("explicit SESSION_SECRET should produce distinct key")
	}
}

func TestLoadRejectsBadConfig(t *testing.T) {
	cases := map[string]func(map[string]string){
		"missing id":             func(m map[string]string) { delete(m, "SC_CLIENT_ID") },
		"missing secret":         func(m map[string]string) { delete(m, "SC_CLIENT_SECRET") },
		"http non-local":         func(m map[string]string) { m["PUBLIC_BASE_URL"] = "http://motlysuana.org" },
		"base with path":         func(m map[string]string) { m["PUBLIC_BASE_URL"] = "https://motlysuana.org/api" },
		"short secret":           func(m map[string]string) { m["SESSION_SECRET"] = "short" },
		"bad session days":       func(m map[string]string) { m["SESSION_TTL_DAYS"] = "0" },
		"session days too high":  func(m map[string]string) { m["SESSION_TTL_DAYS"] = "366" },
		"bad login mins":         func(m map[string]string) { m["LOGIN_TTL_MINUTES"] = "999" },
		"bad trusted proxy cidr": func(m map[string]string) { m["TRUSTED_PROXY_CIDRS"] = "not-a-cidr" },
		"wildcard v4 proxy cidr": func(m map[string]string) { m["TRUSTED_PROXY_CIDRS"] = "0.0.0.0/0" },
		"wildcard v6 proxy cidr": func(m map[string]string) { m["TRUSTED_PROXY_CIDRS"] = "::/0" },
		"partial upstash":        func(m map[string]string) { m["UPSTASH_REDIS_REST_URL"] = "https://x.upstash.io" },
		"insecure upstash": func(m map[string]string) {
			m["UPSTASH_REDIS_REST_URL"] = "http://x.upstash.io"
			m["UPSTASH_REDIS_REST_TOKEN"] = "tok"
		},
	}
	for name, mutate := range cases {
		m := minimalEnv()
		mutate(m)
		if _, err := Load(env(m)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestLoadAllowsLocalhostHTTP(t *testing.T) {
	m := minimalEnv()
	m["PUBLIC_BASE_URL"] = "http://127.0.0.1:8080"
	if _, err := Load(env(m)); err != nil {
		t.Fatalf("localhost http should be allowed: %v", err)
	}
}

func TestLoadTrustedProxyDefaultsAndCustomCIDRs(t *testing.T) {
	m := minimalEnv()
	m["TRUST_PROXY"] = "true"
	c, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	if !c.IsTrustedProxy(netip.MustParseAddr("127.0.0.1")) ||
		!c.IsTrustedProxy(netip.MustParseAddr("10.0.0.5")) ||
		!c.IsTrustedProxy(netip.MustParseAddr("fdaa::1")) ||
		!c.IsTrustedProxy(netip.MustParseAddr("::ffff:172.19.0.2")) {
		t.Fatal("default trusted proxy CIDRs should allow loopback and private/internal proxy addresses")
	}
	if c.IsTrustedProxy(netip.MustParseAddr("198.51.100.7")) {
		t.Fatal("default trusted proxy CIDRs must never trust public internet peers")
	}

	m2 := minimalEnv()
	m2["TRUST_PROXY"] = "true"
	m2["TRUSTED_PROXY_CIDRS"] = "198.51.100.10, 203.0.113.0/24"
	c2, err := Load(env(m2))
	if err != nil {
		t.Fatal(err)
	}
	if !c2.IsTrustedProxy(netip.MustParseAddr("198.51.100.10")) || !c2.IsTrustedProxy(netip.MustParseAddr("203.0.113.44")) {
		t.Fatal("custom TRUSTED_PROXY_CIDRS should trust configured IP and CIDR")
	}
	if c2.IsTrustedProxy(netip.MustParseAddr("10.0.0.5")) || c2.IsTrustedProxy(netip.MustParseAddr("198.51.100.11")) {
		t.Fatal("custom TRUSTED_PROXY_CIDRS must override defaults and reject unlisted peers")
	}
}
