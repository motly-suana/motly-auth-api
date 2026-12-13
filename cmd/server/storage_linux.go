//go:build linux

// SPDX-FileCopyrightText: Copyright (C) 2026 Motlysuana and motly-auth-api contributors
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"syscall"
)

const (
	// Matches gcr.io/distroless/static-debian12:nonroot.
	nonrootUID = 65532
	nonrootGID = 65532
)

// prepareDataDirAndDropPrivs fixes ownership of root-mounted persistent volumes
// (such as Railway's default root:root 0755 /data mount) and then drops process
// privileges to nonroot (65532:65532) before any network listener starts.
func prepareDataDirAndDropPrivs(dataDir string, log *slog.Logger) error {
	if dataDir != "" {
		if err := os.MkdirAll(dataDir, 0o700); err != nil {
			return err
		}
	}
	if os.Geteuid() != 0 {
		return nil
	}
	if dataDir != "" {
		if err := chownDataDir(dataDir, nonrootUID, nonrootGID); err != nil {
			log.Warn("could not chown DATA_DIR to nonroot; continuing as current user", "dir", dataDir, "err", err)
			return nil
		}
	}
	if err := syscall.Setgid(nonrootGID); err != nil {
		log.Warn("could not drop GID to nonroot", "gid", nonrootGID, "err", err)
		return nil
	}
	if err := syscall.Setuid(nonrootUID); err != nil {
		log.Warn("could not drop UID to nonroot", "uid", nonrootUID, "err", err)
		return nil
	}
	log.Info("dropped privileges to nonroot", "uid", os.Geteuid(), "gid", os.Getegid())
	return nil
}

func chownDataDir(dir string, uid, gid int) error {
	if err := os.Chown(dir, uid, gid); err != nil {
		return err
	}
	_ = os.Chmod(dir, 0o700)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		_ = os.Chown(filepath.Join(dir, entry.Name()), uid, gid)
	}
	return nil
}

// probeDataDirWritable verifies the process can actually create and remove files
// inside dataDir (catching read-only or root-owned volume mounts at startup).
func probeDataDirWritable(dataDir string) error {
	f, err := os.CreateTemp(dataDir, ".write-probe-*")
	if err != nil {
		return err
	}
	name := f.Name()
	closeErr := f.Close()
	rmErr := os.Remove(name)
	if closeErr != nil {
		return closeErr
	}
	return rmErr
}
