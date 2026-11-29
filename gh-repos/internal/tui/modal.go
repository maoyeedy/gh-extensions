package tui

import (
	"strings"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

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
	lines := tuikit.RenderHelpLines(keys.helpGroups(), mo.width)
	footer := tuikit.RenderHint("?", "close") + "  " + tuikit.RenderHint("esc", "close")
	return title + "\n\n" + strings.Join(lines, "\n") + "\n\n" + footer
}
