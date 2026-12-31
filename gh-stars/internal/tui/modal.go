package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-stars/internal/githubapi"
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

	onConfirm func(mo *modal) tea.Cmd
	bulkRetry func(failedNWOs []string) tea.Cmd

	submitting   bool
	submitErr    string
	bulkFailure  *bulkFailureState
	scrollOffset int
	height       int
	// Bound when the confirmation opens, so later changes behind the dialog
	// cannot retarget the mutation.
	targets      []string
	repo         domain.Repository
	list         domain.StarList
	ctx          context.Context
	svc          githubapi.Service
	confirmFocus bool
	opening      bool
}
