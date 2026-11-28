package sberdisk

import (
	"errors"
	"testing"
)

// TestClient_Move_Copy covers moves and copies as the live service answered
// them on 28.11.2026.
func TestClient_Move_Copy(t *testing.T) {
	t.Parallel()

	fd := newFakeDisk(t)
	c := fd.client(t)
	ctx := t.Context()

	x := fd.add("/a/x.txt", false, []byte("hello"))
	fd.add("/b", true, nil)
	fd.add("/a/sub/y.txt", false, []byte("y"))

	if err := c.Move(ctx, "/a/x.txt", "/b"); err != nil {
		t.Fatalf("Move: %v", err)
	}

	moved, err := c.Stat(ctx, "/b/x.txt")
	if err != nil || moved.ID != x.ID {
		t.Fatalf("after Move: Stat = %+v, %v; want ID %d kept", moved, err, x.ID)
	}

	if err := c.Copy(ctx, "/b/x.txt", "/a"); err != nil {
		t.Fatalf("Copy: %v", err)
	}

	copied, err := c.Stat(ctx, "/a/x.txt")
	if err != nil || copied.ID == x.ID {
		t.Fatalf("after Copy: Stat = %+v, %v; want a new ID", copied, err)
	}

	if err := c.Copy(ctx, "/a/sub", "/b"); err != nil {
		t.Fatalf("Copy folder: %v", err)
	}

	if _, err := c.Stat(ctx, "/b/sub/y.txt"); err != nil {
		t.Fatalf("Copy folder copied nothing inside: %v", err)
	}

	errTests := []struct {
		name     string
		do       func() error
		want     error
		wantNone bool
	}{
		{name: "move onto an existing name", do: func() error { return c.Move(ctx, "/b/x.txt", "/a") }, want: ErrExists},
		{name: "copy onto an existing name", do: func() error { return c.Copy(ctx, "/b/x.txt", "/a") }, want: ErrExists},
		{name: "move a missing file", do: func() error { return c.Move(ctx, "/nope.txt", "/b") }, want: ErrNotFound},
		{name: "copy a missing file", do: func() error { return c.Copy(ctx, "/nope.txt", "/b") }, want: ErrNotFound},
		{name: "move to a missing folder", do: func() error { return c.Move(ctx, "/b/x.txt", "/zzz") }, want: ErrNotFound},
		{name: "copy to a missing folder", do: func() error { return c.Copy(ctx, "/b/x.txt", "/zzz") }, want: ErrNotFound},
		{name: "move the root", do: func() error { return c.Move(ctx, "/", "/b") }, want: ErrInvalidPath},
		{name: "move a relative path", do: func() error { return c.Move(ctx, "b/x.txt", "/a") }, want: ErrInvalidPath},
	}

	for _, tt := range errTests {
		if err := tt.do(); !errors.Is(err, tt.want) {
			t.Errorf("%s: error = %v, want %v", tt.name, err, tt.want)
		}
	}

	if err := c.Move(ctx, "/a", "/a/sub"); err == nil {
		t.Error("move a folder into itself: no error")
	}
}
