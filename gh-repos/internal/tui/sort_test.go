package tui

import (
	"slices"
	"testing"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

func TestSortRepos(t *testing.T) {
	t.Parallel()

	now := fixedTestNow()
	fixture := []domain.RepoRow{
		{
			Name:           "zebra",
			FullName:       "alice/zebra",
			Language:       "",
			StargazerCount: 5,
			UpdatedAt:      now.Add(-10 * time.Hour),
			PushedAt:       now.Add(-2 * time.Hour),
		},
		{
			Name:           "alpha",
			FullName:       "alice/alpha",
			Language:       "Rust",
			StargazerCount: 100,
			UpdatedAt:      now.Add(-30 * time.Hour),
			PushedAt:       now.Add(-20 * time.Hour),
		},
		{
			Name:           "middle",
			FullName:       "alice/middle",
			Language:       "Go",
			StargazerCount: 40,
			UpdatedAt:      now.Add(-1 * time.Hour),
			PushedAt:       now.Add(-10 * time.Hour),
		},
	}

	tests := []struct {
		name string
		key  sortKey
		want []string
	}{
		{
			name: "pushed desc",
			key:  sortPushed,
			want: []string{"zebra", "middle", "alpha"},
		},
		{
			name: "updated desc",
			key:  sortUpdated,
			want: []string{"middle", "zebra", "alpha"},
		},
		{
			name: "stars desc",
			key:  sortStars,
			want: []string{"alpha", "middle", "zebra"},
		},
		{
			name: "name asc",
			key:  sortName,
			want: []string{"alpha", "middle", "zebra"},
		},
		{
			name: "language asc with empty last",
			key:  sortLanguage,
			want: []string{"middle", "alpha", "zebra"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rows := make([]domain.RepoRow, len(fixture))
			copy(rows, fixture)
			sortRepos(rows, tc.key)
			got := make([]string, len(rows))
			for i, r := range rows {
				got[i] = r.Name
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("sortRepos(%v) = %v, want %v", tc.key, got, tc.want)
			}
		})
	}
}
