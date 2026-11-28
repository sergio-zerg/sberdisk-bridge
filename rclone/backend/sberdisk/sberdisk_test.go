package sberdisk_test

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rclone/rclone/backend/crypt"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/config/obscure"
	"github.com/rclone/rclone/fs/object"
	"github.com/rclone/rclone/fstest/fstests"

	"github.com/sergio-zerg/sberdisk-bridge/internal/fakedisk"
	"github.com/sergio-zerg/sberdisk-bridge/rclone/backend/sberdisk"
)

// srv is the fake service when the tests run against it.
var srv *fakedisk.Server

// TestMain points the TestSberDisk remote at an in-memory fake of the service
// unless a real remote is configured with RCLONE_TEST_REAL=1.
// skipDotDot skips the fstests case for a file named "..": the client
// refuses names that read as ".." (see sberdisk.CleanPath), because live the
// service answered such a name with HTTP 403 and then blocked every request
// for minutes. An explicit -test.skip wins.
const skipDotDot = "^TestIntegration$/^FsMkdir$/^FsEncoding$/^dot_dot$"

// skipEncodingReal skips all of FsEncoding against the real service: its
// punctuation case also got HTTP 403 and a block of every request for minutes
// (27.11.2026), so probing name rules further would break the gentle-load rule.
const skipEncodingReal = "^TestIntegration$/^FsMkdir$/^FsEncoding$"

func TestMain(m *testing.M) {
	flag.Parse()

	if f := flag.Lookup("test.skip"); f != nil && f.Value.String() == "" {
		skip := skipDotDot
		if os.Getenv("RCLONE_TEST_REAL") != "" {
			skip = skipEncodingReal
		}

		_ = f.Value.Set(skip)
	}

	if os.Getenv("RCLONE_TEST_REAL") != "" {
		os.Exit(m.Run())
	}

	srv = fakedisk.Start()
	for k, v := range map[string]string{
		"RCLONE_CONFIG_TESTSBERDISK_TYPE":                "sberdisk",
		"RCLONE_CONFIG_TESTSBERDISK_COOKIE":              fakedisk.Cookie,
		"RCLONE_CONFIG_TESTSBERDISK_API_URL":             srv.URL,
		"RCLONE_CONFIG_TESTSBERDISK_UPLOAD_URL":          srv.URL,
		"RCLONE_CONFIG_TESTSBERDISK_REQUESTS_PER_SECOND": "0",
		// crypt on top of SberDisk, as users are expected to run it.
		"RCLONE_CONFIG_TESTSBERDISKCRYPT_TYPE":     "crypt",
		"RCLONE_CONFIG_TESTSBERDISKCRYPT_REMOTE":   "TestSberDisk:crypt",
		"RCLONE_CONFIG_TESTSBERDISKCRYPT_PASSWORD": obscure.MustObscure("test-password"),
	} {
		_ = os.Setenv(k, v)
	}

	code := m.Run()

	srv.Close()
	os.Exit(code)
}

// TestIntegration runs the standard rclone backend test suite.
func TestIntegration(t *testing.T) {
	fstests.Run(t, &fstests.Opt{
		RemoteName: "TestSberDisk:",
		NilObject:  (*sberdisk.Object)(nil),
	})
}

// TestIntegrationCrypt runs the suite through rclone's crypt backend.
// TestIntegrationCrypt runs fstests through crypt: on the fake, or live when
// a TestSberDiskCrypt: remote is configured (RCLONE_CONFIG_TESTSBERDISKCRYPT_*).
func TestIntegrationCrypt(t *testing.T) {
	if srv == nil && os.Getenv("RCLONE_CONFIG_TESTSBERDISKCRYPT_TYPE") == "" {
		t.Skip("live: configure the TestSberDiskCrypt: remote")
	}

	fstests.Run(t, &fstests.Opt{
		RemoteName:                   "TestSberDiskCrypt:",
		NilObject:                    (*crypt.Object)(nil),
		UnimplementableFsMethods:     []string{"OpenWriterAt", "OpenChunkWriter"},
		UnimplementableObjectMethods: []string{"MimeType"},
	})
}

// newFs returns a remote rooted at a fresh folder of the fake.
func newFs(t *testing.T, root string) fs.Fs {
	t.Helper()

	if srv == nil {
		t.Skip("runs against the fake only")
	}

	f, err := fs.NewFs(t.Context(), "TestSberDisk:"+root)
	if err != nil {
		t.Fatalf("NewFs: %v", err)
	}

	return f
}

func put(ctx context.Context, t *testing.T, f fs.Fs, remote, content string) fs.Object {
	t.Helper()

	src := object.NewStaticObjectInfo(remote, time.Now(), int64(len(content)), true, nil, f)

	o, err := f.Put(ctx, strings.NewReader(content), src)
	if err != nil {
		t.Fatalf("Put %s: %v", remote, err)
	}

	return o
}

func TestUpdateLeavesNoPartialFile(t *testing.T) {
	ctx := t.Context()
	f := newFs(t, "unit-update")

	put(ctx, t, f, "a.txt", "old")
	put(ctx, t, f, "a.txt", "new content") // goes through Update

	data, ok := srv.File("/unit-update/a.txt")
	if !ok || string(data) != "new content" {
		t.Fatalf("content = %q, %v", data, ok)
	}

	for _, p := range srv.Paths() {
		if strings.HasPrefix(p, "/unit-update/") && strings.Contains(p, "partial-") {
			t.Fatalf("temporary file left behind: %s", p)
		}
	}
}

