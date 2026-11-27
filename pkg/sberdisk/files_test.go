package sberdisk

import (
	"errors"
	"fmt"
	"testing"
)

func TestCleanPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "root", in: "/", want: "/"},
		{name: "trailing slash", in: "/a/b/", want: "/a/b"},
		{name: "dot dot is resolved", in: "/a/../b", want: "/b"},
		{name: "cannot escape root", in: "/../../etc", want: "/etc"},
		{name: "relative", in: "a/b", wantErr: true},
		{name: "empty", in: "", wantErr: true},
		{name: "control character", in: "/a\x00b", wantErr: true},
		{name: "unicode", in: "/Музыка/трек.mp3", want: "/Музыка/трек.mp3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := CleanPath(tt.in)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidPath) {
					t.Fatalf("CleanPath(%q) error = %v, want ErrInvalidPath", tt.in, err)
				}

				return
			}

			if err != nil || got != tt.want {
				t.Fatalf("CleanPath(%q) = %q, %v; want %q", tt.in, got, err, tt.want)
			}
		})
	}
}

func TestClient_Mkdir_List_Stat(t *testing.T) {
	t.Parallel()

	fd := newFakeDisk(t)
	c := fd.client(t)
	ctx := t.Context()

	if err := c.Mkdir(ctx, "/docs"); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}

	if err := c.Mkdir(ctx, "/docs"); !errors.Is(err, ErrExists) {
		t.Fatalf("second Mkdir error = %v, want ErrExists", err)
	}

	it, err := c.Stat(ctx, "/docs/")
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}

	if !it.IsFolder || it.Path() != "/docs" {
		t.Fatalf("Stat = %+v, want folder /docs", it)
	}

	if _, err := c.Stat(ctx, "/missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Stat missing error = %v, want ErrNotFound", err)
	}

	if _, err := c.List(ctx, "/missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("List missing error = %v, want ErrNotFound", err)
	}
}

func TestClient_List_pagination(t *testing.T) {
	t.Parallel()

	fd := newFakeDisk(t)
	c := fd.client(t)

	const n = listPageSize*2 + 5
	for i := range n {
		fd.add(fmt.Sprintf("/f%03d.txt", i), false, []byte("x"))
	}

	items, err := c.List(t.Context(), "/")
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(items) != n {
		t.Fatalf("List returned %d items, want %d", len(items), n)
	}
}

func TestClient_Rename_Trash(t *testing.T) {
	t.Parallel()

	fd := newFakeDisk(t)
	c := fd.client(t)
	ctx := t.Context()
	it := fd.add("/a.txt", false, []byte("hello"))

	if err := c.Rename(ctx, it.ID, "b.txt"); err != nil {
		t.Fatalf("Rename: %v", err)
	}

	if err := c.Rename(ctx, it.ID, "x/y"); !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("Rename with slash error = %v, want ErrInvalidPath", err)
	}

	got, err := c.Stat(ctx, "/b.txt")
	if err != nil {
		t.Fatalf("Stat after rename: %v", err)
	}

	if err := c.Trash(ctx, got.ID); err != nil {
		t.Fatalf("Trash: %v", err)
	}

	if _, err := c.Stat(ctx, "/b.txt"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Stat after trash error = %v, want ErrNotFound", err)
	}
}

func TestClient_About(t *testing.T) {
	t.Parallel()

	fd := newFakeDisk(t)

	q, err := fd.client(t).About(t.Context())
	if err != nil {
		t.Fatalf("About: %v", err)
	}

	want := Quota{Total: 2290291310592, Used: 499094, Trash: 27}
	if q != want {
		t.Fatalf("About = %+v, want %+v", q, want)
	}
}
