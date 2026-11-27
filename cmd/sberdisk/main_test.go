package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		cookie  string
		wantOut string
		wantErr error
	}{
		{name: "no args", args: nil, wantErr: errUsage},
		{name: "version", args: []string{"version"}, wantOut: Version},
		{name: "help", args: []string{"help"}, wantOut: "Usage:"},
		{name: "unknown command", args: []string{"nope"}, cookie: "c=1", wantErr: errUsage},
		{name: "wrong arity", args: []string{"get", "/only-one"}, cookie: "c=1", wantErr: errUsage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SBERDISK_COOKIE", tt.cookie)

			var out bytes.Buffer

			err := run(t.Context(), tt.args, &out)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("run(%v) error = %v, want %v", tt.args, err, tt.wantErr)
				}

				return
			}

			if err != nil || !strings.Contains(out.String(), tt.wantOut) {
				t.Fatalf("run(%v) = %q, %v; want output containing %q", tt.args, out.String(), err, tt.wantOut)
			}
		})
	}
}
