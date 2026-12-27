package tui

import (
	"fmt"
	"strings"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

type modalKind int

const (
	modalHelp modalKind = iota
	modalConfirmDelete
)

type modal struct {
	kind      modalKind
	deleteIDs []string
	bulk      bool
	hidden    int // selected gists the search or filter does not show
	subject   string
	width     int
	height    int
}

func newHelpModal() *modal {
	return &modal{kind: modalHelp}
}

func newDeleteConfirmModal(ids []string, subject string, bulk bool, hidden int) *modal {
	copied := make([]string, len(ids))
	copy(copied, ids)
	return &modal{
		kind:      modalConfirmDelete,
		deleteIDs: copied,
		bulk:      bulk,
		hidden:    hidden,
		subject:   subject,
	}
}

func (mo *modal) view() string {
	switch mo.kind {
	case modalHelp:
		title := styleModalTitle.Render("Keybindings")
		lines := tuikit.RenderHelpLines(keys.helpGroups(), mo.width)
		footer := tuikit.RenderHint("?", "close") + "  " + tuikit.RenderHint("esc", "close")
		return title + "\n\n" + strings.Join(lines, "\n") + "\n\n" + footer
	case modalConfirmDelete:
		title := styleModalTitle.Render("Confirm Delete")
		prompt := mo.deletePrompt()
		footer := tuikit.RenderHint(
			"y",
			"confirm",
		) + "  " + tuikit.RenderHint(
			"n/esc",
			"cancel",
		)
		return title + "\n\n" + prompt + "\n\n" + footer
	default:
		return ""
	}
}

// deletePrompt puts the hidden count and the warning on their own lines, so a
// long title never cuts them off. The title shrinks before the gist ID does.
func (mo *modal) deletePrompt() string {
	var lines []string
	if mo.bulk {
		lines = append(lines, fmt.Sprintf("Delete %d selected gists?", len(mo.deleteIDs)))
		if mo.hidden > 0 {
			lines = append(lines, fmt.Sprintf("%d hidden from view.", mo.hidden))
		}
	} else {
		id := ""
		if len(mo.deleteIDs) == 1 {
			id = mo.deleteIDs[0]
		}
		subject := mo.subject
		const minSubjectW = 4 // one character plus "..."
		if room := mo.width - len(fmt.Sprintf("Delete gist %q (%s)?", "", id)); room >= minSubjectW {
			subject = tuikit.TruncateToWidth(subject, room)
		}
		lines = append(lines, fmt.Sprintf("Delete gist %q (%s)?", subject, id))
	}
	lines = append(lines, "This cannot be undone.")
	if mo.width > 0 {
		for i := range lines {
			lines[i] = tuikit.TruncateToWidth(lines[i], mo.width)
		}
	}
	return strings.Join(lines, "\n")
}
