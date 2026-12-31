package tui

import (
	"time"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

type gistsLoadedMsg struct {
	seq   int
	gists []domain.GistRow
	err   error
}

type editReq struct {
	id          string
	seq         int
	from        time.Time
	hasFrom     bool
	baseline    string
	hasBaseline bool
	tries       int
}

type gistDetailLoadedMsg struct {
	seq  int
	id   string
	gist domain.GistRow
	err  error
	edit *editReq
}

type editRetryMsg struct{ edit editReq }

type (
	openBrowserDoneMsg struct{ err error }
	editDoneMsg        struct {
		gistID string
		err    error
	}
)

type deleteDoneMsg struct {
	deleted []string
	failed  map[string]error
}
type statusExpiredMsg struct{ seq int }
