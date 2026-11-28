package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// spinnerFrames is the Line spinner frame set, carried over verbatim from
// charm.land/bubbles/v2 (spinner.Line).
var spinnerFrames = []string{"|", "/", "-", "\\"}

// spinnerFPS is the Line spinner frame interval (bubbles: time.Second / 10).
const spinnerFPS = time.Second / 10

// spinnerTickMsg advances the loading spinner one frame. The tag identifies
// the tick chain the message belongs to: Update advances the frame only when
// the tag matches the model's current chain, so a restarted chain (a mutation
// submit while a tick is in flight) collapses instead of doubling the rate.
type spinnerTickMsg struct {
	tag int
}

// spinnerStart returns a command that emits the first tick of a new chain.
// Update answers it with the delayed follow-up via tea.Tick.
func (m model) spinnerStart() tea.Cmd {
	tag := m.spinnerTag
	return func() tea.Msg { return spinnerTickMsg{tag: tag} }
}
