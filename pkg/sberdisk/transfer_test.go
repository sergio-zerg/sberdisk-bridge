package sberdisk

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestClient_Upload_Open(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		path string
		data []byte
		mime string
	}{
		{name: "text", path: "/rclone-test/hello.txt", data: []byte("hello from test"), mime: "text/plain"},
		{name: "empty file", path: "/empty.bin", data: []byte{}, mime: "application/octet-stream"},
		{name: "default mime", path: "/deep/nested/blob", data: bytes.Repeat([]byte("ab"), 50_000)},
		// mime.TypeByExtension(".txt") returns parameters; the live service rejects them.
		{name: "mime with charset", path: "/notes.txt", data: []byte("x"), mime: "text/plain; charset=utf-8"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fd := newFakeDisk(t)
			c := fd.client(t)
			ctx := t.Context()

			res, err := c.Upload(ctx, tt.path, bytes.NewReader(tt.data), int64(len(tt.data)), tt.mime)
			if err != nil {
				t.Fatalf("Upload: %v", err)
			}

			if res.Path != tt.path || res.Size != int64(len(tt.data)) {
				t.Fatalf("Upload result = %+v", res)
			}

			rc, it, err := c.Open(ctx, tt.path)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			defer rc.Close()

			got, err := io.ReadAll(rc)
			if err != nil {
				t.Fatalf("read: %v", err)
			}

			if !bytes.Equal(got, tt.data) || it.Size != int64(len(tt.data)) {
				t.Fatalf("downloaded %d bytes (item size %d), want %d", len(got), it.Size, len(tt.data))
			}
		})
	}
}

func TestClient_Upload_badMime(t *testing.T) {
	t.Parallel()

	fd := newFakeDisk(t)

	_, err := fd.client(t).Upload(t.Context(), "/a.txt", strings.NewReader("x"), 1, "document")

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "InvalidFiles.0.mimeType" {
		t.Fatalf("Upload with bad mime error = %v, want APIError InvalidFiles.0.mimeType", err)
	}
}

func TestClient_Open_folder(t *testing.T) {
	t.Parallel()

	fd := newFakeDisk(t)
	fd.add("/dir", true, nil)

	if _, _, err := fd.client(t).Open(t.Context(), "/dir"); !errors.Is(err, ErrIsFolder) {
		t.Fatalf("Open folder error = %v, want ErrIsFolder", err)
	}
}
