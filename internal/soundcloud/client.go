// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package soundcloud talks to SoundCloud's official OAuth 2.1 (PKCE) and REST API on behalf of
// stored sessions, transparently refreshing single-use refresh tokens.
package soundcloud

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/motly-suana/motly-auth-api/internal/store"
)

const (
	refreshSkew     = 60 * time.Second
	maxResponseBody = 16 << 20
)

// ErrSessionRevoked means SoundCloud rejected the refresh token; the user must sign in again.
var ErrSessionRevoked = errors.New("soundcloud session revoked")

// Config is the subset of server configuration this package needs.
type Config struct {
	ClientID      string
	ClientSecret  string
	WebClientID   string // optional SC_WEB_CLIENT_ID override for api-v2 Discover calls
	RedirectURI   string
	AuthBase      string
	APIBase       string
	APIV2Base     string // optional override for tests; defaults to https://api-v2.soundcloud.com
	WebScrapeBase string // optional override for tests; defaults to https://soundcloud.com
}

// TokenError is a non-200 response from the OAuth token endpoint.
type TokenError struct {
	Status int
	Code   string
}

func (e *TokenError) Error() string {
	return fmt.Sprintf("token endpoint returned HTTP %d (%s)", e.Status, e.Code)
}

// Revoked reports whether the error means the grant is no longer valid.
func (e *TokenError) Revoked() bool {
	return e.Code == "invalid_grant" || e.Status == http.StatusUnauthorized
}

// Client performs authorised SoundCloud requests.
type Client struct {
	cfg      Config
	store    *store.Store
	http     *http.Client
	noFollow *http.Client
	apiURL   *url.URL
	apiV2URL *url.URL
	webCID   *webClientIDCache
}

const defaultAPIV2Base = "https://api-v2.soundcloud.com"

// New builds a Client with pooled, timeout-bounded HTTP transports.
func New(cfg Config, st *store.Store) (*Client, error) {
	api, err := url.Parse(cfg.APIBase)
	if err != nil || api.Host == "" {
		return nil, fmt.Errorf("invalid API base URL %q", cfg.APIBase)
	}
	v2Raw := strings.TrimRight(cfg.APIV2Base, "/")
	if v2Raw == "" {
		v2Raw = defaultAPIV2Base
	}
	apiV2, err := url.Parse(v2Raw)
	if err != nil || apiV2.Host == "" {
		return nil, fmt.Errorf("invalid API v2 base URL %q", v2Raw)
	}
	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          16,
		MaxIdleConnsPerHost:   8,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ForceAttemptHTTP2:     true,
	}
	noFollow := &http.Client{
		Transport:     tr,
		Timeout:       15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return &Client{
		cfg:      cfg,
		store:    st,
		apiURL:   api,
		apiV2URL: apiV2,
		http:     &http.Client{Transport: tr, Timeout: 20 * time.Second},
		noFollow: noFollow,
		webCID:   newWebClientIDCache(cfg.WebClientID, cfg.WebScrapeBase, noFollow),
	}, nil
}

// APIHost returns the host[:port] of the SoundCloud API.
func (c *Client) APIHost() string { return c.apiURL.Host }

// AuthorizeURL builds the consent-page URL for a sign-in request.
func (c *Client) AuthorizeURL(state, challenge string) string {
	q := url.Values{}
	q.Set("client_id", c.cfg.ClientID)
	q.Set("redirect_uri", c.cfg.RedirectURI)
	q.Set("response_type", "code")
	q.Set("code_challenge_method", "S256")
	q.Set("code_challenge", challenge)
	q.Set("state", state)
	return c.cfg.AuthBase + "/authorize?" + q.Encode()
}

// URL joins an already-escaped API path with an optional query.
func (c *Client) URL(path string, q url.Values) string {
	u := c.cfg.APIBase + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	return u
}

