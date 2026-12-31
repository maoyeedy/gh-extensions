package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/atotto/clipboard"
	"github.com/cli/go-gh/v2/pkg/browser"
	ghterm "github.com/cli/go-gh/v2/pkg/term"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/githubapi"
	"github.com/maoyeedy/gh-extensions/gh-gists/internal/tui"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

var (
	isTerminal = ghterm.IsTerminal
	runTUI     = defaultRunTUI
)

func defaultRunTUI(ctx context.Context, svc githubapi.Service) error {
	return tui.Run(ctx, svc, tui.Options{
		Colors: ui.DetectColors(),
		OpenBrowser: func(url string) error {
			return browser.New("", io.Discard, io.Discard).Browse(url)
		},
		CopyClipboard: clipboard.WriteAll,
	})
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, svc githubapi.Service) int {
	for _, a := range args {
		if a == "--version" {
			_, _ = fmt.Fprintln(stdout, "gh gists "+versionString())
			return 0
		}
		if a == "--help" || a == "-h" {
			_, _ = fmt.Fprint(
				stdout,
				"Usage: gh gists [--version]\n\nBrowse your GitHub data in the terminal. With no flags it opens the interactive view.\n",
			)
			return 0
		}
	}
	if len(args) > 0 {
		_, _ = io.WriteString(
			stderr,
			"error: unexpected arguments; run without arguments in an interactive terminal\n",
		)
		return 2
	}
	if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
		_, _ = io.WriteString(stderr, "error: requires an interactive terminal\n")
		return 2
	}
	if err := runTUI(ctx, svc); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr, newService()))
}
