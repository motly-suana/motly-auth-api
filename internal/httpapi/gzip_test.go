// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package httpapi

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGzipMiddleware(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/html":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<!doctype html><h1>MotlySCL</h1>" + strings.Repeat("hello ", 40)))
		case "/bin":
			w.Header().Set("Content-Type", "image/webp")
			_, _ = w.Write([]byte("RIFFxxxxWEBP"))
		case "/tracks/1/stream":
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("stream-bypass"))
		}
	})
	h := gzipMiddleware(inner)

	// 1. Compressible HTML with Accept-Encoding: gzip
	req := httptest.NewRequest(http.MethodGet, "/html", nil)
	req.Header.Set("Accept-Encoding", "gzip, deflate")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding=%q, want gzip", got)
	}
	if !strings.Contains(rec.Header().Get("Vary"), "Accept-Encoding") {
		t.Fatalf("Vary=%q, want Accept-Encoding", rec.Header().Get("Vary"))
	}
	gr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	body, err := io.ReadAll(gr)
	_ = gr.Close()
	if err != nil || !strings.Contains(string(body), "MotlySCL") {
		t.Fatalf("decoded body=%q err=%v", string(body), err)
	}

	// 2. Binary WebP stays uncompressed
	req = httptest.NewRequest(http.MethodGet, "/bin", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("binary asset compressed unexpectedly: %q", got)
	}

	// 3. /stream path is never wrapped
	req = httptest.NewRequest(http.MethodGet, "/tracks/1/stream", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("stream path compressed unexpectedly: %q", got)
	}
}

func TestGzipRejectsQZeroSkipsRangeAndDoesNotCommitStatusOnPanic(t *testing.T) {
	if acceptsGzip("gzip;q=0.0") || acceptsGzip("gzip;q=0.00") || acceptsGzip("gzip;q=0") {
		t.Fatalf("acceptsGzip should reject q=0 / q=0.0")
	}
	if !acceptsGzip("gzip;q=0.5") {
		t.Fatalf("acceptsGzip should accept q=0.5")
	}

	rangeHandler := gzipMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Range", "bytes 0-3/10")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte("abcd"))
	}))
	req := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	req.Header.Set("Range", "bytes=0-3")
	rec := httptest.NewRecorder()
	rangeHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusPartialContent || rec.Header().Get("Content-Encoding") != "" || rec.Body.String() != "abcd" {
		t.Fatalf("Range response corrupted: code=%d enc=%q body=%q", rec.Code, rec.Header().Get("Content-Encoding"), rec.Body.String())
	}

	panicking := gzipMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		panic("boom")
	}))
	pReq := httptest.NewRequest(http.MethodGet, "/me", nil)
	pReq.Header.Set("Accept-Encoding", "gzip")
	pRec := httptest.NewRecorder()
	recovered := false
	func() {
		defer func() {
			if recover() != nil {
				recovered = true
			}
		}()
		panicking.ServeHTTP(pRec, pReq)
	}()
	if !recovered {
		t.Fatalf("expected panic to propagate to outer recover middleware")
	}
	pRec.WriteHeader(http.StatusInternalServerError)
	if pRec.Code != http.StatusInternalServerError {
		t.Fatalf("expected outer 500 after panic unwind, got %d", pRec.Code)
	}

	tinyHandler := gzipMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", "15")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	tReq := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	tReq.Header.Set("Accept-Encoding", "gzip")
	tRec := httptest.NewRecorder()
	tinyHandler.ServeHTTP(tRec, tReq)
	if tRec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("expected tiny known Content-Length to skip gzip, got %q", tRec.Header().Get("Content-Encoding"))
	}

	// writeJSON sets Content-Length so tiny status polls bypass the gzip writer pool,
	// while larger JSON payloads (>= minGzipContentLength) still compress cleanly.
	smallJSON := gzipMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "pending"})
	}))
	sReq := httptest.NewRequest(http.MethodGet, "/auth/login/status", nil)
	sReq.Header.Set("Accept-Encoding", "gzip")
	sRec := httptest.NewRecorder()
	smallJSON.ServeHTTP(sRec, sReq)
	if sRec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("expected tiny writeJSON response to skip gzip, got %q", sRec.Header().Get("Content-Encoding"))
	}
	if sRec.Header().Get("Content-Length") == "" {
		t.Fatalf("expected writeJSON to set Content-Length")
	}

	bigJSON := gzipMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"payload": strings.Repeat("motly-", 80)})
	}))
	bReq := httptest.NewRequest(http.MethodGet, "/me", nil)
	bReq.Header.Set("Accept-Encoding", "gzip")
	bRec := httptest.NewRecorder()
	bigJSON.ServeHTTP(bRec, bReq)
	if bRec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected large writeJSON response to be gzipped, got %q", bRec.Header().Get("Content-Encoding"))
	}
}
