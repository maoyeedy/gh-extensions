package tui

import (
	"fmt"
	"strings"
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
	subject   string
	width     int
	height    int
}

func newHelpModal() *modal {
	return &modal{kind: modalHelp}
}

func newDeleteConfirmModal(ids []string, subject string, bulk bool) *modal {
	copied := make([]string, len(ids))
	copy(copied, ids)
	return &modal{
		kind:      modalConfirmDelete,
		deleteIDs: copied,
		bulk:      bulk,
		subject:   subject,
	}
}

func (mo *modal) view() string {
	switch mo.kind {
	case modalHelp:
		title := styleModalTitle.Render("Keybindings")
		lines := renderHelpLines(mo.width)
		footer := renderHint("?", "close") + "  " + renderHint("esc", "close")
		return title + "\n\n" + strings.Join(lines, "\n") + "\n\n" + footer
	case modalConfirmDelete:
		title := styleModalTitle.Render("Confirm Delete")
		var prompt string
		if mo.bulk {
			prompt = fmt.Sprintf(
				"Delete %d selected gists? This cannot be undone.",
				len(mo.deleteIDs),
			)
		} else {
			id := ""
			if len(mo.deleteIDs) == 1 {
				id = mo.deleteIDs[0]
			}
			prompt = fmt.Sprintf(
				"Delete gist %q (%s)? This cannot be undone.",
				mo.subject,
				id,
			)
		}
		if mo.width > 0 {
			prompt = truncateToWidth(prompt, mo.width)
		}
		footer := renderHint(
			"y",
			"confirm",
		) + "  " + renderHint(
			"n/esc",
			"cancel",
		)
		return title + "\n\n" + prompt + "\n\n" + footer
	default:
		return ""
	}
}
