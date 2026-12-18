// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package web

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	defaultRepoAPIURL = "https://api.github.com/repos/motly-suana/MotlySCL"
	defaultStarSVGURL = "https://api.star-history.com/svg?repos=motly-suana%2Fmotlyscl&type=Date&theme=dark"
	statsCacheTTL     = 15 * time.Minute
	starSVGCacheTTL   = 60 * time.Minute
	maxStarSVGBytes   = 512 << 10
	maxRepoJSONBytes  = 128 << 10
)

// githubStatsPayload is returned by GET /api/github-stats for the landing page.
type githubStatsPayload struct {
	Stars   int    `json:"stars"`
	Forks   int    `json:"forks"`
	Release string `json:"release"`
	Cached  bool   `json:"cached"`
}

// githubFeed serves cached GitHub repo metrics and the Star History SVG using a
// stale-while-revalidate pattern backed by embedded fallbacks so requests never
// block on upstream rate limits or break CSP.
type githubFeed struct {
	repoAPIURL  string
	starSVGURL  string
	client      *http.Client
	statsTTL    time.Duration
	starTTL     time.Duration
	fallbackSVG []byte

	mu             sync.RWMutex
	stats          githubStatsPayload
	statsUpdated   time.Time
	statsFetching  bool
	starSVG        []byte
	starSVGUpdated time.Time
	starFetching   bool
}

func newGitHubFeed() *githubFeed {
	fb, _ := files.ReadFile("assets/star-history-fallback.svg")
	return &githubFeed{
		repoAPIURL:  defaultRepoAPIURL,
		starSVGURL:  defaultStarSVGURL,
		client:      &http.Client{Timeout: 4 * time.Second},
		statsTTL:    statsCacheTTL,
		starTTL:     starSVGCacheTTL,
		fallbackSVG: fb,
		stats: githubStatsPayload{
			Stars:   89,
			Forks:   13,
			Release: "v1.9.0-rc.3",
			Cached:  true,
		},
		starSVG: fb,
	}
}

func (f *githubFeed) handleStats(w http.ResponseWriter, _ *http.Request) {
	f.mu.RLock()
	out := f.stats
	stale := time.Since(f.statsUpdated) >= f.statsTTL
	fetching := f.statsFetching
	f.mu.RUnlock()

	if stale && !fetching {
		f.triggerStatsRefresh()
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.Header().Set("CDN-Cache-Control", "public, max-age=300")
	_ = json.NewEncoder(w).Encode(out)
}

func (f *githubFeed) triggerStatsRefresh() {
	f.mu.Lock()
	if f.statsFetching || time.Since(f.statsUpdated) < f.statsTTL {
		f.mu.Unlock()
		return
	}
	f.statsFetching = true
	f.mu.Unlock()

	go func() {
		defer func() {
			f.mu.Lock()
			f.statsFetching = false
			f.mu.Unlock()
		}()
		f.refreshStats(context.Background())
	}()
}

func (f *githubFeed) refreshStats(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	// Always advance statsUpdated on return (success or failure) so network/decode
	// errors back off for statsTTL instead of spawning a goroutine per request.
	defer func() {
		f.mu.Lock()
		f.statsUpdated = time.Now()
		f.mu.Unlock()
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.repoAPIURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "MotlySCL-Web/1.9.0-rc.3")

	resp, err := f.client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		return
	}

	var raw struct {
		StargazersCount int `json:"stargazers_count"`
		ForksCount      int `json:"forks_count"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxRepoJSONBytes)).Decode(&raw); err != nil {
		return
	}
	if raw.StargazersCount <= 0 {
		return
	}

	f.mu.Lock()
	f.stats.Stars = raw.StargazersCount
	f.stats.Forks = raw.ForksCount
	f.stats.Cached = false
	f.mu.Unlock()
}

func (f *githubFeed) handleStarHistorySVG(w http.ResponseWriter, _ *http.Request) {
	f.mu.RLock()
	svg := f.starSVG
	stale := time.Since(f.starSVGUpdated) >= f.starTTL
	fetching := f.starFetching
	f.mu.RUnlock()

	if stale && !fetching {
		f.triggerStarSVGRefresh()
	}

	if len(svg) == 0 {
		svg = f.fallbackSVG
	}

	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=1800")
	w.Header().Set("CDN-Cache-Control", "public, max-age=1800")
	_, _ = w.Write(svg)
}

func (f *githubFeed) triggerStarSVGRefresh() {
	f.mu.Lock()
	if f.starFetching || time.Since(f.starSVGUpdated) < f.starTTL {
		f.mu.Unlock()
		return
	}
	f.starFetching = true
	f.mu.Unlock()

	go func() {
		defer func() {
			f.mu.Lock()
			f.starFetching = false
			f.mu.Unlock()
		}()
		f.refreshStarSVG(context.Background())
	}()
}

func (f *githubFeed) refreshStarSVG(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	defer func() {
		f.mu.Lock()
		f.starSVGUpdated = time.Now()
		f.mu.Unlock()
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.starSVGURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "MotlySCL-Web/1.9.0-rc.3")

	resp, err := f.client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		return
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxStarSVGBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxStarSVGBytes {
		return
	}
	trimmed := bytes.TrimSpace(data)
	if !bytes.HasPrefix(trimmed, []byte("<svg")) {
		return
	}

	f.mu.Lock()
	f.starSVG = trimmed
	f.mu.Unlock()
}