// TokenSet is the result of a token grant.
type TokenSet struct {
	Access    string
	Refresh   string
	ExpiresIn time.Duration
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

func (c *Client) postToken(ctx context.Context, form url.Values) (*TokenSet, error) {
	form.Set("client_id", c.cfg.ClientID)
	form.Set("client_secret", c.cfg.ClientSecret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.AuthBase+"/oauth/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json; charset=utf-8")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(body, &e)
		return nil, &TokenError{Status: resp.StatusCode, Code: e.Error}
	}
	var tr tokenResponse
	if err := json.Unmarshal(body, &tr); err != nil || tr.AccessToken == "" {
		return nil, errors.New("token endpoint returned an invalid payload")
	}
	exp := time.Duration(tr.ExpiresIn) * time.Second
	if exp <= 0 {
		exp = time.Hour
	}
	return &TokenSet{Access: tr.AccessToken, Refresh: tr.RefreshToken, ExpiresIn: exp}, nil
}

// ExchangeCode trades an authorization code (plus PKCE verifier) for tokens.
func (c *Client) ExchangeCode(ctx context.Context, code, verifier string) (*TokenSet, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("redirect_uri", c.cfg.RedirectURI)
	form.Set("code", code)
	form.Set("code_verifier", verifier)
	return c.postToken(ctx, form)
}

// refreshLocked refreshes tokens; the caller must hold the session's refresh lock.
func (c *Client) refreshLocked(ctx context.Context, s *store.Session, stale string) (string, error) {
	// Detach from the caller's request context BEFORE posting to /oauth/token so a
	// mid-refresh client disconnect never aborts after SoundCloud rotates the
	// single-use refresh token and drops the new token before PersistSession runs.
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()

	if c.store.ReloadSession(rctx, s, stale) {
		acc, _, _ := s.Tokens()
		return acc, nil
	}
	_, refresh, _ := s.Tokens()
	if refresh == "" {
		c.store.DeleteSession(s.ID)
		return "", ErrSessionRevoked
	}
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refresh)
	ts, err := c.postToken(rctx, form)
	if err != nil {
		var te *TokenError
		if errors.As(err, &te) && te.Revoked() {
			// Another replica may have rotated the single-use refresh token concurrently;
			// reload before deleting so we never wipe a freshly rotated valid session.
			if c.store.ReloadSession(rctx, s, stale) {
				acc, _, _ := s.Tokens()
				return acc, nil
			}
			c.store.DeleteSession(s.ID)
			return "", ErrSessionRevoked
		}
		return "", err
	}
	if ts.Refresh == "" {
		ts.Refresh = refresh
	}
	s.SetTokens(ts.Access, ts.Refresh, time.Now().Add(ts.ExpiresIn))
	_ = c.store.PersistSession(rctx, s)
	return ts.Access, nil
}

func (c *Client) freshToken(ctx context.Context, s *store.Session) (string, error) {
	if acc, _, exp := s.Tokens(); acc != "" && time.Until(exp) > refreshSkew {
		return acc, nil
	}
	s.LockRefresh()
	defer s.UnlockRefresh()
	if acc, _, exp := s.Tokens(); acc != "" && time.Until(exp) > refreshSkew {
		return acc, nil // another request refreshed while we waited
	}
	acc, _, _ := s.Tokens()
	return c.refreshLocked(ctx, s, acc)
}

func (c *Client) forceRefresh(ctx context.Context, s *store.Session, stale string) (string, error) {
	s.LockRefresh()
	defer s.UnlockRefresh()
	if acc, _, _ := s.Tokens(); acc != "" && acc != stale {
		return acc, nil
	}
	return c.refreshLocked(ctx, s, stale)
}

// Request describes one upstream call.
type Request struct {
	Method      string
	URL         string
	Body        []byte
	ContentType string
	NoFollow    bool // return redirects instead of following them
}

func (c *Client) checkURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != c.apiURL.Scheme || u.Host != c.apiURL.Host {
		return errors.New("refusing to send credentials to a non-SoundCloud host")
	}
	return nil
}

