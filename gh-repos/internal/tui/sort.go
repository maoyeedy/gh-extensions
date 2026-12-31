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

func (k sortKey) Next() sortKey { return sortKey((int(k) + 1) % int(sortEnd)) }

func sortRepos(repos []domain.RepoRow, key sortKey, desc bool) {
	sort.Slice(repos, func(i, j int) bool {
		a, b := repos[i], repos[j]
		c := compareRepos(a, b, key, desc)
		if c != 0 {
			return c < 0
		}
		fa, fb := strings.ToLower(a.FullName), strings.ToLower(b.FullName)
		if fa != fb {
			return fa < fb
		}
		return a.FullName < b.FullName
	})
}

// compareRepos orders a against b for key; a negative result puts a first.
func compareRepos(a, b domain.RepoRow, key sortKey, desc bool) int {
	cmp := 0
	switch key {
	case sortPushed:
		cmp = a.PushedAt.Compare(b.PushedAt)
	case sortUpdated:
		cmp = a.UpdatedAt.Compare(b.UpdatedAt)
	case sortStars:
		cmp = cmpInt(a.StargazerCount, b.StargazerCount)
	case sortName:
		cmp = strings.Compare(strings.ToLower(a.DisplayTitle()), strings.ToLower(b.DisplayTitle()))
	case sortLanguage:
		// empty language stays last in both directions
		if a.Language == "" && b.Language != "" {
			return 1
		}
		if a.Language != "" && b.Language == "" {
			return -1
		}
		cmp = strings.Compare(strings.ToLower(a.Language), strings.ToLower(b.Language))
	}
	if desc {
		cmp = -cmp
	}
	return cmp
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
