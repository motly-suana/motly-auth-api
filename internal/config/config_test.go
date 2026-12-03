package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func validEnv() map[string]string {
	return map[string]string{
		"SC_CLIENT_ID":     "id",
		"SC_CLIENT_SECRET": "secret",
		"PUBLIC_BASE_URL":  "https://motlysuana.org/",
		"SESSION_SECRET":   strings.Repeat("x", 32),
	}
}

func TestLoadValidDefaults(t *testing.T) {
	c, err := Load(env(validEnv()))
	if err != nil {
		t.Fatal(err)
	}
	if c.RedirectURI() != "https://motlysuana.org/auth/callback" {
		t.Fatalf("redirect uri = %q", c.RedirectURI())
	}
	if c.Addr != ":8080" || c.SessionTTL != 90*24*time.Hour || c.LoginTTL != 10*time.Minute || !c.TrustProxy {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if c.AuthBaseURL != "https://secure.soundcloud.com" || c.APIBaseURL != "https://api.soundcloud.com" {
		t.Fatalf("unexpected upstream defaults: %+v", c)
	}
}

func TestLoadRejectsBadConfig(t *testing.T) {
	cases := map[string]func(map[string]string){
		"missing id":       func(m map[string]string) { delete(m, "SC_CLIENT_ID") },
		"missing secret":   func(m map[string]string) { delete(m, "SC_CLIENT_SECRET") },
		"missing base":     func(m map[string]string) { delete(m, "PUBLIC_BASE_URL") },
		"http non-local":   func(m map[string]string) { m["PUBLIC_BASE_URL"] = "http://motlysuana.org" },
		"base with path":   func(m map[string]string) { m["PUBLIC_BASE_URL"] = "https://motlysuana.org/api" },
		"short secret":     func(m map[string]string) { m["SESSION_SECRET"] = "short" },
		"bad session days": func(m map[string]string) { m["SESSION_TTL_DAYS"] = "0" },
		"bad login mins":   func(m map[string]string) { m["LOGIN_TTL_MINUTES"] = "999" },
	}
	for name, mutate := range cases {
		m := validEnv()
		mutate(m)
		if _, err := Load(env(m)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestLoadAllowsLocalhostHTTP(t *testing.T) {
	m := validEnv()
	m["PUBLIC_BASE_URL"] = "http://127.0.0.1:8080"
	if _, err := Load(env(m)); err != nil {
		t.Fatalf("localhost http should be allowed: %v", err)
	}
}
