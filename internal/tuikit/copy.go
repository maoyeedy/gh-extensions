package tuikit

import (
	"errors"

	tea "charm.land/bubbletea/v2"
)

// CopiedMsg reports a finished Copy.
type CopiedMsg struct {
	What string
	Err  error
}

// Copy puts text on the clipboard. What names it for the footer.
func Copy(write func(string) error, text, what string) tea.Cmd {
	return func() tea.Msg {
		if write == nil {
			return CopiedMsg{What: what, Err: errors.New("no clipboard here")}
		}
		return CopiedMsg{What: what, Err: write(text)}
	}
}

// Status is the footer message, and whether the copy failed.
func (c CopiedMsg) Status() (string, bool) {
	if c.Err != nil {
		return "Could not copy " + c.What + ": " + c.Err.Error(), true
	}
	return "Copied " + c.What, false
}
