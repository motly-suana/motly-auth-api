(() => {
  const dict = {
    en: {
      skip: "Skip to content",
      nav_bench: "Benchmarks",
      nav_showcase: "Showcase",
      nav_arch: "Architecture",
      nav_download: "Download",
      nav_contrib: "Contributors",
      nav_faq: "FAQ",
      nav_home: "Home",
      nav_privacy: "Privacy Policy",
      nav_terms: "Terms of Use",
      nav_cta: "Get v1.8.1",
      hero_chip: "MotlySCL v1.8.1 (Windows, Linux & macOS) live",
      hero_title: "SoundCloud, without the browser.",
      hero_lead:
        "MotlySCL is a pure Native Rust SoundCloud desktop app for Windows, Linux & macOS \u2014 featuring Wi-Fi Speakers (Google Cast & DLNA), Discord Rich Presence, 14 modular performance toggles, non-DRM Go+ HQ (256kbps AAC/Opus/AES-128 HLS) streaming, 30s official previews for Widevine CENC tracks, 10-band EQ, DPAPI / Secret Service / ChaCha20-Poly1305 credential protection, and a 2.0\u20138 MB tray footprint.",
      cta_download: "Download (.exe / AppImage / .dmg)",
      cta_repo: "MotlySCL on GitHub",
      cta_api_repo: "Gateway API Source",
      hero_meta:
        "GPL-3.0 (MIT attribution) \u00b7 Pure Rust OpenGL & Go stdlib \u00b7 Zero Electron \u00b7 Zero WebView2",
      stats_heading: "Key measurements",
      stat_tray: "RAM in system tray (0% CPU)",
      stat_play: "RAM with window open (under 90 MB)",
      stat_exe: "Windows .exe (AppImage 9.02 MiB \u00b7 macOS .dmg 11.26 MiB)",
      stat_audio: "AAC 256k \u00b7 Opus \u00b7 HLS Audio",
      stats_note:
        "RAM & CPU captured via Windows Task Manager on a Windows 11 Pro PC (v1.6.0 captures); v1.8.1 builds ship leaner Windows MSVC .exe (10.47 MiB), PipeWire-safe Linux x86_64 AppImage (9.02 MiB, GLIBC 2.30+), and macOS 11+ Universal .dmg / .zip (11.26 MiB / 10.47 MiB) with OS mmap fonts, macOS App Nap playback fix, persistent history/library cache, Discord Rich Presence, 14 Ultra-Lite toggles, and published SHA256SUMS.txt.",
      bench_eyebrow: "Benchmarks",
      bench_title: "Measured memory, not browser bloat.",
      bench_lede:
        "Built directly on winit, glutin, egui_glow, and rodio with zero Chromium or WebView2 processes. When minimized to the tray, GPU artwork and buffers are released and the Windows working set is trimmed.",
      bench_caption: "MotlySCL resource usage compared against browser-based players",
      col_metric: "Metric",
      col_motly: "MotlySCL (v1.8.1)",
      col_web: "SoundCloud Web (Browser Tab)",
      col_electron: "Electron / WebView2 Wrappers",
      row_tray: "RAM (Minimized to Tray)",
      val_tray: "2.0\u20138 MB (0% CPU)",
      web_tray: "Browser process stays resident",
      elec_tray: "Chromium / WebView2 background runtime",
      row_play: "RAM (Open Window / Playback)",
      val_play: "< 90 MB (35\u201385 MB typical)",
      web_play: "Full browser tab + JS VM + media stack",
      elec_play: "Embedded Chromium renderer + audio process",
      row_dl: "Download Size",
      val_dl: "10.47 MiB (.exe) \u00b7 9.02 MiB (AppImage) \u00b7 11.26 MiB (.dmg)",
      web_dl: "Browser installation required",
      elec_dl: "Full runtime installer",
      row_disk: "Installed Disk Footprint",
      val_disk: "10.47 MiB (.exe) / 9.02 MiB (AppImage) / 10.47 MiB (.zip)",
      web_disk: "Browser binary + profile cache",
      elec_disk: "Bundled runtime + web assets",
      row_browser: "Embedded Web Browser",
      val_browser: "No (Pure Rust OpenGL)",
      web_browser: "Yes",
      elec_browser: "Yes",
      cap_tray: "Windows 11 Pro PC \u00b7 Minimized to System Tray: 5.2 MB capture (2.0\u20138 MB typical) \u00b7 0% CPU",
      cap_play: "Windows 11 Pro PC \u00b7 Playback Snapshot: 35.2 MB RAM \u00b7 < 90 MB open window",
      show_eyebrow: "Interface & Features",
      show_title: "Liquid Glass desktop workspace.",
      show_lede:
        "Discover charts, 3rd-party Playlist Importer, Synced LRCLib Lyrics, Quick Audio Controls, verified artist profiles, 10-band RBJ biquad equalizer, and bilingual English / Vietnamese UI.",
      tab_all: "6-View Showcase",
      tab_lib: "Liked Tracks",
      tab_disc: "Discover",
      tab_imp: "Import Playlist",
      tab_np: "Now Playing",
      tab_lyr: "Synced Lyrics",
      tab_prof: "Artist Profiles",
      tab_eq: "10-Band EQ",
      feat1_t: "Discover Charts, Radio & Go+ Audio",
      feat1_p:
        "Browse Trending / Top 50 charts across 11 genres, spin Related Tracks Radio, and play MP3, pure-Rust Opus, AES-128 HLS, and non-DRM Go+ HQ (256kbps AAC). Widevine DRM tracks play official 30s previews with a PREVIEW 30S badge.",
      feat2_t: "AutoMix Beat-Sync, Loudness & Wi-Fi Speakers",
      feat2_p:
        "Equal-power Crossfade & AutoMix BPM matching, -14 dBFS Normalization, A\u2013B Loop, Sleep Timer, WSOLA Speed (0.50x\u20132.00x), live Opus Pitch Shift, plus Google Cast & DLNA Wi-Fi Speakers (0 heap RAM & 0 background sockets when idle, suspending local audio sink while casting).",
      feat3_t: "Playlist Importer & Flexible Auth",
      feat3_p:
        "Import public playlists from Spotify, Apple Music, Deezer, Tidal, Amazon Music, Resso or CSV with SSRF-guarded redirects; sign in via 1-click Browser OAuth, Firefox/Zen cookie import, or manual oauth_token.",
      feat4_t: "10-Band EQ & 6 Themes (OLED Black)",
      feat4_p:
        "Real-time 31 Hz\u201316 kHz RBJ biquad equalizer with Auto-Headroom and custom saved presets, paired with Liquid Glass, OLED Pitch Black, Midnight Navy, Nord Arctic, Ros\u00e9 Pine, and Flat Minimal themes.",
      feat5_t: "Overlays, History, URLs & Lyrics",
      feat5_p:
        "Quick Audio Popover, Slide-Out Queue & Recently Played Drawer (50 tracks locally), right-click Play Next / reorder, Direct SoundCloud URL paste (Ctrl+V), 72-bar waveform seekbar, Shortcuts modal (?), LRCLib lyrics & Miniplayer (Ctrl+M).",
      feat6_t: "Zero-Spin Tray & 14 Modular Performance Toggles",
      feat6_p:
        "ControlFlow::Wait keeps tray idle at 2.0\u20138 MB RAM (0% CPU) with idle sink auto-suspend, Condvar playback watcher, minimize deep sleep, 1-shot 0-byte HEAD release check, and 14 independent Ultra-Lite switches (separating EQ, Speed/Pitch, AutoMix, Discover, Radio, Cast, Discord Rich Presence, and more).",
      arch_eyebrow: "Under the Hood",
      arch_title: "What is motlysuana.org?",
      arch_lede:
        "You are visiting the primary OAuth 2.1 (PKCE) & API gateway built in pure Go stdlib (net/http) with zero third-party Go dependencies. Audio bytes never pass through this server \u2014 stream requests 302-redirect directly to SoundCloud's CDN.",
      arch_client_p:
        "Standalone OpenGL native UI (winit + glutin + egui_glow) for Windows, Linux, and macOS paired with rodio/symphonia and rustls. Connects directly to SoundCloud (oauth_token), or uses motlysuana.org for 1-click browser sign-in.",
      arch_sec_link: "Read Security Policy (SECURITY.md) \u2192",
      arch_privacy_link: "Privacy Policy \u2192",
      arch_terms_link: "Terms of Use \u2192",
      arch_api_p:
        "Seals OAuth tokens at rest with AES-256-GCM (random nonce), never logs tokens or query strings, revokes immediately on POST /auth/logout, enforces strict SSRF allowlists, and 302-redirects streams straight to SoundCloud CDNs.",
      dl_title: "Download MotlySCL v1.8.1",
      dl_sub: "Portable Windows x64 MSVC (.exe), Linux x86_64 AppImage (GLIBC 2.30+ \u00b7 PipeWire/ALSA safe) & macOS 11+ Universal (.dmg / .zip) \u00b7 Includes Discord Rich Presence \u00b7 No installer required",
      dl_btn: "Download Latest Release",
      dl_vt_win: "SHA-256 v1.8.1 (Windows .exe)",
      dl_vt_linux: "SHA-256 v1.8.1 (Linux AppImage)",
      dl_vt_macos: "SHA-256 v1.8.1 (macOS .dmg)",
      dl_all: "View All Releases & SHA256",
      dl_sec: "Security Policy",
      page_title: "MotlySCL \u2014 Native Rust SoundCloud Client & Motly Auth Gateway",
      privacy_title: "Privacy Policy \u2014 MotlySCL & Motly Auth Gateway",
      terms_title: "Terms of Use \u2014 MotlySCL & Motly Auth Gateway",
      legal_eyebrow: "Transparency & Compliance",
      privacy_h1: "Privacy Policy",
      terms_h1: "Terms of Use & Service",
      legal_updated: "Last Updated: December 7, 2026 \u00b7 Applies to MotlySCL & motlysuana.org (motly-auth-api)",
      cli_cap: "CLI Install · SHA-256 Verified",
      cli_win_note: "Installs verified motly-scl.exe → %LOCALAPPDATA%\\Programs\\MotlySCL",
      cli_mac_note: "Installs verified Universal app → /Applications/MotlySCL.app",
      cli_linux_note: "Installs verified AppImage → ~/.local/bin/motly-scl",
      build_cap: "Build natively from source (Cargo / macOS Universal script)",
      copy_btn: "Copy",
      copied_short: "Copied",
      copy_failed: "Copy failed",
      copied: "Copied command to clipboard.",
      contrib_eyebrow: "Open Source Community",
      contrib_title: "Star History & Contributors",
      contrib_lede:
        "Built in the open under GPL-3.0. Every merged pull request keeps full author commit attribution and is credited here alongside our GitHub Star History and Contributors graph.",
      themes_strip_label: "6 Native Themes:",
      star_title: "GitHub Star History",
      star_sub: "Live growth chart for motly-suana/MotlySCL — cached server-side with zero third-party browser tracking.",
      star_label: "Stars",
      fork_label: "Forks",
      star_cta: "Star on GitHub →",
      contrib_role_owner: "Creator & Maintainer",
      contrib_owner_p:
        "Designed and architected MotlySCL's zero-spin OpenGL engine, audio seek/HLS decoder pipeline, Windows DPAPI hardening, on-demand font/memory optimization, and the open-source Go OAuth 2.1 gateway (motly-auth-api).",
      contrib_role_core: "Contributor \u00b7 v1.7.5",
      contrib_bnh_p:
        "Ported MotlySCL to native Linux x86_64 AppImage (MPRIS D-Bus, ksni tray, Secret Service credential slots, embedded Noto Sans), added custom EQ presets, and resolved 20 audio, queue, config, and security audit findings.",
      contrib_role_pr2: "Contributor \u00b7 PR #2",
      contrib_dusk_p:
        "Contributed Discover charts & Related Radio, 6 themes (OLED Pitch Black), Speed & Pitch Shift DSP, Synced LRCLib lyrics, Floating Miniplayer, 3rd-party Playlist Importer, and 8-way Win32 resize controls.",
      contrib_role_pr5: "Contributor \u00b7 PR #5 & #7",
      contrib_jvneczko_p:
        "Ported MotlySCL to native macOS universal .app (NSStatusItem menu bar & background playback, MPNowPlayingInfoCenter / MPRemoteCommandCenter media controls, Dock/Window menu integration) and hardened Keychain-free ChaCha20-Poly1305 credential migration & legacy config scrubbing.",
      contrib_role_i4: "Contributor \u00b7 Issue #4",
      contrib_ra1n_p:
        "Reported & isolated Linux Fedora 45 PipeWire master-volume routing, Chrome audio contention recovery, and duplicate instance/tray window fixes shipped in v1.7.10.",
      contrib_role_pr10: "Contributor \u00b7 PR #10",
      contrib_taha_p:
        "Implemented contextual Arabic text shaping & Unicode bidirectional (RTL/mixed-script) layout across desktop labels, lyrics copy preservation, and a bundled Arabic-only Noto Sans Arabic subset.",
      faq_title: "Frequently asked questions.",
      q1_t: "Why does motlysuana.org exist?",
      q1_b:
        "motlysuana.org is the official OAuth 2.1 + PKCE gateway (motly-auth-api) for MotlySCL. It lets users authorize SoundCloud safely inside their own browser with 1 click while keeping SoundCloud app secrets off desktop binaries.",
      q2_t: "Is MotlySCL free and open source?",
      q2_b:
        "Yes. MotlySCL is open source under GPLv3 (preserving original MIT notices for adapted foundations from LazerProOk1/soundcloud_mod). motly-auth-api is also open source under GPLv3 so anyone can self-host or audit it.",
      q3_t: "Do I need a paid SoundCloud subscription to listen?",
      q3_b:
        "No. You can play public SoundCloud tracks right away without signing in. Signing in syncs your library and supports non-DRM Go+ HQ streams (256kbps/160kbps AAC). However, Go+ catalog locked with Widevine/PlayReady CENC DRM requires a browser CDM, so MotlySCL plays SoundCloud's 30s official preview with a PREVIEW 30S badge.",
      q4_t: "Why is RAM usage under 90 MB (2.0\u20138 MB in tray)?",
      q4_b:
        "Instead of shipping Chromium or WebView2, MotlySCL renders directly via Rust OpenGL (egui_glow), streams audio with rodio/symphonia, loads heavy CJK/Emoji fallback fonts lazily only on demand, releases GPU textures, artwork channels, search/discover lists, and optional fonts on minimize, skips swap buffers when occluded, and trims OS memory (Win32 K32EmptyWorkingSet, Linux malloc_trim, macOS malloc_zone_pressure_relief) when parked in the tray/menu bar. Settings -> Performance provides Ultra-Lite Mode plus 14 independent switches (Backdrop, Artwork mode, CJK fonts, EQ, Speed/Pitch, Crossfade/AutoMix, Normalization, Discover, Radio, Lyrics, Miniplayer, Importer, Wi-Fi Speakers, and Discord Rich Presence) so disabled modules run zero background tasks and hold zero buffers.",
      q5_t: "Does motlysuana.org log or read my token? What about Privacy & Security?",
      q5_b:
        "No. motly-auth-api is 100% open source (GPL-3.0): it never logs tokens or query strings, seals refresh tokens at rest with AES-256-GCM, deletes sessions server-side on POST /auth/logout, and returns HTTP 302 directly to SoundCloud CDNs. Optional Synced Lyrics (https://lrclib.net), Playlist Importer (SSRF-guarded hosts, 2 MiB cap), 1-shot HEAD update check, Discord Rich Presence (local IPC only, zero sockets when disabled), and LAN-only Wi-Fi Speakers (mDNS/SSDP only when opened, RFC1918 LAN speakers only, 128-bit token HTTP relay, 0 SoundCloud auth headers sent to speakers) maintain strict isolation; history stays local, secrets use Windows DPAPI, Linux Secret Service, or macOS ChaCha20-Poly1305 (0600 secrets.key), and builds enforce Cargo.lock (--locked).",
      q6_t: "What is planned next on the Roadmap to v2.0?",
      q6_b:
        "v1.7.5 shipped Windows DPAPI, MSVC builds, PREVIEW 30S, and Linux AppImage; v1.7.6\u2013v1.7.8 added Discover/Radio, 6 themes, WSOLA Speed/Pitch DSP, LRCLib lyrics, Miniplayer, Importer, and AutoMix; v1.7.9\u2013v1.7.10 added zero-RAM-idle Wi-Fi Speakers, Fedora 45 PipeWire-ALSA master volume routing, cross-app audio contention recovery, WASAPI friendly endpoint names, and cross-platform single-instance activation. v1.8.0\u2013v1.8.1 ship prebuilt macOS 11+ Universal .dmg/.zip bundles (PR #5 & #7) with App Nap background playback hardening, Discord Rich Presence, 14 Performance toggles, read-only OS mmap fonts (zero embedded default font bloat), persistent guest/signed-in history & local library cache, Linux ChaCha20-Poly1305 fallback keystore, relative upload age, artwork CDN fallbacks, and audio/Cast/Discord concurrency hardening \u2014 with native .deb/.rpm packages and an optional GPU visualizer next on Roadmap v2.0.",
      footer_tag: "Pure Rust SoundCloud client & OAuth gateway",
      footer_fine:
        "Independent open-source software by Motlysuana; not affiliated with, endorsed, or sponsored by SoundCloud Global Limited & Co. KG. \"SoundCloud\" is used strictly to describe service compatibility. Bundled Rust dependency notices & LazerProOk1/soundcloud_mod attribution are in THIRD_PARTY_NOTICES.md.",
      gateway_ok: "Go \u00b7 Live ({sessions} sessions)",
      gateway_offline: "Go \u00b7 OAuth Gateway"
    },
    vi: {
      skip: "Chuy\u1ec3n t\u1edbi n\u1ed9i dung ch\u00ednh",
      nav_bench: "\u0110o RAM",
      nav_showcase: "Giao di\u1ec7n",
      nav_arch: "Ki\u1ebfn tr\u00fac",
      nav_download: "T\u1ea3i v\u1ec1",
      nav_contrib: "\u0110\u00f3ng g\u00f3p",
      nav_faq: "H\u1ecfi \u0111\u00e1p",
      nav_home: "Trang ch\u1ee7",
      nav_privacy: "Quy\u1ec1n ri\u00eang t\u01b0",
      nav_terms: "\u0110i\u1ec1u kho\u1ea3n s\u1eed d\u1ee5ng",
      nav_cta: "T\u1ea3i v1.8.1",
      hero_chip: "MotlySCL v1.8.1 (Windows, Linux & macOS) \u0111\u00e3 ph\u00e1t h\u00e0nh",
      hero_title: "SoundCloud, kh\u00f4ng c\u1ea7n tr\u00ecnh duy\u1ec7t.",
      hero_lead:
        "MotlySCL l\u00e0 tr\u00ecnh nghe nh\u1ea1c SoundCloud thu\u1ea7n Native Rust cho Windows, Linux & macOS \u2014 h\u1ed7 tr\u1ee3 Loa Wi-Fi (Google Cast & DLNA), Discord Rich Presence, 14 c\u00f4ng t\u1eafc hi\u1ec7u n\u0103ng \u0111\u1ed9c l\u1eadp, nh\u1ea1c th\u01b0\u1eddng & Go+ HQ 256kbps kh\u00f4ng DRM, Equalizer 10 d\u1ea3i, m\u00e3 h\u00f3a DPAPI / Secret Service / ChaCha20-Poly1305 v\u1edbi m\u1ee9c RAM ch\u1ec9 2.0\u20138 MB khi \u1ea9n khay.",
      cta_download: "T\u1ea3i v\u1ec1 (.exe / AppImage / .dmg)",
      cta_repo: "Source MotlySCL",
      cta_api_repo: "Source Gateway API",
      hero_meta:
        "GPL-3.0 (k\u00e8m th\u00f4ng b\u00e1o MIT g\u1ed1c) \u00b7 Thu\u1ea7n Rust OpenGL & Go stdlib \u00b7 Kh\u00f4ng Electron \u00b7 Kh\u00f4ng WebView2",
      stats_heading: "Th\u00f4ng s\u1ed1 \u0111o \u0111\u1ea1c th\u1ef1c t\u1ebf",
      stat_tray: "RAM khi \u1ea9n khay h\u1ec7 th\u1ed1ng (0% CPU)",
      stat_play: "RAM khi m\u1edf c\u1eeda s\u1ed5 (d\u01b0\u1edbi 90 MB)",
      stat_exe: ".exe Windows (AppImage 9.02 MiB \u00b7 macOS .dmg 11.26 MiB)",
      stat_audio: "AAC 256k \u00b7 Opus \u00b7 HLS Audio",
      stats_note:
        "M\u1ee9c RAM & CPU \u0111\u01b0\u1ee3c \u0111o b\u1eb1ng Windows Task Manager tr\u00ean Windows 11 Pro PC (b\u1ea3n v1.6.0); b\u1ea3n v1.8.1 g\u1ecdn h\u01a1n v\u1edbi Windows MSVC .exe (10.47 MiB), Linux x86_64 AppImage (9.02 MiB, GLIBC 2.30+) v\u00e0 macOS 11+ Universal .dmg / .zip (11.26 MiB / 10.47 MiB) k\u00e8m font OS mmap, v\u00e1 ph\u00e1t nh\u1ea1c n\u1ec1n macOS App Nap, l\u01b0u l\u1ecbch s\u1eed/th\u01b0 vi\u1ec7n c\u1ee5c b\u1ed9, Discord Rich Presence, 14 c\u00f4ng t\u1eafc Si\u00eau nh\u1eb9 v\u00e0 SHA256SUMS.txt.",
      bench_eyebrow: "\u0110o \u0111\u1ea1c t\u00e0i nguy\u00ean",
      bench_title: "Ti\u1ebft ki\u1ec7m RAM th\u1ef1c s\u1ef1, n\u00f3i kh\u00f4ng v\u1edbi nh\u00e2n web.",
      bench_lede:
        "Vi\u1ebft tr\u1ef1c ti\u1ebfp tr\u00ean winit, glutin, egui_glow v\u00e0 rodio, lo\u1ea1i b\u1ecf ho\u00e0n to\u00e0n Chromium l\u1eabn WebView2. Khi thu xu\u1ed1ng khay h\u1ec7 th\u1ed1ng, app x\u1ea3 texture GPU v\u00e0 thu h\u1ed3i working set Windows.",
      bench_caption: "So s\u00e1nh m\u1ee9c chi\u1ebfm t\u00e0i nguy\u00ean c\u1ee7a MotlySCL",
      col_metric: "Ti\u00eau ch\u00ed",
      col_motly: "MotlySCL (v1.8.1)",
      col_web: "SoundCloud Web (Tab tr\u00ecnh duy\u1ec7t)",
      col_electron: "App Electron / WebView2",
      row_tray: "RAM (\u1ea8n khay h\u1ec7 th\u1ed1ng)",
      val_tray: "2.0\u20138 MB (0% CPU)",
      web_tray: "Ti\u1ebfn tr\u00ecnh tr\u00ecnh duy\u1ec7t v\u1eabn th\u01b0\u1eddng tr\u1ef1c",
      elec_tray: "Runtime Chromium / WebView2 v\u1eabn ch\u1ea1y n\u1ec1n",
      row_play: "RAM (M\u1edf c\u1eeda s\u1ed5 / Ph\u00e1t nh\u1ea1c)",
      val_play: "< 90 MB (th\u01b0\u1eddng 35\u201385 MB)",
      web_play: "Nguy\u00ean tab web + JS VM + media stack",
      elec_play: "Tr\u00ecnh duy\u1ec7t nh\u00fang + ti\u1ebfn tr\u00ecnh \u00e2m thanh",
      row_dl: "Dung l\u01b0\u1ee3ng t\u1ea3i xu\u1ed1ng",
      val_dl: "10.47 MiB (.exe) \u00b7 9.02 MiB (AppImage) \u00b7 11.26 MiB (.dmg)",
      web_dl: "C\u1ea7n c\u00e0i tr\u00ecnh duy\u1ec7t",
      elec_dl: "B\u1ed9 c\u00e0i k\u00e8m runtime \u0111\u1ea7y \u0111\u0129a",
      row_disk: "Dung l\u01b0\u1ee3ng tr\u00ean \u1ed5 \u0111\u0129a",
      val_disk: "10.47 MiB (.exe) / 9.02 MiB (AppImage) / 10.47 MiB (.zip)",
      web_disk: "B\u1ed9 c\u00e0i tr\u00ecnh duy\u1ec7t + cache",
      elec_disk: "Runtime + t\u00e0i nguy\u00ean web \u0111\u00f3ng g\u00f3i",
      row_browser: "Ch\u1ea1y nh\u00e2n tr\u00ecnh duy\u1ec7t b\u00ean trong",
      val_browser: "Kh\u00f4ng (Thu\u1ea7n Rust OpenGL)",
      web_browser: "C\u00f3",
      elec_browser: "C\u00f3",
      cap_tray: "Windows 11 Pro PC \u00b7 \u1ea8n khay h\u1ec7 th\u1ed1ng: \u1ea3nh ch\u1ee5p 5.2 MB (th\u01b0\u1eddng 2.0\u20138 MB) \u00b7 0% CPU",
      cap_play: "Windows 11 Pro PC \u00b7 \u1ea2nh ch\u1ee5p ph\u00e1t nh\u1ea1c: 35.2 MB RAM \u00b7 < 90 MB khi m\u1edf c\u1eeda s\u1ed5",
      show_eyebrow: "Giao di\u1ec7n & T\u00ednh n\u0103ng",
      show_title: "Kh\u00f4ng gian Liquid Glass m\u01b0\u1ee3t m\u00e0.",
      show_lede:
        "Trang Kh\u00e1m ph\u00e1, Nh\u1eadp Playlist \u0111a n\u1ec1n t\u1ea3ng, L\u1eddi b\u00e0i h\u00e1t \u0111\u1ed3ng b\u1ed9 LRCLib, B\u1ea3ng \u00c2m thanh nhanh, H\u1ed3 s\u01a1 Ngh\u1ec7 s\u0129 x\u00e1c minh, Equalizer 10 d\u1ea3i v\u00e0 giao di\u1ec7n song ng\u1eef Anh / Vi\u1ec7t.",
      tab_all: "T\u1ed5ng h\u1ee3p 6 g\u00f3c",
      tab_lib: "Th\u01b0 vi\u1ec7n & Likes",
      tab_disc: "Kh\u00e1m ph\u00e1",
      tab_imp: "Nh\u1eadp Playlist",
      tab_np: "Now Playing",
      tab_lyr: "L\u1eddi b\u00e0i h\u00e1t",
      tab_prof: "H\u1ed3 s\u01a1 Ngh\u1ec7 s\u0129",
      tab_eq: "Equalizer 10 d\u1ea3i",
      feat1_t: "Kh\u00e1m ph\u00e1, Radio & \u00c2m thanh Go+",
      feat1_p:
        "Xem b\u1ea3ng x\u1ebfp h\u1ea1ng Th\u1ecbnh h\u00e0nh / Top 50 theo 11 th\u1ec3 lo\u1ea1i, b\u1eadt Radio b\u00e0i t\u01b0\u01a1ng t\u1ef1 v\u00e0 nghe MP3, Opus, AES-128 HLS c\u00f9ng Go+ HQ 256kbps AAC kh\u00f4ng DRM (b\u00e0i kh\u00f3a Widevine ph\u00e1t th\u1eed 30s k\u00e8m nh\u00e3n PREVIEW 30S).",
      feat2_t: "AutoMix C\u0103n nh\u1ecbp, C\u00e2n b\u1eb1ng & Loa Wi-Fi",
      feat2_p:
        "Chuy\u1ec3n b\u00e0i Crossfade & AutoMix BPM, C\u00e2n b\u1eb1ng \u00e2m l\u01b0\u1ee3ng -14 dBFS, l\u1eb7p A\u2013B, Sleep Timer, T\u1ed1c \u0111\u1ed9 WSOLA & Cao \u0111\u1ed9 Opus, c\u00f9ng k\u1ebft n\u1ed1i Loa Wi-Fi Google Cast & DLNA (0 RAM/socket khi r\u1ea3nh, t\u1ea1m ngh\u1ec9 sink tr\u00ean m\u00e1y khi cast).",
      feat3_t: "Nh\u1eadp Playlist & \u0110a \u0111\u0103ng nh\u1eadp",
      feat3_p:
        "Nh\u1eadp playlist c\u00f4ng khai t\u1eeb Spotify, Apple Music, Deezer, Tidal, Amazon Music, Resso ho\u1eb7c CSV c\u00f3 ch\u1eb7n redirect SSRF; \u0111\u0103ng nh\u1eadp OAuth 1-click, cookie Firefox/Zen hay oauth_token.",
      feat4_t: "Equalizer 10 d\u1ea3i & 6 Theme (OLED \u0110en)",
      feat4_p:
        "B\u1ed9 l\u1ecdc RBJ 31 Hz\u201316 kHz c\u00f3 Auto-Headroom ch\u1ed1ng r\u00e8 v\u00e0 preset t\u1ef1 l\u01b0u, c\u00f9ng 6 b\u1ed9 giao di\u1ec7n g\u1ed3m Liquid Glass, OLED Pitch Black, Midnight Navy, Nord Arctic, Ros\u00e9 Pine v\u00e0 Flat Minimal.",
      feat5_t: "Popover N\u1ed5i, L\u1ecbch s\u1eed, Link th\u1eb3ng & Lyrics",
      feat5_p:
        "B\u1ea3ng \u00c2m thanh nhanh, Ng\u0103n k\u00e9o H\u00e0ng \u0111\u1ee3i & 50 b\u00e0i g\u1ea7n \u0111\u00e2y, chu\u1ed9t ph\u1ea3i Ph\u00e1t ti\u1ebfp theo / \u0111\u1ea9y h\u00e0ng \u0111\u1ee3i, d\u00e1n link SoundCloud (Ctrl+V), thanh s\u00f3ng \u00e2m 72 c\u1ed9t, b\u1ea3ng Ph\u00edm t\u1eaft (?), Lyric LRCLib & Miniplayer (Ctrl+M).",
      feat6_t: "Khay 0% CPU & 14 C\u00f4ng t\u1eafc Hi\u1ec7u n\u0103ng \u0110\u1ed9c l\u1eadp",
      feat6_p:
        "ControlFlow::Wait gi\u1eef RAM \u1ea9n khay 2.0\u20138 MB (0% CPU) k\u00e8m t\u1ef1 ng\u1eaft sink khi r\u1ea3nh, check c\u1eadp nh\u1eadt 1 l\u1ea7n (HEAD 0-byte) v\u00e0 14 c\u00f4ng t\u1eafc Si\u00eau nh\u1eb9 b\u1eadt/t\u1eaft \u0111\u1ed9c l\u1eadp (t\u00e1ch ri\u00eang EQ, Speed/Pitch, AutoMix, Kh\u00e1m ph\u00e1, Radio, Loa Wi-Fi, Discord Rich Presence...).",
      arch_eyebrow: "C\u01a1 ch\u1ebf ho\u1ea1t \u0111\u1ed9ng",
      arch_title: "motlysuana.org l\u00e0 trang g\u00ec?",
      arch_lede:
        "B\u1ea1n \u0111ang truy c\u1eadp c\u1ed5ng OAuth 2.1 (PKCE) & API Gateway ch\u00ednh ch\u1ee7 vi\u1ebft b\u1eb1ng Go thu\u1ea7n stdlib (net/http, kh\u00f4ng th\u01b0 vi\u1ec7n ngo\u00e0i). D\u1eef li\u1ec7u nh\u1ea1c kh\u00f4ng bao gi\u1edd \u0111i qua server n\u00e0y \u2014 request stream ch\u1ec9 tr\u1ea3 302 tr\u1ef1c ti\u1ebfp v\u1ec1 CDN SoundCloud.",
      arch_client_p:
        "\u1ee8ng d\u1ee5ng desktop OpenGL \u0111\u1ed9c l\u1eadp (winit + glutin + egui_glow) cho Windows, Linux & macOS k\u1ebft h\u1ee3p rodio/symphonia v\u00e0 rustls. K\u1ebft n\u1ed1i th\u1eb3ng t\u1edbi SoundCloud (oauth_token), ho\u1eb7c qua motlysuana.org khi \u0111\u0103ng nh\u1eadp 1-click.",
      arch_sec_link: "\u0110\u1ecdc Ch\u00ednh s\u00e1ch B\u1ea3o m\u1eadt (SECURITY.md) \u2192",
      arch_privacy_link: "Ch\u00ednh s\u00e1ch Quy\u1ec1n ri\u00eang t\u01b0 \u2192",
      arch_terms_link: "\u0110i\u1ec1u kho\u1ea3n S\u1eed d\u1ee5ng \u2192",
      arch_api_p:
        "M\u00e3 h\u00f3a OAuth token b\u1eb1ng AES-256-GCM (nonce ng\u1eabu nhi\u00ean), kh\u00f4ng bao gi\u1edd ghi log token/query string, x\u00f3a phi\u00ean ngay khi POST /auth/logout, ch\u1eb7n SSRF v\u00e0 tr\u1ea3 HTTP 302 th\u1eb3ng t\u1edbi CDN SoundCloud.",
      dl_title: "T\u1ea3i MotlySCL v1.8.1",
      dl_sub: "B\u1ea3n portable Windows x64 MSVC (.exe), Linux x86_64 AppImage (GLIBC 2.30+ \u00b7 Chu\u1ea9n PipeWire/ALSA) & macOS 11+ Universal (.dmg / .zip) \u00b7 K\u00e8m Discord Rich Presence \u00b7 Kh\u00f4ng c\u1ea7n c\u00e0i \u0111\u1eb7t",
      dl_btn: "T\u1ea3i b\u1ea3n ph\u00e1t h\u00e0nh m\u1edbi nh\u1ea5t",
      dl_vt_win: "SHA-256 v1.8.1 (Windows .exe)",
      dl_vt_linux: "SHA-256 v1.8.1 (Linux AppImage)",
      dl_vt_macos: "SHA-256 v1.8.1 (macOS .dmg)",
      dl_all: "Xem t\u1ea5t c\u1ea3 b\u1ea3n ph\u00e1t h\u00e0nh & SHA256",
      dl_sec: "Ch\u00ednh s\u00e1ch B\u1ea3o m\u1eadt",
      page_title: "MotlySCL \u2014 Tr\u00ecnh nghe nh\u1ea1c SoundCloud thu\u1ea7n Rust & C\u1ed5ng OAuth",
      privacy_title: "Ch\u00ednh s\u00e1ch Quy\u1ec1n ri\u00eang t\u01b0 \u2014 MotlySCL & C\u1ed5ng OAuth",
      terms_title: "\u0110i\u1ec1u kho\u1ea3n S\u1eed d\u1ee5ng \u2014 MotlySCL & C\u1ed5ng OAuth",
      legal_eyebrow: "Minh b\u1ea1ch & Tu\u00e2n th\u1ee7",
      privacy_h1: "Ch\u00ednh s\u00e1ch Quy\u1ec1n ri\u00eang t\u01b0",
      terms_h1: "\u0110i\u1ec1u kho\u1ea3n S\u1eed d\u1ee5ng & D\u1ecbch v\u1ee5",
      legal_updated: "C\u1eadp nh\u1eadt: 07/12/2026 \u00b7 \u00c1p d\u1ee5ng cho MotlySCL & motlysuana.org (motly-auth-api)",
      cli_cap: "C\u00e0i qua CLI \u00b7 T\u1ef1 ki\u1ec3m tra SHA-256",
      cli_win_note: "C\u00e0i motly-scl.exe \u0111\u00e3 x\u00e1c minh \u2192 %LOCALAPPDATA%\\Programs\\MotlySCL",
      cli_mac_note: "C\u00e0i \u1ee9ng d\u1ee5ng Universal \u2192 /Applications/MotlySCL.app",
      cli_linux_note: "C\u00e0i AppImage \u0111\u00e3 x\u00e1c minh \u2192 ~/.local/bin/motly-scl",
      build_cap: "T\u1ef1 bi\u00ean d\u1ecbch t\u1eeb m\u00e3 ngu\u1ed3n (Cargo / script macOS Universal)",
      copy_btn: "Sao ch\u00e9p",
      copied_short: "\u0110\u00e3 ch\u00e9p",
      copy_failed: "L\u1ed7i sao ch\u00e9p",
      copied: "\u0110\u00e3 sao ch\u00e9p l\u1ec7nh.",
      contrib_eyebrow: "C\u1ed9ng \u0111\u1ed3ng M\u00e3 ngu\u1ed3n m\u1edf",
      contrib_title: "L\u1ecbch s\u1eed Sao & \u0110\u00f3ng g\u00f3p",
      contrib_lede:
        "Ph\u00e1t tri\u1ec3n c\u00f4ng khai theo gi\u1ea5y ph\u00e9p GPL-3.0. M\u1ecdi Pull Request \u0111\u01b0\u1ee3c g\u1ed9p \u0111\u1ec1u gi\u1eef nguy\u00ean t\u00e1c gi\u1ea3 commit v\u00e0 \u0111\u01b0\u1ee3c ghi nh\u1eadn tr\u1ef1c ti\u1ebfp t\u1ea1i \u0111\u00e2y c\u00f9ng bi\u1ec3u \u0111\u1ed3 GitHub Star History v\u00e0 Contributors.",
      themes_strip_label: "6 Giao di\u1ec7n g\u1ed1c:",
      star_title: "Bi\u1ec3u \u0111\u1ed3 Sao GitHub (Star History)",
      star_sub: "Bi\u1ec3u \u0111\u1ed3 t\u0103ng tr\u01b0\u1edfng c\u1ee7a motly-suana/MotlySCL \u2014 cache ngay t\u1ea1i server, kh\u00f4ng theo d\u00f5i b\u00ean th\u1ee9 ba tr\u00ean tr\u00ecnh duy\u1ec7t.",
      star_label: "Sao",
      fork_label: "Fork",
      star_cta: "T\u1eb7ng sao GitHub \u2192",
      contrib_role_owner: "T\u00e1c gi\u1ea3 & Duy tr\u00ec ch\u00ednh",
      contrib_owner_p:
        "Thi\u1ebft k\u1ebf v\u00e0 x\u00e2y d\u1ef1ng engine OpenGL kh\u00f4ng quay v\u00f2ng CPU, lu\u1ed3ng decode/tua HLS, m\u00e3 h\u00f3a Windows DPAPI, t\u1ed1i \u01b0u RAM/font theo nhu c\u1ea7u v\u00e0 c\u1ed5ng OAuth 2.1 Go (motly-auth-api).",
      contrib_role_core: "Ng\u01b0\u1eddi \u0111\u00f3ng g\u00f3p \u00b7 v1.7.5",
      contrib_bnh_p:
        "\u0110\u01b0a MotlySCL l\u00ean Linux x86_64 AppImage (MPRIS D-Bus, khay ksni, l\u01b0u Secret Service theo slot, nh\u00fang Noto Sans), th\u00eam custom EQ presets v\u00e0 x\u1eed l\u00fd 20 l\u1ed7i audio, h\u00e0ng \u0111\u1ee3i, c\u1ea5u h\u00ecnh v\u00e0 b\u1ea3o m\u1eadt.",
      contrib_role_pr2: "Ng\u01b0\u1eddi \u0111\u00f3ng g\u00f3p \u00b7 PR #2",
      contrib_dusk_p:
        "\u0110\u00f3ng g\u00f3p trang Kh\u00e1m ph\u00e1 & Radio, 6 Theme (OLED \u0110en s\u00e2u), Speed & Pitch DSP, L\u1eddi b\u00e0i h\u00e1t LRCLib, Miniplayer n\u1ed5i, Nh\u1eadp Playlist \u0111a n\u1ec1n t\u1ea3ng v\u00e0 resize c\u1eeda s\u1ed5 Win32 8 h\u01b0\u1edbng.",
      contrib_role_pr5: "Ng\u01b0\u1eddi \u0111\u00f3ng g\u00f3p \u00b7 PR #5 & #7",
      contrib_jvneczko_p:
        "\u0110\u01b0a MotlySCL l\u00ean macOS Universal .app (menu bar NSStatusItem & ph\u00e1t n\u1ec1n, ph\u00edm media MPNowPlayingInfoCenter / MPRemoteCommandCenter, t\u00edch h\u1ee3p Dock/Window menu) v\u00e0 gia c\u1ed1 c\u01a1 ch\u1ebf di tr\u00fa/d\u1ecdn token plaintext c\u0169 cho kho ChaCha20-Poly1305 kh\u00f4ng c\u1ea7n Keychain.",
      contrib_role_i4: "Ng\u01b0\u1eddi \u0111\u00f3ng g\u00f3p \u00b7 Issue #4",
      contrib_ra1n_p:
        "B\u00e1o c\u00e1o & khoanh v\u00f9ng l\u1ed7i \u00e2m l\u01b0\u1ee3ng t\u1ed5ng PipeWire tr\u00ean Fedora 45, xung \u0111\u1ed9t audio Chrome/YouTube v\u00e0 m\u1edf tr\u00f9ng c\u1eeda s\u1ed5/khay h\u1ec7 th\u1ed1ng \u0111\u01b0\u1ee3c x\u1eed l\u00fd trong v1.7.10.",
      contrib_role_pr10: "Ng\u01b0\u1eddi \u0111\u00f3ng g\u00f3p \u00b7 PR #10",
      contrib_taha_p:
        "S\u1eeda hi\u1ec3n th\u1ecb ch\u1eef \u1ea2 R\u1eadp (n\u1ed1i n\u00e9t ng\u1eef c\u1ea3nh & b\u1ed1 c\u1ee5c 2 chi\u1ec1u Unicode Bidi RTL/LTR) tr\u00ean to\u00e0n b\u1ed9 nh\u00e3n giao di\u1ec7n, gi\u1eef nguy\u00ean th\u1ee9 t\u1ef1 g\u1ed1c khi sao ch\u00e9p l\u1eddi b\u00e0i h\u00e1t v\u00e0 nh\u00fang font subset Noto Sans Arabic.",
      faq_title: "C\u00e2u h\u1ecfi th\u01b0\u1eddng g\u1eb7p.",
      q1_t: "T\u1ea1i sao l\u1ea1i c\u00f3 t\u00ean mi\u1ec1n motlysuana.org?",
      q1_b:
        "motlysuana.org l\u00e0 m\u00e1y ch\u1ee7 OAuth 2.1 + PKCE ch\u00ednh th\u1ee9c (motly-auth-api) c\u1ee7a MotlySCL, gi\u00fap ng\u01b0\u1eddi d\u00f9ng \u0111\u0103ng nh\u1eadp SoundCloud an to\u00e0n ngay tr\u00ean tr\u00ecnh duy\u1ec7t ch\u1ec9 v\u1edbi 1 c\u00fa b\u1ea5m m\u00e0 kh\u00f4ng l\u1ed9 secret v\u00e0o app desktop.",
      q2_t: "MotlySCL c\u00f3 mi\u1ec5n ph\u00ed v\u00e0 m\u00e3 ngu\u1ed3n m\u1edf kh\u00f4ng?",
      q2_b:
        "C\u00f3. MotlySCL m\u1edf ngu\u1ed3n theo gi\u1ea5y ph\u00e9p GPLv3 (gi\u1eef nguy\u00ean th\u00f4ng b\u00e1o MIT c\u1ee7a t\u00e1c gi\u1ea3 g\u1ed1c LazerProOk1/soundcloud_mod). C\u1ea3 motly-auth-api c\u0169ng m\u1edf ngu\u1ed3n theo GPLv3 \u0111\u1ec3 b\u1ea5t k\u1ef3 ai c\u00f3 th\u1ec3 ki\u1ec3m tra v\u00e0 t\u1ef1 host.",
      q3_t: "Kh\u00f4ng c\u00f3 g\u00f3i tr\u1ea3 ph\u00ed SoundCloud c\u00f3 nghe \u0111\u01b0\u1ee3c kh\u00f4ng?",
      q3_b:
        "\u0110\u01b0\u1ee3c. B\u1ea1n t\u00ecm v\u00e0 nghe nh\u1ea1c c\u00f4ng khai tho\u1ea3i m\u00e1i kh\u00f4ng c\u1ea7n \u0111\u0103ng nh\u1eadp. Khi \u0111\u0103ng nh\u1eadp, app h\u1ed7 tr\u1ee3 \u0111\u1ed3ng b\u1ed9 th\u01b0 vi\u1ec7n v\u00e0 ph\u00e1t Go+ HQ (256kbps/160kbps) cho b\u00e0i kh\u00f4ng kh\u00f3a DRM; b\u00e0i kh\u00f3a Widevine/PlayReady CENC s\u1ebd ph\u00e1t th\u1eed 30s k\u00e8m nh\u00e3n PREVIEW 30S v\u00ec app thu\u1ea7n Rust kh\u00f4ng nh\u00fang CDM tr\u00ecnh duy\u1ec7t.",
      q4_t: "V\u00ec sao RAM khi m\u1edf c\u1eeda s\u1ed5 ch\u1ec9 d\u01b0\u1edbi 90 MB (2.0\u20138 MB \u1ea9n tray)?",
      q4_b:
        "Thay v\u00ec nh\u00fang nguy\u00ean tr\u00ecnh duy\u1ec7t Chromium hay WebView2, app v\u1ebd tr\u1ef1c ti\u1ebfp qua Rust OpenGL (egui_glow), ph\u00e1t nh\u1ea1c b\u1eb1ng rodio/symphonia, n\u1ea1p font CJK/Emoji theo nhu c\u1ea7u, x\u1ea3 h\u1ebft texture GPU, channel \u1ea3nh b\u00eca, cache t\u00ecm ki\u1ebfm/Kh\u00e1m ph\u00e1 khi \u1ea9n khay, b\u1ecf v\u1ebd GPU khi b\u1ecb che khu\u1ea5t v\u00e0 thu h\u1ed3i RAM OS (Win32 K32EmptyWorkingSet, Linux malloc_trim, macOS malloc_zone_pressure_relief). Tab C\u00e0i \u0111\u1eb7t -> Hi\u1ec7u n\u0103ng cho ph\u00e9p b\u1eadt Ch\u1ebf \u0111\u1ed9 Si\u00eau nh\u1eb9 1-click ho\u1eb7c t\u1eaft ri\u00eang t\u1eebng m\u1ee5c trong 14 c\u00f4ng t\u1eafc (g\u1ed3m c\u1ea3 Loa Wi-Fi v\u00e0 Discord Rich Presence) \u2014 t\u1eaft l\u00e0 d\u1eebng h\u1eb3n v\u00e0 x\u1ea3 RAM ngay l\u1eadp t\u1ee9c.",
      q5_t: "motlysuana.org c\u00f3 ghi log hay \u0111\u1ecdc tr\u1ed9m token kh\u00f4ng?",
      q5_b:
        "Kh\u00f4ng. motly-auth-api m\u1edf ngu\u1ed3n 100% (GPL-3.0): kh\u00f4ng ghi log token hay query string, m\u00e3 h\u00f3a token b\u1eb1ng AES-256-GCM, x\u00f3a phi\u00ean ngay qua POST /auth/logout v\u00e0 tr\u1ea3 302 th\u1eb3ng CDN SoundCloud. L\u1eddi b\u00e0i h\u00e1t (https://lrclib.net), link /resolve & Nh\u1eadp Playlist (allowlist HTTPS, t\u1ed1i \u0111a 2 MiB), check c\u1eadp nh\u1eadt 1 l\u1ea7n (HEAD 0-byte), Discord Rich Presence (ch\u1ec9 m\u1edf IPC c\u1ee5c b\u1ed9, 0 socket khi r\u1ea3nh ho\u1eb7c t\u1eaft) v\u00e0 Loa Wi-Fi (ch\u1ec9 qu\u00e9t mDNS/SSDP trong LAN khi m\u1edf, IP RFC1918, HTTP relay g\u1eafn token 128-bit, 0 g\u1eedi token SoundCloud ra loa) \u0111\u1ec1u t\u00e1ch bi\u1ec7t ch\u1eb7t ch\u1ebd; token m\u00e1y c\u00e1 nh\u00e2n d\u00f9ng Windows DPAPI, Linux Secret Service ho\u1eb7c macOS ChaCha20-Poly1305 (secrets.key 0600), l\u1ecbch s\u1eed recent_history.json ch\u1ec9 l\u01b0u tr\u00ean m\u00e1y v\u00e0 build kh\u00f3a ch\u1eb7t Cargo.lock (--locked).",
      q6_t: "L\u1ed9 tr\u00ecnh ph\u00e1t tri\u1ec3n t\u1edbi v2.0 c\u00f3 g\u00ec?",
      q6_b:
        "v1.7.5 \u0111\u00e3 c\u00f3 Windows DPAPI, MSVC, PREVIEW 30S v\u00e0 AppImage Linux; v1.7.6\u2013v1.7.8 b\u1ed5 sung Discover/Radio, 6 Theme, WSOLA Speed/Pitch DSP, LRCLib lyrics, Miniplayer, Nh\u1eadp Playlist v\u00e0 AutoMix; v1.7.9\u2013v1.7.10 th\u00eam Loa Wi-Fi, v\u00e1 \u00e2m l\u01b0\u1ee3ng PipeWire-ALSA tr\u00ean Fedora 45, kh\u00f4i ph\u1ee5c audio khi Chrome ph\u00e1t nh\u1ea1c kh\u00f4ng r\u00f2 r\u1ec9 poll n\u1ec1n, t\u00ean thi\u1ebft b\u1ecb WASAPI v\u00e0 kh\u00f3a single-instance \u0111a n\u1ec1n t\u1ea3ng. B\u1ea3n v1.8.0\u2013v1.8.1 ph\u00e1t h\u00e0nh s\u1eb5n macOS 11+ Universal .dmg/.zip (PR #5 & #7) k\u00e8m v\u00e1 ph\u00e1t n\u1ec1n ch\u1ed1ng App Nap, Discord Rich Presence, 14 c\u00f4ng t\u1eafc Hi\u1ec7u n\u0103ng, n\u1ea1p font OS mmap ch\u1ec9-\u0111\u1ecdc (b\u1ecf font nh\u00fang th\u1eeba), l\u01b0u l\u1ecbch s\u1eed & cache th\u01b0 vi\u1ec7n c\u1ee5c b\u1ed9, fallback m\u00e3 h\u00f3a Linux ChaCha20-Poly1305, tu\u1ed5i \u0111\u0103ng b\u00e0i, fallback \u1ea3nh b\u00eca CDN v\u00e0 gia c\u1ed1 audio/Cast/Discord \u2014 ti\u1ebfp theo l\u00e0 g\u00f3i .deb/.rpm v\u00e0 Visualizer GPU t\u00f9y ch\u1ecdn.",
      footer_tag: "Tr\u00ecnh nghe nh\u1ea1c SoundCloud thu\u1ea7n Rust & C\u1ed5ng OAuth",
      footer_fine:
        "Ph\u1ea7n m\u1ec1m m\u00e3 ngu\u1ed3n m\u1edf \u0111\u1ed9c l\u1eadp b\u1edfi Motlysuana; kh\u00f4ng li\u00ean k\u1ebft, kh\u00f4ng \u0111\u01b0\u1ee3c t\u00e0i tr\u1ee3 hay ch\u1ee9ng th\u1ef1c b\u1edfi SoundCloud Global Limited & Co. KG. T\u00ean \"SoundCloud\" ch\u1ec9 d\u00f9ng \u0111\u1ec3 ch\u1ec9 \u0111\u1ecbnh kh\u1ea3 n\u0103ng t\u01b0\u01a1ng th\u00edch d\u1ecbch v\u1ee5. Th\u00f4ng b\u00e1o b\u1ea3n quy\u1ec1n c\u00e1c crate Rust & LazerProOk1/soundcloud_mod \u0111\u01b0\u1ee3c l\u01b0u t\u1ea1i THIRD_PARTY_NOTICES.md.",
      gateway_ok: "Go \u00b7 Ho\u1ea1t \u0111\u1ed9ng ({sessions} phi\u00ean)",
      gateway_offline: "Go \u00b7 C\u1ed5ng OAuth"
    }
  };

  let curLang = "en";
  let liveSessions = null;

  function applyLang(lang, persist) {
    curLang = lang === "vi" ? "vi" : "en";
    document.documentElement.lang = curLang;
    const t = dict[curLang];
    const page = document.body ? document.body.getAttribute("data-page") : "";
    const nextTitle = page === "privacy" ? t.privacy_title : page === "terms" ? t.terms_title : t.page_title;
    if (nextTitle) {
      document.title = nextTitle;
    }

    document.querySelectorAll("[data-lang-view]").forEach((el) => {
      el.hidden = el.getAttribute("data-lang-view") !== curLang;
    });

    document.querySelectorAll("[data-i18n]").forEach((el) => {
      const k = el.getAttribute("data-i18n");
      if (t[k]) {
        el.textContent = t[k];
      }
    });

    const toggle = document.getElementById("lang-toggle");
    const label = document.getElementById("lang-label");
    if (toggle && label) {
      label.textContent = curLang === "en" ? "VI" : "EN";
      toggle.setAttribute(
        "aria-label",
        curLang === "en" ? "Switch language to Vietnamese" : "Chuy\u1ec3n giao di\u1ec7n sang ti\u1ebfng Anh"
      );
    }
    if (persist) {
      try {
        localStorage.setItem("motly_lang", curLang);
      } catch {}
    }
    renderGatewayBadge();
  }

  function renderGatewayBadge() {
    const badge = document.getElementById("gateway-status");
    if (!badge) return;
    const t = dict[curLang];
    if (liveSessions !== null) {
      badge.textContent = t.gateway_ok.replace("{sessions}", String(liveSessions));
    } else {
      badge.textContent = t.gateway_offline;
    }
  }

  // Accessible roving-tabindex tabs matching modern-web-guidance/tabs
  const shellLabels = {
    "cli-tab-win": "PowerShell \u00b7 SHA-256",
    "cli-tab-mac": "Zsh / Sh \u00b7 SHA-256",
    "cli-tab-linux": "POSIX Sh \u00b7 SHA-256"
  };
  const shellLabelEl = document.getElementById("term-shell-label");

  document.querySelectorAll(".tabs-shell").forEach((shell) => {
    const tabs = Array.from(shell.querySelectorAll('[role="tab"]'));
    const useUntilFound = shell.hasAttribute("data-until-found");

    function activateTab(nextTab, focusTab, scrollTab = true) {
      for (const tab of tabs) {
        const selected = tab === nextTab;
        tab.setAttribute("aria-selected", String(selected));
        tab.tabIndex = selected ? 0 : -1;
        const panelId = tab.getAttribute("data-tab");
        const panel = panelId ? document.getElementById(panelId) : null;
        if (panel) {
          if (useUntilFound) {
            if (selected) {
              panel.removeAttribute("hidden");
            } else {
              panel.setAttribute("hidden", "until-found");
            }
          } else {
            panel.hidden = !selected;
          }
          if (selected && !panel.querySelector("a, button, pre[tabindex]")) {
            panel.tabIndex = 0;
          } else {
            panel.removeAttribute("tabindex");
          }
        }
      }
      if (shellLabelEl && shellLabels[nextTab.id]) {
        shellLabelEl.textContent = shellLabels[nextTab.id];
      }
      if (focusTab) {
        nextTab.focus();
      }
      if (scrollTab) {
        try {
          nextTab.scrollIntoView({ block: "nearest", inline: "nearest", container: "nearest" });
        } catch {
          nextTab.scrollIntoView({ block: "nearest", inline: "nearest" });
        }
      }
    }

    tabs.forEach((tab, idx) => {
      tab.addEventListener("click", () => activateTab(tab, false));
      tab.addEventListener("keydown", (e) => {
        let next = null;
        if (e.key === "ArrowRight") next = tabs[(idx + 1) % tabs.length];
        else if (e.key === "ArrowLeft") next = tabs[(idx - 1 + tabs.length) % tabs.length];
        else if (e.key === "Home") next = tabs[0];
        else if (e.key === "End") next = tabs[tabs.length - 1];
        if (next) {
          e.preventDefault();
          activateTab(next, true);
        }
      });

      if (useUntilFound) {
        const panelId = tab.getAttribute("data-tab");
        const panel = panelId ? document.getElementById(panelId) : null;
        if (panel) {
          panel.addEventListener("beforematch", () => activateTab(tab, false));
        }
      }
    });

    if (shell.id === "cli-installer") {
      const ua = ((navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || navigator.userAgent || "").toLowerCase();
      const targetId = ua.includes("mac") ? "cli-tab-mac" : ua.includes("linux") ? "cli-tab-linux" : "cli-tab-win";
      const targetTab = document.getElementById(targetId);
      if (targetTab) activateTab(targetTab, false, false);
    }
  });

  // Bilingual switcher
  const langBtn = document.getElementById("lang-toggle");
  if (langBtn) {
    langBtn.addEventListener("click", () => {
      applyLang(curLang === "en" ? "vi" : "en", true);
    });
  }

  // Restore user preference if saved; otherwise default to Vietnamese on Vietnamese browsers
  let savedLang = null;
  try {
    savedLang = localStorage.getItem("motly_lang");
  } catch {}
  if (savedLang === "vi" || savedLang === "en") {
    applyLang(savedLang, false);
  } else if ((navigator.language || "").toLowerCase().startsWith("vi")) {
    applyLang("vi", false);
  }

  // Copy commands via Invoker Commands + progressive fallback (modern-web-guidance/copy-button)
  const copyTimers = new WeakMap();
  let lastCopyMessage = "";

  function legacyCopy(text) {
    const previousFocus = document.activeElement;
    const field = Object.assign(document.createElement("textarea"), { value: text });
    field.setAttribute("readonly", "");
    field.style.cssText = "position:fixed;inset-block-start:0;opacity:0";
    document.body.append(field);
    field.select();
    try {
      return document.execCommand("copy");
    } finally {
      field.remove();
      if (previousFocus && typeof previousFocus.focus === "function") {
        previousFocus.focus({ preventScroll: true });
      }
    }
  }

  function reportCopy(button, ok) {
    const tip = button.nextElementSibling;
    clearTimeout(copyTimers.get(button));
    button.removeAttribute("data-copied");
    button.removeAttribute("data-failed");
    const t = dict[curLang];
    let message = ok ? (t.copied_short || "Copied") : (t.copy_failed || "Copy failed");
    if (message === lastCopyMessage) message += "\u00A0";
    lastCopyMessage = message;
    if (tip) tip.textContent = "";
    void button.offsetWidth;
    button.setAttribute(ok ? "data-copied" : "data-failed", "");
    requestAnimationFrame(() => {
      if (tip) tip.textContent = message;
    });
    copyTimers.set(
      button,
      setTimeout(() => {
        button.removeAttribute("data-copied");
        button.removeAttribute("data-failed");
        if (tip) tip.textContent = "";
      }, 1800)
    );
  }

  async function copyTarget(button, target) {
    if (!button || !target) return;
    const text = target.matches("input, textarea")
      ? target.value
      : (target.innerText || target.textContent || "").trim();
    if (!text) return;
    try {
      try {
        await navigator.clipboard.writeText(text);
      } catch {
        if (!legacyCopy(text)) throw new Error("Copy failed");
      }
      reportCopy(button, true);
    } catch {
      reportCopy(button, false);
    }
  }

  if ("CommandEvent" in window) {
    document.addEventListener(
      "command",
      (event) => {
        if (event.command && event.command.startsWith("--copy")) {
          copyTarget(event.source, event.target);
        }
      },
      true
    );
  } else {
    document.addEventListener("click", (event) => {
      if (event.defaultPrevented) return;
      const button = event.target.closest('button[command^="--copy"]');
      if (!button) return;
      const id = button.getAttribute("commandfor");
      const target = id ? document.getElementById(id) : null;
      if (target) copyTarget(button, target);
    });
  }

  // Same-origin /healthz live indicator
  fetch("/healthz", { cache: "no-store" })
    .then((r) => (r.ok ? r.json() : null))
    .then((data) => {
      if (data && typeof data.sessions === "number") {
        liveSessions = data.sessions;
        renderGatewayBadge();
      }
    })
    .catch(() => {});

  // Same-origin /api/github-stats live Stars & Forks
  fetch("/api/github-stats")
    .then((r) => (r.ok ? r.json() : null))
    .then((data) => {
      if (!data) return;
      if (typeof data.stars === "number" && data.stars > 0) {
        document.querySelectorAll("[data-gh-stars]").forEach((el) => {
          el.textContent = String(data.stars);
        });
      }
      if (typeof data.forks === "number" && data.forks >= 0) {
        document.querySelectorAll("[data-gh-forks]").forEach((el) => {
          el.textContent = String(data.forks);
        });
      }
    })
    .catch(() => {});

  // 6 Built-in Themes accent preview switcher
  const themeButtons = Array.from(document.querySelectorAll("[data-theme-preview]"));
  themeButtons.forEach((btn) => {
    btn.addEventListener("click", () => {
      const theme = btn.getAttribute("data-theme-preview") || "liquid";
      if (theme === "liquid") {
        document.documentElement.removeAttribute("data-preview-theme");
      } else {
        document.documentElement.setAttribute("data-preview-theme", theme);
      }
      themeButtons.forEach((b) => {
        const active = b === btn;
        b.classList.toggle("is-active", active);
        b.setAttribute("aria-pressed", String(active));
      });
    });
  });

  // Fallback header condense state for browsers without CSS scroll-driven animations
  const siteHeader = document.querySelector(".site-header");
  if (siteHeader && !CSS.supports("(animation-timeline: scroll()) and (animation-range: 0% 100%)")) {
    const syncHeader = () => siteHeader.classList.toggle("is-scrolled", window.scrollY > 24);
    syncHeader();
    window.addEventListener("scroll", syncHeader, { passive: true });
  }
})();
