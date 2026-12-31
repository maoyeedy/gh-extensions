package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/githubapi"
	"github.com/maoyeedy/gh-extensions/internal/ui"
	"github.com/maoyeedy/gh-extensions/internal/wheel"
)

// Options configures the TUI browser.
type Options struct {
	NoColor       bool
	OpenBrowser   func(string) error
	CopyClipboard func(string) error
	Now           func() time.Time
	Tick          func(time.Duration, func(time.Time) tea.Msg) tea.Cmd
	WheelLines    int
	Colors        ui.Colors
}

// Run launches the interactive two-pane TUI browser.
func Run(ctx context.Context, svc githubapi.Service, opts Options) error {
	if opts.WheelLines == 0 {
		opts.WheelLines = wheel.Lines()
	}
	m := newModel(ctx, svc, opts)
	_, err := tea.NewProgram(m, m.cfg.colors.Options()...).Run()
	return err
}
