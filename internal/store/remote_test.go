package store

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func fakeUpstashServer(t *testing.T, wantToken string) (*httptest.Server, map[string]string) {
	t.Helper()
	var mu sync.Mutex
	kv := make(map[string]string)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+wantToken {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		raw, _ := io.ReadAll(r.Body)
		var cmd []string
		if err := json.Unmarshal(raw, &cmd); err != nil || len(cmd) < 2 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch cmd[0] {
		case "SET":
			kv[cmd[1]] = cmd[2]
			_, _ = w.Write([]byte(`{"result":"OK"}`))
		case "GET":
			if val, ok := kv[cmd[1]]; ok {
				b, _ := json.Marshal(val)
				_, _ = w.Write([]byte(`{"result":` + string(b) + `}`))
			} else {
				_, _ = w.Write([]byte(`{"result":null}`))
			}
		case "DEL":
			delete(kv, cmd[1])
			_, _ = w.Write([]byte(`{"result":1}`))
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, kv
}

func TestRemoteUpstashHydratesAcrossColdRestartAndPersistsRefresh(t *testing.T) {
	srv, kv := fakeUpstashServer(t, "up-tok")
	key := [32]byte{7, 8, 9}

	st1 := New(10*time.Minute, 3650*24*time.Hour)
	st1.ConfigurePersistence(key, NewUpstashBackend(srv.URL, "up-tok"))

	sess, err := st1.CreateSession("acc-1", "ref-1", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if len(kv) != 1 {
		t.Fatalf("expected 1 remote key stored, got %d", len(kv))
	}

	// Simulate rotated refresh token persisted synchronously.
	sess.SetTokens("acc-2", "ref-2", time.Now().Add(time.Hour))
	if err := st1.PersistSession(context.Background(), sess); err != nil {
		t.Fatal(err)
	}

	// Simulate fresh stateless container after restart (empty in-memory store).
	st2 := New(10*time.Minute, 3650*24*time.Hour)
	st2.ConfigurePersistence(key, NewUpstashBackend(srv.URL, "up-tok"))

	got, ok := st2.GetSession(sess.ID)
	if !ok {
		t.Fatal("expected cold store to hydrate session from remote backend")
	}
	if acc, ref, _ := got.Tokens(); acc != "acc-2" || ref != "ref-2" {
		t.Fatalf("hydrated tokens = %q %q, want acc-2 ref-2", acc, ref)
	}

	// Wrong encryption key must refuse hydration cleanly.
	stBad := New(10*time.Minute, 24*time.Hour)
	stBad.ConfigurePersistence([32]byte{99}, NewUpstashBackend(srv.URL, "up-tok"))
	if _, ok := stBad.GetSession(sess.ID); ok {
		t.Fatal("wrong key must not hydrate remote session")
	}

	// Deletion cleans up remote storage as well.
	st2.DeleteSession(sess.ID)
	if len(kv) != 0 {
		t.Fatalf("expected remote key deleted, still has %d", len(kv))
	}
}
