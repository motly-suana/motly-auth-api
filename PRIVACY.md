# Privacy Policy (`motly-auth-api` & `motlysuana.org`)

[English](#english) · [Tiếng Việt](#tiếng-việt) · [Terms of Use](TERMS.md) · [MotlySCL Privacy Policy](https://github.com/motly-suana/MotlySCL/blob/main/PRIVACY.md) · [Security Policy](https://github.com/motly-suana/MotlySCL/blob/main/SECURITY.md) · [Web Page (`motlysuana.org/privacy`)](https://motlysuana.org/privacy)

**Last Updated:** December 7, 2026  
**Service / Repository:** `motly-auth-api` (`https://motlysuana.org`)  
**Maintainer:** Motlysuana (GPL-3.0 Open Source)

This Privacy Policy describes how the public **Motly Auth API** gateway (`https://motlysuana.org`) — and the open-source Go software powering it ([`motly-suana/motly-auth-api`](https://github.com/motly-suana/motly-auth-api)) — handles data when used by desktop clients such as **[MotlySCL](https://github.com/motly-suana/MotlySCL)** or visited in a web browser.

---

<a id="english"></a>
## 1. Data Minimization Principles

- **Zero analytics, ads, or tracking cookies:** Neither the REST API nor the landing site sets advertising/tracking cookies or third-party analytics beacons. The web portal uses browser `localStorage` (`motly_lang`) solely to remember your display language preference (`en`, `vi`, `de`, `ru`, `es`, or `zh-CN`) when selected.
- **No sensitive data in server logs (`internal/httpapi/middleware.go`):** Server logs record **only** the HTTP method, URL path, response status code, and request duration (`ms`). **URL query strings (which carry OAuth `code` / `state`), `x-session-id` headers, and SoundCloud access/refresh tokens are NEVER written to logs.**
- **Zero audio proxying:** `GET /tracks/{urn}/stream` resolves SoundCloud's signed CDN link and returns HTTP `302 Found`. Audio files never pass through `motlysuana.org`.
- **No local plaintext credential storage (desktop client):** On Windows, `config.json` tokens are sealed with **Windows DPAPI** (`CryptProtectData`); on Linux, credentials use **Secret Service** (`org.motlysuana.MotlySCL`) with automatic **ChaCha20-Poly1305** (`local:v1:` + `0o600` `secrets.key`) fallback when no Secret Service daemon is available (zero plaintext disk fallback); on macOS, credentials use **ChaCha20-Poly1305** (`ring`, `local:v1:`) keyed by `0o600` `secrets.key` in `~/Library/Application Support/org.motlysuana.MotlySCL/` (temporary key/plaintext buffers volatile-zeroized after use, avoiding repeated ad-hoc Keychain dialogs).

## 2. Data Processed & Stored

1. **Pending PKCE Sign-In Requests (`/auth/login`, `/auth/callback`, `/auth/login/status`):**
   - Stores a temporary `code_verifier`, `state`, and terminal status encrypted with **AES-256-GCM** (in memory and, if configured by the server operator, Upstash Redis) for up to `LOGIN_TTL_MINUTES` (default `10` minutes).
2. **Authenticated Sessions (`/auth/callback`, `/me*`, `/tracks*`, `/likes*`):**
   - Exchanges the one-time SoundCloud OAuth code using server credentials (`SC_CLIENT_ID`, `SC_CLIENT_SECRET`) and stores your SoundCloud OAuth `access_token`, single-use `refresh_token`, and expiry timestamps mapped to a random opaque `session_id`.
   - All session records are **sealed at rest with AES-256-GCM** (random per-record nonce) inside `sessions.enc` (and optionally synced encrypted to Upstash Redis over HTTPS when `UPSTASH_REDIS_REST_URL` is configured).
   - Sessions do not include your SoundCloud password and are validated strictly against SoundCloud endpoints configured in `SC_API_BASE_URL` / `SC_AUTH_BASE_URL` (SSRF protection).
3. **Abuse Protection (`internal/ratelimit`, `clientIP`):**
   - Client IP addresses derived from connection headers (`TRUST_PROXY`) are kept **ephemerally in server RAM only** inside memory-bounded token buckets to rate-limit `/auth/login`, `/auth/login/status`, and per-session bursts. They are not persisted into `/data/sessions.enc`.
4. **Public Showcase Portal (`/`, `/privacy`, `/terms`, `/healthz`):**
   - `/healthz` exposes only aggregate session/login counts (zero user IDs or tokens) for uptime/status inspection. Strict security headers (`X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `X-Content-Type-Options: nosniff`, and Content Security Policy) apply on every route.

## 3. Retention, Deletion & User Control

- **Immediate Revocation (`POST /auth/logout`):** Calling `/auth/logout` with `x-session-id` immediately deletes your session and encrypted OAuth tokens from RAM, pending disk snapshot, and remote Redis (if enabled).
- **Inactivity Expiry (`SESSION_TTL_DAYS`):** Sessions remain valid up to `SESSION_TTL_DAYS` (`3650` days default on `motlysuana.org`) unless revoked earlier or manually purged.
- **Revoke via SoundCloud:** You can revoke app permissions anytime at [SoundCloud Connected Apps](https://soundcloud.com/settings/connections).
- **Self-Hosting Option:** Because `motly-auth-api` is 100% open source under GPL-3.0, you may self-host your own private instance on Docker/Fly.io and retain total control over `/data` and logs.

## 4. Security & Contact

Do not post vulnerabilities publicly. Report security or privacy concerns confidentially via **[GitHub Private Security Advisories](https://github.com/motly-suana/MotlySCL/security/advisories/new)** (also documented in [`SECURITY.md`](https://github.com/motly-suana/MotlySCL/blob/main/SECURITY.md)).

---

<a id="tiếng-việt"></a>
## Tóm tắt Tiếng Việt (Chính sách Quyền riêng tư `motly-auth-api`)

1. **Không quảng cáo, không analytics, không log nhạy cảm:**
   - Cổng OAuth `motlysuana.org` (`motly-auth-api`) không đặt cookie theo dõi. Nhật ký server chỉ lưu phương thức HTTP, đường dẫn, mã HTTP và thời gian phản hồi (`ms`); **tuyệt đối không ghi log query string (`code`/`state`), header `x-session-id` hay token SoundCloud**.
   - Phát nhạc qua `GET /tracks/{urn}/stream` chỉ trả **HTTP `302 Found`** trỏ thẳng về CDN SoundCloud; dữ liệu âm thanh không đi qua `motlysuana.org`.
   - **Bảo vệ token trên desktop:** Windows mã hóa bằng **Windows DPAPI**; Linux lưu trong **Secret Service** (`org.motlysuana.MotlySCL`) và tự động chuyển dự phòng sang **ChaCha20-Poly1305** (`local:v1:` + `secrets.key` `0o600`) khi chưa có Secret Service (không bao giờ lưu plaintext); macOS mã hóa **ChaCha20-Poly1305** (`local:v1:`) bằng file khóa `secrets.key` quyền `0o600` đặt cạnh `config.json` tại `~/Library/Application Support/org.motlysuana.MotlySCL/` (xóa đệm RAM bằng volatile write và bỏ qua Keychain để tránh pop-up lặp lại).
2. **Dữ liệu lưu trữ & mã hóa:**
   - Lúc đăng nhập PKCE, mã tạm chỉ tồn tại tối đa `LOGIN_TTL_MINUTES` (mặc định 10 phút).
   - Phiên đăng nhập lưu `access_token` và `refresh_token` được **mã hóa AES-256-GCM** (trong `/data/sessions.enc` và tùy chọn Upstash Redis mã hóa qua HTTPS nếu operator cấu hình), gắn với `session_id` ngẫu nhiên (tối đa `SESSION_TTL_DAYS = 3650` ngày nếu không đăng xuất).
   - IP client chỉ giữ tạm thời trong RAM để chống spam (`ratelimit`), không lưu vĩnh viễn cùng dữ liệu phiên.
3. **Xóa dữ liệu & Tự chủ:**
   - Bấm Sign Out trong app (gọi `POST /auth/logout`) sẽ **xóa ngay lập tức** phiên và token trên server. Bạn cũng có thể thu hồi quyền tại [SoundCloud Connected Apps](https://soundcloud.com/settings/connections) hoặc tự host `motly-auth-api` theo giấy phép GPL-3.0.
4. **Báo cáo bảo mật mật:** Gửi qua **[GitHub Private Security Advisories](https://github.com/motly-suana/MotlySCL/security/advisories/new)**.
