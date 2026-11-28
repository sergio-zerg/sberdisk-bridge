//go:build unix && !darwin

package drive

import (
	"os"
	"path/filepath"
	"syscall"
)

// isMounted reports whether something is mounted at dir: dir is on another
// device than its parent. An unreadable dir counts as mounted (a dead mount
// cannot be stat-ed either).
func isMounted(dir string) bool {
	d, err := os.Stat(dir) //nolint:gosec // our own mount folder
	if err != nil {
		return !os.IsNotExist(err)
	}

	p, err := os.Stat(filepath.Dir(dir)) //nolint:gosec // its parent
	if err != nil {
		return true
	}

	ds, ok1 := d.Sys().(*syscall.Stat_t)
	ps, ok2 := p.Sys().(*syscall.Stat_t)

	return !ok1 || !ok2 || ds.Dev != ps.Dev
}
