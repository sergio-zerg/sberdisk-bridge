package drive

import (
	"path/filepath"

	"golang.org/x/sys/unix"
)

// isMounted reports whether something is mounted at dir, from the system's
// mount table. It never touches dir: on a dead NFS mount (server gone) even
// listing the folder hangs (28.11.2026).
func isMounted(dir string) bool {
	want, err := filepath.Abs(dir)
	if err != nil {
		return true
	}

	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil {
		return true
	}

	buf := make([]unix.Statfs_t, n+8)

	n, err = unix.Getfsstat(buf, unix.MNT_NOWAIT)
	if err != nil {
		return true
	}

	for i := range buf[:n] {
		if unix.ByteSliceToString(buf[i].Mntonname[:]) == want {
			return true
		}
	}

	return false
}
