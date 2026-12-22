// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package web

import (
	"compress/gzip"
	"encoding/json"
	"io"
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
		{"/", http.StatusOK, "/code-signing"},
		{"/", http.StatusOK, "Free code signing provided by SignPath.io, certificate by SignPath Foundation"},
		{"/code-signing", http.StatusOK, "Code signing policy"},
		{"/code-signing", http.StatusOK, "SignPath Foundation"},
		{"/code-signing", http.StatusOK, "Committers / Authors"},
		{"/code-signing", http.StatusOK, "Approvers"},
		{"/code-signing", http.StatusOK, "gh attestation verify"},
		{"/code-signing", http.StatusOK, "VirusTotal"},
		{"/code-signing", http.StatusOK, "GitHub CodeQL"},
		{"/code-signing", http.StatusOK, "data-lang-view=\"vi\""},
		{"/privacy", http.StatusOK, "AES-256-GCM"},
		{"/privacy", http.StatusOK, "ChaCha20-Poly1305"},
		{"/privacy", http.StatusOK, "playback_progress.json"},
		{"/privacy", http.StatusOK, "bookmarks.json"},
		{"/privacy", http.StatusOK, "/me/play-history"},
		{"/privacy", http.StatusOK, "listening_stats.json"},
		{"/privacy", http.StatusOK, "data-lang-view=\"vi\""},
		{"/terms", http.StatusOK, "GPL-3.0"},
		{"/terms", http.StatusOK, "AGPL-3.0"},
		{"/terms", http.StatusOK, "PREVIEW 30S"},
		{"/terms", http.StatusOK, "data-lang-view=\"vi\""},
		{"/", http.StatusOK, "v1.9.0-rc.3"},
		{"/", http.StatusOK, "DPAPI"},
		{"/", http.StatusOK, "ChaCha20-Poly1305"},
		{"/", http.StatusOK, "PREVIEW 30S"},
		{"/", http.StatusOK, "/assets/app.css?v=1.9.0-rc.3-i18n"},
		{"/", http.StatusOK, "/assets/app.js?v=1.9.0-rc.3-i18n"},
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
		{"/", http.StatusOK, "18 Modular Performance Toggles"},
		{"/", http.StatusOK, "Living Light"},
		{"/", http.StatusOK, "9 Themes"},
		{"/", http.StatusOK, "LRCLIB v2"},
		{"/", http.StatusOK, "LyricsPlus"},
		{"/privacy", http.StatusOK, "lrclib.net"},
		{"/privacy", http.StatusOK, "music.163.com"},
		{"/privacy", http.StatusOK, "lyrist.vercel.app"},
		{"/privacy", http.StatusOK, "api.lyrics.ovh"},
		{"/privacy", http.StatusOK, "lyricsplus.binimum.org"},
		{"/privacy", http.StatusOK, "lyrics_cache/"},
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
		{"/", http.StatusOK, "12.27 MiB"},
		{"/", http.StatusOK, "5.76 MiB"},
		{"/", http.StatusOK, "9.21 MiB"},
		{"/", http.StatusOK, "5.21 MiB"},
		{"/", http.StatusOK, "5.30 MiB"},
		{"/", http.StatusOK, "12.45 MiB"},
		{"/", http.StatusOK, ".dmg"},
		{"/", http.StatusOK, "7f58e2442b980c25734a5c54facaaf54f2a5a170367a796e4512b03449bff046"},
		{"/", http.StatusOK, "0b7bfc7f95f9a6c276bb30fcf5d5f67990308ea4e989608e435dda8703d8b46b"},
		{"/", http.StatusOK, "f19631e5d2bf140b303a6a727132478367ccf15f017cf08ded9c75af43274425"},
		{"/", http.StatusOK, "03b440d09d9a0ab2d56f9b4825f3668ee8f3a1f2328f71cf8693f07154172505"},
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
		{"/robots.txt", http.StatusOK, "Allow: /code-signing"},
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
		if (tc.path == "/" || tc.path == "/privacy" || tc.path == "/terms" || tc.path == "/code-signing" || tc.path == "/assets/app.js") &&
			(strings.Contains(rec.Body.String(), "scdinternal") || strings.Contains(rec.Body.String(), "scnative.space")) {
			t.Errorf("%s: response must not reference removed third-party fallback OAuth hosts", tc.path)
		}
		if tc.path == "/" || tc.path == "/privacy" || tc.path == "/terms" || tc.path == "/code-signing" ||
			tc.path == "/assets/app.js" || strings.HasPrefix(tc.path, "/assets/i18n/") {
			body := rec.Body.String()
			for _, forbidden := range []string{
				"K32EmptyWorkingSet",
				"malloc_trim",
				"malloc_zone_pressure_relief",
				"cookies.sqlite",
				"Firefox/Zen",
			} {
				if strings.Contains(body, forbidden) {
					t.Errorf("%s: response must not reference removed/private detail %q", tc.path, forbidden)
				}
			}
		}
	}

	for _, hdrCase := range []struct {
		path string
		want string
	}{
		{"/", "no-cache"},
		{"/privacy", "no-cache"},
		{"/terms", "no-cache"},
		{"/code-signing", "no-cache"},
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

func TestPrecompressedStaticAssets(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux)

	for _, tc := range []struct {
		path string
		want string
	}{
		{"/", "SoundCloud, without the browser."},
		{"/assets/app.css", "@layer reset"},
		{"/assets/app.js", "applyLang"},
		{"/assets/i18n/de.json", "SoundCloud, ganz ohne Browser."},
		{"/install.sh", "SHA256SUMS.txt"},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req.Header.Set("Accept-Encoding", "gzip, deflate")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status=%d, want 200", tc.path, rec.Code)
		}
		if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
			t.Fatalf("%s: Content-Encoding=%q, want gzip", tc.path, got)
		}
		etag := rec.Header().Get("ETag")
		if etag == "" {
			t.Fatalf("%s: expected non-empty ETag", tc.path)
		}
		if !strings.Contains(rec.Header().Get("Vary"), "Accept-Encoding") {
			t.Fatalf("%s: expected Vary: Accept-Encoding", tc.path)
		}

		gr, err := gzip.NewReader(rec.Body)
		if err != nil {
			t.Fatalf("%s: gzip.NewReader: %v", tc.path, err)
		}
		body, err := io.ReadAll(gr)
		_ = gr.Close()
		if err != nil || !strings.Contains(string(body), tc.want) {
			t.Fatalf("%s: decompressed body missing %q (err=%v)", tc.path, tc.want, err)
		}

		// Conditional GET with matching ETag returns 304 Not Modified.
		req304 := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req304.Header.Set("Accept-Encoding", "gzip")
		req304.Header.Set("If-None-Match", etag)
		rec304 := httptest.NewRecorder()
		mux.ServeHTTP(rec304, req304)
		if rec304.Code != http.StatusNotModified {
			t.Fatalf("%s: If-None-Match status=%d, want 304", tc.path, rec304.Code)
		}
	}

	// Range requests bypass precompressed gzip and fall back to uncompressed ServeFileFS.
	reqRange := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	reqRange.Header.Set("Accept-Encoding", "gzip")
	reqRange.Header.Set("Range", "bytes=0-15")
	recRange := httptest.NewRecorder()
	mux.ServeHTTP(recRange, reqRange)
	if recRange.Code != http.StatusPartialContent || recRange.Header().Get("Content-Encoding") != "" {
		t.Fatalf("range request should bypass precompressed gzip: code=%d enc=%q", recRange.Code, recRange.Header().Get("Content-Encoding"))
	}
}
