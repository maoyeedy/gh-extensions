package tui

import (
	"context"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/githubapi"
)

// Options configures the TUI browser.
type Options struct {
	NoColor       bool
	OpenBrowser   func(string) error
	CopyClipboard func(string) error
	// Now is the injectable clock for toast expiry and open-state/age
	// rendering. Defaults to time.Now.
	Now func() time.Time
	// Tick schedules a delayed message. Defaults to tea.Tick; tests inject a
	// function that returns nil so no test waits on a real timer.
	Tick func(time.Duration, func(time.Time) tea.Msg) tea.Cmd
}

// Run launches the interactive two-pane TUI browser.
func Run(ctx context.Context, svc githubapi.Service, opts Options) error {
	if os.Getenv("NO_COLOR") != "" {
		opts.NoColor = true
	}
	m := newModel(ctx, svc, opts)
	var progOpts []tea.ProgramOption
	if opts.NoColor {
		progOpts = append(progOpts, tea.WithColorProfile(colorprofile.NoTTY))
	}
	p := tea.NewProgram(m, progOpts...)
	_, err := p.Run()
	return err
}
