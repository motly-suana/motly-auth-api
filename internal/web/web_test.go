package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLandingAndStaticAssets(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux)

	for _, tc := range []struct {
		path string
		code int
		want string
	}{
		{"/", http.StatusOK, "SoundCloud, without the browser."},
		{"/", http.StatusOK, "https://www.opensourcealternatives.to/badge-osa.svg"},
		{"/", http.StatusOK, "SECURITY.md"},
		{"/", http.StatusOK, "v1.7.1"},
		{"/", http.StatusOK, "DPAPI"},
		{"/", http.StatusOK, "PREVIEW 30S"},
		{"/", http.StatusOK, "/assets/app.css?v=1.7.1"},
		{"/", http.StatusOK, "/assets/app.js?v=1.7.1"},
		{"/", http.StatusOK, "cargo build --release --locked"},
		{"/", http.StatusOK, "virustotal.com/gui/file/9489b3900db418d0ab7fed99daea2def17c4676ba38845fea083bdc41bb9b7dc"},
		{"/", http.StatusOK, "Roadmap v2.0"},
		{"/assets/app.css", http.StatusOK, "@layer reset"},
		{"/assets/app.js", http.StatusOK, "applyLang"},
		{"/assets/showcase-hero-1600.webp", http.StatusOK, "WEBP"},
		{"/assets/ram-tray.png", http.StatusOK, "PNG"},
		{"/favicon.ico", http.StatusOK, "PNG"},
		{"/robots.txt", http.StatusOK, "Disallow: /auth/"},
		{"/does-not-exist", http.StatusNotFound, ""},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != tc.code {
			t.Errorf("%s: status=%d, want %d", tc.path, rec.Code, tc.code)
			continue
		}
		if tc.want != "" && !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%s: response did not contain %q", tc.path, tc.want)
		}
	}

	for _, hdrCase := range []struct {
		path string
		want string
	}{
		{"/", "no-cache"},
		{"/assets/app.js", "no-cache"},
		{"/assets/app.css", "no-cache"},
		{"/assets/showcase-hero-1600.webp", "public, max-age=86400"},
	} {
		req := httptest.NewRequest(http.MethodGet, hdrCase.path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if got := rec.Header().Get("Cache-Control"); got != hdrCase.want {
			t.Errorf("%s: Cache-Control=%q, want %q", hdrCase.path, got, hdrCase.want)
		}
	}
}
