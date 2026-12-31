package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-stars/internal/githubapi"
)

type (
	listsLoadedMsg struct {
		lists []domain.StarList
		gen   uint64
	}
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

type errMsg struct {
	err error
	gen uint64
}

func loadListsCmd(ctx context.Context, svc githubapi.Service, gen uint64) tea.Cmd {
	return func() tea.Msg {
		lists, err := svc.ListStarLists(ctx)
		if err != nil {
			return errMsg{err: err, gen: gen}
		}
		return listsLoadedMsg{lists: lists, gen: gen}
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
		enriched, err := p.getStarredAt(ctx, svc, repos, gen)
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
	// Bound removal target, so a successful removal can be hidden from stale
	// reads.
	removedListID     string
	removedRepoNWO    string
	removedFromListID string
}

type bulkDoneMsg struct {
	verb          string // "removed"
	succeeded     int
	failed        int
	failedNWOs    []string
	attemptedNWOs []string
	removeListIDs []string
}

type statusExpiredMsg struct{ seq int }

func deleteListCmd(ctx context.Context, svc githubapi.Service, listID string) tea.Cmd {
	return func() tea.Msg {
		err := svc.DeleteStarList(ctx, listID)
		return mutationDoneMsg{
			kind:          modalConfirmDelete,
			statusMsg:     "Deleted list",
			err:           err,
			removedListID: listID,
		}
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
		return mutationDoneMsg{
			kind:              modalConfirmDelete,
			statusMsg:         "Removed " + nameWithOwner,
			err:               err,
			removedRepoNWO:    nameWithOwner,
			removedFromListID: fromListID,
		}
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
	addIDs, removeIDs []string,
) tea.Cmd {
	return func() tea.Msg {
		succeeded, failed, failedNWOs := app.NewStarListService(svc).
			BulkUpdateRepositoryLists(ctx, nwos, addIDs, removeIDs)
		return bulkDoneMsg{
			verb:          verb,
			succeeded:     succeeded,
			failed:        failed,
			failedNWOs:    failedNWOs,
			attemptedNWOs: append([]string(nil), nwos...),
			removeListIDs: append([]string(nil), removeIDs...),
		}
	}
}

type browserDoneMsg struct{ err error }
