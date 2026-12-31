package tui

import (
	"fmt"
	"slices"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

type modalKind int

const (
	modalHelp modalKind = iota
	modalConfirmDelete
	modalCopyFile
)

type modal struct {
	kind      modalKind
	deleteIDs []string
	bulk      bool
	confirm   ui.Confirm
	files     []domain.GistFile
	menu      *ui.Menu
}

func newHelpModal() *modal { return &modal{kind: modalHelp} }

// newDeleteConfirmModal asks about one gist by its title, or about the
// selection when title is empty. The ID tells gists with the same file name
// apart.
func newDeleteConfirmModal(ids []string, title string, hidden int) *modal {
	mo := &modal{kind: modalConfirmDelete, deleteIDs: slices.Clone(ids), bulk: title == ""}
	mo.confirm.Action = "Delete"
	if mo.bulk {
		mo.confirm.Title = "Delete " + gistCount(len(ids)) + "?"
		if hidden > 0 {
			mo.confirm.Lines = []string{tuikit.HiddenNote(hidden, "search or filter")}
		}
	} else {
		mo.confirm.Title = fmt.Sprintf("Delete %q?", title)
		mo.confirm.Lines = []string{"ID " + ids[0]}
	}
	mo.confirm.Lines = append(mo.confirm.Lines, "This cannot be undone.")
	return mo
}

func (mo *modal) draw(f *ui.Frame, m model) {
	if mo.kind == modalHelp {
		f.Help(
			m.theme,
			tuikit.HelpHints(keys.helpGroups()),
			"Double-click opens a gist.",
			"Click a column title to sort.",
		)
		return
	}
	mo.confirm.Draw(f, m.theme)
}
