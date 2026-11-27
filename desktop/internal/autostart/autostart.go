// Package autostart starts the tray app when the user logs in: a LaunchAgent
// on macOS, an XDG autostart entry on Linux. Other systems are not done yet.
package autostart

import (
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"runtime"
)

// Label identifies the app to launchd and names the autostart files.
const Label = "io.github.sergio-zerg.sberdisk-bridge"

// ErrUnsupported means autostart is not done for this system yet.
var ErrUnsupported = errors.New("запуск при входе: для этой системы ещё не сделан")

// File returns the autostart file under the user's home folder home.
func File(home string) (string, error) {
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "LaunchAgents", Label+".plist"), nil
	case "linux":
		return filepath.Join(home, ".config", "autostart", Label+".desktop"), nil
	default:
		return "", ErrUnsupported
	}
}

// Enabled reports whether the autostart file exists.
func Enabled(home string) bool {
	p, err := File(home)
	if err != nil {
		return false
	}

	_, err = os.Stat(p)

	return err == nil
}

// Enable writes the autostart file that starts exe at login.
func Enable(home, exe string) error {
	p, err := File(home)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return fmt.Errorf("запуск при входе: %w", err)
	}

	if err := os.WriteFile(p, []byte(Content(exe)), 0o600); err != nil {
		return fmt.Errorf("запуск при входе: %w", err)
	}

	return nil
}

// Disable removes the autostart file; a missing one is not an error.
func Disable(home string) error {
	p, err := File(home)
	if err != nil {
		return err
	}

	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("запуск при входе: %w", err)
	}

	return nil
}

// Content is the autostart file for exe on this system.
func Content(exe string) string {
	if runtime.GOOS == "linux" {
		return "[Desktop Entry]\nType=Application\nName=SberDisk bridge\nExec=\"" + exe + "\"\nX-GNOME-Autostart-enabled=true\n"
	}

	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + Label + `</string>
	<key>ProgramArguments</key>
	<array>
		<string>` + html.EscapeString(exe) + `</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>ProcessType</key>
	<string>Interactive</string>
</dict>
</plist>
`
}
