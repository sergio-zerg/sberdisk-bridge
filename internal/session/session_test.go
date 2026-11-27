package session

import (
	"errors"
	"testing"

	"github.com/zalando/go-keyring"
)

// The tests use go-keyring's in-memory mock, never the real secret store.
func TestKeyring(t *testing.T) {
	keyring.MockInit()

	var s Store = Keyring{}

	if _, err := s.Load(); !errors.Is(err, ErrNone) {
		t.Fatalf("Load with nothing saved = %v, want ErrNone", err)
	}

	if err := s.Delete(); err != nil {
		t.Fatalf("Delete with nothing saved: %v", err)
	}

	if err := s.Save(""); err == nil {
		t.Fatal("Save of an empty cookie: want an error")
	}

	if err := s.Save("a=1; b=2"); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if v, err := s.Load(); err != nil || v != "a=1; b=2" {
		t.Fatalf("Load = %q, %v", v, err)
	}

	if err := s.Delete(); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if _, err := s.Load(); !errors.Is(err, ErrNone) {
		t.Fatalf("Load after Delete = %v, want ErrNone", err)
	}
}
