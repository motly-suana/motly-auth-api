# motly-auth-api

Backend OAuth 2.1 (PKCE) & API Gateway cho SoundCloud viết bằng **Golang thuần stdlib** (`net/http`, 0 thư viện ngoài), tối ưu tài nguyên để chạy trên các gói free tier và tương thích sẵn với MotlySCL.

[English](README.md) · [Tiếng Việt](README.vi.md)

## Điểm nổi bật

- **Không thư viện ngoài, cực nhẹ RAM:** Chỉ dùng Go standard library, tách module rõ ràng (`cmd/server`, `internal/config`, `internal/pkce`, `internal/store`, `internal/soundcloud`, `internal/ratelimit`, `internal/httpapi`). Biên dịch ra 1 binary tĩnh (`CGO_ENABLED=0`), chạy trong Docker với `GOMEMLIMIT=48MiB`.
- **OAuth 2.1 + PKCE & Giữ bí mật `client_secret`:** `SC_CLIENT_SECRET` chỉ nằm trên server của bạn; ứng dụng desktop chỉ gọi `GET /auth/login` để mở trang **Allow** của SoundCloud và poll `GET /auth/login/status`.
- **Tự động xoay vòng Refresh Token dùng-một-lần:** Khóa đồng bộ per-session giúp refresh token tự động trước khi hết hạn và tự thử lại khi gặp `401`, tránh lỗi mất phiên do SoundCloud thu hồi refresh token cũ.
- **Không tốn băng thông truyền nhạc:** Endpoint `GET /tracks/{urn}/stream` chỉ lấy link CDN đã ký của SoundCloud rồi trả `302 Found` để client tải nhạc trực tiếp từ SoundCloud CDN.
- **Bảo mật & Lưu phiên mã hóa:** Phiên đăng nhập lưu ra file `sessions.enc` mã hóa AES-256-GCM bằng `SESSION_SECRET`, kèm kiểm tra định dạng URN chống path injection, khóa SSRF host ngoài SoundCloud, rate limit theo IP và session.

## Chuẩn bị App SoundCloud

1. Vào [SoundCloud Your Apps](https://soundcloud.com/you/apps).
2. Đặt **Redirect URI** khớp chính xác `https://<domain-cua-ban>/auth/callback`, ví dụ:
   `https://motlysuana.org/auth/callback`
3. Lấy `Client ID` và `Client Secret`.

## Hướng dẫn Deploy nhanh

Các biến môi trường bắt buộc (xem mẫu tại [.env.example](.env.example)):

- `PUBLIC_BASE_URL`: Domain HTTPS công khai của server (không có `/` ở cuối), ví dụ `https://motlysuana.org`.
- `SC_CLIENT_ID`: Client ID từ SoundCloud.
- `SC_CLIENT_SECRET`: Client Secret từ SoundCloud.
- `SESSION_SECRET`: Chuỗi bí mật tối thiểu 32 ký tự (`openssl rand -hex 32`).
- `DATA_DIR`: Thư mục lưu ổ cứng bền vững (ví dụ `/data`) để người dùng không bị đăng xuất khi khởi động lại container.

### Deploy lên Fly.io

```bash
fly launch --no-deploy
fly volumes create motly_data --size 1 --region sin
fly secrets set \
  PUBLIC_BASE_URL=https://motlysuana.org \
  SC_CLIENT_ID=your_client_id \
  SC_CLIENT_SECRET=your_client_secret \
  SESSION_SECRET="$(openssl rand -hex 32)"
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

## Giấy phép

Phát hành theo [Giấy phép MIT](LICENSE).
