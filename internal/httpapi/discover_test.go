// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/motly-suana/motly-auth-api/internal/config"
	"github.com/motly-suana/motly-auth-api/internal/soundcloud"
	"github.com/motly-suana/motly-auth-api/internal/store"
)

func TestDiscoverV2ProxyValidatesInputAndPreservesSessionOnV2AuthReject(t *testing.T) {
	var gotPath, gotQuery, gotAuth string
	v2Status := http.StatusOK

	v2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(v2Status)
		if v2Status == http.StatusOK {
			_, _ = w.Write([]byte(`{"collection":[{"title":"More of what you like"}]}`))
		} else {
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
		}
	}))
	defer v2.Close()

	st := store.New(10*time.Minute, 24*time.Hour)
	sc, err := soundcloud.New(soundcloud.Config{
		ClientID:     "server-cid-123",
		ClientSecret: "secret",
		RedirectURI:  "https://example.test/auth/callback",
		AuthBase:     v2.URL,
		APIBase:      v2.URL,
		APIV2Base:    v2.URL,
	}, st)
	if err != nil {
		t.Fatal(err)
	}
	app := New(&config.Config{}, st, sc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	handler := app.Routes()

	sess, err := st.CreateSession("acc-tok", "ref-tok", time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Valid /discover/selections ignores client-supplied client_id and clamps limit/locale.
	req := httptest.NewRequest(http.MethodGet, "/discover/selections?limit=99&app_locale=vi&client_id=evil", nil)
	req.Header.Set("x-session-id", sess.ID)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotPath != "/mixed-selections" || gotAuth != "OAuth acc-tok" {
		t.Fatalf("unexpected upstream call: path=%q auth=%q", gotPath, gotAuth)
	}
	if !strings.Contains(gotQuery, "client_id=server-cid-123") || strings.Contains(gotQuery, "evil") {
		t.Fatalf("expected server-side client_id only, got query=%q", gotQuery)
	}
	if !strings.Contains(gotQuery, "limit=16") || !strings.Contains(gotQuery, "app_locale=vi") {
		t.Fatalf("expected clamped limit=16 & app_locale=vi, got query=%q", gotQuery)
	}

	// 2. Valid system-playlist URN succeeds.
	validURN := "soundcloud:system-playlists:personalized-tracks::motlysuana-536756905:2303142611"
	req = httptest.NewRequest(http.MethodGet, "/discover/system-playlists/"+validURN, nil)
	req.Header.Set("x-session-id", sess.ID)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.HasPrefix(gotPath, "/system-playlists/") {
		t.Fatalf("valid URN failed: code=%d path=%q", rec.Code, gotPath)
	}

	// 3. Traversal / non-allowlisted URNs are rejected with 400 before touching upstream.
	for _, bad := range []string{
		"soundcloud:tracks:123",
		"soundcloud:system-playlists:..%2Fme",
		"soundcloud:system-playlists:bad%3Ffoo=bar",
		"soundcloud:system-playlists:bad.dot",
	} {
		req = httptest.NewRequest(http.MethodGet, "/discover/system-playlists/"+bad, nil)
		req.Header.Set("x-session-id", sess.ID)
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for bad URN %q, got %d", bad, rec.Code)
		}
	}

	// 4. An upstream 401 from api-v2 returns 401 cleanly WITHOUT revoking the valid OAuth session.
	v2Status = http.StatusUnauthorized
	req = httptest.NewRequest(http.MethodGet, "/discover/selections", nil)
	req.Header.Set("x-session-id", sess.ID)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected forwarded 401, got %d", rec.Code)
	}
	if _, ok := st.GetSession(sess.ID); !ok {
		t.Fatal("api-v2 401 must NEVER revoke or delete the user's OAuth session")
	}
}
