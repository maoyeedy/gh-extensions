package tui

import (
	"context"
	"os"
	"os/exec"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/maoyeedy/gh-extensions/internal/wheel"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/githubapi"
)

// Options configures the TUI browser.
type Options struct {
	NoColor       bool
	OpenBrowser   func(string) error
	CopyClipboard func(string) error
	EditCommand   func(id, filename string) *exec.Cmd
	Now           func() time.Time
	// Tick schedules a delayed message. Defaults to tea.Tick; tests inject a
	// function that returns nil so no test waits on a real timer.
	Tick func(time.Duration, func(time.Time) tea.Msg) tea.Cmd
	// WheelLines is the lines scrolled per wheel notch (wheel.Page for one
	// screen). Run fills it from the OS setting when zero.
	WheelLines int
}

// Run launches the interactive two-pane gist browser.
func Run(ctx context.Context, svc githubapi.Service, opts Options) error {
	if os.Getenv("NO_COLOR") != "" {
		opts.NoColor = true
	}
	if opts.WheelLines == 0 {
		opts.WheelLines = wheel.Lines()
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
