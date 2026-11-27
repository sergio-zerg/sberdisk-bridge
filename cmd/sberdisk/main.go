// Command sberdisk is a small command-line client for SberDisk built on the
// sberdisk package. It is mainly a development and diagnostics tool.
//
// Authentication: set SBERDISK_COOKIE to the value of the "Cookie" request
// header copied from a logged-in browser session. No password is ever used.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"text/tabwriter"

	"github.com/sergio-zerg/sberdisk-bridge/pkg/sberdisk"
)

// Version is set at build time with -ldflags "-X main.Version=...".
var Version = "dev"

const usage = `sberdisk — unofficial SberDisk command-line client

Usage:
  sberdisk about                       show storage usage
  sberdisk ls [path]                   list a folder (default /)
  sberdisk get <remote> <local>        download a file
  sberdisk put <local> <remote>        upload a file (creates parent folders)
  sberdisk mkdir <path>                create a folder
  sberdisk trash <path>                move a file or folder to the trash
  sberdisk version                     print the version

Environment:
  SBERDISK_COOKIE   value of the Cookie header from a logged-in browser session
`

var errUsage = errors.New("invalid arguments")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Stdout)

	stop()

	if err != nil {
		if errors.Is(err, errUsage) {
			fmt.Fprint(os.Stderr, usage)
		}

		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}

	cmd, args := args[0], args[1:]

	switch cmd {
	case "version":
		_, err := fmt.Fprintln(out, Version)

		return err
	case "help", "-h", "--help":
		_, err := fmt.Fprint(out, usage)

		return err
	}

	c, err := sberdisk.New(os.Getenv("SBERDISK_COOKIE"))
	if err != nil {
		return fmt.Errorf("%w (set SBERDISK_COOKIE)", err)
	}

	return dispatch(ctx, c, out, cmd, args)
}

// dispatch runs a command that needs an authenticated client.
func dispatch(ctx context.Context, c *sberdisk.Client, out io.Writer, cmd string, args []string) error {
	arity := map[string][2]int{ // command: {min, max} arguments
		"about": {0, 0}, "ls": {0, 1}, "get": {2, 2}, "put": {2, 2}, "mkdir": {1, 1}, "trash": {1, 1},
	}

	a, ok := arity[cmd]
	if !ok || len(args) < a[0] || len(args) > a[1] {
		return fmt.Errorf("%w: %s", errUsage, cmd)
	}

	switch cmd {
	case "about":
		return cmdAbout(ctx, c, out)
	case "ls":
		dir := "/"
		if len(args) == 1 {
			dir = args[0]
		}

		return cmdList(ctx, c, out, dir)
	case "get":
		return cmdGet(ctx, c, out, args[0], args[1])
	case "put":
		return cmdPut(ctx, c, out, args[0], args[1])
	case "mkdir":
		return c.Mkdir(ctx, args[0])
	default: // "trash"
		return cmdTrash(ctx, c, args[0])
	}
}

func cmdAbout(ctx context.Context, c *sberdisk.Client, out io.Writer) error {
	q, err := c.About(ctx)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(out, "total: %d\nused:  %d\ntrash: %d\n", q.Total, q.Used, q.Trash)

	return err
}

func cmdList(ctx context.Context, c *sberdisk.Client, out io.Writer, dir string) error {
	items, err := c.List(ctx, dir)
	if err != nil {
		return err
	}

	tw := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for _, it := range items {
		kind := "-"
		if it.IsFolder {
			kind = "d"
		}

		if _, err := fmt.Fprintf(tw, "%s\t%d\t%s\t%s\n", kind, it.Size, it.UploadedAt, it.Name); err != nil {
			return err
		}
	}

	return tw.Flush()
}

func cmdGet(ctx context.Context, c *sberdisk.Client, out io.Writer, remote, local string) (err error) {
	rc, _, err := c.Open(ctx, remote)
	if err != nil {
		return err
	}
	defer func() { _ = rc.Close() }() // read-only stream; close error is not actionable

	f, err := os.Create(filepath.Clean(local)) //nolint:gosec // the user names the local file on purpose
	if err != nil {
		return fmt.Errorf("create %s: %w", local, err)
	}

	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close %s: %w", local, cerr)
		}
	}()

	n, err := io.Copy(f, rc)
	if err != nil {
		return fmt.Errorf("download %s: %w", remote, err)
	}

	_, err = fmt.Fprintf(out, "downloaded %d bytes to %s\n", n, local)

	return err
}

func cmdPut(ctx context.Context, c *sberdisk.Client, out io.Writer, local, remote string) error {
	f, err := os.Open(filepath.Clean(local)) //nolint:gosec // the user names the local file on purpose
	if err != nil {
		return fmt.Errorf("open %s: %w", local, err)
	}
	defer func() { _ = f.Close() }() // opened read-only

	st, err := f.Stat()
	if err != nil {
		return fmt.Errorf("stat %s: %w", local, err)
	}

	res, err := c.Upload(ctx, remote, f, st.Size(), mime.TypeByExtension(filepath.Ext(local)))
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(out, "uploaded %d bytes to %s (id %s)\n", res.Size, res.Path, res.FileID)

	return err
}

func cmdTrash(ctx context.Context, c *sberdisk.Client, p string) error {
	it, err := c.Stat(ctx, p)
	if err != nil {
		return err
	}

	if it.ID == 0 {
		return fmt.Errorf("trash %s: refusing to trash the root", p)
	}

	return c.Trash(ctx, it.ID)
}
