//go:build unix

package main

import (
	"os"

	"golang.org/x/sys/unix"
)

// captureStderr sends the process's stderr — rclone's own messages, such as
// upload errors of the disk as a folder — to the log file too.
func captureStderr(f *os.File) {
	_ = unix.Dup2(int(f.Fd()), int(os.Stderr.Fd()))
}
