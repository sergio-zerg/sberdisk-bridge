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

	err := run(t.Context(), nil, noEnv, &out, &bytes.Buffer{})
	if !errors.Is(err, sberdisk.ErrNoCookie) {
		t.Fatalf("no cookie: %v", err)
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
