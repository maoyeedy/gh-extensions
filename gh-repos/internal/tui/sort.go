package tui

import (
	"sort"
	"strings"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

type sortKey int

const (
	sortPushed sortKey = iota
	sortUpdated
	sortStars
	sortName
	sortLanguage
	sortEnd
)

func (k sortKey) Label() string {
	switch k {
	case sortUpdated:
		return "updated"
	case sortStars:
		return "stars"
	case sortName:
		return "name"
	case sortLanguage:
		return "language"
	default:
		return "pushed"
	}
}

func (k sortKey) Next() sortKey {
	return sortKey((int(k) + 1) % int(sortEnd))
}

func sortRepos(repos []domain.RepoRow, key sortKey) {
	sort.Slice(repos, func(i, j int) bool {
		a, b := repos[i], repos[j]
		switch key {
		case sortPushed:
			if !a.PushedAt.Equal(b.PushedAt) {
				return a.PushedAt.After(b.PushedAt)
			}
		case sortUpdated:
			if !a.UpdatedAt.Equal(b.UpdatedAt) {
				return a.UpdatedAt.After(b.UpdatedAt)
			}
		case sortStars:
			if a.StargazerCount != b.StargazerCount {
				return a.StargazerCount > b.StargazerCount
			}
		case sortName:
			la, lb := strings.ToLower(a.DisplayTitle()), strings.ToLower(b.DisplayTitle())
			if la != lb {
				return la < lb
			}
		case sortLanguage:
			la, lb := strings.ToLower(a.Language), strings.ToLower(b.Language)
			if la == "" && lb != "" {
				return false
			}
			if la != "" && lb == "" {
				return true
			}
			if la != lb {
				return la < lb
			}
		}
		fa, fb := strings.ToLower(a.FullName), strings.ToLower(b.FullName)
		if fa != fb {
			return fa < fb
		}
		return a.FullName < b.FullName
	})
}
