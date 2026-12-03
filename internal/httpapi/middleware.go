package httpapi

import (
	"encoding/json"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/motly-suana/motly-auth-api/internal/store"
)

type apiError struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, apiError{Error: code, Message: msg})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// chain applies panic recovery, security headers and access logging.
// The query string is never logged because it carries OAuth codes.
func (a *App) chain(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'")

		defer func() {
			if rv := recover(); rv != nil {
				a.Log.Error("panic in handler", "panic", rv, "stack", string(debug.Stack()))
				writeError(rec, http.StatusInternalServerError, "internal_error", "unexpected server error")
			}
			a.Log.Info("request", "method", r.Method, "path", r.URL.Path,
				"status", rec.status, "ms", time.Since(start).Milliseconds())
		}()
		next.ServeHTTP(rec, r)
	})
}

func (a *App) clientIP(r *http.Request) string {
	if a.Cfg.TrustProxy {
		if v := strings.TrimSpace(r.Header.Get("Fly-Client-IP")); v != "" {
			return v
		}
		if v := r.Header.Get("X-Forwarded-For"); v != "" {
			first, _, _ := strings.Cut(v, ",")
			if first = strings.TrimSpace(first); first != "" {
				return first
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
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
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "sessions": sessions, "pending_logins": logins})
}
