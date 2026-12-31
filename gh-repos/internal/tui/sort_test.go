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
		desc bool
		want []string
	}{
		{"pushed desc", sortPushed, true, []string{"zebra", "middle", "alpha"}},
		{"pushed asc", sortPushed, false, []string{"alpha", "middle", "zebra"}},
		{"updated desc", sortUpdated, true, []string{"middle", "zebra", "alpha"}},
		{"updated asc", sortUpdated, false, []string{"alpha", "zebra", "middle"}},
		{"stars desc", sortStars, true, []string{"alpha", "middle", "zebra"}},
		{"stars asc", sortStars, false, []string{"zebra", "middle", "alpha"}},
		{"name asc", sortName, false, []string{"alpha", "middle", "zebra"}},
		{"name desc", sortName, true, []string{"zebra", "middle", "alpha"}},
		{"language asc with empty last", sortLanguage, false, []string{"middle", "alpha", "zebra"}},
		{"language desc with empty last", sortLanguage, true, []string{"alpha", "middle", "zebra"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rows := make([]domain.RepoRow, len(fixture))
			copy(rows, fixture)
			sortRepos(rows, tc.key, tc.desc)
			got := make([]string, len(rows))
			for i, r := range rows {
				got[i] = r.Name
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("sortRepos(%v, desc=%v) = %v, want %v", tc.key, tc.desc, got, tc.want)
			}
		})
	}
}
