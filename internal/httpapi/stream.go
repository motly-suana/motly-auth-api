package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/motly-suana/motly-auth-api/internal/soundcloud"
	"github.com/motly-suana/motly-auth-api/internal/store"
)

// Preferred transcodings. SoundCloud's current public streams are AAC HLS; previews are never
// used because a 30-second clip is not a playable result.
var (
	hqOrder = []string{"hls_aac_160_url", "hls_aac_96_url", "hls_mp3_128_url", "http_mp3_128_url"}
	sqOrder = []string{"hls_aac_96_url", "hls_aac_160_url", "hls_mp3_128_url", "http_mp3_128_url"}
)

// stream resolves a playable URL for the signed-in user and answers with a 302 to it, so audio
// bytes flow from SoundCloud's CDN straight to the app and never through this server.
//
//	GET /tracks/{urn}/stream?quality=hq|sq   (hq=true is accepted as an alias for quality=hq)
func (a *App) stream(w http.ResponseWriter, r *http.Request, s *store.Session) {
	urn := r.PathValue("urn")
	if !trackURN.MatchString(urn) {
		writeError(w, http.StatusBadRequest, "bad_urn", "expected soundcloud:tracks:<id>")
		return
	}
	order := sqOrder
	if q := r.URL.Query(); q.Get("quality") == "hq" || q.Get("hq") == "true" {
		order = hqOrder
	}

	candidate, err := a.pickStreamURL(r, s, urn, order)
	var ue *upstreamError
	if errors.Is(err, errNoStream) || errors.As(err, &ue) {
		// Only fall back for "no such stream" style failures, never for revoked sessions.
		candidate, err = a.directStreamRedirect(r, s, urn)
	}
	if err != nil {
		a.fail(w, err)
		return
	}

	final, err := a.resolveToCDN(r, s, candidate)
	if err != nil {
		a.fail(w, err)
		return
	}
	if !a.safeRedirect(final) {
		writeError(w, http.StatusBadGateway, "bad_stream_url", "upstream returned an unusable stream URL")
		return
	}
	w.Header().Set("Location", final)
	w.WriteHeader(http.StatusFound)
}

// errNoStream means SoundCloud has no full-length stream for the track.
var errNoStream = errors.New("no stream available")

// safeRedirect only allows https targets (or the API's own scheme, for local testing).
func (a *App) safeRedirect(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	return u.Scheme == "https" || (u.Scheme == "http" && u.Host == a.SC.APIHost())
}

// pickStreamURL asks GET /tracks/{urn}/streams and chooses the best URL for the quality order.
func (a *App) pickStreamURL(r *http.Request, s *store.Session, urn string, order []string) (string, error) {
	_, body, err := a.call(r, s, soundcloud.Request{Method: http.MethodGet, URL: a.SC.URL("/tracks/"+urn+"/streams", nil)})
	if err != nil {
		return "", err
	}
	var streams map[string]any
	if err := json.Unmarshal(body, &streams); err != nil {
		return "", errors.New("invalid streams payload")
	}
	for _, key := range order {
		if v, ok := streams[key].(string); ok && v != "" {
			return v, nil
		}
	}
	return "", errNoStream
}

// directStreamRedirect falls back to GET /tracks/{urn}/stream, which answers with a redirect.
func (a *App) directStreamRedirect(r *http.Request, s *store.Session, urn string) (string, error) {
	resp, err := a.SC.Do(r.Context(), s, soundcloud.Request{
		Method: http.MethodGet, URL: a.SC.URL("/tracks/"+urn+"/stream", nil), NoFollow: true,
	})
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if loc := resp.Header.Get("Location"); resp.StatusCode/100 == 3 && loc != "" {
		return loc, nil
	}
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden {
		return "", errNoStream
	}
	return "", &upstreamError{Status: resp.StatusCode, RetryAfter: resp.Header.Get("Retry-After")}
}

// resolveToCDN turns an API-hosted stream URL (which needs the OAuth header) into the signed CDN
// URL the app can fetch anonymously. URLs already on another host are used as-is.
func (a *App) resolveToCDN(r *http.Request, s *store.Session, candidate string) (string, error) {
	u, err := url.Parse(candidate)
	if err != nil || (u.Scheme != "https" && u.Host != a.SC.APIHost()) {
		return "", errors.New("upstream returned an unusable stream URL")
	}
	if u.Host != a.SC.APIHost() {
		return candidate, nil
	}
	resp, err := a.SC.Do(r.Context(), s, soundcloud.Request{Method: http.MethodGet, URL: candidate, NoFollow: true})
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	loc := resp.Header.Get("Location")
	if resp.StatusCode/100 == 3 && loc != "" {
		return loc, nil
	}
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden {
		return "", errNoStream
	}
	return "", &upstreamError{Status: resp.StatusCode, RetryAfter: resp.Header.Get("Retry-After")}
}
