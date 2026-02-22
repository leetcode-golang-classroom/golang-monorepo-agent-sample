package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		stdin        string
		wantCode     int
		wantStdout   string
		wantStdoutIn string
		wantStderr   string
		wantStderrIn string
	}{
		{
			name:         "help",
			args:         []string{"-h"},
			wantCode:     0,
			wantStdoutIn: "Usage:",
		},
		{
			name:       "args",
			args:       []string{"hello", "world"},
			wantCode:   0,
			wantStdout: "[demo] hello world",
		},
		{
			name:       "stdin",
			stdin:      "from stdin\n",
			wantCode:   0,
			wantStdout: "[demo] from stdin",
		},
		{
			name:         "no input",
			wantCode:     1,
			wantStderrIn: "no input provided",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, strings.NewReader(tt.stdin), &stdout, &stderr)
			if code != tt.wantCode {
				t.Fatalf("expected exit code %d, got %d", tt.wantCode, code)
			}

			gotStdout := strings.TrimSpace(stdout.String())
			gotStderr := strings.TrimSpace(stderr.String())

			if tt.wantStdout != "" && gotStdout != tt.wantStdout {
				t.Fatalf("expected stdout %q, got %q", tt.wantStdout, gotStdout)
			}
			if tt.wantStdoutIn != "" && !strings.Contains(gotStdout, tt.wantStdoutIn) {
				t.Fatalf("expected stdout to contain %q, got %q", tt.wantStdoutIn, gotStdout)
			}
			if tt.wantStderr != "" && gotStderr != tt.wantStderr {
				t.Fatalf("expected stderr %q, got %q", tt.wantStderr, gotStderr)
			}
			if tt.wantStderrIn != "" && !strings.Contains(gotStderr, tt.wantStderrIn) {
				t.Fatalf("expected stderr to contain %q, got %q", tt.wantStderrIn, gotStderr)
			}
			if tt.wantStderr == "" && tt.wantStderrIn == "" && gotStderr != "" {
				t.Fatalf("expected no stderr, got %q", gotStderr)
			}
			if tt.wantStdout == "" && tt.wantStdoutIn == "" && gotStdout != "" {
				t.Fatalf("expected no stdout, got %q", gotStdout)
			}
		})
	}
}
