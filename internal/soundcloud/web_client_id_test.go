// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package soundcloud

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestWebClientIDCacheScrapesHydrationJSAndUsesNegativeCache(t *testing.T) {
	var hits atomic.Int32
	mode := "js"
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch {
		case r.URL.Path == "/" && mode == "hydration":
			_, _ = w.Write([]byte(`<script>window.__sc_hydration=[{"hydratable":"apiClient","data":{"id":"WebHydrationClientID1234567890"}}];</script>`))
		case r.URL.Path == "/" && mode == "js":
			_, _ = w.Write([]byte(`<script src="` + srv.URL + `/assets/app-123.js"></script>`))
		case r.URL.Path == "/assets/app-123.js":
			_, _ = w.Write([]byte(`var cfg={client_id:"WebBundleClientID9876543210AB"};`))
		default:
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer srv.Close()

	// 1. JS bundle scrape + 12h cache hit
	cache := newWebClientIDCache("", srv.URL, srv.Client())
	cid, err := cache.Get(context.Background(), false)
	if err != nil || cid != "WebBundleClientID9876543210AB" {
		t.Fatalf("js scrape = %q err=%v", cid, err)
	}
	before := hits.Load()
	cid2, err := cache.Get(context.Background(), false)
	if err != nil || cid2 != cid || hits.Load() != before {
		t.Fatalf("expected cached hit without extra HTTP calls: cid=%q hits=%d/%d", cid2, hits.Load(), before)
	}

	// 2. Forced refresh picks up hydration ID
	mode = "hydration"
	cid3, err := cache.Get(context.Background(), true)
	if err != nil || cid3 != "WebHydrationClientID1234567890" {
		t.Fatalf("hydration scrape = %q err=%v", cid3, err)
	}

	// 3. Negative cache prevents hammering when SoundCloud returns 403
	mode = "fail"
	failCache := newWebClientIDCache("", srv.URL, srv.Client())
	now := time.Unix(1_700_000_000, 0)
	failCache.now = func() time.Time { return now }
	if _, err := failCache.Get(context.Background(), false); err == nil {
		t.Fatal("expected error on 403 scrape")
	}
	hitsAfterFail := hits.Load()
	if _, err := failCache.Get(context.Background(), false); err == nil {
		t.Fatal("expected negative-cache backoff error")
	}
	if hits.Load() != hitsAfterFail {
		t.Fatalf("negative cache should skip upstream scrape during backoff")
	}

	// 4. Explicit override bypasses scraping completely
	overrideCache := newWebClientIDCache("OverrideWebClientID1234567890", srv.URL, srv.Client())
	if got, err := overrideCache.Get(context.Background(), true); err != nil || got != "OverrideWebClientID1234567890" {
		t.Fatalf("override = %q err=%v", got, err)
	}
}

func TestWebClientIDCacheLeaderCancelDoesNotPoisonNegativeCache(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			close(started)
			<-release
		}
		_, _ = w.Write([]byte(`<script>window.__sc_hydration=[{"hydratable":"apiClient","data":{"id":"SingleFlightCID1234567890ABCD"}}];</script>`))
	}))
	defer srv.Close()

	cache := newWebClientIDCache("", srv.URL, srv.Client())

	leaderCtx, cancelLeader := context.WithCancel(context.Background())
	leaderDone := make(chan error, 1)
	go func() {
		_, err := cache.Get(leaderCtx, false)
		leaderDone <- err
	}()

	<-started
	cancelLeader()
	if err := <-leaderDone; err == nil {
		t.Fatal("expected cancelled leader to return context error")
	}

	// Second caller joins the detached single-flight scrape and gets the fresh client_id once released.
	waiterRes := make(chan string, 1)
	waiterErr := make(chan error, 1)
	go func() {
		cid, err := cache.Get(context.Background(), false)
		waiterRes <- cid
		waiterErr <- err
	}()

	close(release)
	if err := <-waiterErr; err != nil {
		t.Fatalf("waiter should succeed instead of hitting negative cache: %v", err)
	}
	if cid := <-waiterRes; cid != "SingleFlightCID1234567890ABCD" {
		t.Fatalf("unexpected waiter cid=%q", cid)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected exactly 1 upstream scrape, got %d", hits.Load())
	}
}

type panicRoundTripper struct{}

func (panicRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	panic("boom")
}

func TestWebClientIDCachePanicReleasesInflight(t *testing.T) {
	cache := newWebClientIDCache("", "https://example.test", &http.Client{Transport: panicRoundTripper{}})
	if _, err := cache.Get(context.Background(), false); err == nil {
		t.Fatal("expected error after panicked scrape")
	}
	// Subsequent call must not deadlock (returns negative-cache error immediately).
	if _, err := cache.Get(context.Background(), false); err == nil {
		t.Fatal("expected immediate negative-cache error without deadlock")
	}
}
