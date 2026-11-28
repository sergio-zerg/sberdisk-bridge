package main

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

// maxLog is the size after which the log file starts over.
const maxLog = 1 << 20

// logPath is ~/Library/Logs/sberdisk-bridge/tray.log on macOS, the user cache
// folder elsewhere.
func logPath() string {
	if runtime.GOOS == "darwin" {
		return filepath.Join(homeDir(), "Library", "Logs", "sberdisk-bridge", "tray.log")
	}

	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}

	return filepath.Join(dir, "sberdisk-bridge", "tray.log")
}

// setupLog writes the log to stderr and to logPath, so an app started from
// Finder or at login keeps one. The log never holds the session cookie.
func setupLog() {
	p := logPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return
	}

	flags := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	if fi, err := os.Stat(p); err == nil && fi.Size() > maxLog {
		flags |= os.O_TRUNC
	}

	f, err := os.OpenFile(filepath.Clean(p), flags, 0o600)
	if err != nil {
		return
	}

	// Started from a terminal: keep stderr there and copy the log to the
	// file. Started from Finder or at login: stderr goes nowhere, so send it
	// to the file, rclone's messages included.
	if fi, err := os.Stderr.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		log.SetOutput(io.MultiWriter(os.Stderr, f))

		return
	}

	captureStderr(f)
	log.SetOutput(os.Stderr)
}
