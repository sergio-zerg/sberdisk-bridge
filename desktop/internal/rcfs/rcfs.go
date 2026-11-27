// Package rcfs opens rclone file systems for the tray app: the SberDisk one
// through the sberdisk backend and local folders.
package rcfs

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/rclone/rclone/backend/local"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/config/configmap"

	"github.com/sergio-zerg/sberdisk-bridge/rclone/backend/sberdisk"
)

// Options point the SberDisk file system at a service; empty fields mean the
// real one and the backend's defaults.
type Options struct {
	APIURL, UploadURL string
	// RequestsPerSecond overrides the backend's rate limit when not empty.
	RequestsPerSecond string
}

// SberDisk opens the SberDisk folder root (an absolute path, "/" for the
// whole disk) with the session cookie.
func SberDisk(ctx context.Context, cookie, root string, opt Options) (fs.Fs, error) {
	if cookie == "" {
		return nil, errors.New("no session")
	}

	if !strings.HasPrefix(root, "/") {
		return nil, fmt.Errorf("%q is not an absolute SberDisk path", root)
	}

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

	f, err := sberdisk.NewFs(ctx, "sberdisk", strings.Trim(root, "/"), withDefaults("sberdisk", m))
	if err != nil {
		return nil, fmt.Errorf("open SberDisk folder: %w", err)
	}

	return f, nil
}

// Local opens a local folder.
func Local(ctx context.Context, dir string) (fs.Fs, error) {
	f, err := local.NewFs(ctx, "local", dir, withDefaults("local", configmap.Simple{}))
	if err != nil {
		return nil, fmt.Errorf("open local folder: %w", err)
	}

	return f, nil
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
