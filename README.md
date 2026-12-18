# motly-auth-api

A small Go (`net/http`, zero external dependencies) SoundCloud OAuth 2.1 (PKCE) server and web portal for [MotlySCL](https://github.com/motly-suana/MotlySCL), live at [`motlysuana.org`](https://motlysuana.org).

[English](README.md) · [Tiếng Việt](README.vi.md) · [Website](https://motlysuana.org) · [Privacy](PRIVACY.md) · [Terms](TERMS.md) · [MotlySCL](https://github.com/motly-suana/MotlySCL) · [Security](https://github.com/motly-suana/MotlySCL/blob/main/SECURITY.md)

[![As seen on Open Source Alternatives](https://www.opensourcealternatives.to/badge-osa.svg)](https://www.opensourcealternatives.to)

## What It Does

- **Keeps `SC_CLIENT_SECRET` off the desktop app:** Handles the SoundCloud OAuth 2.1 + PKCE callback and single-use refresh token rotation on the server.
- **No audio proxying:** `GET /tracks/{urn}/stream` resolves the best available stream for the user's account, rejects 30-second preview clips, and returns an HTTP `302` redirect straight to SoundCloud's CDN.
- **Encrypted sessions that survive restarts:** Seals sessions with AES-256-GCM to `/data/sessions.enc` (works with Railway/Fly/Docker volumes — automatically fixes root-mounted volume ownership before dropping to `nonroot`) and optionally syncs to Upstash Redis on diskless hosts.
- **Zero external dependencies:** Pure Go standard library (`CGO_ENABLED=0`), embedded landing page (`/`), CLI install scripts (`/install.sh`, `/install.ps1`), and per-IP/session rate limits.

## Endpoints

| Endpoint | Method | Auth | Purpose |
| :--- | :--- | :--- | :--- |
| `/` | `GET` | None | Embedded landing page (`motlysuana.org`) |
| `/install.sh`, `/install.ps1` | `GET` | None | Official CLI install scripts (checks `SHA256SUMS.txt`) |
| `/privacy`, `/terms`, `/code-signing` | `GET` | None | Privacy Policy, Terms of Use & Code signing policy |
| `/healthz` | `GET` | None | Health, session count, and storage status |
| `/auth/login` | `GET` | IP Limit | Returns `{ url, loginRequestId }` for browser consent |
| `/auth/callback` | `GET` | PKCE State | Exchanges `code` + `code_verifier` for tokens |
| `/auth/login/status` | `GET` | One-shot ID | Poll `?id=...` -> `{ status, session_id, error }` |
| `/auth/logout` | `POST` | `x-session-id` | Deletes server-side session |
| `/me` | `GET` | `x-session-id` | Signed-in SoundCloud profile & plan |
| `/me/likes/tracks`, `/me/likes/playlists`, `/me/playlists` | `GET` | `x-session-id` | Paginated library endpoints |
| `/me/feed/tracks`, `/me/followings/tracks` | `GET` | `x-session-id` | Paginated following feed (uploads + reposts) |
| `/discover/selections` | `GET` | `x-session-id` | SoundCloud Web Discover & Made For You shelves (via public Web `client_id`) |
| `/discover/system-playlists/{urn}` | `GET` | `x-session-id` | Hydrates allowlisted Made For You system playlists |
| `/discover/play-history` | `GET` | `x-session-id` | Authenticated recent play history for cross-device Discover sync |
| `/likes/tracks/{urn}` | `POST` / `DELETE` | `x-session-id` | Like / unlike track |
| `/me/followings/{urn}` | `PUT` / `DELETE` | `x-session-id` | Follow / unfollow user |
| `/users/{me}/followings/{urn}` | `GET` | `x-session-id` | Follow state (`true` / `false`) |
| `/tracks`, `/tracks/{urn}` | `GET` | `x-session-id` | Authenticated track metadata (single or batch up to 50 IDs) |
| `/tracks/{urn}/stream` | `GET` | `x-session-id` | Redirects (`302`) to playable CDN URL |

## SoundCloud App Setup

1. Open [SoundCloud Your Apps](https://soundcloud.com/you/apps).
2. Set **Redirect URI** to `https://<your-domain>/auth/callback` (e.g. `https://motlysuana.org/auth/callback`).
3. Copy your `Client ID` and `Client Secret`.

## Deploying

Only **2 environment variables** are required (sensible defaults are built in for `PORT=8080`, `PUBLIC_BASE_URL`, `SESSION_TTL_DAYS=90`, `TRUST_PROXY=false`, and `/data` auto-detection):

- `SC_CLIENT_ID`
- `SC_CLIENT_SECRET`

**Persisting sessions across deploys:**
- **With a volume (Railway / Fly.io / Docker / VPS):** Mount a persistent volume at `/data`. The server saves encrypted `sessions.enc` there automatically.
- **Without disk (Render Free / Koyeb):** Set `UPSTASH_REDIS_REST_URL` and `UPSTASH_REDIS_REST_TOKEN`.

### Fly.io

```bash
fly launch --no-deploy
fly volumes create motly_data --size 1 --region sin
fly secrets set SC_CLIENT_ID=your_client_id SC_CLIENT_SECRET=your_client_secret
fly deploy
```

### Docker Compose

```bash
cp .env.example .env
# Fill in SC_CLIENT_ID, SC_CLIENT_SECRET, PUBLIC_BASE_URL, SESSION_SECRET
docker compose up -d --build
```

Put Caddy, Nginx, or Cloudflare Tunnel in front of port `8080` for HTTPS.

### Local Tests & Build

```bash
gofmt -l .
go vet ./...
go test -race -count=1 ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o motly-auth-api ./cmd/server
```

## License

Released under **[AGPL-3.0-only](LICENSE)**. See also **[Privacy Policy](PRIVACY.md)** and **[Terms of Service](TERMS.md)**.
