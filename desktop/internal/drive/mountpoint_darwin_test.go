package drive

import (
	"path/filepath"
	"testing"
)

func TestIsMounted(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if isMounted(dir) {
		t.Errorf("isMounted(%s) = true for a plain folder", dir)
	}

	if isMounted(filepath.Join(dir, "missing")) {
		t.Error("isMounted = true for a missing folder")
	}

	if !isMounted("/") {
		t.Error("isMounted(/) = false")
	}
}
