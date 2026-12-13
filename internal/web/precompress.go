// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package web

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
)

const minPrecompressBytes = 256

type precompressedAsset struct {
	gz          []byte
	contentType string
	etag        string
}

type precompressedStore struct {
	entries map[string]precompressedAsset
}

func isPrecompressibleExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".html", ".css", ".js", ".json", ".svg", ".sh", ".ps1", ".txt":
		return true
	default:
		return false
	}
}

func contentTypeForPath(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".sh", ".ps1", ".txt":
		return "text/plain; charset=utf-8"
	default:
		if ct := mime.TypeByExtension(path.Ext(name)); ct != "" {
			return ct
		}
		return "application/octet-stream"
	}
}

func newPrecompressedStore(fsys fs.FS) *precompressedStore {
	entries := make(map[string]precompressedAsset)
	_ = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !isPrecompressibleExt(path.Ext(p)) {
			return nil
		}
		raw, readErr := fs.ReadFile(fsys, p)
		if readErr != nil || len(raw) < minPrecompressBytes {
			return nil
		}
		var buf bytes.Buffer
		gw, gzErr := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		if gzErr != nil {
			return nil
		}
		if _, wErr := gw.Write(raw); wErr != nil {
			_ = gw.Close()
			return nil
		}
		if cErr := gw.Close(); cErr != nil {
			return nil
		}
		gz := buf.Bytes()
		if len(gz) >= len(raw) {
			return nil
		}
		sum := sha256.Sum256(gz)
		entries[p] = precompressedAsset{
			gz:          append([]byte(nil), gz...),
			contentType: contentTypeForPath(p),
			etag:        `W/"` + hex.EncodeToString(sum[:8]) + `-gz"`,
		}
		return nil
	})
	return &precompressedStore{entries: entries}
}

// AcceptsGzip reports whether an Accept-Encoding header permits gzip with q > 0.
func AcceptsGzip(header string) bool {
	for _, part := range strings.Split(header, ",") {
		enc := strings.TrimSpace(part)
		name, params, hasParams := strings.Cut(enc, ";")
		if !strings.EqualFold(strings.TrimSpace(name), "gzip") {
			continue
		}
		if hasParams {
			for _, p := range strings.Split(params, ";") {
				k, v, ok := strings.Cut(strings.TrimSpace(p), "=")
				if ok && strings.EqualFold(strings.TrimSpace(k), "q") {
					if q, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil && q <= 0 {
						return false
					}
				}
			}
		}
		return true
	}
	return false
}

// serveGzip serves a pre-compressed embedded file when the client accepts gzip
// and is not requesting a byte range. Returns true if the request was handled.
func (s *precompressedStore) serveGzip(w http.ResponseWriter, r *http.Request, name string) bool {
	if s == nil || r.Header.Get("Range") != "" || !AcceptsGzip(r.Header.Get("Accept-Encoding")) {
		return false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	asset, ok := s.entries[name]
	if !ok {
		return false
	}
	h := w.Header()
	h.Add("Vary", "Accept-Encoding")
	h.Set("ETag", asset.etag)
	if inm := r.Header.Get("If-None-Match"); inm != "" && strings.Contains(inm, asset.etag) {
		w.WriteHeader(http.StatusNotModified)
		return true
	}
	if h.Get("Content-Type") == "" {
		h.Set("Content-Type", asset.contentType)
	}
	h.Set("Content-Encoding", "gzip")
	h.Set("Content-Length", strconv.Itoa(len(asset.gz)))
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(asset.gz)
	}
	return true
}