// TestMove covers a rename, a move to another folder (the ID is kept, live
// 28.11.2026), a move and rename at once, and what falls back to copy and
// delete.
func TestMove(t *testing.T) {
	ctx := t.Context()
	f := newFs(t, "unit-move")
	mover, ok := f.(fs.Mover)

	if !ok {
		t.Fatal("backend does not implement fs.Mover")
	}

	o := put(ctx, t, f, "dir/a.txt", "x")

	moved, err := mover.Move(ctx, o, "dir/b.txt")
	if err != nil {
		t.Fatalf("Move within folder: %v", err)
	}

	if moved.Remote() != "dir/b.txt" || srv.Exists("/unit-move/dir/a.txt") || !srv.Exists("/unit-move/dir/b.txt") {
		t.Fatalf("after rename: remote %s, paths %v", moved.Remote(), srv.Paths())
	}

	across, err := mover.Move(ctx, moved, "other/b.txt")
	if err != nil {
		t.Fatalf("Move across folders: %v", err)
	}

	if idOf(t, across) != idOf(t, moved) || !srv.Exists("/unit-move/other/b.txt") {
		t.Fatalf("after move: ID %s (was %s), paths %v", idOf(t, across), idOf(t, moved), srv.Paths())
	}

	// The listing of the old folder must not show it any more.
	entries, err := f.List(ctx, "dir")
	if err != nil || len(entries) != 0 {
		t.Fatalf("old folder after move: %v, %v", entries, err)
	}

	both, err := mover.Move(ctx, across, "third/c.txt")
	if err != nil || !srv.Exists("/unit-move/third/c.txt") || srv.Exists("/unit-move/other/b.txt") {
		t.Fatalf("Move and rename: %v, paths %v", err, srv.Paths())
	}

	testMoveFallbacks(ctx, t, f, both)
}

// testMoveFallbacks checks the moves the service cannot do: rclone copies
// and deletes for them.
func testMoveFallbacks(ctx context.Context, t *testing.T, f fs.Fs, both fs.Object) {
	t.Helper()

	mover, _ := f.(fs.Mover)

	// The service keeps a file's extension on rename: rclone copies instead.
	if _, err := mover.Move(ctx, both, "third/c.md"); !errors.Is(err, fs.ErrorCantMove) {
		t.Fatalf("Move with a new extension error = %v, want ErrorCantMove", err)
	}

	// Onto an existing file: rclone copies and deletes instead.
	put(ctx, t, f, "fourth/c.txt", "y")

	if _, err := mover.Move(ctx, both, "fourth/c.txt"); !errors.Is(err, fs.ErrorCantMove) {
		t.Fatalf("Move onto an existing file error = %v, want ErrorCantMove", err)
	}
}

func TestPutStreamOfUnknownSize(t *testing.T) {
	ctx := t.Context()
	f := newFs(t, "unit-stream")
	content := bytes.Repeat([]byte("abc"), 1000)

	src := object.NewStaticObjectInfo("s.bin", time.Now(), -1, true, nil, f)

	o, err := f.Features().PutStream(ctx, io.NopCloser(bytes.NewReader(content)), src)
	if err != nil {
		t.Fatalf("PutStream: %v", err)
	}

	if o.Size() != int64(len(content)) {
		t.Fatalf("size = %d, want %d", o.Size(), len(content))
	}

	data, _ := srv.File("/unit-stream/s.bin")
	if !bytes.Equal(data, content) {
		t.Fatal("stored content differs")
	}
}

func TestAbout(t *testing.T) {
	f := newFs(t, "")

	u, err := f.Features().About(t.Context())
	if err != nil {
		t.Fatalf("About: %v", err)
	}

	if u.Total == nil || u.Used == nil || u.Free == nil || *u.Free != *u.Total-*u.Used {
		t.Fatalf("usage = %+v", u)
	}
}

func TestTrashedHiddenWhileListingLags(t *testing.T) {
	ctx := t.Context()
	f := newFs(t, "unit-ghost")

	srv.KeepTrashedListed(100)
	t.Cleanup(func() { srv.KeepTrashedListed(0) })

	o := put(ctx, t, f, "a.txt", "old")
	if err := o.Remove(ctx); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	if _, err := f.NewObject(ctx, "a.txt"); !errors.Is(err, fs.ErrorObjectNotFound) {
		t.Fatalf("NewObject after Remove error = %v, want ErrorObjectNotFound", err)
	}

	entries, err := f.List(ctx, "")
	if err != nil || len(entries) != 0 {
		t.Fatalf("List after Remove = %v, %v; want empty", entries, err)
	}

	// Removing it again: the service answers ErrorPostDelete.
	if err := o.Remove(ctx); !errors.Is(err, fs.ErrorObjectNotFound) {
		t.Fatalf("second Remove error = %v, want ErrorObjectNotFound", err)
	}

	// A new upload under the same name is a fresh file, not an update of the
	// trashed one.
	put(ctx, t, f, "a.txt", "new")

	if data, ok := srv.File("/unit-ghost/a.txt"); !ok || string(data) != "new" {
		t.Fatalf("content = %q, %v", data, ok)
	}

	if err := f.Rmdir(ctx, ""); !errors.Is(err, fs.ErrorDirectoryNotEmpty) {
		t.Fatalf("Rmdir of a non-empty folder error = %v", err)
	}
}

func idOf(t *testing.T, o fs.Object) string {
	t.Helper()

	ider, ok := o.(fs.IDer)
	if !ok {
		t.Fatalf("%v has no ID", o)
	}

	return ider.ID()
}
