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
		{"/", http.StatusOK, "/privacy"},
		{"/", http.StatusOK, "/terms"},
		{"/privacy", http.StatusOK, "AES-256-GCM"},
		{"/privacy", http.StatusOK, "ChaCha20-Poly1305"},
		{"/privacy", http.StatusOK, "data-lang-view=\"vi\""},
		{"/terms", http.StatusOK, "GPL-3.0"},
		{"/terms", http.StatusOK, "PREVIEW 30S"},
		{"/terms", http.StatusOK, "data-lang-view=\"vi\""},
		{"/", http.StatusOK, "v1.8.0"},
		{"/", http.StatusOK, "DPAPI"},
		{"/", http.StatusOK, "ChaCha20-Poly1305"},
		{"/", http.StatusOK, "PREVIEW 30S"},
		{"/", http.StatusOK, "/assets/app.css?v=1.8.0"},
		{"/", http.StatusOK, "/assets/app.js?v=1.8.0"},
		{"/", http.StatusOK, "AutoMix"},
		{"/", http.StatusOK, "Google Cast"},
		{"/", http.StatusOK, "Discord Rich Presence"},
		{"/", http.StatusOK, "14 modular performance toggles"},
		{"/privacy", http.StatusOK, "Discord Rich Presence"},
		{"/", http.StatusOK, "Sleep Timer"},
		{"/", http.StatusOK, "cargo build --release --locked"},
		{"/", http.StatusOK, "bnhminh1010"},
		{"/", http.StatusOK, "dusk2608-cyber"},
		{"/", http.StatusOK, "JVNECZKO"},
		{"/", http.StatusOK, "pull/5"},
		{"/", http.StatusOK, "pull/7"},
		{"/", http.StatusOK, "ra1n08"},
		{"/", http.StatusOK, "issues/4"},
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
		{"/", http.StatusOK, "11.72 MiB"},
		{"/", http.StatusOK, "9.70 MiB"},
		{"/", http.StatusOK, "12.79 MiB"},
		{"/", http.StatusOK, ".dmg"},
		{"/", http.StatusOK, "2f6e94a43b7b605043c5f593cdd901549dbca2af8f3c359f18bc472768fef088"},
		{"/assets/ram-tray.png", http.StatusOK, "PNG"},
		{"/favicon.ico", http.StatusOK, "PNG"},
		{"/robots.txt", http.StatusOK, "Allow: /privacy"},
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
		{"/privacy", "no-cache"},
		{"/terms", "no-cache"},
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
