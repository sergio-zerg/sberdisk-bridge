package status

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/sergio-zerg/sberdisk-bridge/pkg/sberdisk"
)

func TestGB(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   int64
		want string
	}{
		{in: 0, want: "0,0 ГБ"},
		{in: 1342969601, want: "1,3 ГБ"},
		{in: 2290291310592, want: "2 133 ГБ"}, // the live quota
		{in: 15 << 30, want: "15 ГБ"},
	}

	for _, tt := range tests {
		if got := GB(tt.in); got != tt.want {
			t.Errorf("GB(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestFromCheck(t *testing.T) {
	t.Parallel()

	q := sberdisk.Quota{Total: 2290291310592, Used: 1342969601}

	if s := FromCheck(q, nil); s.Kind != SignedIn || !strings.Contains(s.Line(), "1,3 ГБ из 2 133 ГБ") {
		t.Fatalf("signed in: %+v %q", s, s.Line())
	}

	expired := &sberdisk.APIError{StatusCode: 401, Code: "InvalidAuthorization"}
	if s := FromCheck(sberdisk.Quota{}, fmt.Errorf("about: %w", expired)); s.Kind != Expired || !s.CanSignOut() {
		t.Fatalf("expired: %+v", s)
	}

	if s := FromCheck(sberdisk.Quota{}, errors.New("dial tcp: no route")); s.Kind != Offline ||
		!strings.Contains(s.Tooltip(), "no route") {
		t.Fatalf("offline: %+v %q", s, s.Tooltip())
	}

	if s := (State{}); s.CanSignOut() || s.Line() != "СберДиск: вход не выполнен" {
		t.Fatalf("signed out: %+v %q", s, s.Line())
	}
}

func TestCopyLine(t *testing.T) {
	t.Parallel()

	at := time.Date(2026, 11, 27, 21, 5, 0, 0, time.Local)

	for _, tt := range []struct {
		files, bytes int64
		err          error
		want         string
	}{
		{files: 0, bytes: 0, want: "Копирование 21:05: 0 файлов, 0 Б"},
		{files: 1, bytes: 1536, want: "Копирование 21:05: 1 файл, 1,5 КБ"},
		{files: 3, bytes: 3 << 20, want: "Копирование 21:05: 3 файла, 3,0 МБ"},
		{files: 11, bytes: 100, want: "Копирование 21:05: 11 файлов, 100 Б"},
		{files: 22, bytes: 100, err: errors.New("boom"), want: "Копирование 21:05: 22 файла, 100 Б — ошибка: boom"},
	} {
		if got := CopyLine(at, tt.files, tt.bytes, tt.err); got != tt.want {
			t.Errorf("CopyLine(%d, %d, %v) = %q, want %q", tt.files, tt.bytes, tt.err, got, tt.want)
		}
	}
}
