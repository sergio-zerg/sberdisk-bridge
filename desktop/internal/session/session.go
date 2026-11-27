// Package session keeps the SberDisk session cookie in the system secret
// store: Keychain on macOS, Credential Manager on Windows, the Secret Service
// on Linux. The cookie is never written to a file.
package session

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

const (
	service = "sberdisk-bridge"
	account = "session-cookie"
)

// ErrNone means no session is saved.
var ErrNone = errors.New("session: none saved")

// Store saves, loads and deletes the session cookie.
type Store interface {
	Load() (string, error)
	Save(cookie string) error
	Delete() error
}

// Keyring is the Store backed by the system secret store.
type Keyring struct{}

// Load returns the saved cookie, or ErrNone.
func (Keyring) Load() (string, error) {
	v, err := keyring.Get(service, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNone
	}

	if err != nil {
		return "", fmt.Errorf("session: read from the secret store: %w", err)
	}

	return v, nil
}

// Save stores the cookie, replacing a saved one.
func (Keyring) Save(cookie string) error {
	if cookie == "" {
		return errors.New("session: empty cookie")
	}

	if err := keyring.Set(service, account, cookie); err != nil {
		return fmt.Errorf("session: write to the secret store: %w", err)
	}

	return nil
}

// Delete removes the saved cookie. Deleting when none is saved is not an
// error.
func (Keyring) Delete() error {
	if err := keyring.Delete(service, account); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("session: delete from the secret store: %w", err)
	}

	return nil
}
