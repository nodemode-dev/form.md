package main

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

const desktopLogName = "form-md.log"

func desktopLog(dataDir string, base *slog.Logger) (*slog.Logger, io.Closer, string, error) {
	path := filepath.Join(dataDir, desktopLogName)
	if _, err := os.Stat(path); err == nil {
		_ = os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC|os.O_APPEND, 0o600)
	if err != nil {
		return base, nil, "", err
	}
	file := slog.NewTextHandler(f, &slog.HandlerOptions{Level: slog.LevelWarn})
	return slog.New(slog.NewMultiHandler(base.Handler(), file)), f, path, nil
}
