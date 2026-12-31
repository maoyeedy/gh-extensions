package tui

import "github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"

type reposLoadedMsg struct {
	seq   int
	repos []domain.RepoRow
	err   error
}

type repoDetailLoadedMsg struct {
	seq      int
	fullName string
	detail   domain.RepoDetail
	err      error
}

type openBrowserDoneMsg struct{ err error }

type statusExpiredMsg struct{ seq int }
