package tuikit

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// SpinnerFrames is the Line spinner frame set.
var SpinnerFrames = []string{"|", "/", "-", "\\"}

// SpinnerFPS is the Line spinner frame interval.
const SpinnerFPS = time.Second / 10

// SpinnerTickMsg advances the loading spinner one frame when Tag matches the
// model's active tick chain.
type SpinnerTickMsg struct {
	Tag int
}

// SpinnerStart returns a command that emits the initial tick for tag.
func SpinnerStart(tag int) tea.Cmd {
	return func() tea.Msg { return SpinnerTickMsg{Tag: tag} }
}