func (c *Client) send(ctx context.Context, token string, r Request) (*http.Response, error) {
	var body io.Reader
	if len(r.Body) > 0 {
		body = bytes.NewReader(r.Body)
	}
	req, err := http.NewRequestWithContext(ctx, r.Method, r.URL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "OAuth "+token)
	req.Header.Set("Accept", "application/json; charset=utf-8")
	if r.ContentType != "" {
		req.Header.Set("Content-Type", r.ContentType)
	}
	hc := c.http
	if r.NoFollow {
		hc = c.noFollow
	}
	return hc.Do(req)
}

// Do sends an authorised request, refreshing the token proactively and retrying once on 401.
// The caller must close the returned body.
func (c *Client) Do(ctx context.Context, s *store.Session, r Request) (*http.Response, error) {
	if err := c.checkURL(r.URL); err != nil {
		return nil, err
	}
	token, err := c.freshToken(ctx, s)
	if err != nil {
		return nil, err
	}
	resp, err := c.send(ctx, token, r)
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		return resp, err
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	resp.Body.Close()
	token, err = c.forceRefresh(ctx, s, token)
	if err != nil {
		return nil, err
	}
	return c.send(ctx, token, r)
}

func (c *Client) sendV2(ctx context.Context, token, webCID, path string, q url.Values) (*http.Response, error) {
	params := url.Values{}
	for k, vals := range q {
		if strings.EqualFold(k, "client_id") {
			continue
		}
		for _, v := range vals {
			params.Add(k, v)
		}
	}
	if webCID != "" {
		params.Set("client_id", webCID)
	}
	target := strings.TrimRight(c.apiV2URL.String(), "/") + path
	if len(params) > 0 {
		target += "?" + params.Encode()
	}
	parsed, err := url.Parse(target)
	if err != nil || parsed.Scheme != c.apiV2URL.Scheme || parsed.Host != c.apiV2URL.Host {
		return nil, errors.New("refusing to send credentials to a non-SoundCloud v2 host")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "OAuth "+token)
	req.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
	req.Header.Set("Origin", "https://soundcloud.com")
	req.Header.Set("Referer", "https://soundcloud.com/")
	req.Header.Set("User-Agent", webScrapeUA)
	return c.http.Do(req)
}

// DoV2 performs a best-effort authorised GET against api-v2.soundcloud.com (e.g. mixed-selections,
// system-playlists, play-history) using the session's current OAuth token and SoundCloud's
// public Web client_id (cached & refreshed once on 401). Unlike Do(), a 401/403 from api-v2
// NEVER calls forceRefresh or revokes the user's OAuth session.
func (c *Client) DoV2(ctx context.Context, s *store.Session, path string, q url.Values) (*http.Response, error) {
	if !strings.HasPrefix(path, "/") || strings.Contains(path, "..") {
		return nil, errors.New("invalid api-v2 path")
	}
	token, err := c.freshToken(ctx, s)
	if err != nil {
		return nil, err
	}
	webCID, err := c.webCID.Get(ctx, false)
	if err != nil {
		return nil, err
	}
	resp, err := c.sendV2(ctx, token, webCID, path, q)
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		return resp, err
	}
	// Release the upstream 401 connection before scraping (which can take up to 12s).
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	resp.Body.Close()
	resp.Body = http.NoBody

	// Retry once ONLY if scraping a fresh web client_id yields a different ID; reuse the same token.
	freshCID, cidErr := c.webCID.Get(ctx, true)
	if cidErr != nil || freshCID == "" || freshCID == webCID {
		return resp, nil
	}
	return c.sendV2(ctx, token, freshCID, path, q)
}

// ReadBody reads at most maxResponseBody bytes of an upstream response.
func ReadBody(resp *http.Response) ([]byte, error) {
	return io.ReadAll(io.LimitReader(resp.Body, maxResponseBody))
}
