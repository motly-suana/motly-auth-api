package web

import (
	"encoding/json"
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
		{"/privacy", http.StatusOK, "playback_progress.json"},
		{"/privacy", http.StatusOK, "listening_stats.json"},
		{"/privacy", http.StatusOK, "data-lang-view=\"vi\""},
		{"/terms", http.StatusOK, "GPL-3.0"},
		{"/terms", http.StatusOK, "PREVIEW 30S"},
		{"/terms", http.StatusOK, "data-lang-view=\"vi\""},
		{"/", http.StatusOK, "v1.8.3"},
		{"/", http.StatusOK, "DPAPI"},
		{"/", http.StatusOK, "ChaCha20-Poly1305"},
		{"/", http.StatusOK, "PREVIEW 30S"},
		{"/", http.StatusOK, "/assets/app.css?v=1.8.3-i18n"},
		{"/", http.StatusOK, "/assets/app.js?v=1.8.3-i18n"},
		{"/", http.StatusOK, "id=\"lang-menu\""},
		{"/", http.StatusOK, "data-lang-select=\"de\""},
		{"/", http.StatusOK, "data-lang-select=\"ru\""},
		{"/", http.StatusOK, "data-lang-select=\"es\""},
		{"/", http.StatusOK, "data-lang-select=\"zh-CN\""},
		{"/assets/i18n/de.json", http.StatusOK, "SoundCloud, ganz ohne Browser."},
		{"/assets/i18n/ru.json", http.StatusOK, "SoundCloud — без браузера."},
		{"/assets/i18n/es.json", http.StatusOK, "SoundCloud, sin el navegador."},
		{"/assets/i18n/zh-CN.json", http.StatusOK, "SoundCloud，无需浏览器。"},
		{"/", http.StatusOK, "AutoMix"},
		{"/", http.StatusOK, "Google Cast"},
		{"/", http.StatusOK, "Discord Rich Presence"},
		{"/", http.StatusOK, "17 Modular Performance Toggles"},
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
		{"/", http.StatusOK, "taha3313"},
		{"/", http.StatusOK, "pull/10"},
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
		{"/", http.StatusOK, "11.11 MiB"},
		{"/", http.StatusOK, "5.37 MiB"},
		{"/", http.StatusOK, "9.23 MiB"},
		{"/", http.StatusOK, "5.22 MiB"},
		{"/", http.StatusOK, "5.30 MiB"},
		{"/", http.StatusOK, "11.74 MiB"},
		{"/", http.StatusOK, ".dmg"},
		{"/", http.StatusOK, "db6f907cc8713aa62db8f121b8f8f061b0aa620ccdc1e5e6d7d6389128ece952"},
		{"/", http.StatusOK, "34d329138d04def6a5b3535addf33285c5c0f21b5fbfb3fb2c3a3fb5fcc01a02"},
		{"/", http.StatusOK, "b8dfe9e2e9dafd5e1978eddb568b60df684722abd52366402a646e13713b95be"},
		{"/", http.StatusOK, "67961f1cd4b76a9c0c94b8cb503c1ce86dd9bcbc76a61cbd52a86d118b54e8bc"},
		{"/", http.StatusOK, "cli-tab-win"},
		{"/", http.StatusOK, "cli-tab-mac"},
		{"/", http.StatusOK, "cli-tab-linux"},
		{"/", http.StatusOK, "command=\"--copy\""},
		{"/", http.StatusOK, "/assets/os-windows.svg"},
		{"/", http.StatusOK, "/assets/os-macos.svg"},
		{"/", http.StatusOK, "/assets/os-linux.svg"},
		{"/", http.StatusOK, "irm https://motlysuana.org/install.ps1 | iex"},
		{"/", http.StatusOK, "curl -fsSL https://motlysuana.org/install.sh | sh"},
		{"/assets/os-windows.svg", http.StatusOK, "<svg"},
		{"/assets/os-macos.svg", http.StatusOK, "<svg"},
		{"/assets/os-linux.svg", http.StatusOK, "<svg"},
		{"/assets/fonts/bricolage-latin.woff2", http.StatusOK, "wOF2"},
		{"/assets/fonts/bricolage-vietnamese.woff2", http.StatusOK, "wOF2"},
		{"/assets/fonts/instrument-latin.woff2", http.StatusOK, "wOF2"},
		{"/assets/fonts/jakarta-vietnamese.woff2", http.StatusOK, "wOF2"},
		{"/assets/fonts/doto-latin.woff2", http.StatusOK, "wOF2"},
		{"/assets/cheri-preview.mp3", http.StatusOK, ""},
		{"/assets/cheri-cover.jpg", http.StatusOK, ""},
		{"/", http.StatusOK, "Cheri Cheri Lady"},
		{"/", http.StatusOK, "id=\"eq-canvas\""},
		{"/", http.StatusOK, "id=\"vu-bench\""},
		{"/", http.StatusOK, "id=\"soundboard\""},
		{"/assets/star-history.svg", http.StatusOK, "<svg"},
		{"/api/github-stats", http.StatusOK, "\"stars\""},
		{"/assets/avatars/motly-suana.png", http.StatusOK, "PNG"},
		{"/assets/avatars/bnhminh1010.jpg", http.StatusOK, ""},
		{"/assets/avatars/dusk2608-cyber.png", http.StatusOK, "PNG"},
		{"/assets/avatars/jvneczko.png", http.StatusOK, "PNG"},
		{"/assets/avatars/ra1n08.jpg", http.StatusOK, ""},
		{"/assets/avatars/taha3313.png", http.StatusOK, "PNG"},
		{"/", http.StatusOK, "/assets/star-history.svg"},
		{"/", http.StatusOK, "/assets/avatars/motly-suana.png"},
		{"/", http.StatusOK, "/assets/avatars/bnhminh1010.jpg"},
		{"/", http.StatusOK, "/assets/avatars/dusk2608-cyber.png"},
		{"/", http.StatusOK, "/assets/avatars/jvneczko.png"},
		{"/", http.StatusOK, "/assets/avatars/ra1n08.jpg"},
		{"/", http.StatusOK, "/assets/avatars/taha3313.png"},
		{"/install.sh", http.StatusOK, "SHA256SUMS.txt"},
		{"/install.ps1", http.StatusOK, "Get-FileHash"},
		{"/assets/ram-tray.png", http.StatusOK, "PNG"},
		{"/assets/ram-comparison.png", http.StatusOK, "PNG"},
		{"/", http.StatusOK, "/assets/ram-comparison.png"},
		{"/", http.StatusOK, "246+ MB"},
		{"/", http.StatusOK, "286 MB"},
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
		if (tc.path == "/" || tc.path == "/privacy" || tc.path == "/terms") &&
			(strings.Contains(rec.Body.String(), "scdinternal") || strings.Contains(rec.Body.String(), "scnative.space")) {
			t.Errorf("%s: response must not reference removed third-party fallback OAuth hosts", tc.path)
		}
	}

	for _, hdrCase := range []struct {
		path string
		want string
	}{
		{"/", "no-cache"},
		{"/privacy", "no-cache"},
		{"/terms", "no-cache"},
		{"/install.sh", "no-cache"},
		{"/install.ps1", "no-cache"},
		{"/assets/app.js", "no-cache"},
		{"/assets/app.css", "no-cache"},
		{"/assets/i18n/de.json", "no-cache"},
		{"/assets/i18n/ru.json", "no-cache"},
		{"/assets/i18n/es.json", "no-cache"},
		{"/assets/i18n/zh-CN.json", "no-cache"},
		{"/assets/showcase-hero-1600.webp", "public, max-age=86400"},
		{"/assets/ram-comparison.png", "public, max-age=86400"},
	} {
		req := httptest.NewRequest(http.MethodGet, hdrCase.path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if got := rec.Header().Get("Cache-Control"); got != hdrCase.want {
			t.Errorf("%s: Cache-Control=%q, want %q", hdrCase.path, got, hdrCase.want)
		}
	}

	// Verify all lazy i18n JSON packs decode cleanly and share identical key sets.
	var refKeys map[string]string
	for _, langPath := range []string{
		"/assets/i18n/de.json",
		"/assets/i18n/ru.json",
		"/assets/i18n/es.json",
		"/assets/i18n/zh-CN.json",
	} {
		req := httptest.NewRequest(http.MethodGet, langPath, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status=%d, want 200", langPath, rec.Code)
		}
		var pack map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &pack); err != nil {
			t.Fatalf("%s: invalid JSON: %v", langPath, err)
		}
		if len(pack) < 180 {
			t.Errorf("%s: expected >=180 keys, got %d", langPath, len(pack))
		}
		if refKeys == nil {
			refKeys = pack
		} else if len(pack) != len(refKeys) {
			t.Errorf("%s: key count=%d, want %d", langPath, len(pack), len(refKeys))
		}
		for k, v := range pack {
			if strings.TrimSpace(v) == "" {
				t.Errorf("%s: empty value for key %q", langPath, k)
			}
		}
	}
}
