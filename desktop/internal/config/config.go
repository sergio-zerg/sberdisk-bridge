// Package config keeps the tray app's settings in a JSON file in the user's
// config folder. No secrets go there: the session is in the secret store.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Config is the tray app's settings.
type Config struct {
	// Mounted opens the disk as a folder at start: it was open when the app
	// was last closed.
	Mounted bool `json:"mounted,omitempty"`
}

// Path returns the settings file: <user config dir>/sberdisk-bridge/tray.json.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("config: %w", err)
	}

	return filepath.Join(dir, "sberdisk-bridge", "tray.json"), nil
}

// Load reads the settings at p; a missing file gives the zero Config.
func Load(p string) (Config, error) {
	var c Config

	raw, err := os.ReadFile(filepath.Clean(p))
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}

	if err != nil {
		return c, fmt.Errorf("config: %w", err)
	}

	if err := json.Unmarshal(raw, &c); err != nil {
		return Config{}, fmt.Errorf("config: %s: %w", p, err)
	}

	return c, nil
}

// Save writes the settings to p, readable only by the user.
func Save(p string, c Config) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return fmt.Errorf("config: %w", err)
	}

	raw, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
		return fmt.Errorf("config: %w", err)
	}

	if err := os.Rename(tmp, p); err != nil {
		return fmt.Errorf("config: %w", err)
	}

	return nil
}
