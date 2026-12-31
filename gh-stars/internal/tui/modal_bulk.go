package tui

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-stars/internal/githubapi"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

type bulkFailureState struct {
	verb       string
	succeeded  int
	failedNWOs []string
	offset     int
}

func newBulkRemoveModal(
	ctx context.Context,
	svc githubapi.Service,
	nwos []string,
	hidden int,
	fromListID string,
	fromListName string,
) *modal {
	body := "They stay starred and in your other lists."
	if len(nwos) == 1 {
		body = "It stays starred and in your other lists."
	}
	if hidden > 0 {
		body = tuikit.HiddenNote(hidden, "search") + "\n" + body
	}
	mo := &modal{
		kind:  modalConfirmDelete,
		title: fmt.Sprintf("Remove %s from %q?", repoCountLabel(len(nwos)), fromListName),
		body:  body,
		ctx:   ctx,
		svc:   svc,
		list:  domain.StarList{ID: fromListID, Name: fromListName},
		// Copy the exact targets so mutating the selection behind the dialog
		// cannot change what it removes.
		targets: append([]string(nil), nwos...),
	}
	mo.onConfirm = func(m *modal) tea.Cmd {
		return bulkMutateReposCmd(
			ctx, svc, append([]string(nil), m.targets...), "removed", nil, []string{m.list.ID},
		)
	}
	mo.bulkRetry = func(failedNWOs []string) tea.Cmd {
		return bulkMutateReposCmd(
			ctx, svc, failedNWOs, "removed", nil, []string{mo.list.ID},
		)
	}
	return mo
}

func (mo *modal) updateBulkFailure(msg tea.KeyPressMsg) (*modal, tea.Cmd) {
	switch msg.String() {
	case "esc":
		return nil, nil
	case "enter", "r", "R":
		if mo.bulkRetry == nil || len(mo.bulkFailure.failedNWOs) == 0 {
			return mo, nil
		}
		failedNWOs := append([]string(nil), mo.bulkFailure.failedNWOs...)
		cmd := mo.bulkRetry(failedNWOs)
		if cmd == nil {
			return mo, nil
		}
		mo.bulkFailure = nil
		return nil, cmd
	case "up", "k":
		if mo.bulkFailure.offset > 0 {
			mo.bulkFailure.offset--
		}
		return mo, nil
	case "down", "j":
		maxOffset := max(len(mo.bulkFailure.failedNWOs)-mo.bulkFailureVisible(), 0)
		if mo.bulkFailure.offset < maxOffset {
			mo.bulkFailure.offset++
		}
		return mo, nil
	}
	return mo, nil
}

const bulkFailureMaxVisible = 8

// bulkFailureVisible caps the failed-repo list so the box fits the terminal
// height. Height 0 (tests) means the declared cap.
func (mo *modal) bulkFailureVisible() int {
	if mo.height <= 0 {
		return bulkFailureMaxVisible
	}
	return clampInt(mo.height-16, 3, bulkFailureMaxVisible)
}
