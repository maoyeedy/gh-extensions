package githubapi

import (
	"strings"

	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/domain"
)

// MergeStarredAt returns repositories with StarredAt copied from the viewer's
// starred repositories when GitHub exposes a matching starred edge.
func MergeStarredAt(repos, starred []domain.Repository) []domain.Repository {
	if len(repos) == 0 || len(starred) == 0 {
		return repos
	}
	byID := make(map[string]string, len(starred))
	byName := make(map[string]string, len(starred))
	for _, repo := range starred {
		if repo.StarredAt == "" {
			continue
		}
		if repo.ID != "" {
			byID[repo.ID] = repo.StarredAt
		}
		if repo.NameWithOwner != "" {
			byName[strings.ToLower(repo.NameWithOwner)] = repo.StarredAt
		}
	}
	if len(byID) == 0 && len(byName) == 0 {
		return repos
	}
	out := make([]domain.Repository, len(repos))
	copy(out, repos)
	for i := range out {
		if out[i].StarredAt != "" {
			continue
		}
		if out[i].ID != "" {
			if starredAt := byID[out[i].ID]; starredAt != "" {
				out[i].StarredAt = starredAt
				continue
			}
		}
		if out[i].NameWithOwner != "" {
			out[i].StarredAt = byName[strings.ToLower(out[i].NameWithOwner)]
		}
	}
	return out
}
