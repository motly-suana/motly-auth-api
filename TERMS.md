# Terms of Service (`motly-auth-api` & `motlysuana.org`)

[English](#english) · [Tiếng Việt](#tiếng-việt) · [Privacy Policy](PRIVACY.md) · [License (AGPL-3.0)](LICENSE) · [MotlySCL Terms](https://github.com/motly-suana/MotlySCL/blob/main/TERMS.md) · [Web Page (`motlysuana.org/terms`)](https://motlysuana.org/terms)

**Last Updated:** December 13, 2026  
**Scope:** `motly-auth-api` open-source software and hosted public gateway at `https://motlysuana.org`.

By running `motly-auth-api` or accessing `https://motlysuana.org`, you agree to these Terms of Service and the [`PRIVACY.md`](PRIVACY.md) policy.

---

<a id="english"></a>
## 1. Open-Source License

`motly-auth-api` (`Copyright (C) 2026 Motlysuana`) is licensed under the **[GNU Affero General Public License v3.0 (AGPL-3.0-only)](LICENSE)** (including Section 13 network source disclosure obligations for modified server deployments). The companion desktop client **MotlySCL** remains licensed under **GPL-3.0-only**.

## 2. Independent Status & Non-Affiliation

`motly-auth-api` and `motlysuana.org` are **not affiliated with, endorsed by, sponsored by, or operated on behalf of SoundCloud Global Limited & Co. KG ("SoundCloud")**. All SoundCloud trademarks remain property of SoundCloud.

## 3. Acceptable Use & Compliance

- **SoundCloud Compliance:** You remain solely responsible for abiding by SoundCloud's Terms of Use and applicable laws when authenticating and accessing streams or user endpoints through the gateway.
- **Fair & Lawful Traffic Only:** You may not send automated scraping floods, spoofed requests, DDoS traffic, or attempts to bypass `AuthLimiter` / `StatusLimiter` / `SessionLimiter`.
- **Hosted Scope:** The gateway forwards strictly allowed SoundCloud API routes (`/me*`, `/likes/*`, `/tracks*`) with regex-validated URNs and never hosts, transcodes, or redistributes audio content.

## 4. Public Instance Availability & Changes

- **Best-Effort Free Service (No SLA):** `https://motlysuana.org` is operated without uptime guarantees. Operators may enforce rate limits, clear sessions, rotate signing/encryption secrets, upgrade, suspend abusive IPs, or shut down the public instance at any time.
- **Self-Hosting Freedom:** You are encouraged to deploy your own `motly-auth-api` instance using Docker or Fly.io if you require dedicated capacity or direct administrative ownership.

## 5. No Warranty & Limitation of Liability (AGPL-3.0)

THE SOFTWARE AND PUBLIC GATEWAY ARE PROVIDED **"AS IS"**, WITHOUT WARRANTY OF ANY KIND (EXPRESS OR IMPLIED, INCLUDING MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE, NON-INFRINGEMENT, OR UPSTREAM API CONTINUITY). IN NO EVENT SHALL THE MAINTAINERS OR CONTRIBUTORS BE LIABLE FOR DIRECT OR INDIRECT DAMAGES, SERVICE DOWNTIME, DATA LOSS, OR ACCOUNT ACTIONS TAKEN BY THIRD-PARTY PLATFORMS.

## 6. Updates & Security Reporting

Updates to these Terms are tracked in public Git history and published at `motlysuana.org/terms`. For security reports, follow [`SECURITY.md`](https://github.com/motly-suana/MotlySCL/blob/main/SECURITY.md).

---

<a id="tiếng-việt"></a>
## Tóm tắt Tiếng Việt (Điều khoản Dịch vụ `motly-auth-api`)

1. **Giấy phép AGPL-3.0-only:** Mã nguồn `motly-auth-api` phát hành theo **[GNU Affero GPL v3.0 (AGPL-3.0-only)](LICENSE)** (mọi bản chỉnh sửa chạy làm dịch vụ mạng đều phải công khai mã nguồn theo Điều 13); ứng dụng desktop `MotlySCL` vẫn giữ nguyên giấy phép **GPL-3.0-only**.
2. **Không liên kết SoundCloud:** `motly-auth-api` / `motlysuana.org` là dự án mã nguồn mở độc lập, không trực thuộc hay được bảo trợ bởi SoundCloud.
3. **Quy tắc sử dụng hợp lệ:** Người dùng tự chịu trách nhiệm tuân thủ Điều khoản SoundCloud và pháp luật bản quyền; nghiêm cấm spam, cào dữ liệu tự động, vượt rate-limit hoặc tấn công dịch vụ. Gateway chỉ chuyển tiếp các route SoundCloud hợp lệ và không lưu trữ/phát tán file nhạc.
4. **Dịch vụ miễn phí không SLA:** `https://motlysuana.org` vận hành theo khả năng tốt nhất, có thể giới hạn tốc độ, dọn phiên hoặc ngừng hoạt động bất kỳ lúc nào (người dùng có thể tự host bản riêng bằng Docker/Fly.io).
5. **Miễn trừ bảo đảm & trách nhiệm ("AS IS" theo AGPL-3.0):** Cung cấp nguyên trạng không bảo đảm, tác giả không chịu trách nhiệm đối với thiệt hại gián tiếp, gián đoạn dịch vụ hoặc thay đổi từ phía SoundCloud.
6. **Cập nhật & Liên hệ:** Xem cập nhật trong Git / [`motlysuana.org/terms`](https://motlysuana.org/terms); báo cáo bảo mật tại [`SECURITY.md`](https://github.com/motly-suana/MotlySCL/blob/main/SECURITY.md).
