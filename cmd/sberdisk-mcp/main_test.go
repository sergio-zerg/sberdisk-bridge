package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sergio-zerg/sberdisk-bridge/pkg/sberdisk"
)

func TestParseFlags(t *testing.T) {
	cfg, err := parseFlags([]string{"-root", "/a/b/../c/", "-allow-destructive"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}

	if cfg.root != "/a/c" || !cfg.allowDestructive || cfg.readOnly || cfg.maxReadBytes != defaultMaxReadBytes {
		t.Fatalf("cfg = %+v", cfg)
	}

	for _, args := range [][]string{{"-root", "rel"}, {"-max-read-bytes", "0"}, {"extra"}, {"-nope"}} {
		if _, err := parseFlags(args, &bytes.Buffer{}); err == nil {
			t.Errorf("parseFlags(%v): want error", args)
		}
	}
}

func TestRunVersionAndCookie(t *testing.T) {
	noEnv := func(string) string { return "" }

	var out bytes.Buffer
	if err := run(t.Context(), []string{"-version"}, noEnv, &out, &bytes.Buffer{}); err != nil || !strings.Contains(out.String(), Version) {
		t.Fatalf("version: %q, %v", out.String(), err)
	}

	if err := run(t.Context(), []string{"-h"}, noEnv, &out, &bytes.Buffer{}); err != nil {
		t.Fatalf("help: %v", err)
	}
}

// With no cookie at all the server starts: it lists its tools, and every call
// explains how to sign in (catalogs such as Glama start servers without one).
func TestNoSession(t *testing.T) {
	var stderr bytes.Buffer

	d, err := openDisk("", &stderr)
	if err != nil {
		t.Fatalf("openDisk: %v", err)
	}

	if _, ok := d.(noSession); !ok || !strings.Contains(stderr.String(), "no session") {
		t.Fatalf("openDisk(\"\") = %T, stderr %q", d, stderr.String())
	}

	cs := connect(t, d, testConfig())

	res, err := cs.ListTools(t.Context(), nil)
	if err != nil || len(res.Tools) == 0 {
		t.Fatalf("ListTools = %v, %v", res, err)
	}

	for _, tool := range []struct {
		name string
		args map[string]any
	}{
		{"about", nil},
		{"list", map[string]any{"path": "/"}},
		{"stat", map[string]any{"path": "/a.txt"}},
		{"read", map[string]any{"path": "/a.txt"}},
		{"upload", map[string]any{"path": "/a.txt", "content": "x"}},
		{"mkdir", map[string]any{"path": "/d"}},
	} {
		msg := call(t, cs, tool.name, tool.args, nil)
		if !strings.Contains(msg, "no SberDisk session") || !strings.Contains(msg, "sign in") {
			t.Errorf("%s without a session: %q", tool.name, msg)
		}
	}

	if !errors.Is(errNoSession, sberdisk.ErrNoCookie) {
		t.Error("errNoSession does not wrap sberdisk.ErrNoCookie")
	}

	if _, err := openDisk("a=1", &stderr); err != nil {
		t.Fatalf("openDisk with a cookie: %v", err)
	}
}

func TestLoadCookie(t *testing.T) {
	file := filepath.Join(t.TempDir(), "cookie")
	if err := os.WriteFile(file, []byte("  a=1; b=2\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	env := func(v string) func(string) string { return func(string) string { return v } }

	tests := []struct {
		name, env, file, want string
		wantErr               bool
	}{
		{name: "env wins", env: "e=1", file: file, want: "e=1"},
		{name: "file", file: file, want: "a=1; b=2"},
		{name: "none"},
		{name: "missing file", file: file + ".nope", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := loadCookie(env(tt.env), tt.file)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("loadCookie = %q, %v", got, err)
			}
		})
	}
}

func TestRunCookieKeyring(t *testing.T) { //nolint:paralleltest // replaces keyringCookie
	orig := keyringCookie
	t.Cleanup(func() { keyringCookie = orig })

	noEnv := func(string) string { return "" }
	keyringCookie = func() (string, error) { return "", errors.New("no session in the system secret store") }

	err := run(t.Context(), []string{"-cookie-keyring"}, noEnv, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "secret store") {
		t.Fatalf("run -cookie-keyring with no saved session = %v", err)
	}

	// The environment wins: the secret store is not read.
	keyringCookie = func() (string, error) {
		t.Fatal("secret store read although SBERDISK_COOKIE is set")

		return "", nil
	}

	withCookie := func(k string) string {
		if k == "SBERDISK_COOKIE" {
			return "a=1"
		}

		return ""
	}

	if c, err := loadCookie(withCookie, ""); err != nil || c != "a=1" {
		t.Fatalf("loadCookie = %q, %v", c, err)
	}
}
