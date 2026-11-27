//go:build unix || cmount

package drive

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/rcfs"
)

// TestMountLive mounts the live disk, lists its root and writes one small
// file under /rclone-test. It runs only with SBERDISK_LIVE_MOUNT=1 and the
// session in SBERDISK_COOKIE.
func TestMountLive(t *testing.T) {
	cookie := os.Getenv("SBERDISK_COOKIE")
	if os.Getenv("SBERDISK_LIVE_MOUNT") != "1" || cookie == "" {
		t.Skip("set SBERDISK_LIVE_MOUNT=1 and SBERDISK_COOKIE")
	}

	f, err := rcfs.SberDisk(t.Context(), cookie, "/", rcfs.Options{})
	if err != nil {
		t.Fatal(err)
	}

	dir := filepath.Join(t.TempDir(), "SberDisk")

	d, err := Mount(f, dir)
	if err != nil {
		t.Fatalf("Mount: %v", err)
	}

	defer func() {
		start := time.Now()
		if err := d.Unmount(); err != nil {
			t.Errorf("Unmount: %v", err)
		}

		t.Logf("unmount took %v", time.Since(start))
	}()

	t.Logf("%s mounted", time.Now().Format("15:04:05"))

	root, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read root: %v", err)
	}

	for _, e := range root {
		t.Logf("root: %s (dir=%v)", e.Name(), e.IsDir())
	}

	sub := filepath.Join(dir, "rclone-test", "mount-"+time.Now().Format("150405"))
	if err := os.MkdirAll(sub, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	p := filepath.Join(sub, "привет.txt")
	if err := os.WriteFile(p, []byte("привет из диска-папки"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	got, err := os.ReadFile(p)
	if err != nil || string(got) != "привет из диска-папки" {
		t.Fatalf("read back = %q, %v", got, err)
	}

	t.Logf("%s wrote and read %s", time.Now().Format("15:04:05"), p)

	if !d.WaitUploads(2 * time.Minute) {
		t.Fatalf("not uploaded in 2 minutes: %d pending", d.Pending())
	}

	t.Logf("%s uploads done", time.Now().Format("15:04:05"))

	o, err := f.NewObject(t.Context(), "rclone-test/"+filepath.Base(sub)+"/привет.txt")
	if err != nil || o.Size() != int64(len("привет из диска-папки")) {
		t.Fatalf("on the service: %v, %v", o, err)
	}

	t.Logf("%s on the service: %s, %d bytes", time.Now().Format("15:04:05"), o.Remote(), o.Size())
}
