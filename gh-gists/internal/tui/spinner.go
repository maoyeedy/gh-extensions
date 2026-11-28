package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

var spinnerFrames = []string{"|", "/", "-", "\\"}

const spinnerFPS = time.Second / 10

type spinnerTickMsg struct {
	tag int
}

func (m model) spinnerStart() tea.Cmd {
	tag := m.spinnerTag
	return func() tea.Msg { return spinnerTickMsg{tag: tag} }
}
