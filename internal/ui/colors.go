package ui

import (
	"image/color"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

// ColorsEnv gives the colours by hand as "#text,#background", for terminals
// that do not report them, such as the one screenshots are taken in.
const ColorsEnv = "TUI_COLORS"

// colorsWait bounds how long the first frame waits for the terminal to report
// its colours. Painting a guess first would flash the wrong theme.
const colorsWait = 150 * time.Millisecond

// ColorsTimeoutMsg ends the wait for a terminal that does not answer.
type ColorsTimeoutMsg struct{}

// Colors is what is known about the terminal's colours. A program asks with
// Ask, passes every message to Handle and paints nothing until Ready.
type Colors struct {
	FG, BG  color.Color
	Profile colorprofile.Profile
	NoColor bool
	waited  bool
}

// DetectColors reads the environment.
func DetectColors() Colors {
	c := Colors{
		NoColor: os.Getenv("NO_COLOR") != "",
		Profile: colorprofile.Detect(os.Stdout, os.Environ()),
	}
	fg, bg, ok := strings.Cut(os.Getenv(ColorsEnv), ",")
	if ok && strings.HasPrefix(fg, "#") && strings.HasPrefix(bg, "#") {
		c.FG, c.BG = lipgloss.Color(fg), lipgloss.Color(bg)
	}
	return c
}

// Options are the program options that go with the colours. ASCII drops
// colours but keeps bold and reverse; NoTTY drops both.
func (c Colors) Options() []tea.ProgramOption {
	if c.NoColor {
		return []tea.ProgramOption{tea.WithColorProfile(colorprofile.ASCII)}
	}
	return nil
}

// Ready reports whether the first frame can be painted.
func (c Colors) Ready() bool { return c.NoColor || c.waited || c.FG != nil && c.BG != nil }

// Ask asks the terminal for its colours, unless they are known.
func (c Colors) Ask() tea.Cmd {
	if c.Ready() {
		return nil
	}
	return tea.Batch(
		tea.RequestForegroundColor,
		tea.RequestBackgroundColor,
		tea.Tick(colorsWait, func(time.Time) tea.Msg { return ColorsTimeoutMsg{} }),
	)
}

// Handle takes in a message and reports whether it was about colours, in
// which case the theme has to be built again.
func (c *Colors) Handle(msg tea.Msg) bool {
	switch msg := msg.(type) {
	case tea.ColorProfileMsg:
		c.Profile = msg.Profile
	case tea.ForegroundColorMsg:
		c.FG = msg.Color
	case tea.BackgroundColorMsg:
		c.BG = msg.Color
	case ColorsTimeoutMsg:
		c.waited = true
	default:
		return false
	}
	return true
}

// Theme builds the colour roles from what is known.
func (c Colors) Theme() Theme { return NewTheme(c.FG, c.BG, c.Profile, c.NoColor) }
