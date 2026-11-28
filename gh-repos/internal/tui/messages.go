package tui

import "github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"

type reposLoadedMsg struct {
	repos []domain.RepoRow
	err   error
}

type repoDetailLoadedMsg struct {
	fullName string
	detail   domain.RepoDetail
	err      error
}

type openBrowserDoneMsg struct {
	err error
}

type deleteDoneMsg struct {
	deleted []string
	failed  map[string]error
}

// statusExpiredMsg is the timer event for the toast it was scheduled for;
// a message whose seq is no longer current is stale and ignored.
type statusExpiredMsg struct {
	seq int
}
