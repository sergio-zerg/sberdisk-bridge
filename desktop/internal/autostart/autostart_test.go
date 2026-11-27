package autostart

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

func TestEnableDisable(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	exe := "/Users/me/Applications/SberDisk Bridge.app/Contents/MacOS/sberdisk-tray & co"

	if _, err := File(home); errors.Is(err, ErrUnsupported) {
		if Enabled(home) || !errors.Is(Enable(home, exe), ErrUnsupported) {
			t.Fatal("unsupported system: want ErrUnsupported")
		}

		return
	}

	if Enabled(home) {
		t.Fatal("enabled before Enable")
	}

	if err := Enable(home, exe); err != nil {
		t.Fatalf("Enable: %v", err)
	}

	p, _ := File(home)
	checkContent(t, p, exe)

	if !Enabled(home) {
		t.Fatal("not enabled after Enable")
	}

	if err := Disable(home); err != nil || Enabled(home) {
		t.Fatalf("Disable: %v, enabled %v", err, Enabled(home))
	}

	if err := Disable(home); err != nil {
		t.Fatalf("second Disable: %v", err)
	}
}

// checkContent checks the autostart file p written for exe.
func checkContent(t *testing.T, p, exe string) {
	t.Helper()

	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	want := []string{"[Desktop Entry]", `Exec="` + exe + `"`}
	if runtime.GOOS == "darwin" {
		want = []string{"<string>" + Label + "</string>", "SberDisk Bridge.app", "&amp; co", "<key>RunAtLoad</key>"}
	}

	for _, w := range want {
		if !strings.Contains(string(raw), w) {
			t.Fatalf("content has no %q:\n%s", w, raw)
		}
	}

	// macOS: the plist must parse.
	if plutil, err := exec.LookPath("plutil"); err == nil && runtime.GOOS == "darwin" {
		if out, err := exec.CommandContext(t.Context(), plutil, "-lint", p).CombinedOutput(); err != nil {
			t.Fatalf("plutil -lint: %v\n%s", err, out)
		}
	}
}
