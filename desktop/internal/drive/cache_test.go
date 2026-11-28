package drive

import (
	"testing"

	"github.com/rclone/rclone/fs"
)

// The VFS write cache lives in a local rclone fs. With the local backend
// not linked in, the mounted disk refused every write ("Permission denied",
// seen 28.11.2026 after the folder copy, the last user of it, was removed).
func TestLocalBackendLinked(t *testing.T) {
	if _, err := fs.Find("local"); err != nil {
		t.Fatalf("local backend not registered: %v", err)
	}
}
