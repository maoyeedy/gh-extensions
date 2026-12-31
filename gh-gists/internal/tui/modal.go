package tui

import (
	"fmt"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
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
	hidden    int
	subject   string
	panel     tuikit.Panel
}

func newHelpModal() *modal { return &modal{kind: modalHelp} }

func newDeleteConfirmModal(ids []string, subject string, bulk bool, hidden int) *modal {
	copied := make([]string, len(ids))
	copy(copied, ids)
	mo := &modal{kind: modalConfirmDelete, deleteIDs: copied, bulk: bulk, hidden: hidden, subject: subject}
	mo.panel = tuikit.Panel{
		Title:   "Delete gist?",
		Lines:   deletePromptLines(copied, subject, bulk, hidden, 0),
		Primary: "Delete",
		Second:  "Cancel",
		Confirm: true,
	}
	return mo
}

// deletePromptLines names the gist (or count) and states irreversibility. When
// width is set, only the subject shortens so the gist ID, the "?" and the
// warning always survive.
func deletePromptLines(ids []string, subject string, bulk bool, hidden, width int) []string {
	var lines []string
	if bulk {
		lines = append(lines, fmt.Sprintf("Delete %d selected gists?", len(ids)))
		if hidden > 0 {
			lines = append(lines, fmt.Sprintf("%d hidden from view.", hidden))
		}
	} else {
		id := ""
		if len(ids) == 1 {
			id = ids[0]
		}
		line := fmt.Sprintf("Delete gist %q (%s)?", subject, id)
		if width > 0 && ui.Width(line) > width {
			fixed := ui.Width(fmt.Sprintf("Delete gist %q (%s)?", "", id))
			if room := width - fixed; room >= 4 {
				line = fmt.Sprintf("Delete gist %q (%s)?", tuikit.Truncate(subject, room), id)
			}
		}
		lines = append(lines, line)
	}
	lines = append(lines, "This cannot be undone.")
	return lines
}

func (mo *modal) draw(f *ui.Frame, m model) {
	if mo.kind == modalHelp {
		tuikit.DrawHelp(f, m.theme, keys.helpGroups(), "?/esc")
		return
	}
	mo.panel.Lines = deletePromptLines(mo.deleteIDs, mo.subject, mo.bulk, mo.hidden, max(1, f.W-6))
	mo.panel.Draw(f, m.theme)
}
