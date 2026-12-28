package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	const usage = "greet: want exactly one non-blank name\nusage: greet <name>\n"
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{name: "one name", args: []string{"Ada"}, wantStdout: "Hello, Ada!\n"},
		{name: "no name", args: nil, wantCode: 2, wantStderr: usage},
		{name: "empty name", args: []string{""}, wantCode: 2, wantStderr: usage},
		{name: "only whitespace", args: []string{" \t "}, wantCode: 2, wantStderr: usage},
		{name: "two names", args: []string{"Ada", "Grace"}, wantCode: 2, wantStderr: usage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(tt.args, &stdout, &stderr); got != tt.wantCode {
				t.Errorf("run(%q) = %d, want %d", tt.args, got, tt.wantCode)
			}
			if got := stdout.String(); got != tt.wantStdout {
				t.Errorf("run(%q) stdout = %q, want %q", tt.args, got, tt.wantStdout)
			}
			if got := stderr.String(); got != tt.wantStderr {
				t.Errorf("run(%q) stderr = %q, want %q", tt.args, got, tt.wantStderr)
			}
		})
	}
}
