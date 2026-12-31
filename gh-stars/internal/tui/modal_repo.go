package tui

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-stars/internal/githubapi"
)

func newRemoveRepoModal(ctx context.Context, svc githubapi.Service,
	repo domain.Repository, fromListID, fromListName string,
) *modal {
	mo := &modal{
		kind:  modalConfirmDelete,
		title: "Remove from List",
		// The body names the subject of the destructive action; the
		// blanked panes behind the modal hide it otherwise.
		body: fmt.Sprintf("Remove %s from %q?", repo.NameWithOwner, fromListName),
		ctx:  ctx,
		svc:  svc,
		repo: repo,
		list: domain.StarList{ID: fromListID, Name: fromListName},
	}
	mo.onConfirm = func(m *modal) tea.Cmd {
		return removeRepoFromListCmd(ctx, svc, m.repo.NameWithOwner, m.list.ID)
	}
	return mo
}

func newRepoDetailModal(repo domain.Repository, openBrowser func(string) error) *modal {
	return &modal{
		kind:  modalRepoDetail,
		title: "Repo Details",
		repo:  repo,
		onConfirm: func(m *modal) tea.Cmd {
			return openBrowserCmd(openBrowser, m.repo.URL)
		},
	}
}

func newListDetailModal(list domain.StarList) *modal {
	return &modal{
		kind:  modalListDetail,
		title: "List Details",
		list:  list,
	}
}
