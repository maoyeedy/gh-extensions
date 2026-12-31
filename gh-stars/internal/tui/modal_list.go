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
		return "1 repo"
	}
	return fmt.Sprintf("%d repos", count)
}

func newDeleteListModal(
	ctx context.Context,
	svc githubapi.Service,
	list domain.StarList,
) *modal {
	mo := &modal{
		kind:  modalConfirmDelete,
		title: "Delete List",
		body: fmt.Sprintf(
			"Delete %q? %s will be removed from this list.\nThis cannot be undone.",
			list.Name,
			repoCountLabel(list.RepoCount),
		),
		ctx:  ctx,
		svc:  svc,
		list: list,
	}
	mo.onConfirm = func(m *modal) tea.Cmd {
		return deleteListCmd(ctx, svc, m.list.ID)
	}
	return mo
}
