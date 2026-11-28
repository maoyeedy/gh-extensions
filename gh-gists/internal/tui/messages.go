package tui

import "github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"

type gistsLoadedMsg struct {
	gists []domain.GistRow
	err   error
}

type gistDetailLoadedMsg struct {
	id   string
	gist domain.GistRow
	err  error
}

type openBrowserDoneMsg struct {
	err error
}

type editDoneMsg struct {
	gistID string
	err    error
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
