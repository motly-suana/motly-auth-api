// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package web serves the embedded MotlySCL & Motly Auth Gateway landing page at /.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed index.html privacy.html terms.html code-signing.html install.sh install.ps1 all:assets
var files embed.FS

// RegisterRoutes attaches the root showcase page, static assets, favicon, and robots.txt
// using Go 1.22+ exact root matching (GET /{$}) so unknown paths still return 404.
func RegisterRoutes(mux *http.ServeMux) {
	assetsFS, err := fs.Sub(files, "assets")
	if err != nil {
		panic(err)
	}
	assetServer := http.FileServerFS(assetsFS)
	precomp := newPrecompressedStore(files)
	ghFeed := newGitHubFeed()

	serveEmbedded := func(w http.ResponseWriter, r *http.Request, name string) {
		if precomp.serveGzip(w, r, name) {
			return
		}
		http.ServeFileFS(w, r, files, name)
	}

	mux.HandleFunc("GET /api/github-stats", ghFeed.handleStats)
	mux.HandleFunc("GET /assets/star-history.svg", ghFeed.handleStarHistorySVG)

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		serveEmbedded(w, r, "index.html")
	})

	mux.HandleFunc("GET /privacy", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		serveEmbedded(w, r, "privacy.html")
	})

	mux.HandleFunc("GET /terms", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		serveEmbedded(w, r, "terms.html")
	})

	mux.HandleFunc("GET /code-signing", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		serveEmbedded(w, r, "code-signing.html")
	})

	mux.HandleFunc("GET /install.sh", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		serveEmbedded(w, r, "install.sh")
	})

	mux.HandleFunc("GET /install.ps1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		serveEmbedded(w, r, "install.ps1")
	})

	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		info, statErr := fs.Stat(assetsFS, clean)
		if statErr != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		// Revalidate JS, CSS, and lazy i18n JSON packs on every load (including CDN edges) so UI copy/styles never drift from HTML across deploys.
		if strings.HasSuffix(clean, ".js") || strings.HasSuffix(clean, ".css") || strings.HasSuffix(clean, ".json") {
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("CDN-Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=86400")
		}
		if precomp.serveGzip(w, r, "assets/"+clean) {
			return
		}
		assetServer.ServeHTTP(w, r)
	})))

	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFileFS(w, r, files, "assets/icon-32.png")
	})

	mux.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write([]byte("User-agent: *\nAllow: /$\nAllow: /code-signing\nAllow: /privacy\nAllow: /terms\nDisallow: /auth/\nDisallow: /me\nDisallow: /tracks\nDisallow: /likes\nDisallow: /users\n"))
	})
}
