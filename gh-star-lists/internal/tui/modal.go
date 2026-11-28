package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/githubapi"
)

type modalKind int

const (
	modalNone modalKind = iota
	modalConfirmDelete
	modalHelp
	modalRepoDetail
	modalListDetail
)

type modal struct {
	kind  modalKind
	title string
	body  string

	// mutation to run on confirm (set by constructor)
	// Returns (nil, cmd) when triggered.
	onConfirm func(mo *modal) tea.Cmd
	bulkRetry func(failedNWOs []string) tea.Cmd

	// submitting is true while a mutation command is in flight.
	// Input events are discarded and the view shows a "submitting" indicator.
	submitting bool
	// submitErr holds the error message from the last failed mutation attempt.
	// Cleared when submitting starts; displayed in the view when not submitting.
	submitErr   string
	bulkFailure *bulkFailureState

	// scroll offset for scrollable modals (help)
	scrollOffset int

	// inner content width and terminal height set by the renderer; width 0
	// means unconstrained (measurement pass, tests)
	width  int
	height int

	// repo / list detail modal
	repo domain.Repository
	list domain.StarList

	// context for cancel-without-side-effect
	ctx context.Context
	svc githubapi.Service
}
