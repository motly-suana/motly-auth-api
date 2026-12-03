package store

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// RemoteBackend persists sealed per-session blobs on an external store so even stateless
// ephemeral hosts keep users signed in across cold restarts and sleep/wake cycles.
type RemoteBackend interface {
	Put(ctx context.Context, id string, blob []byte, ttl time.Duration) error
	Get(ctx context.Context, id string) (blob []byte, found bool, err error)
	Delete(ctx context.Context, id string) error
}

// UpstashBackend talks to Upstash Redis REST API using pure standard library net/http.
type UpstashBackend struct {
	baseURL string
	token   string
	prefix  string
	http    *http.Client
}

// NewUpstashBackend constructs an HTTP REST client for Upstash Redis.
func NewUpstashBackend(baseURL, token string) *UpstashBackend {
	return &UpstashBackend{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		prefix:  "motly:sess:",
		http:    &http.Client{Timeout: 6 * time.Second},
	}
}

func (u *UpstashBackend) key(id string) string { return u.prefix + id }

type upstashResp struct {
	Result json.RawMessage `json:"result"`
	Error  string          `json:"error"`
}

func (u *UpstashBackend) exec(ctx context.Context, cmd []string) (json.RawMessage, error) {
	payload, err := json.Marshal(cmd)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.baseURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+u.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := u.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("upstash HTTP %d", resp.StatusCode)
	}
	var out upstashResp
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	if out.Error != "" {
		return nil, errors.New(out.Error)
	}
	return out.Result, nil
}

// Put writes a base64-encoded sealed blob with TTL.
func (u *UpstashBackend) Put(ctx context.Context, id string, blob []byte, ttl time.Duration) error {
	secs := max(int(ttl.Seconds()), 60)
	encoded := base64.StdEncoding.EncodeToString(blob)
	_, err := u.exec(ctx, []string{"SET", u.key(id), encoded, "EX", strconv.Itoa(secs)})
	return err
}

// Get fetches and decodes a sealed blob by session ID.
func (u *UpstashBackend) Get(ctx context.Context, id string) ([]byte, bool, error) {
	raw, err := u.exec(ctx, []string{"GET", u.key(id)})
	if err != nil {
		return nil, false, err
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil, false, nil
	}
	var encoded string
	if err := json.Unmarshal(raw, &encoded); err != nil {
		return nil, false, err
	}
	if encoded == "" {
		return nil, false, nil
	}
	blob, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, false, err
	}
	return blob, true, nil
}

// Delete removes a session from Upstash Redis.
func (u *UpstashBackend) Delete(ctx context.Context, id string) error {
	_, err := u.exec(ctx, []string{"DEL", u.key(id)})
	return err
}
