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
		{"/", http.StatusOK, "v1.7.8"},
		{"/", http.StatusOK, "DPAPI"},
		{"/", http.StatusOK, "PREVIEW 30S"},
		{"/", http.StatusOK, "/assets/app.css?v=1.7.8"},
		{"/", http.StatusOK, "/assets/app.js?v=1.7.8"},
		{"/", http.StatusOK, "AutoMix"},
		{"/", http.StatusOK, "Sleep Timer"},
		{"/", http.StatusOK, "cargo build --release --locked"},
		{"/", http.StatusOK, "bnhminh1010"},
		{"/", http.StatusOK, "dusk2608-cyber"},
		{"/", http.StatusOK, "pull/2"},
		{"/", http.StatusOK, "lrclib.net"},
		{"/", http.StatusOK, "OLED Pitch Black"},
		{"/", http.StatusOK, "Roadmap v2.0"},
		{"/assets/app.css", http.StatusOK, "@layer reset"},
		{"/assets/app.js", http.StatusOK, "applyLang"},
		{"/assets/showcase-hero-1600.webp", http.StatusOK, "WEBP"},
		{"/assets/preview-discover.webp", http.StatusOK, "WEBP"},
		{"/assets/preview-import.webp", http.StatusOK, "WEBP"},
		{"/assets/preview-lyrics.webp", http.StatusOK, "WEBP"},
		{"/", http.StatusOK, "10.99 MiB"},
		{"/", http.StatusOK, "9.46 MiB"},
		{"/", http.StatusOK, "cbe22a7c36f0931fc71c7e6cc17fc81e3dba7f89e1634f232a03932e1b361843"},
		{"/", http.StatusOK, "SHA256SUMS.txt"},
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
		if tc.path == "/" && strings.Contains(rec.Body.String(), "avatars.githubusercontent.com") {
			t.Errorf("/: response must not reference external GitHub avatar URLs blocked by CSP")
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
