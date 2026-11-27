// Package copier copies a local folder to SberDisk one way with rclone and
// the sberdisk backend: new and changed files are uploaded, nothing is
// deleted on either side, and local files are only read.
package copier

import (
	"context"
	"fmt"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/accounting"
	rcsync "github.com/rclone/rclone/fs/sync"

	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/rcfs"
)

// Options point the copy at a service; empty fields mean the real one.
type Options = rcfs.Options

// Result sums up one copy.
type Result struct {
	Files  int64 // files uploaded
	Bytes  int64 // bytes uploaded
	Errors int64
	Took   time.Duration
}

var runs atomic.Int64 // separates the stats of consecutive copies

// Copy copies the local folder src to the SberDisk folder dst (an absolute
// path, created when missing). Files already there with the same size are
// skipped: the service keeps no hashes or modification times.
func Copy(ctx context.Context, cookie, src, dst string, opt Options) (Result, error) {
	start := time.Now()
	ctx = accounting.WithStatsGroup(ctx, "tray-copy-"+strconv.FormatInt(runs.Add(1), 10))

	// Gentle: one file at a time.
	ctx, ci := fs.AddConfig(ctx)
	ci.Transfers = 1
	ci.Checkers = 2

	fdst, err := rcfs.SberDisk(ctx, cookie, dst, opt)
	if err != nil {
		return Result{}, fmt.Errorf("copy: %w", err)
	}

	fsrc, err := rcfs.Local(ctx, src)
	if err != nil {
		return Result{}, fmt.Errorf("copy: %w", err)
	}

	err = rcsync.CopyDir(ctx, fdst, fsrc, false)

	st := accounting.Stats(ctx)
	res := Result{Files: st.GetTransfers(), Bytes: st.GetBytes(), Errors: st.GetErrors(), Took: time.Since(start)}

	if err != nil {
		return res, fmt.Errorf("copy: %w", err)
	}

	return res, nil
}
