package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/githubapi"
)

type (
	listsLoadedMsg struct{ lists []domain.StarList }
	reposLoadedMsg struct {
		repos  []domain.Repository
		err    error
		listID string
		gen    uint64
	}
	starredAtEnrichedMsg struct {
		repos  []domain.Repository
		err    error
		listID string
		gen    uint64
	}
)
type errMsg struct{ err error }

func loadListsCmd(ctx context.Context, svc githubapi.Service) tea.Cmd {
	return func() tea.Msg {
		lists, err := svc.ListStarLists(ctx)
		if err != nil {
			return errMsg{err}
		}
		return listsLoadedMsg{lists}
	}
}

func loadReposCmd(
	ctx context.Context,
	svc githubapi.Service,
	listID string,
	gen uint64,
) tea.Cmd {
	return func() tea.Msg {
		if ctx.Err() != nil {
			return nil
		}
		var (
			repos []domain.Repository
			err   error
		)
		if listID == virtualUnlistedListID {
			repos, err = app.NewStarListService(svc).ListUnlistedRepos(ctx)
		} else {
			repos, err = svc.ListRepositories(ctx, listID)
		}
		if ctx.Err() != nil {
			return nil
		}
		return reposLoadedMsg{
			repos:  repos,
			err:    err,
			listID: listID,
			gen:    gen,
		}
	}
}

func enrichStarredAtCmd(
	ctx context.Context,
	svc githubapi.Service,
	p *preloader,
	listID string,
	repos []domain.Repository,
	gen uint64,
) tea.Cmd {
	return func() tea.Msg {
		if ctx.Err() != nil {
			return nil
		}
		enriched, err := p.getStarredAt(ctx, svc, repos)
		if ctx.Err() != nil {
			return nil
		}
		return starredAtEnrichedMsg{
			repos:  enriched,
			err:    err,
			listID: listID,
			gen:    gen,
		}
	}
}

type mutationDoneMsg struct {
	kind      modalKind
	statusMsg string
	err       error
}

type bulkDoneMsg struct {
	verb       string // "removed"
	succeeded  int
	failed     int
	failedNWOs []string
}

type statusExpiredMsg struct{ seq int }

func deleteListCmd(ctx context.Context, svc githubapi.Service, listID string) tea.Cmd {
	return func() tea.Msg {
		err := svc.DeleteStarList(ctx, listID)
		return mutationDoneMsg{kind: modalConfirmDelete, statusMsg: "Deleted list.", err: err}
	}
}

func removeRepoFromListCmd(
	ctx context.Context,
	svc githubapi.Service,
	nameWithOwner, fromListID string,
) tea.Cmd {
	return func() tea.Msg {
		err := githubapi.ModifyRepositoryMemberships(
			ctx,
			svc,
			nameWithOwner,
			nil,
			[]string{fromListID},
		)
		return mutationDoneMsg{kind: modalConfirmDelete, statusMsg: "Removed from list.", err: err}
	}
}

// bulkMutateReposCmd applies a bulk membership change through the app use
// case. Per-repository failures are collected into bulkDoneMsg so the modal
// can offer a retry of the failed subset.
func bulkMutateReposCmd(
	ctx context.Context,
	svc githubapi.Service,
	nwos []string,
	verb string,
	allLists []domain.StarList,
	addIDs, removeIDs []string,
) tea.Cmd {
	return func() tea.Msg {
		succeeded, failed, failedNWOs := app.NewStarListService(svc).
			BulkUpdateRepositoryLists(ctx, allLists, nwos, addIDs, removeIDs)
		return bulkDoneMsg{
			verb:       verb,
			succeeded:  succeeded,
			failed:     failed,
			failedNWOs: failedNWOs,
		}
	}
}
