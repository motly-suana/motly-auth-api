// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Command server runs the MotlySCL OAuth + API gateway.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/motly-suana/motly-auth-api/internal/config"
	"github.com/motly-suana/motly-auth-api/internal/httpapi"
	"github.com/motly-suana/motly-auth-api/internal/soundcloud"
	"github.com/motly-suana/motly-auth-api/internal/store"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		log.Error("invalid configuration", "err", err)
		os.Exit(1)
	}

	st := store.New(cfg.LoginTTL, cfg.SessionTTL)
	var remote store.RemoteBackend
	if cfg.HasRemoteStore() {
		remote = store.NewUpstashBackend(cfg.UpstashURL, cfg.UpstashToken)
		log.Info("upstash remote session store enabled")
	}
	st.ConfigurePersistence(cfg.SessionKey, remote)

	if err := prepareDataDirAndDropPrivs(cfg.DataDir, log); err != nil {
		log.Error("cannot prepare DATA_DIR", "err", err)
		os.Exit(1)
	}

	persistPath := ""
	storageWritable := false
	storageMode := "memory"
	if cfg.DataDir != "" {
		if err := probeDataDirWritable(cfg.DataDir); err != nil {
			log.Error("DATA_DIR is not writable — sessions will NOT persist across restarts", "dir", cfg.DataDir, "uid", os.Geteuid(), "err", err)
		} else {
			storageWritable = true
			storageMode = "volume"
		}
		persistPath = filepath.Join(cfg.DataDir, "sessions.enc")
		if err := st.LoadFile(persistPath, cfg.SessionKey); err != nil {
			log.Warn("starting with an empty session store", "err", err)
		}
	}
	if cfg.HasRemoteStore() {
		if storageMode == "volume" {
			storageMode = "volume+upstash"
		} else {
			storageMode = "upstash"
			storageWritable = true
		}
	} else if cfg.DataDir == "" {
		log.Warn("no DATA_DIR or Upstash configured: sessions live in memory only across restarts")
	}

	sc, err := soundcloud.New(soundcloud.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		WebClientID:  cfg.WebClientID,
		RedirectURI:  cfg.RedirectURI(),
		AuthBase:     cfg.AuthBaseURL,
		APIBase:      cfg.APIBaseURL,
	}, st)
	if err != nil {
		log.Error("cannot create SoundCloud client", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Give maintenance its own context cancelled AFTER srv.Shutdown finishes, so any
	// in-flight login or single-use refresh token rotated during SIGTERM drain is
	// guaranteed to be flushed to /data/sessions.enc before exit.
	maintCtx, cancelMaint := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		st.RunMaintenance(maintCtx, persistPath, cfg.SessionKey, 2*time.Second, log)
	}()

	app := httpapi.New(cfg, st, sc, log)
	app.StorageMode = storageMode
	app.StorageWritable = storageWritable
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           app.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}

	go func() {
		log.Info("listening", "addr", cfg.Addr, "redirect_uri", cfg.RedirectURI())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server stopped", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	cancelMaint()
	wg.Wait() // final session flush after all HTTP handlers have drained
}
