// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package soundcloud

import (
	"context"
	"crypto/sha256"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/motly-suana/motly-auth-api/internal/store"
)

type ctxCheckingRemote struct {
	mu      sync.Mutex
	blobs   map[string][]byte
	putErrs int
}

func (r *ctxCheckingRemote) Put(ctx context.Context, id string, blob []byte, _ time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		r.putErrs++
		return err
	}
	if r.blobs == nil {
		r.blobs = make(map[string][]byte)
	}
	r.blobs[id] = append([]byte(nil), blob...)
	return nil
}

func (r *ctxCheckingRemote) Get(_ context.Context, id string) ([]byte, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.blobs[id]
	return b, ok, nil
}

func (r *ctxCheckingRemote) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.blobs, id)
	return nil
}

func TestRefreshPersistsRotatedTokenEvenIfCallerContextCancels(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var authSrv *httptest.Server
	authSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/token" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"new-access","refresh_token":"new-refresh","expires_in":3600}`))
	}))
	defer authSrv.Close()

	st := store.New(10*time.Minute, 24*time.Hour)
	remote := &ctxCheckingRemote{}
	key := sha256.Sum256([]byte("test-key-32-bytes-long-0123456789"))
	st.ConfigurePersistence(key, remote)

	sess, err := st.CreateSession("expired-access", "old-refresh", -time.Minute)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	// Reset remote state so we can verify refreshLocked writes the rotated token.
	remote.mu.Lock()
	delete(remote.blobs, sess.ID)
	remote.mu.Unlock()

	sc, err := New(Config{
		ClientID:     "cid",
		ClientSecret: "csec",
		RedirectURI:  authSrv.URL + "/auth/callback",
		AuthBase:     authSrv.URL,
		APIBase:      authSrv.URL,
	}, st)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// Cancel caller ctx right as the /oauth/token response body finishes closing,
	// after SoundCloud has already rotated the single-use refresh token.
	origRT := sc.http.Transport
	sc.http.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		resp, err := origRT.RoundTrip(req)
		if err == nil && req.URL.Path == "/oauth/token" {
			resp.Body = &cancelOnCloseBody{ReadCloser: resp.Body, onClose: cancel}
		}
		return resp, err
	})

	tok, err := sc.freshToken(ctx, sess)
	if err != nil {
		t.Fatalf("freshToken: %v", err)
	}
	if tok != "new-access" {
		t.Fatalf("expected new-access, got %q", tok)
	}

	remote.mu.Lock()
	defer remote.mu.Unlock()
	if remote.putErrs != 0 {
		t.Fatalf("PersistSession failed %d times due to cancelled caller ctx", remote.putErrs)
	}
	if _, ok := remote.blobs[sess.ID]; !ok {
		t.Fatalf("expected rotated refresh token to be persisted to remote backend")
	}
}

func TestRefreshRevokedReloadsConcurrentlyRotatedSessionInsteadOfDeleting(t *testing.T) {
	key := sha256.Sum256([]byte("test-key-32-bytes-long-0123456789"))
	remote := &ctxCheckingRemote{}

	// Replica A and Replica B share the same remote backend.
	stA := store.New(10*time.Minute, 24*time.Hour)
	stA.ConfigurePersistence(key, remote)
	stB := store.New(10*time.Minute, 24*time.Hour)
	stB.ConfigurePersistence(key, remote)

	sessA, err := stA.CreateSession("stale-access", "single-use-refresh-1", -time.Minute)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	sessB, ok := stB.GetSession(sessA.ID)
	if !ok {
		t.Fatalf("Replica B did not load session from remote")
	}

	// Simulate Replica A succeeding and persisting the rotated token while Replica B's
	// /oauth/token call is in flight and gets 400 invalid_grant.
	authSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sessA.SetTokens("fresh-access-from-A", "single-use-refresh-2", time.Now().Add(time.Hour))
		_ = stA.PersistSession(context.Background(), sessA)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
	}))
	defer authSrv.Close()

	scB, err := New(Config{
		ClientID:     "cid",
		ClientSecret: "csec",
		RedirectURI:  authSrv.URL + "/auth/callback",
		AuthBase:     authSrv.URL,
		APIBase:      authSrv.URL,
	}, stB)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	tok, err := scB.freshToken(context.Background(), sessB)
	if err != nil {
		t.Fatalf("expected reload fallback instead of revocation error, got: %v", err)
	}
	if tok != "fresh-access-from-A" {
		t.Fatalf("got token %q, want fresh-access-from-A", tok)
	}
	remote.mu.Lock()
	_, stillPresent := remote.blobs[sessA.ID]
	remote.mu.Unlock()
	if !stillPresent {
		t.Fatalf("Replica B deleted Replica A's freshly rotated session from remote backend!")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type cancelOnCloseBody struct {
	io.ReadCloser
	onClose func()
}

func (b *cancelOnCloseBody) Close() error {
	err := b.ReadCloser.Close()
	if b.onClose != nil {
		b.onClose()
	}
	return err
}
