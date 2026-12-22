(() => {
  const dict = {
    en: {
      skip: "Skip to content",
      nav_live: "Live Audio",
      nav_themes: "Themes",
      nav_bench: "Benchmarks",
      nav_showcase: "Showcase",
      nav_arch: "Architecture",
      nav_download: "Download",
      nav_contrib: "Contributors",
      nav_faq: "FAQ",
      nav_home: "Home",
      nav_privacy: "Privacy Policy",
      nav_terms: "Terms of Use",
      nav_codesign: "Code signing policy",
      nav_cta: "Get v1.9.0-rc.3",
      hero_chip: "MotlySCL v1.9.0-rc.3 (Windows, Linux & macOS) live",
      hero_title: "SoundCloud, without the browser.",
      hero_lead:
        "MotlySCL is a native Rust SoundCloud player for Windows, Linux, and macOS \u2014 featuring real OpenGL Liquid Glass & Apple Music Living Light, Smart Karaoke Lyrics (LRCLIB v2, NetEase & opt-in LyricsPlus), Wi-Fi Speakers (Google Cast & DLNA), Discord Rich Presence, a 10-band equalizer, Go+ HQ playback, 18 modular performance toggles, and a ~3.9 MB system-tray footprint at 0% CPU.",
      cta_download: "Download (.exe / AppImage / .dmg)",
      cta_listen: "Try Live Audio + EQ",
      cta_repo: "MotlySCL on GitHub",
      cta_api_repo: "Gateway API Source",
      hero_meta:
        "GPL-3.0 (MIT attribution) \u00b7 Pure Rust OpenGL & Go stdlib \u00b7 Zero Electron \u00b7 Zero WebView2",
      pause_ticker: "Pause",
      play_ticker: "Resume",
      live_eyebrow: "Interactive Audio Engine",
      live_title: "Hear the real 10-band EQ & synced lyrics.",
      live_lede:
        "Press Play to hear an actual 30-second audio preview of Modern Talking \u2014 Cheri Cheri Lady routed live through 10 Web Audio RBJ biquad filters, a real-time FFT spectrum analyzer, and clickable time-synced lyrics.",
      audio_ready: "Ready \u00b7 Click Play for real sound + live 10-band EQ",
      audio_loading: "Decoding MP3 through 10-band Web Audio EQ...",
      audio_playing: "Playing live \u00b7 Web Audio 10-band Biquad DSP active",
      audio_paused: "Paused \u00b7 Press Play or click any lyric line",
      audio_error: "Could not decode audio preview in this browser.",
      lyrics_tip: "Click any line to seek",
      eq_live_title: "Live 10-Band RBJ Biquad EQ (31 Hz \u2013 16 kHz)",
      eq_desc_flat: "Flat \u00b7 Transparent reference response (0 dB across all bands)",
      eq_desc_bass: "Bass Boost \u00b7 Deep sub-bass punch (+7.5 dB @ 31\u201362 Hz) with Auto-Headroom",
      eq_desc_club: "Club \u00b7 Warm punchy bass + crisp hi-hat air",
      eq_desc_vocal: "Vocal \u00b7 Forward presence (+6 dB @ 1\u20132 kHz) for crisp lyrics",
      eq_desc_night: "Late Night \u00b7 Gentle low-end warmth, tamed upper treble",
      themes_eyebrow: "6 Native Materials & Themes",
      themes_title: "True Liquid Glass, OLED Black, and 4 studio palettes.",
      themes_lede:
        "Click any theme card below to transform the entire website's optical material live \u2014 from refractive Liquid Glass with chromatic specular rims to pitch-black OLED and zero-blur Flat Minimal.",
      th_liquid_d: "Refractive glass \u00b7 caustic rim",
      th_oled_d: "Pure #000000 \u00b7 razor ember",
      th_navy_d: "Deep sapphire \u00b7 cyan ice",
      th_nord_d: "Polar frost \u00b7 aurora slate",
      th_rose_d: "Twilight velvet \u00b7 rose iris",
      th_flat_d: "Zero-blur matte \u00b7 crisp UI",
      vu_mode_tray: "Playing (Minimized to Tray)",
      vu_mode_play: "Playing (Window Open)",
      vu_mode_size: "Binary Size",
      vu_replay: "Replay meter",
      vu_foot_tray:
        "LED scale (~9 MB/segment, Windows 11 Task Manager Private Working Set): 3.9 MB vs. 246+ MB (WebView2 renderer alone) vs. 286 MB browser tab.",
      vu_foot_play:
        "LED scale (~9 MB/segment, active open-window playback): 34.9 MB (0% CPU) vs. 246+ MB (WebView2 renderer alone) vs. 286 MB browser tab.",
      vu_foot_size:
        "LED scale (~7 MB/segment, Windows package size): 10.9 MB native .exe vs. ~43 MB WebView2 portable vs. ~220 MB bundled installer.",
      stats_heading: "Key measurements",
      stat_tray: "Playing (Minimized to Tray) \u00b7 0% CPU",
      stat_play: "Playing (Window Open) \u00b7 under 50 MB",
      stat_exe: "Windows .exe (Installer 5.76 MiB \u00b7 .deb 5.21 MiB \u00b7 AppImage 9.21 MiB \u00b7 macOS .dmg 12.45 MiB)",
      stat_audio: "AAC 256k \u00b7 Opus \u00b7 HLS Audio",
      stats_note:
        "RAM & CPU measured via Windows 11 Task Manager (Memory column / Private Working Set, v1.8.2 captures: 3.9 MB Playing Minimized to Tray, 34.9 MB Playing Window Open, 0% CPU); v1.9.0-rc.3 builds ship Windows per-user Inno Setup installer (5.76 MiB) & portable MSVC .exe (12.27 MiB), Linux x86_64 AppImage (9.21 MiB) + native .deb (5.21 MiB) & .rpm (5.30 MiB, GLIBC 2.31+), and macOS 11+ Universal .dmg / .zip (12.45 MiB / 11.57 MiB) with published SHA256SUMS.txt \u2014 adding Real OpenGL Liquid Glass GLSL, 32\u00d732 Living Light, 4-source Karaoke lyrics (12s timeout & instant cancel), 9 themes, in-app Changelog & version comparison, lower Tray/Minimized background playback RAM, safer OpenGL restore guards, and 18 performance toggles.",
      bench_eyebrow: "Benchmarks",
      bench_title: "Measured memory, not browser bloat.",
      bench_lede:
        "Built directly on winit, glutin, egui_glow, and rodio with zero Chromium or WebView2 processes. When minimized to the tray, GPU artwork and transient UI buffers are released immediately while the event loop parks at 0% CPU.",
      bench_caption: "MotlySCL resource usage compared against browser-based players",
      col_metric: "Metric",
      col_motly: "MotlySCL (v1.9.0-rc.3)",
      col_web: "SoundCloud Web (Browser Tab)",
      col_electron: "WebView2-based Client",
      row_tray: "RAM \u2014 Playing (Minimized to Tray)",
      val_tray: "3.9 MB (0% CPU)",
      web_tray: "286 MB (browser tab active)",
      elec_tray: "246+ MB (WebView2 only, excl. host app)",
      row_play: "RAM \u2014 Playing (Window Open)",
      val_play: "34.9 MB (0% CPU)",
      web_play: "286 MB (SoundCloud web tab)",
      elec_play: "246+ MB (WebView2 only, excl. host app)",
      row_dl: "Download Size",
      val_dl: "5.76 MiB (Installer) \u00b7 12.27 MiB (.exe) \u00b7 5.21 MiB (.deb) \u00b7 5.30 MiB (.rpm) \u00b7 9.21 MiB (AppImage) \u00b7 12.45 MiB (.dmg)",
      web_dl: "Browser installation required",
      elec_dl: "~43 MB portable \u00b7 ~220 MB installer",
      row_disk: "Installed Disk Footprint",
      val_disk: "12.27 MiB (.exe) / 9.21 MiB (AppImage) / 11.57 MiB (.zip)",
      web_disk: "Browser binary + profile cache",
      elec_disk: "Bundled runtime + web assets",
      row_browser: "Embedded Web Browser",
      val_browser: "No (Native Rust + OpenGL)",
      web_browser: "Yes",
      elec_browser: "Yes",
      cap_tray: "Windows 11 Task Manager (Private Working Set, v1.8.2) \u00b7 Playing (Minimized to Tray): 3.9 MB \u00b7 0% CPU",
      cap_play: "Windows 11 Task Manager (Private Working Set, v1.8.2) \u00b7 Playing (Window Open): 34.9 MB \u00b7 0% CPU",
      show_eyebrow: "Interface & Features",
      show_title: "Liquid Glass desktop workspace.",
      show_lede:
        "Real OpenGL Liquid Glass & 32\u00d732 Living Light, multi-shelf Discover, Playlist Importer, Smart Karaoke Lyrics (LRCLIB v2, NetEase & opt-in LyricsPlus), Quick Audio Controls, verified artist profiles, 10-band EQ, in-app Changelog comparison, and 6 UI languages (EN \u00b7 VI \u00b7 DE \u00b7 RU \u00b7 ES \u00b7 \u7b80\u4f53\u4e2d\u6587).",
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
        "Browse Trending and Top 50 charts across 11 genres, start Related Tracks Radio, and play MP3, Opus, HLS, and non-DRM Go+ HQ (256kbps AAC). Browser-DRM tracks play SoundCloud's official 30s preview with a PREVIEW 30S badge.",
      feat2_t: "AutoMix Beat-Sync, Loudness & Wi-Fi Speakers",
      feat2_p:
        "Equal-power Crossfade & AutoMix BPM matching, -14 dBFS Normalization, A\u2013B Loop, Sleep Timer, WSOLA Speed (0.50x\u20132.00x), live Opus Pitch Shift, plus Google Cast & DLNA Wi-Fi Speakers (0 heap RAM & 0 background sockets when idle, suspending local audio sink while casting).",
      feat3_t: "Playlist Importer & Flexible Auth",
      feat3_p:
        "Import public playlists from Spotify, Apple Music, Deezer, Tidal, Amazon Music, Resso or CSV with SSRF-guarded redirects; sign in via 1-click Browser OAuth or manual oauth_token \u2014 zero browser cookie scanning.",
      feat4_t: "10-Band EQ, Liquid Glass & 9 Themes",
      feat4_p:
        "Real-time 31 Hz\u201316 kHz 10-band equalizer with Auto-Headroom and custom saved presets, paired with Real OpenGL Liquid Glass GLSL, 32\u00d732 Living Light in Now Playing, and 9 themes (Liquid Glass Dark, Apple Pearl Light, Apple Music Velvet, Deezer Dark, OLED Pitch Black, Midnight Navy, Nord Arctic, Ros\u00e9 Pine, Flat Minimal).",
      feat5_t: "Smart Karaoke Lyrics, Overlays & In-App Changelog",
      feat5_p:
        "Giant Apple Music-style word & syllable Karaoke lyrics (LRCLIB v2 lyricsfile, NetEase YRC/LRC, Lyrist, Lyrics.ovh + optional opt-in LyricsPlus KPOE with backing vocals & duets), per-track offset, 0 B idle RAM disk cache (lyrics_cache/), Quick Audio Popover, Queue Drawer, Direct SoundCloud URL paste (Ctrl+V), Track Bookmarks, Miniplayer (Ctrl+M), and a zero-RAM in-app Changelog & Old-vs-New Version Comparison modal.",
      feat6_t: "0% CPU Tray & 18 Modular Performance Toggles",
      feat6_p:
        "Minimizing to the system tray releases GPU FBOs/textures/shaders and parks the UI thread at 0% CPU (3.9 MB Private Working Set), paired with 18 independent Ultra-Lite switches (Liquid Glass GLSL, Backdrop, Artwork, EQ, Speed/Pitch, AutoMix, Discover, Following Feed, Bookmarks, Playback Resume, Wi-Fi Cast, Discord RPC) plus local Motly Wrapped PNG export.",
      arch_eyebrow: "Under the Hood",
      arch_title: "What is motlysuana.org?",
      arch_lede:
        "You are visiting the official open-source OAuth 2.1 (PKCE) gateway built with Go's standard library. MotlySCL ships zero third-party fallback OAuth servers \u2014 audio stream requests 302-redirect directly to SoundCloud's CDN, and you can also self-host this gateway or use Direct Mode with no gateway at all.",
      node_gl: "Native GPU UI \u00b7 0% idle CPU",
      node_audio: "256k AAC / Opus / HLS DSP",
      node_gw: "Go PKCE OAuth \u00b7 AES-256-GCM",
      node_cdn: "HTTP 302 direct \u00b7 0 proxy bytes",
      arch_client_p:
        "Standalone OpenGL native UI (winit + glutin + egui_glow) for Windows, Linux, and macOS paired with rodio/symphonia and rustls. Connects directly to SoundCloud (oauth_token), or uses motlysuana.org for 1-click browser sign-in.",
      arch_sec_link: "Read Security Policy (SECURITY.md) \u2192",
      arch_privacy_link: "Privacy Policy \u2192",
      arch_terms_link: "Terms of Use \u2192",
      arch_api_p:
        "Seals OAuth tokens at rest with AES-256-GCM (random nonce), never logs tokens or query strings, revokes immediately on POST /auth/logout, enforces strict SSRF allowlists, and 302-redirects streams straight to SoundCloud CDNs.",
      dl_title: "Download MotlySCL v1.9.0-rc.3",
      dl_sub:
        "Windows x64 Per-User Installer (no UAC) & Portable MSVC (.exe), Linux x86_64 AppImage / .deb / .rpm (GLIBC 2.31+ \u00b7 PipeWire/ALSA safe) & macOS 11+ Universal (.dmg / .zip) \u00b7 Built-in SHA-256 verification",
      dl_btn: "Download Latest Release",
      dl_vt_win_setup: "SHA-256 v1.9.0-rc.3 (Windows Setup)",
      dl_vt_win: "SHA-256 v1.9.0-rc.3 (Windows .exe)",
      dl_vt_linux: "SHA-256 v1.9.0-rc.3 (Linux AppImage / .deb / .rpm)",
      dl_vt_macos: "SHA-256 v1.9.0-rc.3 (macOS .dmg)",
      dl_all: "View All Releases & SHA256",
      dl_sec: "Security Policy",
      dl_codesign_note:
        "Code signing policy: Free code signing provided by SignPath.io, certificate by SignPath Foundation (application pending approval; team roles \u2014 Committers/Authors, Reviewers & Approvers: @motly-suana, MFA enforced; see /code-signing and /privacy).",
      page_title: "MotlySCL \u2014 Native Rust SoundCloud Client & Motly Auth Gateway",
      privacy_title: "Privacy Policy \u2014 MotlySCL & Motly Auth Gateway",
      terms_title: "Terms of Use \u2014 MotlySCL & Motly Auth Gateway",
      codesign_title: "Code signing policy \u2014 MotlySCL",
      legal_eyebrow: "Transparency & Compliance",
      privacy_h1: "Privacy Policy",
      terms_h1: "Terms of Use & Service",
      codesign_h1: "Code signing policy",
      legal_updated: "Last Updated: December 22, 2026 \u00b7 Applies to MotlySCL & motlysuana.org (motly-auth-api)",
      cli_cap: "CLI Install \u00b7 SHA-256 Verified",
      cli_win_note: "Installs verified motly-scl.exe \u2192 %LOCALAPPDATA%\\Programs\\MotlySCL",
      cli_mac_note: "Installs verified Universal app \u2192 /Applications/MotlySCL.app",
      cli_linux_note: "Installs verified AppImage \u2192 ~/.local/bin/motly-scl",
      build_cap: "Build natively from source (Cargo / macOS Universal script)",
      copy_btn: "Copy",
      copied_short: "Copied",
      copy_failed: "Copy failed",
      copied: "Copied command to clipboard.",
      contrib_eyebrow: "Open Source Community",
      contrib_title: "Star History & Contributors",
      contrib_lede:
        "Built in the open under GPL-3.0. Every merged pull request keeps full author commit attribution and is credited here alongside our GitHub Star History and Contributors graph.",
      star_title: "GitHub Star History",
      star_sub: "Live growth chart for motly-suana/MotlySCL \u2014 cached server-side with zero third-party browser tracking.",
      star_label: "Stars",
      fork_label: "Forks",
      star_cta: "Star on GitHub \u2192",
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
        "Yes. MotlySCL is open source under GPL-3.0-only (preserving original MIT notices for adapted foundations from LazerProOk1/soundcloud_mod). motly-auth-api is open source under AGPL-3.0-only so anyone can audit or self-host it while keeping network modifications open.",
      q3_t: "Do I need a paid SoundCloud subscription to listen?",
      q3_b:
        "No. You can play public SoundCloud tracks right away without signing in. Signing in syncs your library and supports non-DRM Go+ HQ streams (256kbps/160kbps AAC). However, Go+ catalog locked with Widevine/PlayReady CENC DRM requires a browser CDM, so MotlySCL plays SoundCloud's 30s official preview with a PREVIEW 30S badge.",
      q4_t: "Why is RAM usage under 50 MB (2.0\u20138 MB in tray)?",
      q4_b:
        "Instead of shipping Chromium or WebView2, MotlySCL renders directly via Rust OpenGL (egui_glow), streams audio with rodio/symphonia, loads heavy CJK/Emoji fallback fonts lazily only on demand via read-only OS mmap, releases OpenGL FBOs/textures/shaders, artwork channels, search/discover lists, and idle caches on minimize or Now Playing, and skips swap buffers when occluded. Settings -> Performance provides Ultra-Lite Mode plus 18 independent switches (Backdrop, Liquid Glass GLSL shader, Artwork mode, CJK fonts, EQ, Speed/Pitch, Crossfade/AutoMix, Normalization, Discover, Following Feed, Radio, Playback Progress, Bookmarks, Lyrics, Miniplayer, Importer, Wi-Fi Speakers, and Discord Rich Presence) so disabled modules run zero background tasks and hold zero buffers.",
      q5_t: "Does motlysuana.org log or read my token? What about Privacy & Security?",
      q5_b:
        "No. motly-auth-api is 100% open source (AGPL-3.0): it never logs tokens or query strings, seals refresh tokens at rest with AES-256-GCM, deletes sessions server-side on POST /auth/logout, and returns HTTP 302 directly to SoundCloud CDNs. MotlySCL never scans browser cookies; optional Synced & Karaoke Lyrics (built-in: https://lrclib.net v2, https://music.163.com, https://lyrist.vercel.app, https://api.lyrics.ovh; optional opt-in OFF by default: LyricsPlus KPOE https://lyricsplus.binimum.org or custom public https:// mirror with SSRF/no-redirect/4s/512 KiB guards and 0600 lyrics_cache/ wiped on Factory Reset), Playlist Importer (SSRF-guarded hosts, 2 MiB cap), 1-shot HEAD update check, Discord Rich Presence (local IPC only, zero sockets when disabled), and LAN-only Wi-Fi Speakers (mDNS/SSDP only when opened, RFC1918 LAN speakers only, 128-bit token HTTP relay, 0 SoundCloud auth headers sent to speakers) maintain strict isolation. Local secrets use Windows DPAPI, Linux Secret Service (with ChaCha20-Poly1305 fallback), or macOS ChaCha20-Poly1305 (0600 secrets.key); CI enforces Cargo.lock (--locked), CodeQL, RustSec, Gitleaks, GitHub Build Attestations, and VirusTotal release scans.",
      q6_t: "What is planned next on the Roadmap to v2.0?",
      q6_b:
        "v1.7.5\u2013v1.8.3 delivered DPAPI/Secret Service encryption, macOS Universal .dmg/.zip (PR #5 & #7), Discord Rich Presence, Motly Wrapped PNG, Following Feed, 6 UI languages + Arabic RTL (PR #10), per-user Windows Inno Setup installer, and native Linux .deb/.rpm packages. v1.9.0-rc.2 added multi-shelf SoundCloud Web Discover & Dual-Auth Web Boost, List/Grid/Wave layouts with lazy real waveforms, Artist Reposts, local track bookmarks & right-drag A\u2013B loop, Liked Tracks Infinite Scroll & Go+ auto-skip, Miniplayer smart positioning & full window restore, Windows Taskbar Thumbnail media controls, and reliable System Tray restore. v1.9.0-rc.3 shipped Real OpenGL Liquid Glass GLSL & 32\u00d732 Living Light, 9 themes, spring-physics cover zoom, lower Tray/Minimized background playback RAM (#48), safer OpenGL restore guards, and in-app Changelog comparison \u2014 while main toward v1.9.0 adds a Polyphase Sinc Audio Resampler (#58), Unified Setup/Portable storage & 1-click Factory Reset (#60), and the Smart Modular Lyrics Engine (#62: LRCLIB v2 lyricsfile, NetEase YRC/LRC, opt-in LyricsPlus KPOE duets/backing vocals & 0 B idle RAM disk cache), with Roadmap v2.0 continuing toward signed releases, remappable global hotkeys, and package manager listings.",
      footer_tag: "Pure Rust SoundCloud client & OAuth gateway",
      footer_fine:
        "Independent open-source software by Motlysuana; not affiliated with, endorsed, or sponsored by SoundCloud Global Limited & Co. KG. \"SoundCloud\" is used strictly to describe service compatibility. Bundled Rust dependency notices & LazerProOk1/soundcloud_mod attribution are in THIRD_PARTY_NOTICES.md.",
      gateway_ok: "Go \u00b7 Live ({sessions} sessions)",
      gateway_offline: "Go \u00b7 OAuth Gateway"
    },
    vi: {
      skip: "Chuy\u1ec3n t\u1edbi n\u1ed9i dung ch\u00ednh",
      nav_live: "Nghe th\u1eed",
      nav_themes: "Ch\u1ee7 \u0111\u1ec1",
      nav_bench: "\u0110o RAM",
      nav_showcase: "Giao di\u1ec7n",
      nav_arch: "Ki\u1ebfn tr\u00fac",
      nav_download: "T\u1ea3i v\u1ec1",
      nav_contrib: "\u0110\u00f3ng g\u00f3p",
      nav_faq: "H\u1ecfi \u0111\u00e1p",
      nav_home: "Trang ch\u1ee7",
      nav_privacy: "Quy\u1ec1n ri\u00eang t\u01b0",
      nav_terms: "\u0110i\u1ec1u kho\u1ea3n s\u1eed d\u1ee5ng",
      nav_codesign: "Code signing policy",
      nav_cta: "T\u1ea3i v1.9.0-rc.3",
      hero_chip: "MotlySCL v1.9.0-rc.3 (Windows, Linux & macOS) \u0111\u00e3 ph\u00e1t h\u00e0nh",
      hero_title: "SoundCloud, kh\u00f4ng c\u1ea7n tr\u00ecnh duy\u1ec7t.",
      hero_lead:
        "MotlySCL l\u00e0 tr\u00ecnh nghe nh\u1ea1c SoundCloud vi\u1ebft b\u1eb1ng Rust cho Windows, Linux v\u00e0 macOS \u2014 s\u1edf h\u1eefu k\u00ednh l\u1ecfng OpenGL Liquid Glass & n\u1ec1n \u00e1nh s\u00e1ng Living Light 32\u00d732, Smart Karaoke Lyrics (LRCLIB v2, NetEase & t\u00f9y ch\u1ecdn LyricsPlus), Loa Wi-Fi (Google Cast & DLNA), Discord Rich Presence, Equalizer 10 d\u1ea3i, Go+ HQ, 18 c\u00f4ng t\u1eafc hi\u1ec7u n\u0103ng v\u00e0 m\u1ee9c RAM ~3.9 MB (0% CPU) khi thu xu\u1ed1ng khay.",
      cta_download: "T\u1ea3i v\u1ec1 (.exe / AppImage / .dmg)",
      cta_listen: "Nghe th\u1eed nh\u1ea1c & EQ",
      cta_repo: "Source MotlySCL",
      cta_api_repo: "Source Gateway API",
      hero_meta:
        "GPL-3.0 (k\u00e8m th\u00f4ng b\u00e1o MIT g\u1ed1c) \u00b7 Thu\u1ea7n Rust OpenGL & Go stdlib \u00b7 Kh\u00f4ng Electron \u00b7 Kh\u00f4ng WebView2",
      pause_ticker: "D\u1eebng",
      play_ticker: "Ch\u1ea1y",
      live_eyebrow: "Tr\u1ea3i nghi\u1ec7m \u00c2m thanh Th\u1ef1c",
      live_title: "Nghe th\u1eed Equalizer 10 d\u1ea3i & l\u1eddi b\u00e0i h\u00e1t \u0111\u1ed3ng b\u1ed9.",
      live_lede:
        "B\u1ea5m Ph\u00e1t \u0111\u1ec3 nghe b\u1ea3n nh\u1ea1c th\u1eadt 30 gi\u00e2y Modern Talking \u2014 Cheri Cheri Lady \u0111i qua 10 b\u1ed9 l\u1ecdc RBJ Biquad Web Audio th\u1ef1c, ph\u1ed5 FFT th\u1eddi gian th\u1ef1c v\u00e0 l\u1eddi b\u00e0i h\u00e1t b\u1ea5m \u0111\u1ec3 tua.",
      audio_ready: "S\u1eb5n s\u00e0ng \u00b7 B\u1ea5m Ph\u00e1t \u0111\u1ec3 nghe nh\u1ea1c th\u1eadt + EQ 10 d\u1ea3i",
      audio_loading: "\u0110ang gi\u1ea3i m\u00e3 MP3 qua 10 b\u1ed9 l\u1ecdc EQ Web Audio...",
      audio_playing: "\u0110ang ph\u00e1t tr\u1ef1c ti\u1ebfp \u00b7 DSP EQ 10 d\u1ea3i \u0111ang ho\u1ea1t \u0111\u1ed9ng",
      audio_paused: "\u0110\u00e3 t\u1ea1m d\u1eebng \u00b7 B\u1ea5m Ph\u00e1t ho\u1eb7c ch\u1ecdn d\u00f2ng l\u1eddi b\u00e0i h\u00e1t",
      audio_error: "Tr\u00ecnh duy\u1ec7t kh\u00f4ng th\u1ec3 gi\u1ea3i m\u00e3 \u0111o\u1ea1n nh\u1ea1c th\u1eed.",
      lyrics_tip: "B\u1ea5m d\u00f2ng b\u1ea5t k\u1ef3 \u0111\u1ec3 tua",
      eq_live_title: "Equalizer 10 D\u1ea3i RBJ Tr\u1ef1c Ti\u1ebfp (31 Hz \u2013 16 kHz)",
      eq_desc_flat: "Flat \u00b7 \u00c2m thanh nguy\u00ean b\u1ea3n (0 dB tr\u00ean c\u1ea3 10 d\u1ea3i)",
      eq_desc_bass: "Bass Boost \u00b7 Si\u00eau tr\u1ea7m m\u1ea1nh m\u1ebd (+7.5 dB @ 31\u201362 Hz) c\u00f3 Auto-Headroom",
      eq_desc_club: "Club \u00b7 Bass ch\u1eafc \u1ea5m + d\u1ea3i cao s\u00e1ng s\u1eafc n\u00e9t",
      eq_desc_vocal: "Vocal \u00b7 N\u1ed5i b\u1eadt gi\u1ecdng h\u00e1t (+6 dB @ 1\u20132 kHz)",
      eq_desc_night: "Late Night \u00b7 \u00c2m thanh \u00eam \u00e1i ban \u0111\u00eam, gi\u1ea3m treble g\u1eaft",
      themes_eyebrow: "6 Ch\u1ea5t Li\u1ec7u & Giao Di\u1ec7n G\u1ed1c",
      themes_title: "K\u00ednh l\u1ecfng Liquid Glass, OLED \u0110en v\u00e0 4 b\u1ed9 m\u00e0u studio.",
      themes_lede:
        "B\u1ea5m ch\u1ecdn b\u1ea5t k\u1ef3 th\u1ebb ch\u1ee7 \u0111\u1ec1 n\u00e0o \u0111\u1ec3 \u0111\u1ed5i ch\u1ea5t li\u1ec7u quang h\u1ecdc to\u00e0n trang ngay l\u1eadp t\u1ee9c \u2014 t\u1eeb k\u00ednh l\u1ecfng Liquid Glass ph\u1ea3n x\u1ea1 vi\u1ec1n s\u00e1ng t\u1edbi OLED #000000 v\u00e0 Flat Minimal.",
      th_liquid_d: "K\u00ednh l\u1ecfng ph\u1ea3n x\u1ea1 \u00b7 vi\u1ec1n s\u00e1ng",
      th_oled_d: "\u0110en tuy\u1ec1n #000 \u00b7 s\u1eafc n\u00e9t",
      th_navy_d: "Xanh \u0111\u1ea1i d\u01b0\u01a1ng \u00b7 b\u0103ng cyan",
      th_nord_d: "B\u1eafc C\u1ef1c \u00b7 s\u01b0\u01a1ng m\u1edd",
      th_rose_d: "Nhung t\u00edm \u00b7 h\u1ed3ng ho\u00e0ng h\u00f4n",
      th_flat_d: "Ph\u1eb3ng t\u1ed1i gi\u1ea3n \u00b7 kh\u00f4ng m\u1edd",
      vu_mode_tray: "\u0110ang ph\u00e1t nh\u1ea1c (Thu g\u1ecdn xu\u1ed1ng Tray)",
      vu_mode_play: "\u0110ang ph\u00e1t nh\u1ea1c (M\u1edf c\u1eeda s\u1ed5)",
      vu_mode_size: "Dung l\u01b0\u1ee3ng file",
      vu_replay: "Ch\u1ea1y l\u1ea1i thanh \u0111o",
      vu_foot_tray:
        "Thang LED (~9 MB/\u0111\u00e8n, Windows 11 Task Manager Private Working Set): 3.9 MB so v\u1edbi 246+ MB (ri\u00eang WebView2) v\u00e0 286 MB (tab tr\u00ecnh duy\u1ec7t).",
      vu_foot_play:
        "Thang LED (~9 MB/\u0111\u00e8n, m\u1edf c\u1eeda s\u1ed5 ph\u00e1t nh\u1ea1c): 34.9 MB (0% CPU) so v\u1edbi 246+ MB (ri\u00eang WebView2) v\u00e0 286 MB (tab tr\u00ecnh duy\u1ec7t).",
      vu_foot_size:
        "Thang LED (~7 MB/\u0111\u00e8n, dung l\u01b0\u1ee3ng g\u00f3i Windows): 10.9 MB file .exe thu\u1ea7n Rust so v\u1edbi ~43 MB b\u1ea3n portable WebView2 v\u00e0 ~220 MB b\u1ed9 c\u00e0i.",
      stats_heading: "Th\u00f4ng s\u1ed1 \u0111o \u0111\u1ea1c th\u1ef1c t\u1ebf",
      stat_tray: "\u0110ang ph\u00e1t nh\u1ea1c (Thu g\u1ecdn xu\u1ed1ng Tray) \u00b7 0% CPU",
      stat_play: "\u0110ang ph\u00e1t nh\u1ea1c (M\u1edf c\u1eeda s\u1ed5) \u00b7 d\u01b0\u1edbi 50 MB",
      stat_exe: ".exe Windows (Setup 5.76 MiB \u00b7 .deb 5.21 MiB \u00b7 AppImage 9.21 MiB \u00b7 macOS .dmg 12.45 MiB)",
      stat_audio: "AAC 256k \u00b7 Opus \u00b7 HLS Audio",
      stats_note:
        "RAM & CPU \u0111o b\u1eb1ng Windows 11 Task Manager (c\u1ed9t Memory / Private Working Set, b\u1ea3n v1.8.2: 3.9 MB \u0110ang ph\u00e1t nh\u1ea1c Thu g\u1ecdn xu\u1ed1ng Tray, 34.9 MB \u0110ang ph\u00e1t nh\u1ea1c M\u1edf c\u1eeda s\u1ed5, 0% CPU); b\u1ea3n v1.9.0-rc.3 k\u00e8m b\u1ed9 c\u00e0i Windows kh\u00f4ng c\u1ea7n UAC (5.76 MiB) & portable MSVC .exe (12.27 MiB), Linux x86_64 AppImage (9.21 MiB) + g\u00f3i .deb (5.21 MiB) & .rpm (5.30 MiB, GLIBC 2.31+) v\u00e0 macOS 11+ Universal .dmg / .zip (12.45 MiB / 11.57 MiB) c\u00f9ng SHA256SUMS.txt \u2014 mang \u0111\u1ebfn K\u00ednh l\u1ecfng OpenGL GLSL, Living Light 32\u00d732, Karaoke 4 ngu\u1ed3n (timeout 12s & h\u1ee7y t\u1ee9c th\u00ec), 9 theme, Changelog & so s\u00e1nh phi\u00ean b\u1ea3n trong app, gi\u1ea3m RAM ph\u00e1t nh\u1ea1c n\u1ec1n \u1edf Tray/Taskbar, b\u1ea3o v\u1ec7 kh\u00f4i ph\u1ee5c OpenGL v\u00e0 18 c\u00f4ng t\u1eafc hi\u1ec7u n\u0103ng.",
      bench_eyebrow: "\u0110o \u0111\u1ea1c t\u00e0i nguy\u00ean",
      bench_title: "Ti\u1ebft ki\u1ec7m RAM th\u1ef1c s\u1ef1, n\u00f3i kh\u00f4ng v\u1edbi nh\u00e2n web.",
      bench_lede:
        "Vi\u1ebft tr\u1ef1c ti\u1ebfp tr\u00ean winit, glutin, egui_glow v\u00e0 rodio, lo\u1ea1i b\u1ecf ho\u00e0n to\u00e0n Chromium l\u1eabn WebView2. Khi thu xu\u1ed1ng khay h\u1ec7 th\u1ed1ng, app x\u1ea3 texture GPU v\u00e0 b\u1ed9 \u0111\u1ec7m giao di\u1ec7n t\u1ee9c th\u00ec, \u0111\u01b0a v\u00f2ng l\u1eb7p v\u1ec1 0% CPU.",
      bench_caption: "So s\u00e1nh m\u1ee9c chi\u1ebfm t\u00e0i nguy\u00ean c\u1ee7a MotlySCL",
      col_metric: "Ti\u00eau ch\u00ed",
      col_motly: "MotlySCL (v1.9.0-rc.3)",
      col_web: "SoundCloud Web (Tab tr\u00ecnh duy\u1ec7t)",
      col_electron: "Client d\u00f9ng WebView2",
      row_tray: "RAM \u2014 \u0110ang ph\u00e1t nh\u1ea1c (Thu g\u1ecdn xu\u1ed1ng Tray)",
      val_tray: "3.9 MB (0% CPU)",
      web_tray: "286 MB (tab tr\u00ecnh duy\u1ec7t \u0111ang ph\u00e1t)",
      elec_tray: "246+ MB (ri\u00eang WebView2, ch\u01b0a t\u00ednh host app)",
      row_play: "RAM \u2014 \u0110ang ph\u00e1t nh\u1ea1c (M\u1edf c\u1eeda s\u1ed5)",
      val_play: "34.9 MB (0% CPU)",
      web_play: "286 MB (tab web SoundCloud)",
      elec_play: "246+ MB (ri\u00eang WebView2, ch\u01b0a t\u00ednh host app)",
      row_dl: "Dung l\u01b0\u1ee3ng t\u1ea3i xu\u1ed1ng",
      val_dl: "5.76 MiB (Setup) \u00b7 12.27 MiB (.exe) \u00b7 5.21 MiB (.deb) \u00b7 5.30 MiB (.rpm) \u00b7 9.21 MiB (AppImage) \u00b7 12.45 MiB (.dmg)",
      web_dl: "C\u1ea7n c\u00e0i tr\u00ecnh duy\u1ec7t",
      elec_dl: "~43 MB portable \u00b7 ~220 MB b\u1ed9 c\u00e0i",
      row_disk: "Dung l\u01b0\u1ee3ng tr\u00ean \u1ed5 \u0111\u0129a",
      val_disk: "12.27 MiB (.exe) / 9.21 MiB (AppImage) / 11.57 MiB (.zip)",
      web_disk: "B\u1ed9 c\u00e0i tr\u00ecnh duy\u1ec7t + cache",
      elec_disk: "Runtime + t\u00e0i nguy\u00ean web \u0111\u00f3ng g\u00f3i",
      row_browser: "Ch\u1ea1y nh\u00e2n tr\u00ecnh duy\u1ec7t b\u00ean trong",
      val_browser: "Kh\u00f4ng (Thu\u1ea7n Rust OpenGL)",
      web_browser: "C\u00f3",
      elec_browser: "C\u00f3",
      cap_tray: "Windows 11 Task Manager (Private Working Set, v1.8.2) \u00b7 \u0110ang ph\u00e1t nh\u1ea1c (Thu g\u1ecdn xu\u1ed1ng Tray): 3.9 MB \u00b7 0% CPU",
      cap_play: "Windows 11 Task Manager (Private Working Set, v1.8.2) \u00b7 \u0110ang ph\u00e1t nh\u1ea1c (M\u1edf c\u1eeda s\u1ed5): 34.9 MB \u00b7 0% CPU",
      show_eyebrow: "Giao di\u1ec7n & T\u00ednh n\u0103ng",
      show_title: "Kh\u00f4ng gian Liquid Glass m\u01b0\u1ee3t m\u00e0.",
      show_lede:
        "K\u00ednh l\u1ecfng OpenGL GLSL & Living Light 32\u00d732, Kh\u00e1m ph\u00e1 \u0111a k\u1ec7, Nh\u1eadp Playlist, Smart Karaoke Lyrics (LRCLIB v2, NetEase & t\u00f9y ch\u1ecdn LyricsPlus), B\u1ea3ng \u00c2m thanh nhanh, H\u1ed3 s\u01a1 Ngh\u1ec7 s\u0129, Equalizer 10 d\u1ea3i, Changelog so s\u00e1nh b\u1ea3n c\u0169/m\u1edbi v\u00e0 6 ng\u00f4n ng\u1eef (EN \u00b7 VI \u00b7 DE \u00b7 RU \u00b7 ES \u00b7 \u7b80\u4f53\u4e2d\u6587).",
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
        "Xem b\u1ea3ng x\u1ebfp h\u1ea1ng Th\u1ecbnh h\u00e0nh / Top 50 theo 11 th\u1ec3 lo\u1ea1i, b\u1eadt Radio b\u00e0i t\u01b0\u01a1ng t\u1ef1 v\u00e0 nghe MP3, Opus, HLS c\u00f9ng Go+ HQ 256kbps AAC kh\u00f4ng DRM (b\u00e0i kh\u00f3a DRM tr\u00ecnh duy\u1ec7t ph\u00e1t b\u1ea3n th\u1eed 30s k\u00e8m nh\u00e3n PREVIEW 30S).",
      feat2_t: "AutoMix C\u0103n nh\u1ecbp, C\u00e2n b\u1eb1ng & Loa Wi-Fi",
      feat2_p:
        "Chuy\u1ec3n b\u00e0i Crossfade & AutoMix BPM, C\u00e2n b\u1eb1ng \u00e2m l\u01b0\u1ee3ng -14 dBFS, l\u1eb7p A\u2013B, Sleep Timer, T\u1ed1c \u0111\u1ed9 WSOLA & Cao \u0111\u1ed9 Opus, c\u00f9ng k\u1ebft n\u1ed1i Loa Wi-Fi Google Cast & DLNA (0 RAM/socket khi r\u1ea3nh, t\u1ea1m ngh\u1ec9 sink tr\u00ean m\u00e1y khi cast).",
      feat3_t: "Nh\u1eadp Playlist & \u0110a \u0111\u0103ng nh\u1eadp",
      feat3_p:
        "Nh\u1eadp playlist c\u00f4ng khai t\u1eeb Spotify, Apple Music, Deezer, Tidal, Amazon Music, Resso ho\u1eb7c CSV c\u00f3 ch\u1eb7n redirect SSRF; \u0111\u0103ng nh\u1eadp OAuth 1-click ho\u1eb7c oauth_token th\u1ee7 c\u00f4ng \u2014 tuy\u1ec7t \u0111\u1ed1i kh\u00f4ng qu\u00e9t cookie tr\u00ecnh duy\u1ec7t.",
      feat4_t: "Equalizer 10 d\u1ea3i, Liquid Glass & 9 Theme",
      feat4_p:
        "Equalizer 10 d\u1ea3i 31 Hz\u201316 kHz c\u00f3 Auto-Headroom v\u00e0 preset t\u1ef1 l\u01b0u, k\u1ebft h\u1ee3p K\u00ednh l\u1ecfng OpenGL GLSL, n\u1ec1n \u00e1nh s\u00e1ng Living Light 32\u00d732 trong Now Playing v\u00e0 9 theme (K\u00ednh l\u1ecfng T\u1ed1i, Apple Pearl S\u00e1ng, Apple Music Nhung t\u1ed1i, Deezer Dark, OLED \u0110en s\u00e2u, Midnight Navy, Nord Arctic, Ros\u00e9 Pine, Ph\u1eb3ng t\u1ed1i gi\u1ea3n).",
      feat5_t: "Smart Karaoke Lyrics, Popover & Changelog trong app",
      feat5_p:
        "L\u1eddi b\u00e0i h\u00e1t ph\u00f3ng l\u1edbn & Karaoke t\u1eebng t\u1eeb/\u00e2m ti\u1ebft (LRCLIB v2 lyricsfile, NetEase YRC/LRC, Lyrist, Lyrics.ovh + t\u00f9y ch\u1ecdn LyricsPlus KPOE h\u1ed7 tr\u1ee3 gi\u1ecdng b\u00e8 & song ca), ch\u1ec9nh l\u1ec7ch gi\u00e2y theo b\u00e0i, \u0111\u1ec7m \u0111\u0129a lyrics_cache/ 0 B RAM khi \u0111\u00f3ng/Tray, B\u1ea3ng \u00c2m thanh nhanh, Ng\u0103n H\u00e0ng \u0111\u1ee3i, d\u00e1n link (Ctrl+V), M\u1ed1c nh\u1ea1c, Miniplayer (Ctrl+M) v\u00e0 Changelog 0 KB RAM.",
      feat6_t: "Khay 0% CPU & 18 C\u00f4ng t\u1eafc Hi\u1ec7u n\u0103ng \u0110\u1ed9c l\u1eadp",
      feat6_p:
        "Thu xu\u1ed1ng khay h\u1ec7 th\u1ed1ng s\u1ebd x\u1ea3 s\u1ea1ch FBO/texture/shader GPU v\u00e0 \u0111\u01b0a giao di\u1ec7n v\u1ec1 0% CPU (3.9 MB Private Working Set), k\u00e8m 18 c\u00f4ng t\u1eafc Si\u00eau nh\u1eb9 b\u1eadt/t\u1eaft \u0111\u1ed9c l\u1eadp (Shader Liquid Glass, N\u1ec1n \u0111\u1ed9ng, \u1ea2nh b\u00eca, EQ, Speed/Pitch, AutoMix, Kh\u00e1m ph\u00e1, \u0110ang theo d\u00f5i, M\u1ed1c nh\u1ea1c, Nh\u1edb gi\u00e2y nghe, Loa Wi-Fi, Discord RPC) v\u00e0 xu\u1ea5t th\u1ebb Motly Wrapped PNG.",
      arch_eyebrow: "C\u01a1 ch\u1ebf ho\u1ea1t \u0111\u1ed9ng",
      arch_title: "motlysuana.org l\u00e0 trang g\u00ec?",
      arch_lede:
        "B\u1ea1n \u0111ang truy c\u1eadp c\u1ed5ng OAuth 2.1 (PKCE) m\u00e3 ngu\u1ed3n m\u1edf vi\u1ebft b\u1eb1ng th\u01b0 vi\u1ec7n chu\u1ea9n Go. MotlySCL kh\u00f4ng ch\u1ee9a b\u1ea5t k\u1ef3 m\u00e1y ch\u1ee7 OAuth d\u1ef1 ph\u00f2ng b\u00ean th\u1ee9 ba n\u00e0o \u2014 lu\u1ed3ng nh\u1ea1c tr\u1ea3 302 th\u1eb3ng v\u1ec1 CDN SoundCloud, v\u00e0 b\u1ea1n c\u00f3 th\u1ec3 t\u1ef1 host c\u1ed5ng n\u00e0y ho\u1eb7c d\u00f9ng Ch\u1ebf \u0111\u1ed9 Tr\u1ef1c ti\u1ebfp kh\u00f4ng c\u1ea7n gateway.",
      node_gl: "Giao di\u1ec7n GPU thu\u1ea7n \u00b7 0% CPU r\u1ea3nh",
      node_audio: "Gi\u1ea3i m\u00e3 256k AAC / Opus / HLS",
      node_gw: "Go PKCE OAuth \u00b7 AES-256-GCM",
      node_cdn: "HTTP 302 th\u1eb3ng \u00b7 0 byte proxy",
      arch_client_p:
        "\u1ee8ng d\u1ee5ng desktop OpenGL \u0111\u1ed9c l\u1eadp (winit + glutin + egui_glow) cho Windows, Linux & macOS k\u1ebft h\u1ee3p rodio/symphonia v\u00e0 rustls. K\u1ebft n\u1ed1i th\u1eb3ng t\u1edbi SoundCloud (oauth_token), ho\u1eb7c qua motlysuana.org khi \u0111\u0103ng nh\u1eadp 1-click.",
      arch_sec_link: "\u0110\u1ecdc Ch\u00ednh s\u00e1ch B\u1ea3o m\u1eadt (SECURITY.md) \u2192",
      arch_privacy_link: "Ch\u00ednh s\u00e1ch Quy\u1ec1n ri\u00eang t\u01b0 \u2192",
      arch_terms_link: "\u0110i\u1ec1u kho\u1ea3n S\u1eed d\u1ee5ng \u2192",
      arch_api_p:
        "M\u00e3 h\u00f3a OAuth token b\u1eb1ng AES-256-GCM (nonce ng\u1eabu nhi\u00ean), kh\u00f4ng bao gi\u1edd ghi log token/query string, x\u00f3a phi\u00ean ngay khi POST /auth/logout, ch\u1eb7n SSRF v\u00e0 tr\u1ea3 HTTP 302 th\u1eb3ng t\u1edbi CDN SoundCloud.",
      dl_title: "T\u1ea3i MotlySCL v1.9.0-rc.3",
      dl_sub:
        "B\u1ed9 c\u00e0i Windows x64 kh\u00f4ng c\u1ea7n UAC & Portable MSVC (.exe), Linux x86_64 AppImage / .deb / .rpm (GLIBC 2.31+ \u00b7 Chu\u1ea9n PipeWire/ALSA) & macOS 11+ Universal (.dmg / .zip) \u00b7 T\u00edch h\u1ee3p ki\u1ec3m tra SHA-256",
      dl_btn: "T\u1ea3i b\u1ea3n ph\u00e1t h\u00e0nh m\u1edbi nh\u1ea5t",
      dl_vt_win_setup: "SHA-256 v1.9.0-rc.3 (B\u1ed9 c\u00e0i Windows)",
      dl_vt_win: "SHA-256 v1.9.0-rc.3 (Windows .exe)",
      dl_vt_linux: "SHA-256 v1.9.0-rc.3 (Linux AppImage / .deb / .rpm)",
      dl_vt_macos: "SHA-256 v1.9.0-rc.3 (macOS .dmg)",
      dl_all: "Xem t\u1ea5t c\u1ea3 b\u1ea3n ph\u00e1t h\u00e0nh & SHA256",
      dl_sec: "Ch\u00ednh s\u00e1ch B\u1ea3o m\u1eadt",
      dl_codesign_note:
        "Code signing policy: Free code signing provided by SignPath.io, certificate by SignPath Foundation (\u0111ang ch\u1edd duy\u1ec7t; Committers/Authors, Reviewers & Approvers: @motly-suana, b\u1eadt MFA; xem /code-signing v\u00e0 /privacy).",
      page_title: "MotlySCL \u2014 Tr\u00ecnh nghe nh\u1ea1c SoundCloud thu\u1ea7n Rust & C\u1ed5ng OAuth",
      privacy_title: "Ch\u00ednh s\u00e1ch Quy\u1ec1n ri\u00eang t\u01b0 \u2014 MotlySCL & C\u1ed5ng OAuth",
      terms_title: "\u0110i\u1ec1u kho\u1ea3n S\u1eed d\u1ee5ng \u2014 MotlySCL & C\u1ed5ng OAuth",
      codesign_title: "Code signing policy \u2014 MotlySCL",
      legal_eyebrow: "Minh b\u1ea1ch & Tu\u00e2n th\u1ee7",
      privacy_h1: "Ch\u00ednh s\u00e1ch Quy\u1ec1n ri\u00eang t\u01b0",
      terms_h1: "\u0110i\u1ec1u kho\u1ea3n S\u1eed d\u1ee5ng & D\u1ecbch v\u1ee5",
      codesign_h1: "Code signing policy",
      legal_updated: "C\u1eadp nh\u1eadt: 22/12/2026 \u00b7 \u00c1p d\u1ee5ng cho MotlySCL & motlysuana.org (motly-auth-api)",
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
        "C\u00f3. MotlySCL m\u1edf ngu\u1ed3n theo gi\u1ea5y ph\u00e9p GPL-3.0-only (gi\u1eef nguy\u00ean th\u00f4ng b\u00e1o MIT c\u1ee7a t\u00e1c gi\u1ea3 g\u1ed1c LazerProOk1/soundcloud_mod). C\u1ed5ng motly-auth-api m\u1edf ngu\u1ed3n theo AGPL-3.0-only \u0111\u1ec3 b\u1ea5t k\u1ef3 ai c\u00f3 th\u1ec3 ki\u1ec3m tra v\u00e0 t\u1ef1 host.",
      q3_t: "Kh\u00f4ng c\u00f3 g\u00f3i tr\u1ea3 ph\u00ed SoundCloud c\u00f3 nghe \u0111\u01b0\u1ee3c kh\u00f4ng?",
      q3_b:
        "\u0110\u01b0\u1ee3c. B\u1ea1n t\u00ecm v\u00e0 nghe nh\u1ea1c c\u00f4ng khai tho\u1ea3i m\u00e1i kh\u00f4ng c\u1ea7n \u0111\u0103ng nh\u1eadp. Khi \u0111\u0103ng nh\u1eadp, app h\u1ed7 tr\u1ee3 \u0111\u1ed3ng b\u1ed9 th\u01b0 vi\u1ec7n v\u00e0 ph\u00e1t Go+ HQ (256kbps/160kbps) cho b\u00e0i kh\u00f4ng kh\u00f3a DRM; b\u00e0i kh\u00f3a Widevine/PlayReady CENC s\u1ebd ph\u00e1t th\u1eed 30s k\u00e8m nh\u00e3n PREVIEW 30S v\u00ec app thu\u1ea7n Rust kh\u00f4ng nh\u00fang CDM tr\u00ecnh duy\u1ec7t.",
      q4_t: "V\u00ec sao RAM khi m\u1edf c\u1eeda s\u1ed5 ch\u1ec9 d\u01b0\u1edbi 50 MB (2.0\u20138 MB \u1ea9n tray)?",
      q4_b:
        "Thay v\u00ec nh\u00fang nguy\u00ean tr\u00ecnh duy\u1ec7t Chromium hay WebView2, app v\u1ebd tr\u1ef1c ti\u1ebfp qua Rust OpenGL (egui_glow), ph\u00e1t nh\u1ea1c b\u1eb1ng rodio/symphonia, n\u1ea1p font CJK/Emoji theo nhu c\u1ea7u qua OS mmap ch\u1ec9 \u0111\u1ecdc, x\u1ea3 s\u1ea1ch FBO/texture/shader OpenGL, channel \u1ea3nh b\u00eca v\u00e0 cache nh\u00e0n r\u1ed7i khi \u1ea9n khay ho\u1eb7c v\u00e0o Now Playing, v\u00e0 b\u1ecf v\u1ebd GPU khi b\u1ecb che khu\u1ea5t. Tab C\u00e0i \u0111\u1eb7t -> Hi\u1ec7u n\u0103ng c\u00f3 Ch\u1ebf \u0111\u1ed9 Si\u00eau nh\u1eb9 1-click c\u00f9ng 18 c\u00f4ng t\u1eafc \u0111\u1ed9c l\u1eadp (g\u1ed3m c\u1ea3 Shader K\u00ednh l\u1ecfng GLSL, Loa Wi-Fi, \u0110ang theo d\u00f5i, M\u1ed1c nh\u1ea1c, Nh\u1edb gi\u00e2y nghe v\u00e0 Discord Rich Presence) \u2014 t\u1eaft l\u00e0 d\u1eebng h\u1eb3n v\u00e0 x\u1ea3 RAM ngay l\u1eadp t\u1ee9c.",
      q5_t: "motlysuana.org c\u00f3 ghi log hay \u0111\u1ecdc tr\u1ed9m token kh\u00f4ng?",
      q5_b:
        "Kh\u00f4ng. motly-auth-api m\u1edf ngu\u1ed3n 100% (AGPL-3.0): kh\u00f4ng ghi log token hay query string, m\u00e3 h\u00f3a token b\u1eb1ng AES-256-GCM, x\u00f3a phi\u00ean ngay qua POST /auth/logout v\u00e0 tr\u1ea3 302 th\u1eb3ng CDN SoundCloud. MotlySCL kh\u00f4ng bao gi\u1edd qu\u00e9t cookie tr\u00ecnh duy\u1ec7t; L\u1eddi b\u00e0i h\u00e1t & Karaoke (m\u1eb7c \u0111\u1ecbnh: https://lrclib.net v2, https://music.163.com, https://lyrist.vercel.app, https://api.lyrics.ovh; t\u00f9y ch\u1ecdn t\u1eaft m\u1eb7c \u0111\u1ecbnh: LyricsPlus KPOE https://lyricsplus.binimum.org ho\u1eb7c mirror https:// c\u00f4ng khai ch\u1eb7n SSRF/redirect, gi\u1edbi h\u1ea1n 4s/512 KiB, \u0111\u1ec7m \u0111\u0129a lyrics_cache/ 0600 t\u1ef1 x\u00f3a khi Reset), link /resolve & Nh\u1eadp Playlist (allowlist HTTPS, t\u1ed1i \u0111a 2 MiB), check c\u1eadp nh\u1eadt 1 l\u1ea7n (HEAD 0-byte), Discord Rich Presence (ch\u1ec9 m\u1edf IPC c\u1ee5c b\u1ed9, 0 socket khi r\u1ea3nh ho\u1eb7c t\u1eaft) v\u00e0 Loa Wi-Fi (ch\u1ec9 qu\u00e9t mDNS/SSDP trong LAN khi m\u1edf, IP RFC1918, HTTP relay g\u1eafn token 128-bit, 0 g\u1eedi token SoundCloud ra loa) \u0111\u1ec1u t\u00e1ch bi\u1ec7t ch\u1eb7t ch\u1ebd. Token m\u00e1y c\u00e1 nh\u00e2n d\u00f9ng Windows DPAPI, Linux Secret Service (c\u00f3 d\u1ef1 ph\u00f2ng ChaCha20-Poly1305) ho\u1eb7c macOS ChaCha20-Poly1305 (secrets.key 0600); CI kh\u00f3a Cargo.lock (--locked) v\u00e0 qu\u00e9t t\u1ef1 \u0111\u1ed9ng b\u1eb1ng CodeQL, RustSec, Gitleaks, GitHub Build Attestations v\u00e0 VirusTotal.",
      q6_t: "L\u1ed9 tr\u00ecnh ph\u00e1t tri\u1ec3n t\u1edbi v2.0 c\u00f3 g\u00ec?",
      q6_b:
        "v1.7.5\u2013v1.8.3 \u0111\u00e3 mang t\u1edbi m\u00e3 h\u00f3a DPAPI/Secret Service, macOS Universal .dmg/.zip (PR #5 & #7), Discord Rich Presence, th\u1ebb PNG Motly Wrapped, B\u1ea3ng tin \u0110ang theo d\u00f5i, 6 ng\u00f4n ng\u1eef + RTL (PR #10), b\u1ed9 c\u00e0i Windows Inno Setup v\u00e0 g\u00f3i Linux .deb/.rpm g\u1ed1c. B\u1ea3n v1.9.0-rc.2 b\u1ed5 sung Kh\u00e1m ph\u00e1 \u0111a k\u1ec7 chu\u1ea9n Web & Dual-Auth Web Boost, 3 ch\u1ebf \u0111\u1ed9 List/Grid/Wave k\u00e8m s\u00f3ng nh\u1ea1c th\u1eadt t\u1ea3i l\u01b0\u1eddi, tab Reposts, \u0111\u00e1nh d\u1ea5u m\u1ed1c & k\u00e9o chu\u1ed9t ph\u1ea3i l\u1eb7p A\u2013B, cu\u1ed9n v\u00f4 h\u1ea1n \u0110\u00e3 th\u00edch & t\u1ef1 b\u1ecf qua b\u00e0i Go+, kh\u00f4i ph\u1ee5c v\u1ecb tr\u00ed Miniplayer/c\u1eeda s\u1ed5 ch\u00ednh, n\u00fat \u0111i\u1ec1u khi\u1ec3n nh\u1ea1c tr\u00ean Taskbar Thumbnail Windows v\u00e0 b\u1eadt l\u1ea1i t\u1eeb System Tray. B\u1ea3n v1.9.0-rc.3 mang t\u1edbi K\u00ednh l\u1ecfng OpenGL GLSL & Living Light 32\u00d732, 9 theme, thu ph\u00f3ng \u1ea3nh b\u00eca l\u00f2 xo, gi\u1ea3m RAM ph\u00e1t nh\u1ea1c n\u1ec1n \u1edf Tray/Taskbar (#48), b\u1ea3o v\u1ec7 OpenGL context v\u00e0 Changelog trong app \u2014 c\u00f2n nh\u00e1nh main h\u01b0\u1edbng t\u1edbi v1.9.0 \u0111\u00e3 b\u1ed5 sung Polyphase Sinc Audio Resampler (#58), l\u01b0u tr\u1eef th\u1ed1ng nh\u1ea5t Setup/Portable & Reset 1 ch\u1ea1m (#60) v\u00e0 Smart Modular Lyrics Engine (#62: LRCLIB v2 lyricsfile, NetEase YRC/LRC, t\u00f9y ch\u1ecdn LyricsPlus KPOE gi\u1ecdng b\u00e8/song ca & \u0111\u1ec7m \u0111\u0129a 0 B RAM).",
      footer_tag: "Tr\u00ecnh nghe nh\u1ea1c SoundCloud thu\u1ea7n Rust & C\u1ed5ng OAuth",
      footer_fine:
        "Ph\u1ea7n m\u1ec1m m\u00e3 ngu\u1ed3n m\u1edf \u0111\u1ed9c l\u1eadp b\u1edfi Motlysuana; kh\u00f4ng li\u00ean k\u1ebft, kh\u00f4ng \u0111\u01b0\u1ee3c t\u00e0i tr\u1ee3 hay ch\u1ee9ng th\u1ef1c b\u1edfi SoundCloud Global Limited & Co. KG. T\u00ean \"SoundCloud\" ch\u1ec9 d\u00f9ng \u0111\u1ec3 ch\u1ec9 \u0111\u1ecbnh kh\u1ea3 n\u0103ng t\u01b0\u01a1ng th\u00edch d\u1ecbch v\u1ee5. Th\u00f4ng b\u00e1o b\u1ea3n quy\u1ec1n c\u00e1c crate Rust & LazerProOk1/soundcloud_mod \u0111\u01b0\u1ee3c l\u01b0u t\u1ea1i THIRD_PARTY_NOTICES.md.",
      gateway_ok: "Go \u00b7 Ho\u1ea1t \u0111\u1ed9ng ({sessions} phi\u00ean)",
      gateway_offline: "Go \u00b7 C\u1ed5ng OAuth"
    }
  };

  const LANG_META = {
    en: { code: "EN", name: "English" },
    vi: { code: "VI", name: "Ti\u1ebfng Vi\u1ec7t" },
    de: { code: "DE", name: "Deutsch" },
    ru: { code: "RU", name: "\u0420\u0443\u0441\u0441\u043a\u0438\u0439" },
    es: { code: "ES", name: "Espa\u00f1ol" },
    "zh-CN": { code: "\u4e2d\u6587", name: "\u7b80\u4f53\u4e2d\u6587" }
  };

  let curLang = "en";
  let langReqId = 0;
  let liveSessions = null;
  let curVuMode = "tray";
  let curEqPreset = "club";
  let curAudioState = "ready";

  const themeNames = {
    liquid: "Liquid Glass",
    oled: "OLED Pitch Black",
    navy: "Midnight Navy",
    nord: "Nord Arctic",
    rose: "Ros\u00e9 Pine",
    flat: "Flat Minimal"
  };

  function normalizeLang(raw) {
    if (!raw) return "en";
    const s = String(raw).trim().toLowerCase();
    if (s === "vi" || s.startsWith("vi-")) return "vi";
    if (s === "de" || s.startsWith("de-")) return "de";
    if (s === "ru" || s.startsWith("ru-")) return "ru";
    if (s === "es" || s.startsWith("es-")) return "es";
    if (s === "zh" || s.startsWith("zh-") || s === "zh_cn") return "zh-CN";
    return "en";
  }

  function evictUnusedLazyLangs(keepLang) {
    for (const key of Object.keys(dict)) {
      if (key !== "en" && key !== "vi" && key !== keepLang) {
        delete dict[key];
      }
    }
  }

  function commitLang(target, persist) {
    curLang = dict[target] ? target : "en";
    evictUnusedLazyLangs(curLang);
    document.documentElement.lang = curLang;
    const t = dict[curLang];
    const page = document.body ? document.body.getAttribute("data-page") : "";
    const nextTitle =
      page === "privacy"
        ? t.privacy_title
        : page === "terms"
          ? t.terms_title
          : page === "code-signing"
            ? t.codesign_title
            : t.page_title;
    if (nextTitle) document.title = nextTitle;

    // Privacy & Terms articles are authored in EN and VI; other UI languages fall back cleanly to EN legal copy.
    const legalLang = curLang === "vi" ? "vi" : "en";
    document.querySelectorAll("[data-lang-view]").forEach((el) => {
      el.hidden = el.getAttribute("data-lang-view") !== legalLang;
    });

    document.querySelectorAll("[data-i18n]").forEach((el) => {
      const k = el.getAttribute("data-i18n");
      if (t[k]) el.textContent = t[k];
    });

    const toggle = document.getElementById("lang-toggle");
    const label = document.getElementById("lang-label");
    const meta = LANG_META[curLang] || LANG_META.en;
    if (toggle && label) {
      label.textContent = meta.code;
      toggle.setAttribute("aria-label", `Language: ${meta.name}`);
    }

    document.querySelectorAll("[data-lang-select]").forEach((btn) => {
      const active = btn.getAttribute("data-lang-select") === curLang;
      btn.classList.toggle("is-active", active);
      btn.setAttribute("aria-checked", String(active));
    });

    if (persist) {
      try {
        localStorage.setItem("motly_lang", curLang);
      } catch {}
    }

    renderGatewayBadge();
    syncVuFoot();
    syncEqDesc();
    syncAudioStatus();
    syncMarqueeLabel();
  }

  function applyLang(lang, persist) {
    const target = normalizeLang(lang);
    const reqId = ++langReqId;
    if (dict[target]) {
      commitLang(target, persist);
      return;
    }
    fetch(`/assets/i18n/${encodeURIComponent(target)}.json`, { cache: "no-cache" })
      .then((r) => (r.ok ? r.json() : null))
      .then((pack) => {
        if (reqId !== langReqId) return;
        if (pack && typeof pack === "object") {
          dict[target] = Object.assign({}, dict.en, pack);
          commitLang(target, persist);
        } else {
          commitLang("en", persist);
        }
      })
      .catch(() => {
        if (reqId === langReqId) commitLang("en", persist);
      });
  }

  function renderGatewayBadge() {
    const badge = document.getElementById("gateway-status");
    if (!badge) return;
    const t = dict[curLang];
    badge.textContent =
      liveSessions !== null
        ? t.gateway_ok.replace("{sessions}", String(liveSessions))
        : t.gateway_offline;
  }

  // Accessible Marquee Pause Control (WCAG 2.2.2)
  const marqueeWrap = document.getElementById("marquee-wrap");
  const marqueePauseBtn = document.getElementById("marquee-pause");

  function syncMarqueeLabel() {
    if (!marqueeWrap || !marqueePauseBtn) return;
    const paused = marqueeWrap.classList.contains("is-paused");
    marqueePauseBtn.textContent = paused ? dict[curLang].play_ticker : dict[curLang].pause_ticker;
    marqueePauseBtn.setAttribute("aria-label", paused ? "Resume scrolling ticker" : "Pause scrolling ticker");
  }

  if (marqueeWrap && marqueePauseBtn) {
    marqueePauseBtn.addEventListener("click", () => {
      marqueeWrap.classList.toggle("is-paused");
      syncMarqueeLabel();
    });
  }

  // Mobile popover close on link navigation
  const mobileNav = document.getElementById("mobile-nav");
  if (mobileNav) {
    mobileNav.querySelectorAll("a").forEach((link) => {
      link.addEventListener("click", () => {
        if (typeof mobileNav.hidePopover === "function") {
          try {
            mobileNav.hidePopover();
          } catch {}
        }
      });
    });
  }

  // =========================================================================
  // REAL WEB AUDIO ENGINE — Modern Talking: Cheri Cheri Lady (30s Preview)
  // 10 real cascaded BiquadFilterNodes + GainNode + AnalyserNode FFT Canvas
  // =========================================================================
  const soundboard = document.getElementById("soundboard");
  const playBtn = document.getElementById("audio-play-btn");
  const seekEl = document.getElementById("audio-seek");
  const volEl = document.getElementById("audio-vol");
  const curTimeEl = document.getElementById("audio-cur");
  const durTimeEl = document.getElementById("audio-dur");
  const statusEl = document.getElementById("audio-status");
  const eqCanvas = document.getElementById("eq-canvas");
  const lyricEls = Array.from(document.querySelectorAll("#lyrics-list .lyric-line"));

  const EQ_FREQS = [31, 62, 125, 250, 500, 1000, 2000, 4000, 8000, 16000];
  const EQ_CURVES = {
    flat:  [0, 0, 0, 0, 0, 0, 0, 0, 0, 0],
    bass:  [7.5, 6.8, 4.5, 1.5, -0.5, -0.8, 0, 1.0, 1.5, 2.0],
    club:  [5.0, 6.2, 3.4, -0.6, 0.8, 2.0, 3.8, 5.2, 4.0, 2.8],
    vocal: [-3.2, -2.4, -1.0, 2.0, 5.2, 6.4, 5.6, 2.8, 0.5, -0.4],
    night: [1.5, 2.2, 1.6, 0.8, -0.4, -1.0, -2.0, -3.5, -5.0, -6.0]
  };

  let audioCtx = null;
  let audioBuffer = null;
  let sourceNode = null;
  let filterNodes = [];
  let gainNode = null;
  let analyserNode = null;
  let freqData = null;

  let isPlaying = false;
  let isLoadingAudio = false;
  let startCtxTime = 0;
  let pauseOffset = 0;
  let totalDuration = 29.99;
  let activeLyricIdx = -1;
  const lyricsScroller = document.getElementById("lyrics-list");

  function fmtTime(sec) {
    const s = Math.max(0, Math.floor(sec));
    const m = Math.floor(s / 60);
    const r = s % 60;
    return `${m}:${r < 10 ? "0" : ""}${r}`;
  }

  function syncAudioStatus() {
    if (!statusEl) return;
    const key = "audio_" + curAudioState;
    if (dict[curLang][key]) statusEl.textContent = dict[curLang][key];
  }

  function syncEqDesc() {
    const el = document.getElementById("eq-preset-desc");
    const key = "eq_desc_" + curEqPreset;
    if (el && dict[curLang][key]) el.textContent = dict[curLang][key];
  }

  function applyEqGains(preset) {
    curEqPreset = EQ_CURVES[preset] ? preset : "club";
    if (soundboard) soundboard.setAttribute("data-eq-preset", curEqPreset);
    syncEqDesc();

    const gains = EQ_CURVES[curEqPreset];
    if (audioCtx && filterNodes.length === EQ_FREQS.length) {
      const now = audioCtx.currentTime;
      let maxPos = 0;
      for (let i = 0; i < gains.length; i++) {
        if (gains[i] > maxPos) maxPos = gains[i];
        filterNodes[i].gain.setTargetAtTime(gains[i], now, 0.035);
      }
      // Auto-Headroom prevents digital clipping on heavy Bass Boost
      if (gainNode) {
        const userVol = volEl ? Number(volEl.value) / 100 : 0.8;
        const headroom = Math.pow(10, -Math.max(0, maxPos - 2) / 28);
        gainNode.gain.setTargetAtTime(userVol * headroom, now, 0.04);
      }
    }
  }

  async function ensureAudioGraph() {
    if (!audioCtx) {
      const Ctx = window.AudioContext || window.webkitAudioContext;
      audioCtx = new Ctx();
      filterNodes = EQ_FREQS.map((freq, idx) => {
        const f = audioCtx.createBiquadFilter();
        f.type = idx === 0 ? "lowshelf" : idx === EQ_FREQS.length - 1 ? "highshelf" : "peaking";
        f.frequency.value = freq;
        f.Q.value = 1.4;
        f.gain.value = EQ_CURVES[curEqPreset][idx] || 0;
        return f;
      });
      gainNode = audioCtx.createGain();
      analyserNode = audioCtx.createAnalyser();
      analyserNode.fftSize = 128;
      analyserNode.smoothingTimeConstant = 0.78;
      freqData = new Uint8Array(analyserNode.frequencyBinCount);

      for (let i = 0; i < filterNodes.length - 1; i++) {
        filterNodes[i].connect(filterNodes[i + 1]);
      }
      filterNodes[filterNodes.length - 1].connect(gainNode);
      gainNode.connect(analyserNode);
      analyserNode.connect(audioCtx.destination);
    }

    if (audioCtx.state === "suspended") {
      await audioCtx.resume();
    }

    if (!audioBuffer) {
      isLoadingAudio = true;
      curAudioState = "loading";
      syncAudioStatus();
      const resp = await fetch("/assets/cheri-preview.mp3");
      if (!resp.ok) throw new Error("audio fetch failed");
      const raw = await resp.arrayBuffer();
      audioBuffer = await audioCtx.decodeAudioData(raw);
      totalDuration = audioBuffer.duration || 30.0;
      if (durTimeEl) durTimeEl.textContent = fmtTime(totalDuration);
      isLoadingAudio = false;
    }

    applyEqGains(curEqPreset);
  }

  function stopSourceNode() {
    if (sourceNode) {
      sourceNode.onended = null;
      try {
        sourceNode.stop();
      } catch {}
      try {
        sourceNode.disconnect();
      } catch {}
      sourceNode = null;
    }
  }

  function getPlaybackPosition() {
    if (!isPlaying || !audioCtx) return pauseOffset;
    const raw = audioCtx.currentTime - startCtxTime;
    const dur = totalDuration > 0 ? totalDuration : 29.99;
    return ((raw % dur) + dur) % dur;
  }

  async function startPlaybackAt(offsetSec) {
    if (isLoadingAudio) return;
    try {
      await ensureAudioGraph();
      stopSourceNode();
      pauseOffset = Math.max(0, Math.min(offsetSec, Math.max(0, totalDuration - 0.05)));

      const src = audioCtx.createBufferSource();
      src.buffer = audioBuffer;
      src.loop = true;
      src.connect(filterNodes[0]);
      src.start(0, pauseOffset);
      sourceNode = src;
      startCtxTime = audioCtx.currentTime - pauseOffset;
      isPlaying = true;
      curAudioState = "playing";
      if (soundboard) soundboard.setAttribute("data-playing", "true");
      document.documentElement.setAttribute("data-music-playing", "true");
      if (playBtn) playBtn.setAttribute("aria-label", "Pause Cheri Cheri Lady");
      updateLyricsUI(pauseOffset);
      syncAudioStatus();
      wakeSpectrum();
    } catch {
      isLoadingAudio = false;
      isPlaying = false;
      curAudioState = "error";
      document.documentElement.removeAttribute("data-music-playing");
      syncAudioStatus();
    }
  }

  function pausePlayback() {
    if (!isPlaying) return;
    pauseOffset = getPlaybackPosition();
    stopSourceNode();
    isPlaying = false;
    curAudioState = "paused";
    if (soundboard) soundboard.setAttribute("data-playing", "false");
    document.documentElement.removeAttribute("data-music-playing");
    if (playBtn) playBtn.setAttribute("aria-label", "Play Cheri Cheri Lady");
    syncAudioStatus();
  }

  function updateLyricsUI(pos) {
    if (lyricEls.length === 0) return;
    let nextIdx = 0;
    for (let i = 0; i < lyricEls.length; i++) {
      const t = parseFloat(lyricEls[i].getAttribute("data-time") || "0");
      if (pos + 0.08 >= t) nextIdx = i;
    }
    if (nextIdx !== activeLyricIdx) {
      activeLyricIdx = nextIdx;
      lyricEls.forEach((el, i) => {
        el.classList.toggle("is-active", i === nextIdx);
        el.classList.toggle("is-past", i < nextIdx);
      });
      if (lyricsScroller && isPlaying) {
        const el = lyricEls[nextIdx];
        const targetTop = Math.max(0, el.offsetTop - lyricsScroller.clientHeight * 0.36 + el.offsetHeight * 0.5);
        lyricsScroller.scrollTo({ top: targetTop, behavior: "smooth" });
      }
    }
  }

  if (soundboard && playBtn) {
    playBtn.addEventListener("click", () => {
      if (isPlaying) pausePlayback();
      else startPlaybackAt(pauseOffset);
    });

    if (seekEl) {
      seekEl.addEventListener("input", () => {
        const target = (Number(seekEl.value) / 1000) * totalDuration;
        if (curTimeEl) curTimeEl.textContent = fmtTime(target);
        updateLyricsUI(target);
        if (isPlaying) startPlaybackAt(target);
        else pauseOffset = target;
      });
    }

    if (volEl) {
      volEl.addEventListener("input", () => {
        applyEqGains(curEqPreset);
      });
    }

    lyricEls.forEach((el) => {
      el.addEventListener("click", () => {
        const t = parseFloat(el.getAttribute("data-time") || "0");
        startPlaybackAt(t);
      });
    });

    const eqButtons = Array.from(soundboard.querySelectorAll("[data-eq-select]"));
    eqButtons.forEach((btn) => {
      btn.addEventListener("click", () => {
        const preset = btn.getAttribute("data-eq-select") || "club";
        applyEqGains(preset);
        eqButtons.forEach((b) => {
          const active = b === btn;
          b.classList.toggle("is-active", active);
          b.setAttribute("aria-pressed", String(active));
        });
      });
    });
  }

  // Real-time 60fps FFT Spectrum Canvas Renderer (Zero-spin when paused)
  let spectrumRaf = 0;
  let spectrumAccent = "#ff5c1a";
  let spectrumAccentSoft = "#ff9c5c";
  let spectrumAccent2 = "#ff3b6b";

  function refreshSpectrumPalette() {
    const cs = getComputedStyle(document.documentElement);
    spectrumAccent = cs.getPropertyValue("--accent").trim() || "#ff5c1a";
    spectrumAccentSoft = cs.getPropertyValue("--accent-soft").trim() || "#ff9c5c";
    spectrumAccent2 = cs.getPropertyValue("--accent-2").trim() || "#ff3b6b";
  }

  function drawSpectrumFrame() {
    if (!eqCanvas) return;
    const ctx2d = eqCanvas.getContext("2d");
    if (!ctx2d) return;
    const w = eqCanvas.width;
    const h = eqCanvas.height;
    ctx2d.clearRect(0, 0, w, h);

    const grad = ctx2d.createLinearGradient(0, h, 0, 8);
    grad.addColorStop(0, spectrumAccent);
    grad.addColorStop(0.65, spectrumAccentSoft);
    grad.addColorStop(1, spectrumAccent2);

    const bars = 40;
    const gap = 4;
    const barW = (w - gap * (bars - 1)) / bars;

    if (isPlaying && analyserNode && freqData) {
      analyserNode.getByteFrequencyData(freqData);
      const pos = getPlaybackPosition() % totalDuration;
      if (seekEl) seekEl.value = String(Math.round((pos / totalDuration) * 1000));
      if (curTimeEl) curTimeEl.textContent = fmtTime(pos);
      updateLyricsUI(pos);
    }

    for (let i = 0; i < bars; i++) {
      let norm;
      if (isPlaying && freqData) {
        const bin = Math.min(freqData.length - 1, Math.floor((i / bars) * (freqData.length * 0.82)));
        norm = Math.max(0.08, freqData[bin] / 255);
      } else {
        const wave = Math.sin(i * 0.34 + 0.8) * 0.25 + Math.cos(i * 0.19 - 0.5) * 0.2 + 0.45;
        norm = 0.14 + wave * 0.36;
      }
      const barH = Math.max(8, norm * (h - 14));
      const x = i * (barW + gap);
      const y = h - barH;

      ctx2d.fillStyle = grad;
      ctx2d.beginPath();
      if (typeof ctx2d.roundRect === "function") {
        ctx2d.roundRect(x, y, barW, barH, [4, 4, 2, 2]);
      } else {
        ctx2d.rect(x, y, barW, barH);
      }
      ctx2d.fill();
    }

    if (isPlaying) {
      spectrumRaf = requestAnimationFrame(drawSpectrumFrame);
    } else {
      spectrumRaf = 0;
    }
  }

  function wakeSpectrum() {
    if (!eqCanvas) return;
    if (!spectrumRaf) {
      spectrumRaf = requestAnimationFrame(drawSpectrumFrame);
    }
  }

  if (eqCanvas) {
    refreshSpectrumPalette();
    drawSpectrumFrame();
  }

  // =========================================================================
  // 6 Native Themes Material Gallery Switcher (with View Transition support)
  // =========================================================================
  const themeButtons = Array.from(document.querySelectorAll("[data-theme-preview]"));
  const navThemeName = document.getElementById("nav-theme-name");

  function setTheme(theme, persist) {
    const clean = themeNames[theme] ? theme : "liquid";
    if (clean === "liquid") {
      document.documentElement.removeAttribute("data-preview-theme");
    } else {
      document.documentElement.setAttribute("data-preview-theme", clean);
    }
    themeButtons.forEach((b) => {
      const active = b.getAttribute("data-theme-preview") === clean;
      b.classList.toggle("is-active", active);
      b.setAttribute("aria-pressed", String(active));
    });
    if (navThemeName) navThemeName.textContent = themeNames[clean];
    refreshSpectrumPalette();
    if (!isPlaying) drawSpectrumFrame();

    if (persist) {
      try {
        localStorage.setItem("motly_theme", clean);
      } catch {}
    }
  }

  let savedTheme = null;
  try {
    savedTheme = localStorage.getItem("motly_theme");
  } catch {}
  if (savedTheme && themeNames[savedTheme]) {
    setTheme(savedTheme, false);
  }

  themeButtons.forEach((btn) => {
    btn.addEventListener("click", () => {
      setTheme(btn.getAttribute("data-theme-preview") || "liquid", true);
    });
  });

  // =========================================================================
  // Accessible Roving-Tabindex Tabs (modern-web-guidance/tabs)
  // =========================================================================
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
            if (selected) panel.removeAttribute("hidden");
            else panel.setAttribute("hidden", "until-found");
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
      if (focusTab) nextTab.focus();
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

  // =========================================================================
  // Interactive LED VU-Meter Memory Benchmark
  // =========================================================================
  const vuBench = document.getElementById("vu-bench");
  const LED_COUNT = 32;
  const vuPresets = {
    tray: {
      motly: { leds: 1, val: "3.9", unit: "MB" },
      elec: { leds: 27, val: "246+", unit: "MB" },
      web: { leds: 31, val: "286", unit: "MB" },
      footKey: "vu_foot_tray"
    },
    play: {
      motly: { leds: 4, val: "34.9", unit: "MB" },
      elec: { leds: 27, val: "246+", unit: "MB" },
      web: { leds: 31, val: "286", unit: "MB" },
      footKey: "vu_foot_play"
    },
    size: {
      motly: { leds: 2, val: "10.9", unit: "MB" },
      elec: { leds: 6, val: "~43", unit: "MB" },
      web: { leds: 31, val: "~220", unit: "MB" },
      footKey: "vu_foot_size"
    }
  };
  let vuTimers = [];

  function syncVuFoot() {
    const foot = document.getElementById("vu-foot");
    const preset = vuPresets[curVuMode];
    if (foot && preset && dict[curLang][preset.footKey]) {
      foot.textContent = dict[curLang][preset.footKey];
    }
  }

  function buildLedTrack(id) {
    const el = document.getElementById(id);
    if (!el || el.childElementCount > 0) return el;
    const frag = document.createDocumentFragment();
    for (let i = 0; i < LED_COUNT; i++) {
      const dot = document.createElement("span");
      dot.className = "vu-led";
      frag.append(dot);
    }
    el.append(frag);
    return el;
  }

  function runVuMeter(mode, animate) {
    curVuMode = vuPresets[mode] ? mode : "tray";
    const preset = vuPresets[curVuMode];
    vuTimers.forEach((t) => clearTimeout(t));
    vuTimers = [];

    const reduced = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const shouldAnim = animate && !reduced;

    ["motly", "elec", "web"].forEach((key) => {
      const track = buildLedTrack("vu-track-" + key);
      const valEl = document.getElementById("vu-val-" + key);
      const unitEl = document.getElementById("vu-unit-" + key);
      const cfg = preset[key];
      if (valEl) valEl.textContent = cfg.val;
      if (unitEl) unitEl.textContent = cfg.unit;
      if (!track) return;

      const leds = Array.from(track.children);
      leds.forEach((d) => d.classList.remove("is-lit"));
      for (let i = 0; i < cfg.leds; i++) {
        if (shouldAnim) {
          vuTimers.push(
            setTimeout(() => {
              if (leds[i]) leds[i].classList.add("is-lit");
            }, i * 22)
          );
        } else if (leds[i]) {
          leds[i].classList.add("is-lit");
        }
      }
    });

    if (vuBench) {
      vuBench.setAttribute("data-vu-mode", curVuMode);
      vuBench.querySelectorAll("[data-vu-select]").forEach((btn) => {
        const active = btn.getAttribute("data-vu-select") === curVuMode;
        btn.classList.toggle("is-active", active);
        btn.setAttribute("aria-pressed", String(active));
      });
    }
    syncVuFoot();
  }

  if (vuBench) {
    runVuMeter("tray", false);
    vuBench.querySelectorAll("[data-vu-select]").forEach((btn) => {
      btn.addEventListener("click", () => {
        runVuMeter(btn.getAttribute("data-vu-select") || "tray", true);
      });
    });
    const replayBtn = document.getElementById("vu-replay");
    if (replayBtn) {
      replayBtn.addEventListener("click", () => runVuMeter(curVuMode, true));
    }
  }

  // 6-language popover switcher (lazy-loads DE/RU/ES/zh-CN on demand)
  const langBtn = document.getElementById("lang-toggle");
  const langMenu = document.getElementById("lang-menu");
  const supportsPopover = typeof HTMLElement !== "undefined" && "showPopover" in HTMLElement.prototype;

  function closeLangMenu() {
    if (!langMenu) return;
    if (supportsPopover && typeof langMenu.hidePopover === "function") {
      try {
        langMenu.hidePopover();
      } catch {}
    } else {
      langMenu.classList.remove("is-open");
    }
  }

  if (langBtn && langMenu) {
    if (!supportsPopover) {
      langBtn.addEventListener("click", (e) => {
        e.stopPropagation();
        langMenu.classList.toggle("is-open");
      });
      document.addEventListener("click", (e) => {
        if (!langMenu.contains(e.target) && e.target !== langBtn) {
          langMenu.classList.remove("is-open");
        }
      });
      document.addEventListener("keydown", (e) => {
        if (e.key === "Escape") langMenu.classList.remove("is-open");
      });
    }

    langMenu.querySelectorAll("[data-lang-select]").forEach((item) => {
      item.addEventListener("click", () => {
        const chosen = item.getAttribute("data-lang-select") || "en";
        applyLang(chosen, true);
        closeLangMenu();
      });
    });
  } else if (langBtn) {
    langBtn.addEventListener("click", () => {
      applyLang(curLang === "en" ? "vi" : "en", true);
    });
  }

  let savedLang = null;
  try {
    savedLang = localStorage.getItem("motly_lang");
  } catch {}
  if (savedLang && LANG_META[normalizeLang(savedLang)]) {
    applyLang(savedLang, false);
  } else {
    const detected = normalizeLang(navigator.language || "");
    if (detected !== "en") {
      applyLang(detected, false);
    } else {
      commitLang("en", false);
    }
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

  // Scrollspy aria-current sync + IntersectionObserver fallback (modern-web-guidance/scrollspy)
  const navLinks = Array.from(document.querySelectorAll('.primary-nav a[href^="#"]'));
  if (navLinks.length > 0) {
    if (CSS.supports("scroll-target-group: auto")) {
      const syncAriaCurrent = () => {
        const currentLink = document.querySelector(".primary-nav a:target-current");
        navLinks.forEach((link) => {
          link.setAttribute("aria-current", link === currentLink ? "true" : "false");
        });
      };
      syncAriaCurrent();
      document.addEventListener("scrollend", syncAriaCurrent);
    } else {
      const sections = navLinks
        .map((l) => document.getElementById(l.getAttribute("href").slice(1)))
        .filter(Boolean);
      const setActive = (id) => {
        navLinks.forEach((link) => {
          const isActive = link.getAttribute("href") === "#" + id;
          link.classList.toggle("target-current", isActive);
          link.setAttribute("aria-current", String(isActive));
        });
      };
      if (sections[0]) setActive(sections[0].id);
      const observer = new IntersectionObserver(
        (entries) => {
          for (const entry of entries) {
            if (entry.isIntersecting) setActive(entry.target.id);
          }
        },
        { rootMargin: "-40% 0px -50% 0px", threshold: 0 }
      );
      sections.forEach((sec) => observer.observe(sec));
    }
  }
})();
