// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package soundcloud

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	defaultWebScrapeBase = "https://soundcloud.com"
	webScrapeUA          = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	webCIDTTL            = 12 * time.Hour
	webCIDNegTTL         = 45 * time.Second
	maxWebHTMLBytes      = 6 << 20
	maxWebJSBytes        = 4 << 20
	maxWebJSBundles      = 6
)

var (
	hydrationCIDRe = regexp.MustCompile(`"hydratable"\s*:\s*"apiClient"[^}]*"id"\s*:\s*"([A-Za-z0-9]{20,64})"`)
	assetScriptRe  = regexp.MustCompile(`https://a-v2\.sndcdn\.com/assets/[A-Za-z0-9._/-]+\.js`)
	jsCIDRe        = regexp.MustCompile(`client_id\s*[:=]\s*["']([A-Za-z0-9]{20,64})["']`)
	validCIDRe     = regexp.MustCompile(`^[A-Za-z0-9]{20,64}$`)
)

type webCIDFlight struct {
	done chan struct{}
	cid  string
	err  error
}

// webClientIDCache resolves and caches SoundCloud's public web client_id required by
// api-v2.soundcloud.com, using single-flight coalescing, negative caching, TTL jitter,
// and an optional SC_WEB_CLIENT_ID override.
type webClientIDCache struct {
	override   string
	scrapeBase string
	assetHost  string // defaults to "a-v2.sndcdn.com"; matches scrapeBase host in tests
	http       *http.Client
	now        func() time.Time

	mu       sync.Mutex
	cid      string
	expires  time.Time
	negUntil time.Time
	inflight *webCIDFlight
}

func newWebClientIDCache(override, scrapeBase string, noFollowClient *http.Client) *webClientIDCache {
	base := strings.TrimRight(strings.TrimSpace(scrapeBase), "/")
	assetHost := "a-v2.sndcdn.com"
	if base == "" {
		base = defaultWebScrapeBase
	} else if u, err := url.Parse(base); err == nil && u.Host != "" {
		assetHost = u.Host
	}
	cleanOverride := strings.TrimSpace(override)
	if !validCIDRe.MatchString(cleanOverride) {
		cleanOverride = ""
	}
	return &webClientIDCache{
		override:   cleanOverride,
		scrapeBase: base,
		assetHost:  assetHost,
		http:       noFollowClient,
		now:        time.Now,
	}
}

func jitteredTTL(base time.Duration) time.Duration {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return base
	}
	// Uniform ±10% jitter around base to avoid synchronized replica stampedes.
	span := int64(base / 5)
	offset := int64(binary.LittleEndian.Uint64(b[:])%uint64(span)) - span/2
	return base + time.Duration(offset)
}

func (w *webClientIDCache) waitFlight(ctx context.Context, f *webCIDFlight) (string, error) {
	select {
	case <-f.done:
		if f.err == nil && f.cid != "" {
			return f.cid, nil
		}
		w.mu.Lock()
		stale := w.cid
		w.mu.Unlock()
		if stale != "" {
			return stale, nil
		}
		if f.err != nil {
			return "", f.err
		}
		return "", errors.New("could not extract soundcloud web client_id")
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (w *webClientIDCache) Get(ctx context.Context, forceRefresh bool) (string, error) {
	if w.override != "" {
		return w.override, nil
	}

	w.mu.Lock()
	now := w.now()
	if !forceRefresh && w.cid != "" && now.Before(w.expires) {
		cid := w.cid
		w.mu.Unlock()
		return cid, nil
	}
	if now.Before(w.negUntil) {
		fallback := w.cid
		w.mu.Unlock()
		if fallback != "" {
			return fallback, nil
		}
		return "", errors.New("web client_id scrape in negative-cache backoff")
	}
	if w.inflight != nil {
		f := w.inflight
		w.mu.Unlock()
		return w.waitFlight(ctx, f)
	}
	f := &webCIDFlight{done: make(chan struct{})}
	w.inflight = f
	w.mu.Unlock()

	// Detach single-flight scrape from the leader's request cancellation so one aborted client
	// cannot poison the 45s negative cache for everyone; scrape() enforces its own 12s timeout.
	bgCtx := context.WithoutCancel(ctx)
	go func() {
		var scraped string
		var err error
		defer func() {
			if r := recover(); r != nil {
				err = errors.New("web client_id scrape panicked")
			}
			w.mu.Lock()
			if err == nil && validCIDRe.MatchString(scraped) {
				w.cid = scraped
				w.expires = w.now().Add(jitteredTTL(webCIDTTL))
				w.negUntil = time.Time{}
				f.cid = scraped
			} else {
				if err == nil {
					err = errors.New("could not extract soundcloud web client_id")
				}
				f.err = err
				w.negUntil = w.now().Add(webCIDNegTTL)
			}
			if w.inflight == f {
				w.inflight = nil
			}
			close(f.done)
			w.mu.Unlock()
		}()
		scraped, err = w.scrape(bgCtx)
	}()

	return w.waitFlight(ctx, f)
}

func (w *webClientIDCache) fetchText(ctx context.Context, rawURL string, maxBytes int64) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", webScrapeUA)
	req.Header.Set("Accept", "*/*")
	resp, err := w.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
		return "", errors.New("non-2xx response while scraping web client_id")
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (w *webClientIDCache) isAllowedScriptURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host != w.assetHost {
		return false
	}
	if w.scrapeBase == defaultWebScrapeBase {
		return u.Scheme == "https"
	}
	return u.Scheme == "https" || u.Scheme == "http"
}

func (w *webClientIDCache) scrape(ctx context.Context) (string, error) {
	sctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	html, err := w.fetchText(sctx, w.scrapeBase, maxWebHTMLBytes)
	if err != nil {
		return "", err
	}
	if m := hydrationCIDRe.FindStringSubmatch(html); len(m) == 2 {
		return m[1], nil
	}

	var scripts []string
	if w.scrapeBase == defaultWebScrapeBase {
		scripts = assetScriptRe.FindAllString(html, -1)
	} else {
		// In unit tests against httptest.Server, allow local /assets/*.js URLs matching scrapeBase.
		localRe := regexp.MustCompile(regexp.QuoteMeta(w.scrapeBase) + `/assets/[A-Za-z0-9._/-]+\.js`)
		scripts = localRe.FindAllString(html, -1)
	}

	tried := 0
	for i := len(scripts) - 1; i >= 0 && tried < maxWebJSBundles; i-- {
		scriptURL := scripts[i]
		if !w.isAllowedScriptURL(scriptURL) {
			continue
		}
		tried++
		js, jsErr := w.fetchText(sctx, scriptURL, maxWebJSBytes)
		if jsErr != nil {
			continue
		}
		if m := jsCIDRe.FindStringSubmatch(js); len(m) == 2 {
			return m[1], nil
		}
	}
	return "", errors.New("web client_id not found in homepage or asset scripts")
}
