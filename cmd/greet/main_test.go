package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	const (
		usage   = "usage: greet [-shout] <name> | greet -version\n"
		badName = "greet: want exactly one non-blank name\n" + usage
	)
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{name: "one name", args: []string{"Ada"}, wantStdout: "Hello, Ada!\n"},
		{name: "no name", args: nil, wantCode: 2, wantStderr: badName},
		{name: "empty name", args: []string{""}, wantCode: 2, wantStderr: badName},
		{name: "only whitespace", args: []string{" \t "}, wantCode: 2, wantStderr: badName},
		{name: "two names", args: []string{"Ada", "Grace"}, wantCode: 2, wantStderr: badName},
		{name: "shout", args: []string{"-shout", "Ada"}, wantStdout: "HELLO, ADA!\n"},
		{name: "shout without a name", args: []string{"-shout"}, wantCode: 2, wantStderr: badName},
		{name: "shout with an empty name", args: []string{"-shout", ""}, wantCode: 2, wantStderr: badName},
		{name: "shout with only whitespace", args: []string{"-shout", " \t "}, wantCode: 2, wantStderr: badName},
		{name: "shout with two names", args: []string{"-shout", "Ada", "Grace"}, wantCode: 2, wantStderr: badName},
		{name: "version", args: []string{"-version"}, wantStdout: "greet dev\n"},
		{name: "version with a name", args: []string{"-version", "Ada"}, wantStdout: "greet dev\n"},
		{name: "version with shout", args: []string{"-shout", "-version"}, wantStdout: "greet dev\n"},
		{name: "unknown flag", args: []string{"-loud", "Ada"}, wantCode: 2, wantStderr: "flag provided but not defined: -loud\n" + usage},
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
