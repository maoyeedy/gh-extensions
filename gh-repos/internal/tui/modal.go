package tui

import (
	"fmt"
	"strings"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

type modalKind int

const (
	modalHelp modalKind = iota
	modalConfirmDelete
)

type modal struct {
	kind        modalKind
	deleteRepos []domain.RepoRow
	bulk        bool
	width       int
	height      int
}

func newHelpModal() *modal {
	return &modal{kind: modalHelp}
}

func newDeleteConfirmModal(repos []domain.RepoRow, bulk bool) *modal {
	copied := make([]domain.RepoRow, len(repos))
	copy(copied, repos)
	return &modal{
		kind:        modalConfirmDelete,
		deleteRepos: copied,
		bulk:        bulk,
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
				"Delete %d selected repositories? This cannot be undone.",
				len(mo.deleteRepos),
			)
		} else {
			fullName := ""
			if len(mo.deleteRepos) == 1 {
				fullName = mo.deleteRepos[0].FullName
			}
			prompt = fmt.Sprintf(
				"Delete repository %q? This cannot be undone.",
				fullName,
			)
		}
		if mo.width > 0 {
			prompt = truncateToWidth(prompt, mo.width)
		}
		footer := renderHint("y", "confirm") + "  " + renderHint("n/esc", "cancel")
		return title + "\n\n" + prompt + "\n\n" + footer
	default:
		return ""
	}
}
