package tui

import (
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

// TestRepoPaneKeepsActiveSortAndCommittedFilter: every rebuild of the repo
// pane applies the active sort key and any non-empty search query.
func TestRepoPaneKeepsActiveSortAndCommittedFilter(t *testing.T) {
	t.Parallel()
	// Server order zulu, alpha so the name sort is observable.
	repos := []domain.Repository{
		{ID: "R_z", NameWithOwner: "owner/zulu"},
		{ID: "R_a", NameWithOwner: "owner/alpha"},
	}
	tests := []struct {
		name  string
		steps func(m model) model
		want  []string
	}{
		{
			name: "opening search keeps name sort",
			steps: func(m model) model {
				m = updateWithMsg(m, keyPress('s'))
				return updateWithMsg(m, keyPress('/'))
			},
			want: []string{"owner/alpha", "owner/zulu"},
		},
		{
			name: "starred-at refresh keeps committed filter",
			steps: func(m model) model {
				m = updateWithMsg(m, keyPress('/'))
				for _, r := range "zulu" {
					m = updateWithMsg(m, keyPress(r))
				}
				m = updateWithMsg(m, specialKey(tea.KeyEnter))
				return updateWithMsg(m, starredAtEnrichedMsg{
					repos:  repos,
					listID: "UL_1",
					gen:    m.preloader.generation,
				})
			},
			want: []string{"owner/zulu"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := threeListsSvc()
			svc.repos = repos
			m := newLoadedModelWithRepos(t, svc)
			m.activePane = paneDetail
			m = tt.steps(m)
			var got []string
			for _, r := range m.displayedRepos {
				got = append(got, r.NameWithOwner)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("displayed = %v, want %v", got, tt.want)
			}
		})
	}
}
