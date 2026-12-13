// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package httpapi exposes the MotlySCL-compatible HTTP API.
package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/motly-suana/motly-auth-api/internal/config"
	"github.com/motly-suana/motly-auth-api/internal/ratelimit"
	"github.com/motly-suana/motly-auth-api/internal/soundcloud"
	"github.com/motly-suana/motly-auth-api/internal/store"
	"github.com/motly-suana/motly-auth-api/internal/web"
)

// App wires handlers to their dependencies.
type App struct {
	Cfg             *config.Config
	Store           *store.Store
	SC              *soundcloud.Client
	AuthLimiter     *ratelimit.Limiter // per client IP, protects /auth/login
	StatusLimiter   *ratelimit.Limiter // per client IP, protects /auth/login/status polling
	SessionLimiter  *ratelimit.Limiter // per session, protects the SoundCloud quota
	Log             *slog.Logger
	StorageMode     string // "volume", "upstash", "volume+upstash", or "memory"
	StorageWritable bool
}

// New builds an App with sane default limits.
func New(cfg *config.Config, st *store.Store, sc *soundcloud.Client, log *slog.Logger) *App {
	return &App{
		Cfg:            cfg,
		Store:          st,
		SC:             sc,
		AuthLimiter:    ratelimit.New(20, 10),
		StatusLimiter:  ratelimit.New(240, 60),
		SessionLimiter: ratelimit.New(240, 60),
		Log:            log,
	}
}

// Routes returns the fully wrapped HTTP handler.
func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()

	web.RegisterRoutes(mux)

	mux.HandleFunc("GET /healthz", a.health)

	mux.HandleFunc("GET /auth/login", a.login)
	mux.HandleFunc("GET /auth/callback", a.callback)
	mux.HandleFunc("GET /auth/login/status", a.loginStatus)
	mux.HandleFunc("POST /auth/logout", a.session(a.logout))

	mux.HandleFunc("GET /me", a.session(a.me))
	mux.HandleFunc("GET /me/likes/tracks", a.session(a.paged("likes_tracks", "/me/likes/tracks")))
	mux.HandleFunc("GET /me/likes/playlists", a.session(a.paged("likes_playlists", "/me/likes/playlists")))
	mux.HandleFunc("GET /me/playlists", a.session(a.paged("playlists", "/me/playlists")))
	mux.HandleFunc("GET /me/feed/tracks", a.session(a.paged("feed_tracks", "/me/feed/tracks")))
	mux.HandleFunc("GET /me/followings/tracks", a.session(a.paged("followings_tracks", "/me/followings/tracks")))
	mux.HandleFunc("GET /discover/selections", a.session(a.discoverSelections))
	mux.HandleFunc("GET /discover/system-playlists/{urn}", a.session(a.discoverSystemPlaylist))
	mux.HandleFunc("GET /discover/play-history", a.session(a.discoverPlayHistory))

	mux.HandleFunc("POST /likes/tracks/{urn}", a.session(a.likeTrack))
	mux.HandleFunc("DELETE /likes/tracks/{urn}", a.session(a.likeTrack))

	mux.HandleFunc("PUT /me/followings/{urn}", a.session(a.follow))
	mux.HandleFunc("DELETE /me/followings/{urn}", a.session(a.follow))
	mux.HandleFunc("GET /users/{me}/followings/{urn}", a.session(a.isFollowing))

	mux.HandleFunc("GET /tracks", a.session(a.tracksBatch))
	mux.HandleFunc("GET /tracks/{urn}", a.session(a.track))
	mux.HandleFunc("GET /tracks/{urn}/stream", a.session(a.stream))

	return a.chain(gzipMiddleware(mux))
}
