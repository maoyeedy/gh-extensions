package search

import (
	"slices"
	"strings"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

// repoSortKey is the final tiebreaker key (score desc, stars desc, name asc).
// Reuses the precomputed lowercase name when the GraphQL layer populated it;
// falls back to lowercasing for repositories built outside that path.
func repoSortKey(r domain.Repository) string {
	if r.NormNameWithOwner != "" {
		return r.NormNameWithOwner
	}
	return strings.ToLower(r.NameWithOwner)
}

// listSortKey mirrors repoSortKey for star lists.
func listSortKey(l domain.StarList) string {
	if l.NormName != "" {
		return l.NormName
	}
	return strings.ToLower(l.Name)
}

// FilterRepositories returns repos matching query ranked by relevance
// (score desc, stars desc, name asc). Returns repos unchanged if query is empty.
func FilterRepositories(repos []domain.Repository, query string) []domain.Repository {
	query = strings.TrimSpace(query)
	if query == "" {
		return repos
	}
	terms := searchTerms(query)
	if len(terms) == 0 {
		return nil
	}
	phrase := normalize(query)

	var editPrev, editCurr []int

	// Collect matching indices + scores + sort keys instead of copying whole
	// domain.Repository structs; the output slice is built once at the end.
	// The star count travels with the match so the sort comparator reads only
	// the contiguous matches slice, never the (much larger) repos slice.
	type repoMatch struct {
		idx     int
		score   int
		stars   int
		sortKey string
	}
	matches := make([]repoMatch, 0, len(repos))
	for i, repo := range repos {
		score := scoreRepository(repo, terms, phrase, &editPrev, &editCurr)
		if score > 0 {
			matches = append(matches, repoMatch{
				idx:     i,
				score:   score,
				stars:   repo.StargazerCount,
				sortKey: repoSortKey(repo),
			})
		}
	}
	slices.SortFunc(matches, func(a, b repoMatch) int {
		if a.score != b.score {
			return b.score - a.score
		}
		if a.stars != b.stars {
			return b.stars - a.stars
		}
		return strings.Compare(a.sortKey, b.sortKey)
	})
	out := make([]domain.Repository, len(matches))
	for i, m := range matches {
		out[i] = repos[m.idx]
	}
	return out
}

// FilterStarLists returns star lists matching query ranked by relevance
// (score desc, name asc). Returns lists unchanged if query is empty.
func FilterStarLists(lists []domain.StarList, query string) []domain.StarList {
	query = strings.TrimSpace(query)
	if query == "" {
		return lists
	}
	terms := searchTerms(query)
	if len(terms) == 0 {
		return nil
	}
	phrase := normalize(query)

	var editPrev, editCurr []int

	type listMatch struct {
		idx     int
		score   int
		sortKey string
	}
	matches := make([]listMatch, 0, len(lists))
	for i, list := range lists {
		score := scoreStarList(list, terms, phrase, &editPrev, &editCurr)
		if score > 0 {
			matches = append(matches, listMatch{
				idx:     i,
				score:   score,
				sortKey: listSortKey(list),
			})
		}
	}
	slices.SortFunc(matches, func(a, b listMatch) int {
		if a.score != b.score {
			return b.score - a.score
		}
		return strings.Compare(a.sortKey, b.sortKey)
	})
	out := make([]domain.StarList, len(matches))
	for i, m := range matches {
		out[i] = lists[m.idx]
	}
	return out
}
