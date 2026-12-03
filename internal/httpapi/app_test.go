package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/motly-suana/motly-auth-api/internal/config"
	"github.com/motly-suana/motly-auth-api/internal/pkce"
	"github.com/motly-suana/motly-auth-api/internal/soundcloud"
	"github.com/motly-suana/motly-auth-api/internal/store"
)

// fakeSC is a minimal stand-in for SoundCloud's OAuth + REST API.
type fakeSC struct {
	t  *testing.T
	ts *httptest.Server

	mu            sync.Mutex
	challenge     string // PKCE challenge captured from the app's authorize URL
	currentAccess string
	currentRef    string
	generation    int
	expiresIn     int
	refreshCalls  int
	revokeRefresh bool // answer refresh grants with invalid_grant
	staleOnce     bool // answer the next API call with 401
	following     map[string]bool
	liked         map[string]bool
	apiCalls      []string
}

func newFakeSC(t *testing.T) *fakeSC {
	f := &fakeSC{t: t, expiresIn: 3600, following: map[string]bool{}, liked: map[string]bool{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /oauth/token", f.token)
	mux.HandleFunc("GET /me", f.api(f.me))
	mux.HandleFunc("GET /me/likes/tracks", f.api(f.likes))
	mux.HandleFunc("GET /me/playlists", f.api(f.playlistsArray))
	mux.HandleFunc("POST /likes/tracks/{urn}", f.api(f.like))
	mux.HandleFunc("DELETE /likes/tracks/{urn}", f.api(f.like))
	mux.HandleFunc("PUT /me/followings/{urn}", f.api(f.follow))
	mux.HandleFunc("DELETE /me/followings/{urn}", f.api(f.follow))
	mux.HandleFunc("GET /me/followings/{urn}", f.api(f.followCheck))
	mux.HandleFunc("GET /tracks/{urn}/streams", f.api(f.streams))
	mux.HandleFunc("GET /tracks/{urn}/stream/hls", f.api(f.hlsRedirect))
	f.ts = httptest.NewServer(mux)
	t.Cleanup(f.ts.Close)
	return f
}

func (f *fakeSC) issue() map[string]any {
	f.generation++
	f.currentAccess = fmt.Sprintf("access-%d", f.generation)
	f.currentRef = fmt.Sprintf("refresh-%d", f.generation)
	return map[string]any{
		"access_token": f.currentAccess, "refresh_token": f.currentRef,
		"expires_in": f.expiresIn, "token_type": "OAuth",
	}
}

func (f *fakeSC) token(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_ = r.ParseForm()
	if r.Form.Get("client_id") != "cid" || r.Form.Get("client_secret") != "csecret" {
		writeJSON(w, 401, map[string]string{"error": "invalid_client"})
		return
	}
	switch r.Form.Get("grant_type") {
	case "authorization_code":
		if r.Form.Get("code") != "good-code" ||
			r.Form.Get("redirect_uri") != "https://motlysuana.org/auth/callback" ||
			pkce.Challenge(r.Form.Get("code_verifier")) != f.challenge {
			writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
			return
		}
		writeJSON(w, 200, f.issue())
	case "refresh_token":
		f.refreshCalls++
		if f.revokeRefresh || r.Form.Get("refresh_token") != f.currentRef {
			writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
			return
		}
		writeJSON(w, 200, f.issue())
	default:
		writeJSON(w, 400, map[string]string{"error": "unsupported_grant_type"})
	}
}

// api wraps handlers with OAuth-header validation and the one-shot 401 injector.
func (f *fakeSC) api(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.apiCalls = append(f.apiCalls, r.Method+" "+r.URL.EscapedPath())
		if f.staleOnce {
			f.staleOnce = false
			f.mu.Unlock()
			w.WriteHeader(401)
			return
		}
		ok := r.Header.Get("Authorization") == "OAuth "+f.currentAccess
		f.mu.Unlock()
		if !ok {
			w.WriteHeader(401)
			return
		}
		h(w, r)
	}
}

func (f *fakeSC) me(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]any{"id": 42, "urn": "soundcloud:users:42", "username": "tester", "plan": "Pro Unlimited"})
}

