// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestProbeDataDirWritableDetectsWritableAndReadOnlyDirs(t *testing.T) {
	dir := t.TempDir()
	if err := probeDataDirWritable(dir); err != nil {
		t.Fatalf("expected temp dir to be writable, got: %v", err)
	}

	// Ensure no leftover probe files remain.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected 0 leftover files, found %d", len(entries))
	}

	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		ro := filepath.Join(dir, "readonly")
		if err := os.Mkdir(ro, 0o555); err != nil {
			t.Fatalf("Mkdir: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(ro, 0o700) })
		if err := probeDataDirWritable(ro); err == nil {
			t.Fatalf("expected read-only dir probe to fail with permission denied")
		}
	}
}
