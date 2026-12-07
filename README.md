# motly-auth-api

Lightweight, zero-dependency pure Go (`net/http`) SoundCloud OAuth 2.1 (PKCE) & API gateway compatible with desktop clients such as MotlySCL.

[English](README.md) · [Tiếng Việt](README.vi.md) · [Website](https://motlysuana.org) · [Privacy Policy](PRIVACY.md) · [Terms of Service](TERMS.md) · [MotlySCL App](https://github.com/motly-suana/MotlySCL) · [Security Policy](https://github.com/motly-suana/MotlySCL/blob/main/SECURITY.md)

[![As seen on Open Source Alternatives](https://www.opensourcealternatives.to/badge-osa.svg)](https://www.opensourcealternatives.to)

## Features

- **Zero External Dependencies:** Pure Go standard library (`cmd/server`, `internal/config`, `internal/pkce`, `internal/store`, `internal/soundcloud`, `internal/ratelimit`, `internal/httpapi`). Compiles to a compact static binary (`CGO_ENABLED=0`) using minimal RAM (`GOMEMLIMIT=48MiB` in Docker).
- **OAuth 2.1 + PKCE & Secret Protection:** Keeps `SC_CLIENT_SECRET` strictly on the server while desktop clients launch SoundCloud's browser **Allow** consent flow (`GET /auth/login` -> `GET /auth/callback` -> `GET /auth/login/status`).
- **Single-Use Refresh Token Rotation:** Proactively refreshes expiring tokens and retries once on `401 Unauthorized` under a per-session mutex, syncing rotated tokens via disk + Upstash Redis so SoundCloud's single-use refresh tokens stay safe even across cold restarts or multiple instances.
- **Full-Track Stream Resolution & Zero Bandwidth Cost:** `GET /tracks/{urn}/stream` walks the full format priority chain (`hls_aac_256_url` -> `hls_aac_160_url` -> `hls_aac_96_url` -> MP3 -> Opus) permitted by the signed-in SoundCloud OAuth session (supports non-DRM streams and non-CENC Go+ tracks where SoundCloud's public API grants a full stream; returns `404 no_full_stream` on 30-second preview clips like `cf-preview-media` / `/0/30/`, stops cleanly on `429`/`401`, and responds with HTTP `302 Found` directly to SoundCloud's CDN).
- **Distributed Login State, Persistence & Security:** Both pending PKCE logins and sessions are AES-256-GCM sealed (`sessions.enc` + optional Upstash Redis with atomic `SET NX` locks for multi-instance login consistency), paired with `access=playable,preview,blocked` pagination, URN regex validation, SSRF host checks, `X-Frame-Options: DENY` / CSP headers, and memory-bounded IP + session rate limiters.

## API Endpoints

| Endpoint | Method | Auth | Description |
| :--- | :--- | :--- | :--- |
| `/` | `GET` | None | Embedded showcase portal for **MotlySCL `v1.8.1`** ([`motlysuana.org`](https://motlysuana.org)) &amp; gateway status |
| `/install.sh`, `/install.ps1` | `GET` | None | Official CLI installer scripts (download from GitHub Releases &amp; verify `SHA256SUMS.txt`) |
| `/privacy`, `/terms` | `GET` | None | Bilingual **Privacy Policy** &amp; **Terms of Use** pages ([`motlysuana.org/privacy`](https://motlysuana.org/privacy), [`motlysuana.org/terms`](https://motlysuana.org/terms)) |
| `/healthz` | `GET` | None | Health & live session/login counts |
| `/auth/login` | `GET` | IP Limit | Returns `{ url, loginRequestId }` for browser consent |
| `/auth/callback` | `GET` | PKCE State | Exchanges `code` + `code_verifier` for tokens |
| `/auth/login/status` | `GET` | One-shot ID | Poll `?id=...` -> `{ status, session_id, error }` |
| `/auth/logout` | `POST` | `x-session-id` | Deletes server-side session |
| `/me` | `GET` | `x-session-id` | Returns signed-in SoundCloud profile & plan |
| `/me/likes/tracks` | `GET` | `x-session-id` | Page-number wrapper (`access=playable,preview,blocked`) |
| `/me/likes/playlists` | `GET` | `x-session-id` | Page-number wrapper for liked playlists |
| `/me/playlists` | `GET` | `x-session-id` | Page-number wrapper for user playlists |
| `/likes/tracks/{urn}` | `POST` / `DELETE` | `x-session-id` | Like or unlike track (`soundcloud:tracks:<id>`) |
| `/me/followings/{urn}` | `PUT` / `DELETE` | `x-session-id` | Follow or unfollow user (`soundcloud:users:<id>`) |
| `/users/{me}/followings/{urn}` | `GET` | `x-session-id` | Returns boolean follow state (`true` / `false`) |
| `/tracks` | `GET` | `x-session-id` | Batch metadata for up to 50 IDs (`?ids=1,2`) |
| `/tracks/{urn}` | `GET` | `x-session-id` | Authenticated track metadata (`full_duration`, `access`, etc.) |
| `/tracks/{urn}/stream` | `GET` | `x-session-id` | Resolves full playable CDN URL (`302 Location`), rejects 30s previews |

## SoundCloud App Setup

1. Open [SoundCloud Your Apps](https://soundcloud.com/you/apps).
2. Set **Redirect URI** to exact origin + `/auth/callback`, for example:
   `https://motlysuana.org/auth/callback`
3. Copy your `Client ID` and `Client Secret`.

## Quick Deploy (Minimal Host Env)

Fixed defaults are already built in (`PUBLIC_BASE_URL=https://motlysuana.org`, `SESSION_TTL_DAYS=3650` [10 years], `PORT=8080`, `TRUST_PROXY=true`, `/data` auto-detection, and automatic AES-256-GCM key derivation if `SESSION_SECRET` is omitted).

**Only 2 environment variables are required on your host:**

- `SC_CLIENT_ID`: Your SoundCloud app Client ID.
- `SC_CLIENT_SECRET`: Your SoundCloud app Client Secret.

**Keeping users signed in forever (recommended):**
- **With persistent disk (Fly.io / VPS / Docker):** Mount `/data` (already configured in [fly.toml](fly.toml) and [docker-compose.yml](docker-compose.yml)) — encrypted sessions (`sessions.enc`) survive restarts automatically.
- **Diskless free hosts (Render Free / Koyeb):** Set `UPSTASH_REDIS_REST_URL` and `UPSTASH_REDIS_REST_TOKEN` (Upstash free tier, pure HTTPS REST with zero dependencies). Every login and single-use refresh token rotation syncs immediately to Redis so sessions persist across container sleep and redeploys.

### Fly.io

```bash
fly launch --no-deploy
fly volumes create motly_data --size 1 --region sin
fly secrets set \
  SC_CLIENT_ID=your_client_id \
  SC_CLIENT_SECRET=your_client_secret
fly deploy
```

### Docker Compose (VPS / Coolify / Dokploy)

```bash
cp .env.example .env
# Fill in SC_CLIENT_ID, SC_CLIENT_SECRET, PUBLIC_BASE_URL, SESSION_SECRET
docker compose up -d --build
```

Place Caddy, Nginx, or Cloudflare Tunnel in front of port `8080` to terminate TLS (`https://motlysuana.org`).

### Run & Test Locally

```bash
go vet ./...
go test -race -count=1 ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o motly-auth-api ./cmd/server
```

## License & Legal

`motly-auth-api` (`Copyright (C) 2026 Motlysuana`) is released under the **[GNU General Public License v3.0 (GPLv3)](LICENSE)**. See also **[Privacy Policy (`PRIVACY.md`)](PRIVACY.md)** and **[Terms of Service (`TERMS.md`)](TERMS.md)**.
