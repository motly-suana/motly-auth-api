# motly-auth-api

Máy chủ OAuth 2.1 (PKCE) và trang web cho [MotlySCL](https://github.com/motly-suana/MotlySCL), viết bằng **Go thuần thư viện chuẩn** (`net/http`, không phụ thuộc thư viện ngoài), đang chạy tại [`motlysuana.org`](https://motlysuana.org).

[English](README.md) · [Tiếng Việt](README.vi.md) · [Trang chủ](https://motlysuana.org) · [Quyền riêng tư](PRIVACY.md) · [Điều khoản](TERMS.md) · [MotlySCL](https://github.com/motly-suana/MotlySCL) · [Bảo mật](https://github.com/motly-suana/MotlySCL/blob/main/SECURITY.md)

[![As seen on Open Source Alternatives](https://www.opensourcealternatives.to/badge-osa.svg)](https://www.opensourcealternatives.to)

## Chức năng chính

- **Giữ `SC_CLIENT_SECRET` ở server:** Xử lý đăng nhập SoundCloud OAuth 2.1 + PKCE, tự động xoay vòng refresh token dùng một lần và cung cấp proxy đọc chỉ-đọc cho thư viện, bảng tin, Discover (`selections` / `system-playlists` / `play-history`) thay cho ứng dụng desktop.
- **Không proxy luồng âm thanh:** `GET /tracks/{urn}/stream` chọn luồng nhạc đầy đủ phù hợp theo tài khoản, chặn các clip nghe thử 30 giây và trả `302` chuyển hướng thẳng về CDN của SoundCloud.
- **Lưu phiên mã hóa bền vững:** Mã hóa phiên bằng AES-256-GCM vào `/data/sessions.enc` (tương thích Volume trên Railway / Fly.io / Docker — tự xử lý quyền thư mục `/data` rồi hạ xuống `nonroot`), hỗ trợ thêm Upstash Redis cho host không có ổ đĩa.
- **Không thư viện ngoài:** Chỉ dùng Go stdlib (`CGO_ENABLED=0`), nhúng sẵn trang giới thiệu (`/`), script cài đặt CLI (`/install.sh`, `/install.ps1`) và giới hạn tần suất theo IP/phiên.

## Chuẩn bị App SoundCloud

1. Vào [SoundCloud Your Apps](https://soundcloud.com/you/apps).
2. Đặt **Redirect URI** là `https://<domain-cua-ban>/auth/callback` (ví dụ `https://motlysuana.org/auth/callback`).
3. Lấy `Client ID` và `Client Secret`.

## Hướng dẫn Deploy

Chỉ cần **2 biến môi trường bắt buộc** (`PORT=8080`, `PUBLIC_BASE_URL`, `SESSION_TTL_DAYS=90`, `TRUST_PROXY=false` và tự nhận `/data` đã có sẵn mặc định):

- `SC_CLIENT_ID`
- `SC_CLIENT_SECRET`

**Giữ phiên đăng nhập qua mỗi lần deploy:**
- **Host có Volume (Railway / Fly.io / Docker / VPS):** Gắn Volume vào `/data` để tự động lưu `sessions.enc`.
- **Host không có ổ đĩa (Render Free / Koyeb):** Thêm `UPSTASH_REDIS_REST_URL` và `UPSTASH_REDIS_REST_TOKEN`.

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
# Điền SC_CLIENT_ID, SC_CLIENT_SECRET, PUBLIC_BASE_URL, SESSION_SECRET
docker compose up -d --build
```

Đặt Caddy, Nginx hoặc Cloudflare Tunnel trước cổng `8080` để bật HTTPS.

### Kiểm thử cục bộ

```bash
gofmt -l .
go vet ./...
go test -race -count=1 ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o motly-auth-api ./cmd/server
```

## Giấy phép

Phát hành theo **[AGPL-3.0-only](LICENSE)**. Xem thêm **[Quyền riêng tư](PRIVACY.md)** và **[Điều khoản Dịch vụ](TERMS.md)**.