// likes serves 5 tracks, 2 per page, cursor-paginated through next_href.
func (f *fakeSC) likes(w http.ResponseWriter, r *http.Request) {
	cursor := 0
	if c := r.URL.Query().Get("cursor"); c != "" {
		fmt.Sscanf(c, "%d", &cursor)
	}
	var coll []map[string]any
	for i := cursor; i < cursor+2 && i < 5; i++ {
		coll = append(coll, map[string]any{"id": 100 + i, "title": fmt.Sprintf("Track %d", i)})
	}
	out := map[string]any{"collection": coll}
	if cursor+2 < 5 {
		out["next_href"] = fmt.Sprintf("%s/me/likes/tracks?limit=2&linked_partitioning=true&cursor=%d", f.ts.URL, cursor+2)
	}
	writeJSON(w, 200, out)
}

func (f *fakeSC) playlistsArray(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, []map[string]any{{"id": 1, "title": "Mix"}})
}

func (f *fakeSC) like(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.liked[r.PathValue("urn")] = r.Method == http.MethodPost
	f.mu.Unlock()
	w.WriteHeader(201)
}

func (f *fakeSC) follow(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.following[r.PathValue("urn")] = r.Method == http.MethodPut
	f.mu.Unlock()
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (f *fakeSC) followCheck(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	ok := f.following[r.PathValue("urn")]
	f.mu.Unlock()
	if !ok {
		w.WriteHeader(404)
		return
	}
	writeJSON(w, 200, map[string]any{"id": 7})
}

func (f *fakeSC) streams(w http.ResponseWriter, r *http.Request) {
	urn := r.PathValue("urn")
	if urn == "soundcloud:tracks:404" {
		writeJSON(w, 200, map[string]any{"preview_mp3_128_url": f.ts.URL + "/preview"})
		return
	}
	writeJSON(w, 200, map[string]any{
		"hls_aac_160_url": f.ts.URL + "/tracks/" + urn + "/stream/hls",
		"hls_aac_96_url":  "https://cdn.example.test/low.m3u8",
	})
}

func (f *fakeSC) hlsRedirect(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Location", "https://cf-hls-media.example.test/signed/high.m3u8?sig=abc")
	w.WriteHeader(http.StatusFound)
}

// --- harness ---------------------------------------------------------------------------

type harness struct {
	t   *testing.T
	sc  *fakeSC
	srv *httptest.Server
	st  *store.Store
	cli *http.Client
}

func newHarness(t *testing.T) *harness {
	sc := newFakeSC(t)
	cfg := &config.Config{
		PublicBaseURL: "https://motlysuana.org", ClientID: "cid", ClientSecret: "csecret",
		LoginTTL: 10 * time.Minute, SessionTTL: 24 * time.Hour,
		AuthBaseURL: sc.ts.URL, APIBaseURL: sc.ts.URL,
	}
	st := store.New(cfg.LoginTTL, cfg.SessionTTL)
	scClient, err := soundcloud.New(soundcloud.Config{
		ClientID: "cid", ClientSecret: "csecret", RedirectURI: cfg.RedirectURI(),
		AuthBase: cfg.AuthBaseURL, APIBase: cfg.APIBaseURL,
	}, st)
	if err != nil {
		t.Fatal(err)
	}
	app := New(cfg, st, scClient, slog.New(slog.NewTextHandler(io.Discard, nil)))
	srv := httptest.NewServer(app.Routes())
	t.Cleanup(srv.Close)
	return &harness{t: t, sc: sc, srv: srv, st: st, cli: &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (h *harness) do(method, path, sid string) (int, []byte, http.Header) {
	h.t.Helper()
	req, _ := http.NewRequest(method, h.srv.URL+path, nil)
	if sid != "" {
		req.Header.Set("X-Session-Id", sid)
	}
	resp, err := h.cli.Do(req)
	if err != nil {
		h.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b, resp.Header
}

// signIn runs the complete login flow and returns the session ID.
func (h *harness) signIn() string {
	h.t.Helper()
	code, body, _ := h.do("GET", "/auth/login", "")
	if code != 200 {
		h.t.Fatalf("login: %d %s", code, body)
	}
	var lr struct {
		URL            string `json:"url"`
		LoginRequestID string `json:"loginRequestId"`
	}
	_ = json.Unmarshal(body, &lr)
	u, err := url.Parse(lr.URL)
	if err != nil {
		h.t.Fatal(err)
	}
	q := u.Query()
	if q.Get("client_id") != "cid" || q.Get("response_type") != "code" ||
		q.Get("code_challenge_method") != "S256" ||
		q.Get("redirect_uri") != "https://motlysuana.org/auth/callback" ||
		q.Get("state") != lr.LoginRequestID || !strings.HasSuffix(u.Path, "/authorize") {
		h.t.Fatalf("bad authorize URL: %s", lr.URL)
	}
	h.sc.mu.Lock()
	h.sc.challenge = q.Get("code_challenge")
	h.sc.mu.Unlock()

	if code, body, _ := h.do("GET", "/auth/login/status?id="+lr.LoginRequestID, ""); code != 200 || !strings.Contains(string(body), `"pending"`) {
		h.t.Fatalf("expected pending, got %d %s", code, body)
	}
	if code, _, _ := h.do("GET", "/auth/callback?code=good-code&state="+lr.LoginRequestID, ""); code != 200 {
		h.t.Fatalf("callback status %d", code)
	}
	_, body, _ = h.do("GET", "/auth/login/status?id="+lr.LoginRequestID, "")
	var st struct {
		Status    string `json:"status"`
		SessionID string `json:"session_id"`
	}
	_ = json.Unmarshal(body, &st)
	if st.Status != "completed" || st.SessionID == "" {
		h.t.Fatalf("expected completed with session, got %s", body)
	}
	return st.SessionID
}

// --- tests -----------------------------------------------------------------------------

func TestFullLoginFlowIsOneShotAndReplayProof(t *testing.T) {
	h := newHarness(t)
	_, body, _ := h.do("GET", "/auth/login", "")
	var lr struct {
		URL, LoginRequestID string
	}
	var raw map[string]string
	_ = json.Unmarshal(body, &raw)
	lr.URL, lr.LoginRequestID = raw["url"], raw["loginRequestId"]
	u, _ := url.Parse(lr.URL)
	h.sc.challenge = u.Query().Get("code_challenge")

	if code, _, _ := h.do("GET", "/auth/callback?code=good-code&state="+lr.LoginRequestID, ""); code != 200 {
		t.Fatalf("callback = %d", code)
	}
	// Replaying the same callback must fail.
	if code, _, _ := h.do("GET", "/auth/callback?code=good-code&state="+lr.LoginRequestID, ""); code != 400 {
		t.Fatalf("replayed callback = %d, want 400", code)
	}
	if _, b, _ := h.do("GET", "/auth/login/status?id="+lr.LoginRequestID, ""); !strings.Contains(string(b), "session_id") {
		t.Fatalf("first poll should deliver session: %s", b)
	}
	if _, b, _ := h.do("GET", "/auth/login/status?id="+lr.LoginRequestID, ""); strings.Contains(string(b), "session_id") || !strings.Contains(string(b), "expired") {
		t.Fatalf("second poll must not leak the session: %s", b)
	}
}

func TestCallbackRejectsBadInputs(t *testing.T) {
	h := newHarness(t)
	for _, p := range []string{"/auth/callback", "/auth/callback?code=x", "/auth/callback?state=unknown&code=x"} {
		if code, _, _ := h.do("GET", p, ""); code != 400 {
			t.Errorf("%s = %d, want 400", p, code)
		}
	}
	// User denied consent -> friendly page, login marked failed.
	_, body, _ := h.do("GET", "/auth/login", "")
	var raw map[string]string
	_ = json.Unmarshal(body, &raw)
	id := raw["loginRequestId"]
	if code, _, _ := h.do("GET", "/auth/callback?error=access_denied&state="+id, ""); code != 200 {
		t.Fatalf("denied callback = %d", code)
	}
	if _, b, _ := h.do("GET", "/auth/login/status?id="+id, ""); !strings.Contains(string(b), "failed") {
		t.Fatalf("status = %s", b)
	}
}

func TestBadAuthorizationCodeFailsLogin(t *testing.T) {
	h := newHarness(t)
	_, body, _ := h.do("GET", "/auth/login", "")
	var raw map[string]string
	_ = json.Unmarshal(body, &raw)
	if code, _, _ := h.do("GET", "/auth/callback?code=bad&state="+raw["loginRequestId"], ""); code != 502 {
		t.Fatalf("callback = %d, want 502", code)
	}
	if _, b, _ := h.do("GET", "/auth/login/status?id="+raw["loginRequestId"], ""); !strings.Contains(string(b), "failed") {
		t.Fatalf("status = %s", b)
	}
}

func TestSessionRequiredAndMe(t *testing.T) {
	h := newHarness(t)
	for _, sid := range []string{"", "bogus"} {
		if code, _, _ := h.do("GET", "/me", sid); code != 401 {
			t.Errorf("sid=%q => %d, want 401", sid, code)
		}
	}
	sid := h.signIn()
	code, body, _ := h.do("GET", "/me", sid)
	if code != 200 || !strings.Contains(string(body), `"Pro Unlimited"`) {
		t.Fatalf("/me = %d %s", code, body)
	}
}

func TestLikesPaginationUsesCursorsAndWalksWhenUncached(t *testing.T) {
	h := newHarness(t)
	sid := h.signIn()

	type page struct {
		Collection []map[string]any `json:"collection"`
		Page       int              `json:"page"`
		HasMore    bool             `json:"has_more"`
	}
	get := func(path string) page {
		code, body, _ := h.do("GET", path, sid)
		if code != 200 {
			t.Fatalf("%s = %d %s", path, code, body)
		}
		var p page
		_ = json.Unmarshal(body, &p)
		return p
	}

	p0 := get("/me/likes/tracks?limit=2&page=0")
	if len(p0.Collection) != 2 || !p0.HasMore || p0.Page != 0 {
		t.Fatalf("page0 = %+v", p0)
	}
	p1 := get("/me/likes/tracks?limit=2&page=1") // served from cached cursor
	if len(p1.Collection) != 2 || !p1.HasMore || p1.Collection[0]["id"].(float64) != 102 {
		t.Fatalf("page1 = %+v", p1)
	}
	p2 := get("/me/likes/tracks?limit=2&page=2")
	if len(p2.Collection) != 1 || p2.HasMore {
		t.Fatalf("page2 = %+v", p2)
	}
	if p9 := get("/me/likes/tracks?limit=2&page=9"); len(p9.Collection) != 0 || p9.HasMore {
		t.Fatalf("beyond-end page = %+v", p9)
	}

	// A fresh session has no cursor cache, so asking for page 2 directly must walk 0 -> 1 -> 2.
	sid2 := h.signIn()
	code, body, _ := h.do("GET", "/me/likes/tracks?limit=2&page=2", sid2)
	var walked page
	_ = json.Unmarshal(body, &walked)
	if code != 200 || len(walked.Collection) != 1 || walked.Collection[0]["id"].(float64) != 104 {
		t.Fatalf("walked page = %d %s", code, body)
	}
}

func TestPlaylistsNormalisesBareArray(t *testing.T) {
	h := newHarness(t)
	sid := h.signIn()
	code, body, _ := h.do("GET", "/me/playlists?limit=50&page=0", sid)
	if code != 200 || !strings.Contains(string(body), `"collection":[{"id":1,"title":"Mix"}]`) || !strings.Contains(string(body), `"has_more":false`) {
		t.Fatalf("playlists = %d %s", code, body)
	}
}

func TestLikeAndFollowAcceptPercentEncodedURNs(t *testing.T) {
	h := newHarness(t)
	sid := h.signIn()

	if code, _, _ := h.do("POST", "/likes/tracks/soundcloud%3Atracks%3A123", sid); code != 204 {
		t.Fatalf("like = %d", code)
	}
	if !h.sc.liked["soundcloud:tracks:123"] {
		t.Fatal("upstream like was not recorded")
	}
	if code, _, _ := h.do("DELETE", "/likes/tracks/soundcloud%3Atracks%3A123", sid); code != 204 || h.sc.liked["soundcloud:tracks:123"] {
		t.Fatalf("unlike = %d liked=%v", code, h.sc.liked["soundcloud:tracks:123"])
	}

	const me, target = "soundcloud%3Ausers%3A42", "soundcloud%3Ausers%3A7"
	if _, body, _ := h.do("GET", "/users/"+me+"/followings/"+target, sid); strings.TrimSpace(string(body)) != "false" {
		t.Fatalf("expected false before following, got %s", body)
	}
	if code, _, _ := h.do("PUT", "/me/followings/"+target, sid); code != 204 {
		t.Fatalf("follow = %d", code)
	}
	if _, body, _ := h.do("GET", "/users/"+me+"/followings/"+target, sid); strings.TrimSpace(string(body)) != "true" {
		t.Fatalf("expected true after following, got %s", body)
	}
	if code, _, _ := h.do("DELETE", "/me/followings/"+target, sid); code != 204 {
		t.Fatalf("unfollow = %d", code)
	}
}

func TestURNValidationBlocksPathInjection(t *testing.T) {
	h := newHarness(t)
	sid := h.signIn()
	before := len(h.sc.apiCalls)
	for _, p := range []string{
		"/likes/tracks/soundcloud%3Atracks%3A1%2F..%2F..%2Fme",
		"/likes/tracks/evil",
		"/tracks/soundcloud%3Ausers%3A1/stream",
	} {
		method := "POST"
		if strings.HasPrefix(p, "/tracks") {
			method = "GET"
		}
		if code, _, _ := h.do(method, p, sid); code != 400 && code != 404 {
			t.Errorf("%s = %d, want 400/404", p, code)
		}
	}
	if len(h.sc.apiCalls) != before {
		t.Fatalf("invalid URNs must never reach SoundCloud, calls: %v", h.sc.apiCalls[before:])
	}
}

func TestStreamRedirectsToSignedCDNAndHonoursQuality(t *testing.T) {
	h := newHarness(t)
	sid := h.signIn()

	code, _, hdr := h.do("GET", "/tracks/soundcloud%3Atracks%3A55/stream?hq=true&quality=hq", sid)
	if code != 302 || hdr.Get("Location") != "https://cf-hls-media.example.test/signed/high.m3u8?sig=abc" {
		t.Fatalf("hq stream = %d Location=%q", code, hdr.Get("Location"))
	}
	code, _, hdr = h.do("GET", "/tracks/soundcloud%3Atracks%3A55/stream?quality=sq", sid)
	if code != 302 || hdr.Get("Location") != "https://cdn.example.test/low.m3u8" {
		t.Fatalf("sq stream = %d Location=%q", code, hdr.Get("Location"))
	}
}

func TestStreamPreviewOnlyTrackIsNotServed(t *testing.T) {
	h := newHarness(t)
	sid := h.signIn()
	code, body, _ := h.do("GET", "/tracks/soundcloud%3Atracks%3A404/stream?quality=hq", sid)
	if code != 404 || !strings.Contains(string(body), "no_full_stream") {
		t.Fatalf("preview-only track = %d %s", code, body)
	}
}

func TestProactiveRefreshRotatesSingleUseRefreshToken(t *testing.T) {
	h := newHarness(t)
	h.sc.expiresIn = 30 // inside the 60s refresh skew, so the very next call must refresh
	sid := h.signIn()
	h.sc.expiresIn = 3600

	if code, _, _ := h.do("GET", "/me", sid); code != 200 {
		t.Fatalf("/me after proactive refresh = %d", code)
	}
	if h.sc.refreshCalls != 1 {
		t.Fatalf("refresh calls = %d, want 1", h.sc.refreshCalls)
	}
	// The rotated refresh token was stored, so a later refresh keeps working.
	sess, _ := h.st.GetSession(sid)
	if _, ref, _ := sess.Tokens(); ref != h.sc.currentRef {
		t.Fatalf("stored refresh token %q != upstream %q", ref, h.sc.currentRef)
	}
}

func TestRetriesOnceAfter401WithRefreshedToken(t *testing.T) {
	h := newHarness(t)
	sid := h.signIn()
	h.sc.staleOnce = true // upstream rejects the first call even though our token looked valid

	if code, _, _ := h.do("GET", "/me", sid); code != 200 {
		t.Fatalf("/me = %d, want 200 after a transparent refresh+retry", code)
	}
	if h.sc.refreshCalls != 1 {
		t.Fatalf("refresh calls = %d, want 1", h.sc.refreshCalls)
	}
}

func TestRevokedRefreshTokenEndsSession(t *testing.T) {
	h := newHarness(t)
	h.sc.expiresIn = 30
	sid := h.signIn()
	h.sc.revokeRefresh = true

	code, body, _ := h.do("GET", "/me", sid)
	if code != 401 || !strings.Contains(string(body), "session_revoked") {
		t.Fatalf("/me = %d %s", code, body)
	}
	if code, body, _ := h.do("GET", "/me", sid); code != 401 || !strings.Contains(string(body), "invalid_session") {
		t.Fatalf("session should be gone: %d %s", code, body)
	}
}

func TestLogoutDeletesSession(t *testing.T) {
	h := newHarness(t)
	sid := h.signIn()
	if code, _, _ := h.do("POST", "/auth/logout", sid); code != 204 {
		t.Fatalf("logout = %d", code)
	}
	if code, _, _ := h.do("GET", "/me", sid); code != 401 {
		t.Fatalf("/me after logout = %d", code)
	}
}

func TestSessionRateLimitAndHealthz(t *testing.T) {
	h := newHarness(t)
	sid := h.signIn()
	limited := false
	for i := 0; i < 400 && !limited; i++ {
		if code, _, hdr := h.do("GET", "/me", sid); code == 429 {
			limited = hdr.Get("Retry-After") != ""
		}
	}
	if !limited {
		t.Fatal("expected the per-session limiter to engage with a Retry-After header")
	}
	if code, body, _ := h.do("GET", "/healthz", ""); code != 200 || !strings.Contains(string(body), `"ok"`) {
		t.Fatalf("healthz = %d %s", code, body)
	}
}

func TestCredentialsNeverSentToForeignHost(t *testing.T) {
	h := newHarness(t)
	sid := h.signIn()
	sess, _ := h.st.GetSession(sid)
	_, err := h.srvClientDo(sess, "https://evil.example.test/steal")
	if err == nil {
		t.Fatal("client must refuse non-SoundCloud hosts")
	}
}

// srvClientDo drives the SoundCloud client directly (white-box helper for the SSRF guard).
func (h *harness) srvClientDo(s *store.Session, rawURL string) (*http.Response, error) {
	c, _ := soundcloud.New(soundcloud.Config{
		ClientID: "cid", ClientSecret: "csecret", RedirectURI: "x",
		AuthBase: h.sc.ts.URL, APIBase: h.sc.ts.URL,
	}, h.st)
	return c.Do(httptest.NewRequest("GET", "/", nil).Context(), s, soundcloud.Request{Method: "GET", URL: rawURL})
}
