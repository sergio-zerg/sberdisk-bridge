package drive

import (
	"errors"
	"os"
	"path/filepath"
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

func TestLocalFilesAndRemoveEmpty(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, ".DS_Store"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	if got := localFiles(dir); len(got) != 0 {
		t.Fatalf("localFiles with only .DS_Store = %v", got)
	}

	if err := os.Mkdir(filepath.Join(dir, "олол"), 0o700); err != nil {
		t.Fatal(err)
	}

	if got := localFiles(dir); len(got) != 1 || got[0] != "олол" {
		t.Fatalf("localFiles = %v", got)
	}

	removeEmpty(dir) // not empty: stays

	if _, err := os.Stat(filepath.Join(dir, "олол")); err != nil {
		t.Fatalf("local folder removed: %v", err)
	}

	if err := os.Remove(filepath.Join(dir, "олол")); err != nil {
		t.Fatal(err)
	}

	removeEmpty(dir)

	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("empty mount folder left: %v", err)
	}
}
