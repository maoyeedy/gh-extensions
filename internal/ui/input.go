package ui

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

// NewInput returns the text input that goes on a Field. It uses the terminal's
// own cursor, which keeps input method windows in the right place.
func NewInput(placeholder string) textinput.Model {
	in := textinput.New()
	in.Prompt = ""
	in.Placeholder = placeholder
	in.SetVirtualCursor(false)
	return in
}

// StyleInput gives an input the field's colours.
func (t Theme) StyleInput(in *textinput.Model) {
	state := textinput.StyleState{
		Text:        t.Text(t.Control),
		Placeholder: t.Muted(t.Control),
		Suggestion:  t.Muted(t.Control),
		Prompt:      t.Text(t.Control),
	}
	in.SetStyles(textinput.Styles{
		Focused: state,
		Blurred: state,
		Cursor:  textinput.CursorStyle{Shape: tea.CursorBar, Blink: true},
	})
}
