package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSave(t *testing.T) {
	t.Parallel()

	p := filepath.Join(t.TempDir(), "sub", "tray.json")

	if c, err := Load(p); err != nil || c != (Config{}) {
		t.Fatalf("Load of a missing file = %+v, %v", c, err)
	}

	want := Config{Mounted: true}
	if err := Save(p, want); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if got, err := Load(p); err != nil || got != want {
		t.Fatalf("Load = %+v, %v; want %+v", got, err, want)
	}

	if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("file mode = %v, %v", fi.Mode(), err)
	}

	if err := os.WriteFile(p, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(p); err == nil {
		t.Fatal("Load of broken JSON: want an error")
	}
}
