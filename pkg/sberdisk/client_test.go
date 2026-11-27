package sberdisk

import (
	"errors"
	"net/http"
	"path"
	"testing"

	"github.com/sergio-zerg/sberdisk-bridge/internal/fakedisk"
)

const testCookie = fakedisk.Cookie

// fakeDisk adapts the shared fake to the helpers these tests use.
type fakeDisk struct{ *fakedisk.Server }

func newFakeDisk(t *testing.T) *fakeDisk {
	t.Helper()

	return &fakeDisk{fakedisk.New(t)}
}

func (fd *fakeDisk) client(t *testing.T) *Client {
	t.Helper()

	c, err := New(testCookie, WithBaseURLs(fd.URL, fd.URL), WithRateLimit(0, 0))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	return c
}

func (fd *fakeDisk) add(p string, folder bool, data []byte) Item {
	if folder {
		return Item{ID: fd.AddFolder(p), Name: path.Base(p), Dir: path.Dir(p), IsFolder: true}
	}

	return Item{ID: fd.AddFile(p, data), Name: path.Base(p), Dir: path.Dir(p), Size: int64(len(data))}
}

func TestNew(t *testing.T) {
	t.Parallel()

	if _, err := New(""); !errors.Is(err, ErrNoCookie) {
		t.Fatalf("New(\"\") error = %v, want ErrNoCookie", err)
	}
}

func TestClient_requiredHeaders(t *testing.T) {
	t.Parallel()

	fd := newFakeDisk(t)

	c, err := New("wrong", WithBaseURLs(fd.URL, fd.URL), WithRateLimit(0, 0))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = c.About(t.Context())
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("About with bad cookie error = %v, want ErrUnauthorized", err)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("error = %#v, want *APIError with 401", err)
	}
}
