// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGitHubFeedRefreshAndFallback(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repo":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"stargazers_count":142,"forks_count":27}`))
		case "/svg":
			w.Header().Set("Content-Type", "image/svg+xml")
			_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="800" height="533"><text>live</text></svg>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	feed := newGitHubFeed()
	feed.repoAPIURL = upstream.URL + "/repo"
	feed.starSVGURL = upstream.URL + "/svg"
	feed.client = upstream.Client()

	// Synchronous refresh validates parsing & caching without sleeping.
	feed.refreshStats(context.Background())
	feed.refreshStarSVG(context.Background())

	rec := httptest.NewRecorder()
	feed.handleStats(rec, httptest.NewRequest(http.MethodGet, "/api/github-stats", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("stats status=%d, want 200", rec.Code)
	}
	var got githubStatsPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal stats: %v", err)
	}
	if got.Stars != 142 || got.Forks != 27 || got.Release != "v1.9.0-rc.2" {
		t.Fatalf("unexpected stats: %+v", got)
	}

	recSVG := httptest.NewRecorder()
	feed.handleStarHistorySVG(recSVG, httptest.NewRequest(http.MethodGet, "/assets/star-history.svg", nil))
	if recSVG.Code != http.StatusOK {
		t.Fatalf("svg status=%d, want 200", recSVG.Code)
	}
	if !strings.Contains(recSVG.Header().Get("Content-Type"), "image/svg+xml") {
		t.Fatalf("unexpected svg content-type: %q", recSVG.Header().Get("Content-Type"))
	}
	if !strings.Contains(recSVG.Body.String(), "<text>live</text>") {
		t.Fatalf("expected refreshed svg, got %q", recSVG.Body.String())
	}

	// Ensure non-SVG upstream payload does not corrupt the cached SVG.
	feed.starSVGURL = upstream.URL + "/repo"
	feed.starSVGUpdated = time.Time{}
	feed.refreshStarSVG(context.Background())
	recSVG2 := httptest.NewRecorder()
	feed.handleStarHistorySVG(recSVG2, httptest.NewRequest(http.MethodGet, "/assets/star-history.svg", nil))
	if !strings.Contains(recSVG2.Body.String(), "<text>live</text>") {
		t.Fatalf("invalid upstream response overwrote valid SVG")
	}
}
