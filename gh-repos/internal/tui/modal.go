package tui

import "strings"

// modal is the help overlay; gh-repos is read-only and has no other dialog.
type modal struct {
	width  int
	height int
}

func newHelpModal() *modal {
	return &modal{}
}

func (mo *modal) view() string {
	title := styleModalTitle.Render("Keybindings")
	lines := renderHelpLines(mo.width)
	footer := renderHint("?", "close") + "  " + renderHint("esc", "close")
	return title + "\n\n" + strings.Join(lines, "\n") + "\n\n" + footer
}
