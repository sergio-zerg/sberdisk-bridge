package drive

import (
	"errors"
	"testing"
)

func TestMountWithoutFUSE(t *testing.T) {
	if Supported {
		t.Skip("built with FUSE")
	}

	if _, err := Mount(nil, t.TempDir()); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Mount = %v, want ErrUnsupported", err)
	}
}
