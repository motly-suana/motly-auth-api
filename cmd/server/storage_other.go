//go:build !linux

package main

import (
	"log/slog"
	"os"
)

func prepareDataDirAndDropPrivs(dataDir string, _ *slog.Logger) error {
	if dataDir == "" {
		return nil
	}
	return os.MkdirAll(dataDir, 0o700)
}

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
