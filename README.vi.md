# motly-auth-api

Backend OAuth 2.1 (PKCE) & API Gateway cho SoundCloud viết bằng **Golang thuần stdlib** (`net/http`, 0 thư viện ngoài), tối ưu tài nguyên để chạy trên các gói free tier và tương thích sẵn với MotlySCL.

[English](README.md) · [Tiếng Việt](README.vi.md) · [Trang chủ](https://motlysuana.org) · [Quyền riêng tư (`PRIVACY.md`)](PRIVACY.md) · [Điều khoản (`TERMS.md`)](TERMS.md) · [MotlySCL App](https://github.com/motly-suana/MotlySCL) · [Chính sách Bảo mật](https://github.com/motly-suana/MotlySCL/blob/main/SECURITY.md)

[![As seen on Open Source Alternatives](https://www.opensourcealternatives.to/badge-osa.svg)](https://www.opensourcealternatives.to)

## Điểm nổi bật

- **Không thư viện ngoài, cực nhẹ RAM:** Chỉ dùng Go standard library, tách module rõ ràng (`cmd/server`, `internal/config`, `internal/pkce`, `internal/store`, `internal/soundcloud`, `internal/ratelimit`, `internal/httpapi`). Biên dịch ra 1 binary tĩnh (`CGO_ENABLED=0`), chạy trong Docker với `GOMEMLIMIT=48MiB`.
- **OAuth 2.1 + PKCE & Giữ bí mật `client_secret`:** `SC_CLIENT_SECRET` chỉ nằm trên server của bạn; ứng dụng desktop chỉ gọi `GET /auth/login` để mở trang **Allow** của SoundCloud và poll `GET /auth/login/status`.
- **Tự động xoay vòng & đồng bộ Refresh Token:** Khóa per-session giúp refresh token tự động trước khi hết hạn và thử lại khi gặp `401`, đồng bộ ngay lên ổ đĩa + Upstash Redis để tránh mất phiên khi xoay vòng trên hệ thống đa máy / ngủ-thức.
- **Lọc bỏ Preview 30s & Chuỗi định dạng đầy đủ:** `GET /tracks/{urn}/stream` duyệt tuần tự các định dạng theo quyền phiên OAuth (`hls_aac_256_url` -> `hls_aac_160_url` -> `hls_aac_96_url` -> MP3 -> Opus, hỗ trợ một phần Go+ đối với các bài SoundCloud mở luồng không DRM qua OAuth), chặn clip preview 30 giây (`cf-preview-media`, `/preview/`, `/0/30/` -> trả `404 no_full_stream`), dừng ngay khi gặp `429`/`401` và trả `302 Found` thẳng tới CDN SoundCloud.
- **Phân trang đầy đủ, Trang giới thiệu nhúng, Cài đặt CLI & Bảo mật đa instance:** Bổ sung `access=playable,preview,blocked` cho Likes/Playlists, `GET /tracks/{urn}` và `GET /tracks?ids=...`, đồng bộ trạng thái đăng nhập PKCE bằng AES-256-GCM + khóa `SET NX` lên Redis, tích hợp trang web [`motlysuana.org`](https://motlysuana.org) cùng script cài nhanh `/install.sh` & `/install.ps1` (tự kiểm chứng `SHA256SUMS.txt` từ GitHub Releases) đồng bộ **MotlySCL `v1.8.1`**, validate URN/IP, chặn SSRF và giới hạn bộ nhớ rate-limiter.

## Chuẩn bị App SoundCloud

1. Vào [SoundCloud Your Apps](https://soundcloud.com/you/apps).
2. Đặt **Redirect URI** khớp chính xác `https://<domain-cua-ban>/auth/callback`, ví dụ:
   `https://motlysuana.org/auth/callback`
3. Lấy `Client ID` và `Client Secret`.

## Hướng dẫn Deploy nhanh (Tối giản biến môi trường)

Các thông số cố định đã được cấu hình sẵn trong code (`PUBLIC_BASE_URL=https://motlysuana.org`, `SESSION_TTL_DAYS=3650` [10 năm], `PORT=8080`, tự nhận diện `/data`, và tự dẫn xuất khóa AES-256-GCM an toàn nếu bạn không điền `SESSION_SECRET`).

**Trên host, bạn chỉ cần thêm đúng 2 biến bắt buộc:**

- `SC_CLIENT_ID`: Client ID từ SoundCloud.
- `SC_CLIENT_SECRET`: Client Secret từ SoundCloud.

**Giữ phiên đăng nhập lâu nhất cho người dùng:**
- **Host có ổ đĩa (Fly.io / VPS / Docker):** Mount `/data` (đã cài sẵn trong [fly.toml](fly.toml) và [docker-compose.yml](docker-compose.yml)) — file mã hóa `sessions.enc` giữ nguyên sau mỗi lần restart.
- **Host free không có ổ cứng (Render Free / Koyeb):** Thêm `UPSTASH_REDIS_REST_URL` và `UPSTASH_REDIS_REST_TOKEN` (gói miễn phí của Upstash, gọi thẳng HTTPS REST). Mỗi lần đăng nhập hoặc xoay vòng refresh token dùng-một-lần sẽ được đồng bộ tức thì lên Redis để người dùng không bị văng khi container ngủ/restart.

### Deploy lên Fly.io

```bash
fly launch --no-deploy
fly volumes create motly_data --size 1 --region sin
fly secrets set \
  SC_CLIENT_ID=your_client_id \
  SC_CLIENT_SECRET=your_client_secret
fly deploy
```

### Deploy bằng Docker Compose (VPS / Render / Koyeb)

```bash
cp .env.example .env
# Điền đầy đủ SC_CLIENT_ID, SC_CLIENT_SECRET, PUBLIC_BASE_URL, SESSION_SECRET
docker compose up -d --build
```

Sau đó trỏ HTTPS (Cloudflare Tunnel, Caddy hoặc Nginx) vào cổng `8080`.

### Chạy kiểm thử cục bộ

```bash
go vet ./...
go test -race -count=1 ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o motly-auth-api ./cmd/server
```

## Giấy phép & Pháp lý

`motly-auth-api` (`Copyright (C) 2026 Motlysuana`) được phát hành theo **[Giấy phép Công cộng GNU phiên bản 3 (GPLv3)](LICENSE)**. Xem thêm **[Chính sách Quyền riêng tư (`PRIVACY.md`)](PRIVACY.md)** và **[Điều khoản Dịch vụ (`TERMS.md`)](TERMS.md)**.
