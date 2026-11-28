package drive

import (
	"errors"

	"golang.org/x/sys/unix"
)

// osUnmount unmounts dir with the unmount system call: politely first,
// forced when busy (Finder keeps the disk open). rclone's own unmount runs
// "diskutil umount force", which reported failures for unmounts that
// happened, failed on ones that did not, and stopped the NFS server either
// way, leaving a dead mount that hung Finder (28.11.2026).
func osUnmount(dir string) error {
	err := unix.Unmount(dir, 0)
	if errors.Is(err, unix.EBUSY) {
		err = unix.Unmount(dir, unix.MNT_FORCE)
	}

	return err
}

// forceUnmount unmounts dir at once, for a dead mount whose server is gone.
func forceUnmount(dir string) error { return unix.Unmount(dir, unix.MNT_FORCE) }
