# Agent Instructions

## Toolchain & Commands
Use **Go 1.24+** stdlib (`net/http`, zero external framework dependencies):
- Package test: `go test -race -count=1 ./internal/<pkg>`
- Full test suite: `go test -race -count=1 ./...`
- Static check: `go vet ./...`
- Build: `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o motly-auth-api ./cmd/server`

## Architecture
Keep packages modular (`cmd/server`, `internal/config`, `internal/pkce`, `internal/store`, `internal/soundcloud`, `internal/ratelimit`, `internal/httpapi`, `internal/web`). Split distinct concerns cleanly by file.

## Mandatory Update Sync
For every API, auth, security, persistence, or website update:
1. Update `README.md` and `README.vi.md`.
2. Update embedded website (`internal/web/index.html`, `internal/web/assets/*` serving `motlysuana.org`) and verify `go test -race ./...`.
3. Cross-check and update `motly-suana/MotlySCL` (`SECURITY.md`, `README.md`, `README.vi.md`) whenever auth privacy or client-facing behavior changes.

## Commit Attribution
Author all commits strictly as `Motlysuana`. Never add AI `Co-Authored-By:` trailers.
