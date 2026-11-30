package main

import (
	"context"
	"fmt"
	"io"

	"github.com/sergio-zerg/sberdisk-bridge/pkg/sberdisk"
)

// errNoSession is what every tool returns when the server was started without
// a session. It wraps sberdisk.ErrNoCookie, so errors.Is still matches it.
var errNoSession = fmt.Errorf("%w: no SberDisk session; set SBERDISK_COOKIE, -cookie-file or -cookie-keyring and restart the server", sberdisk.ErrNoCookie)

// noSession is the disk of a server started without a cookie. The server still
// starts and lists its tools — MCP clients and catalogs can see what it offers —
// and every call explains how to sign in instead of the process exiting.
type noSession struct{}

var _ disk = noSession{}

func (noSession) About(context.Context) (sberdisk.Quota, error) {
	return sberdisk.Quota{}, errNoSession
}

func (noSession) List(context.Context, string) ([]sberdisk.Item, error) { return nil, errNoSession }

func (noSession) Stat(context.Context, string) (sberdisk.Item, error) {
	return sberdisk.Item{}, errNoSession
}

func (noSession) OpenItem(context.Context, sberdisk.Item) (io.ReadCloser, error) {
	return nil, errNoSession
}

func (noSession) Upload(context.Context, string, io.Reader, int64, string) (sberdisk.UploadResult, error) {
	return sberdisk.UploadResult{}, errNoSession
}

func (noSession) Mkdir(context.Context, string) error { return errNoSession }

func (noSession) Trash(context.Context, ...int64) error { return errNoSession }

func (noSession) Rename(context.Context, int64, string) error { return errNoSession }

// openDisk returns the SberDisk client for cookie, or noSession when there is
// no cookie at all.
func openDisk(cookie string, stderr io.Writer) (disk, error) {
	if cookie == "" {
		_, _ = fmt.Fprintln(stderr, "sberdisk-mcp: no session (SBERDISK_COOKIE, -cookie-file, -cookie-keyring); tools will ask to sign in")

		return noSession{}, nil
	}

	client, err := sberdisk.New(cookie)
	if err != nil {
		return nil, fmt.Errorf("%w (set SBERDISK_COOKIE, -cookie-file or -cookie-keyring)", err)
	}

	return client, nil
}
