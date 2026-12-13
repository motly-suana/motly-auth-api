// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/motly-suana/motly-auth-api/internal/soundcloud"
	"github.com/motly-suana/motly-auth-api/internal/store"
)

var (
	systemPlaylistURN = regexp.MustCompile(`^soundcloud:system-playlists:[A-Za-z0-9:_-]{1,130}$`)
	appLocaleRe       = regexp.MustCompile(`^[a-z]{2}(-[A-Z]{2})?$`)
)

func (a *App) proxyV2JSON(w http.ResponseWriter, r *http.Request, s *store.Session, path string, q url.Values) {
	resp, err := a.SC.DoV2(r.Context(), s, path, q)
	if err != nil {
		a.fail(w, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
		a.fail(w, &upstreamError{Status: resp.StatusCode, RetryAfter: resp.Header.Get("Retry-After")})
		return
	}
	body, err := soundcloud.ReadBody(resp)
	if err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(body)
}

// discoverSelections fetches SoundCloud's personalized Discover shelves (/mixed-selections)
// using the signed-in session's OAuth token. Best-effort: upstream 401/403 is forwarded
// cleanly without revoking the session so clients can fall back to hybrid mixes.
func (a *App) discoverSelections(w http.ResponseWriter, r *http.Request, s *store.Session) {
	limit := clampInt(r.URL.Query().Get("limit"), 10, 1, 16)
	q := url.Values{
		"limit": {strconv.Itoa(limit)},
	}
	if loc := strings.TrimSpace(r.URL.Query().Get("app_locale")); appLocaleRe.MatchString(loc) {
		q.Set("app_locale", loc)
	}
	a.proxyV2JSON(w, r, s, "/mixed-selections", q)
}

// discoverSystemPlaylist hydrates a strictly allowlisted SoundCloud system-playlist URN
// (e.g. soundcloud:system-playlists:personalized-tracks::<slug>:<track_id>).
func (a *App) discoverSystemPlaylist(w http.ResponseWriter, r *http.Request, s *store.Session) {
	urn := strings.TrimSpace(r.PathValue("urn"))
	if !systemPlaylistURN.MatchString(urn) {
		writeError(w, http.StatusBadRequest, "invalid_urn", "invalid system-playlist URN")
		return
	}
	a.proxyV2JSON(w, r, s, "/system-playlists/"+url.PathEscape(urn), nil)
}

// discoverPlayHistory fetches recent listening history from api-v2/me/play-history/tracks
// (capped at 50 entries, stripping next_href). Best-effort: upstream 403/404 returns an
// empty collection without revoking the user's OAuth session.
func (a *App) discoverPlayHistory(w http.ResponseWriter, r *http.Request, s *store.Session) {
	limit := clampInt(r.URL.Query().Get("limit"), 50, 1, 50)
	resp, err := a.SC.DoV2(r.Context(), s, "/me/play-history/tracks", url.Values{
		"limit":               {strconv.Itoa(limit)},
		"linked_partitioning": {"1"},
	})
	if err != nil {
		a.fail(w, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusNotFound {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
		writeJSON(w, http.StatusOK, map[string]any{"collection": []json.RawMessage{}})
		return
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
		a.fail(w, &upstreamError{Status: resp.StatusCode, RetryAfter: resp.Header.Get("Retry-After")})
		return
	}
	body, err := soundcloud.ReadBody(resp)
	if err != nil {
		a.fail(w, err)
		return
	}
	var obj struct {
		Collection []json.RawMessage `json:"collection"`
	}
	if err := json.Unmarshal(body, &obj); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"collection": []json.RawMessage{}})
		return
	}
	if obj.Collection == nil {
		obj.Collection = []json.RawMessage{}
	}
	if len(obj.Collection) > limit {
		obj.Collection = obj.Collection[:limit]
	}
	writeJSON(w, http.StatusOK, map[string]any{"collection": obj.Collection})
}
