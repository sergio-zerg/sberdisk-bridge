// Package copier copies a local folder to SberDisk one way with rclone and
// the sberdisk backend: new and changed files are uploaded, nothing is
// deleted on either side, and local files are only read.
package copier

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/rclone/rclone/backend/local"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/accounting"
	"github.com/rclone/rclone/fs/config/configmap"
	rcsync "github.com/rclone/rclone/fs/sync"

	"github.com/sergio-zerg/sberdisk-bridge/rclone/backend/sberdisk"
)

// Options point the copy at a service; empty fields mean the real one.
type Options struct {
	APIURL, UploadURL string
	// RequestsPerSecond overrides the backend's rate limit when not empty.
	RequestsPerSecond string
}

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
	if cookie == "" {
		return Result{}, errors.New("copy: no session")
	}

	if !strings.HasPrefix(dst, "/") {
		return Result{}, fmt.Errorf("copy: %q is not an absolute SberDisk path", dst)
	}

	start := time.Now()
	ctx = accounting.WithStatsGroup(ctx, "tray-copy-"+strconv.FormatInt(runs.Add(1), 10))

	// Gentle: one file at a time.
	ctx, ci := fs.AddConfig(ctx)
	ci.Transfers = 1
	ci.Checkers = 2

	m := configmap.Simple{"cookie": cookie}
	if opt.APIURL != "" {
		m["api_url"] = opt.APIURL
	}

	if opt.UploadURL != "" {
		m["upload_url"] = opt.UploadURL
	}

	if opt.RequestsPerSecond != "" {
		m["requests_per_second"] = opt.RequestsPerSecond
	}

	fdst, err := sberdisk.NewFs(ctx, "sberdisk", strings.TrimPrefix(dst, "/"), withDefaults("sberdisk", m))
	if err != nil {
		return Result{}, fmt.Errorf("copy: open SberDisk folder: %w", err)
	}

	fsrc, err := local.NewFs(ctx, "local", src, withDefaults("local", configmap.Simple{}))
	if err != nil {
		return Result{}, fmt.Errorf("copy: open local folder: %w", err)
	}

	err = rcsync.CopyDir(ctx, fdst, fsrc, false)

	st := accounting.Stats(ctx)
	res := Result{Files: st.GetTransfers(), Bytes: st.GetBytes(), Errors: st.GetErrors(), Took: time.Since(start)}

	if err != nil {
		return res, fmt.Errorf("copy: %w", err)
	}

	return res, nil
}

// withDefaults fills in the registered defaults of a backend's options that m
// does not set: NewFs called directly does not apply them (an empty API URL,
// no name encoding).
func withDefaults(backend string, m configmap.Simple) configmap.Simple {
	ri, err := fs.Find(backend)
	if err != nil {
		return m
	}

	for _, o := range ri.Options {
		if _, ok := m[o.Name]; !ok && o.Default != nil {
			m[o.Name] = o.String()
		}
	}

	return m
}
