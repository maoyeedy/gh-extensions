package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/githubapi"
)

func swapGlobals(
	t *testing.T,
	termFn func(*os.File) bool,
	tuiFn func(context.Context, githubapi.Service) error,
) {
	t.Helper()
	prevTerm := isTerminal
	prevTUI := runTUI
	isTerminal = termFn
	runTUI = tuiFn
	t.Cleanup(func() {
		isTerminal = prevTerm
		runTUI = prevTUI
	})
}

func TestRunRejectsUnexpectedArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "unknown flag", args: []string{"--json"}},
		{name: "list flag", args: []string{"--list"}},
		{name: "json flag", args: []string{"--json"}},
		{name: "positional arg", args: []string{"foo"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			swapGlobals(
				t,
				func(*os.File) bool { return true },
				func(context.Context, githubapi.Service) error {
					called = true
					return nil
				},
			)

			var stderr bytes.Buffer
			code := run(context.Background(), tc.args, io.Discard, &stderr, nil)
			if code != 2 {
				t.Fatalf("exit code = %d, want 2", code)
			}
			if called {
				t.Fatal("runTUI should not be called when arguments are provided")
			}
			want := "error: unexpected arguments; run without arguments in an interactive terminal\n"
			if stderr.String() != want {
				t.Fatalf("stderr = %q, want %q", stderr.String(), want)
			}
		})
	}
}

func TestRunRequiresInteractiveTerminal(t *testing.T) {
	tests := []struct {
		name      string
		stdinTTY  bool
		stdoutTTY bool
	}{
		{name: "neither tty", stdinTTY: false, stdoutTTY: false},
		{name: "stdin not tty", stdinTTY: false, stdoutTTY: true},
		{name: "stdout not tty", stdinTTY: true, stdoutTTY: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			swapGlobals(
				t,
				func(f *os.File) bool {
					if f == os.Stdin {
						return tc.stdinTTY
					}
					if f == os.Stdout {
						return tc.stdoutTTY
					}
					return false
				},
				func(context.Context, githubapi.Service) error {
					called = true
					return nil
				},
			)

			var stderr bytes.Buffer
			code := run(context.Background(), nil, io.Discard, &stderr, nil)
			if code != 2 {
				t.Fatalf("exit code = %d, want 2", code)
			}
			if called {
				t.Fatal("runTUI should not be called when not in an interactive terminal")
			}
			want := "error: requires an interactive terminal\n"
			if stderr.String() != want {
				t.Fatalf("stderr = %q, want %q", stderr.String(), want)
			}
		})
	}
}

func TestRunLaunchesTUI(t *testing.T) {
	boom := errors.New("tui failed")
	tests := []struct {
		name     string
		tuiErr   error
		wantCode int
		wantErr  string
	}{
		{name: "success", tuiErr: nil, wantCode: 0},
		{name: "tui error", tuiErr: boom, wantCode: 1, wantErr: "error: tui failed"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			swapGlobals(
				t,
				func(*os.File) bool { return true },
				func(context.Context, githubapi.Service) error {
					called = true
					return tc.tuiErr
				},
			)

			var stderr bytes.Buffer
			code := run(context.Background(), nil, io.Discard, &stderr, nil)
			if !called {
				t.Fatal("runTUI was not called")
			}
			if code != tc.wantCode {
				t.Fatalf("exit code = %d, want %d", code, tc.wantCode)
			}
			if tc.wantErr == "" && stderr.Len() != 0 {
				t.Fatalf("stderr = %q, want empty", stderr.String())
			}
			if tc.wantErr != "" && !strings.Contains(stderr.String(), tc.wantErr) {
				t.Fatalf("stderr = %q, want substring %q", stderr.String(), tc.wantErr)
			}
		})
	}
}
