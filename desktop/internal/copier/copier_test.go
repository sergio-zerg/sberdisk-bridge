package copier

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sergio-zerg/sberdisk-bridge/internal/fakedisk"
)

func TestCopyIsOneWayAndSkipsSameFiles(t *testing.T) {
	srv := fakedisk.New(t)
	opt := Options{APIURL: srv.URL, UploadURL: srv.URL, RequestsPerSecond: "0"}

	src := t.TempDir()
	write(t, filepath.Join(src, "a.txt"), "hello")
	write(t, filepath.Join(src, "sub", "b.bin"), "12345678")
	write(t, filepath.Join(src, "what?.txt"), "?") // "?" is rejected by the service: encoded

	// Only on SberDisk: must survive, a copy deletes nothing.
	srv.AddFile("/backup/keep.txt", []byte("remote only"))

	res, err := Copy(t.Context(), fakedisk.Cookie, src, "/backup", opt)
	if err != nil {
		t.Fatalf("Copy: %v", err)
	}

	if res.Files != 3 || res.Errors != 0 {
		t.Fatalf("first copy = %+v, want 3 files", res)
	}

	if _, ok := srv.File("/backup/what？.txt"); !ok {
		t.Fatalf("encoded name missing: %v", srv.Paths())
	}

	for p, want := range map[string]string{"/backup/a.txt": "hello", "/backup/sub/b.bin": "12345678", "/backup/keep.txt": "remote only"} {
		if got, ok := srv.File(p); !ok || string(got) != want {
			t.Fatalf("%s = %q, %v; want %q", p, got, ok, want)
		}
	}

	// Nothing changed: nothing is uploaded again.
	res, err = Copy(t.Context(), fakedisk.Cookie, src, "/backup", opt)
	if err != nil || res.Files != 0 {
		t.Fatalf("second copy = %+v, %v; want 0 files", res, err)
	}

	// A changed file (other size) is uploaded again; local files stay.
	write(t, filepath.Join(src, "a.txt"), "hello again")

	res, err = Copy(t.Context(), fakedisk.Cookie, src, "/backup", opt)
	if err != nil || res.Files != 1 {
		t.Fatalf("third copy = %+v, %v; want 1 file", res, err)
	}

	if got, _ := srv.File("/backup/a.txt"); string(got) != "hello again" {
		t.Fatalf("a.txt = %q", got)
	}

	if _, err := os.Stat(filepath.Join(src, "sub", "b.bin")); err != nil {
		t.Fatalf("local file touched: %v", err)
	}
}

func TestCopyRejectsBadInput(t *testing.T) {
	if _, err := Copy(t.Context(), "", t.TempDir(), "/x", Options{}); err == nil {
		t.Fatal("no session: want an error")
	}

	if _, err := Copy(t.Context(), "c=1", t.TempDir(), "x", Options{}); err == nil {
		t.Fatal("relative SberDisk path: want an error")
	}
}

func write(t *testing.T, p, s string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
}
