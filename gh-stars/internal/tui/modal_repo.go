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
		title: fmt.Sprintf("Remove %s from %q?", repo.NameWithOwner, fromListName),
		body:  "It stays starred and in your other lists.",
		ctx:   ctx,
		svc:   svc,
		repo:  repo,
		list:  domain.StarList{ID: fromListID, Name: fromListName},
	}
	mo.onConfirm = func(m *modal) tea.Cmd {
		return removeRepoFromListCmd(ctx, svc, m.repo.NameWithOwner, m.list.ID)
	}
	return mo
}

func newRepoDetailModal(repo domain.Repository, openBrowser func(string) error) *modal {
	return &modal{
		kind: modalRepoDetail,
		repo: repo,
		onConfirm: func(m *modal) tea.Cmd {
			return openBrowserCmd(openBrowser, m.repo.URL)
		},
	}
}

func newListDetailModal(list domain.StarList) *modal {
	return &modal{
		kind: modalListDetail,
		list: list,
	}
}
