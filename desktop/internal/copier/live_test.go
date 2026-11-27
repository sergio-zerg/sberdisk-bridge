package copier

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestCopyLive copies a small temporary folder to /rclone-test/tray-copy-*
// on the live service. It runs only with SBERDISK_LIVE_COPY=1 and the session
// in SBERDISK_COOKIE.
func TestCopyLive(t *testing.T) {
	cookie := os.Getenv("SBERDISK_COOKIE")
	if os.Getenv("SBERDISK_LIVE_COPY") != "1" || cookie == "" {
		t.Skip("set SBERDISK_LIVE_COPY=1 and SBERDISK_COOKIE")
	}

	src := t.TempDir()
	write(t, filepath.Join(src, "привет.txt"), "привет из трея")
	write(t, filepath.Join(src, "sub", "data.bin"), "0123456789")

	dst := "/rclone-test/tray-copy-" + time.Now().Format("150405")

	res, err := Copy(t.Context(), cookie, src, dst, Options{})
	if err != nil || res.Files != 2 {
		t.Fatalf("first copy = %+v, %v; want 2 files", res, err)
	}

	res, err = Copy(t.Context(), cookie, src, dst, Options{})
	if err != nil || res.Files != 0 {
		t.Fatalf("second copy = %+v, %v; want 0 files", res, err)
	}

	t.Logf("copied to %s: %+v", dst, res)
}
