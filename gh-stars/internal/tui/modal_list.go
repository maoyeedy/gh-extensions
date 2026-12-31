package tui

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-stars/internal/githubapi"
)

func repoCountLabel(count int) string {
	if count == 1 {
		return "1 repository"
	}
	return fmt.Sprintf("%d repositories", count)
}

// keepsStars says that deleting a list leaves its repositories starred. An
// empty list needs no such line.
func keepsStars(count int) string {
	switch {
	case count < 0:
		return "Its repositories stay starred.\n"
	case count == 0:
		return ""
	case count == 1:
		return "Its 1 repository stays starred.\n"
	}
	return fmt.Sprintf("Its %d repositories stay starred.\n", count)
}

func newDeleteListModal(
	ctx context.Context,
	svc githubapi.Service,
	list domain.StarList,
) *modal {
	mo := &modal{
		kind:  modalConfirmDelete,
		title: fmt.Sprintf("Delete list %q?", list.Name),
		body:  keepsStars(list.RepoCount) + "This cannot be undone.",
		ctx:   ctx,
		svc:   svc,
		list:  list,
	}
	mo.onConfirm = func(m *modal) tea.Cmd {
		return deleteListCmd(ctx, svc, m.list.ID)
	}
	return mo
}
