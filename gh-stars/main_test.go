package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/githubapi"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		stdinTTY      bool
		stdoutTTY     bool
		tuiErr        error
		wantCode      int
		wantStderr    string
		wantTUICalled bool
	}{
		{
			name:          "unknown flag rejected",
			args:          []string{"--json"},
			stdinTTY:      true,
			stdoutTTY:     true,
			wantCode:      2,
			wantStderr:    "unexpected arguments; run without arguments in an interactive terminal",
			wantTUICalled: false,
		},
		{
			name:          "old CLI subcommand rejected",
			args:          []string{"list"},
			stdinTTY:      true,
			stdoutTTY:     true,
			wantCode:      2,
			wantStderr:    "unexpected arguments; run without arguments in an interactive terminal",
			wantTUICalled: false,
		},
		{
			name:          "non-TTY stdin rejected",
			args:          nil,
			stdinTTY:      false,
			stdoutTTY:     true,
			wantCode:      2,
			wantStderr:    "requires an interactive terminal",
			wantTUICalled: false,
		},
		{
			name:          "non-TTY stdout rejected",
			args:          nil,
			stdinTTY:      true,
			stdoutTTY:     false,
			wantCode:      2,
			wantStderr:    "requires an interactive terminal",
			wantTUICalled: false,
		},
		{
			name:          "interactive TTY launches TUI and returns 0",
			args:          nil,
			stdinTTY:      true,
			stdoutTTY:     true,
			wantCode:      0,
			wantTUICalled: true,
		},
		{
			name:          "TUI error writes stderr and returns 1",
			args:          nil,
			stdinTTY:      true,
			stdoutTTY:     true,
			tuiErr:        errors.New("boom"),
			wantCode:      1,
			wantStderr:    "error: boom",
			wantTUICalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origIsTerminal := isTerminal
			origRunTUI := runTUI
			t.Cleanup(func() {
				isTerminal = origIsTerminal
				runTUI = origRunTUI
			})

			isTerminal = func(f *os.File) bool {
				switch f {
				case os.Stdin:
					return tt.stdinTTY
				case os.Stdout:
					return tt.stdoutTTY
				default:
					return false
				}
			}

			tuiCalled := false
			runTUI = func(_ context.Context, _ githubapi.Service) error {
				tuiCalled = true
				return tt.tuiErr
			}

			var stderr bytes.Buffer
			gotCode := run(context.Background(), tt.args, io.Discard, &stderr, nil)

			if gotCode != tt.wantCode {
				t.Fatalf("run() = %d, want %d (stderr=%q)", gotCode, tt.wantCode, stderr.String())
			}
			if tuiCalled != tt.wantTUICalled {
				t.Fatalf("runTUI called = %v, want %v", tuiCalled, tt.wantTUICalled)
			}
			if tt.wantStderr != "" && !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Fatalf("stderr = %q, want substring %q", stderr.String(), tt.wantStderr)
			}
			if tt.wantStderr == "" && stderr.Len() != 0 {
				t.Fatalf("stderr = %q, want empty", stderr.String())
			}
		})
	}
}
