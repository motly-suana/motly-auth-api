// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package httpapi

import (
	"encoding/json"
	"net"
	"net/http"
	"net/netip"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/motly-suana/motly-auth-api/internal/store"
)

type apiError struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("{\"error\":\"encode_failed\"}\n"))
		return
	}
	data = append(data, '\n')
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, apiError{Error: code, Message: msg})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (r *statusRecorder) WriteHeader(code int) {
	if !r.wrote {
		r.status = code
		r.wrote = true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(p []byte) (int, error) {
	if !r.wrote {
		r.status = http.StatusOK
		r.wrote = true
	}
	return r.ResponseWriter.Write(p)
}

func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func isPublicWebPath(path string) bool {
	return path == "/" || path == "/code-signing" || path == "/privacy" || path == "/terms" || path == "/install.sh" || path == "/install.ps1" || path == "/api/github-stats" || path == "/favicon.ico" || path == "/robots.txt" || strings.HasPrefix(path, "/assets/")
}

// chain applies panic recovery, security headers and access logging.
// The query string is never logged because it carries OAuth codes.
func (a *App) chain(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		if isPublicWebPath(r.URL.Path) {
			h.Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; script-src 'self'; img-src 'self' https://www.opensourcealternatives.to; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		} else {
			h.Set("Cache-Control", "no-store")
			h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'")
		}

		defer func() {
			if rv := recover(); rv != nil {
				a.Log.Error("panic in handler", "panic", rv, "stack", string(debug.Stack()))
				if !rec.wrote {
					writeError(rec, http.StatusInternalServerError, "internal_error", "unexpected server error")
				}
			}
			a.Log.Info("request", "method", r.Method, "path", r.URL.Path,
				"status", rec.status, "ms", time.Since(start).Milliseconds())
		}()
		next.ServeHTTP(rec, r)
	})
}

func parseNormalizedIP(raw string) (netip.Addr, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return netip.Addr{}, false
	}
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.Unmap(), true
}

func (a *App) clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer, ok := parseNormalizedIP(host)
	if !ok {
		return host
	}

	// Only honor forwarded IP headers when the direct TCP peer is an explicitly
	// trusted reverse proxy CIDR. Direct internet peers can never spoof rate limits.
	if a.Cfg != nil && a.Cfg.IsTrustedProxy(peer) {
		if hdr := a.Cfg.TrustedProxyHeader; hdr != "" {
			if ip, valid := parseNormalizedIP(r.Header.Get(hdr)); valid {
				return ip.String()
			}
			// When a specific proxy header is pinned, never fall through to X-Forwarded-For.
			return peer.String()
		}
		// Check CF-Connecting-IP before Fly-Client-IP so Cloudflare-fronted
		// deployments (e.g. Railway behind Cloudflare) cannot be spoofed via
		// an attacker-supplied Fly-Client-IP header.
		for _, hdr := range []string{"CF-Connecting-IP", "Fly-Client-IP", "X-Real-IP"} {
			if ip, valid := parseNormalizedIP(r.Header.Get(hdr)); valid {
				return ip.String()
			}
		}
		if v := r.Header.Get("X-Forwarded-For"); v != "" {
			parts := strings.Split(v, ",")
			var fallback netip.Addr
			for i := len(parts) - 1; i >= 0; i-- {
				ip, valid := parseNormalizedIP(parts[i])
				if !valid {
					continue
				}
				fallback = ip
				if !a.Cfg.IsTrustedProxy(ip) {
					return ip.String()
				}
			}
			if fallback.IsValid() {
				return fallback.String()
			}
		}
	}
	return peer.String()
}

// session authenticates the x-session-id header, applies the per-session rate limit and
// hands the live session to h.
func (a *App) session(h func(http.ResponseWriter, *http.Request, *store.Session)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sid := r.Header.Get("X-Session-Id")
		if sid == "" || len(sid) > 128 {
			writeError(w, http.StatusUnauthorized, "missing_session", "x-session-id header is required")
			return
		}
		s, ok := a.Store.GetSession(sid)
		if !ok {
			writeError(w, http.StatusUnauthorized, "invalid_session", "session is unknown or expired; sign in again")
			return
		}
		if !a.SessionLimiter.Allow(sid) {
			w.Header().Set("Retry-After", "2")
			writeError(w, http.StatusTooManyRequests, "rate_limited", "slow down")
			return
		}
		a.Store.Touch(s)
		h(w, r, s)
	}
}

func (a *App) health(w http.ResponseWriter, _ *http.Request) {
	sessions, logins := a.Store.Stats()
	out := map[string]any{
		"status":         "ok",
		"sessions":       sessions,
		"pending_logins": logins,
	}
	if a.StorageMode != "" {
		out["storage"] = a.StorageMode
		out["storage_writable"] = a.StorageWritable
	}
	writeJSON(w, http.StatusOK, out)
}
