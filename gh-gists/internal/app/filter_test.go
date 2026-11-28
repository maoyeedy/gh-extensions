package app

import (
	"slices"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

func TestFilterGistsByMode(t *testing.T) {
	t.Parallel()

	gists := []domain.GistRow{
		{ID: "g1", PrimaryFilename: "alpha.go", Public: true},
		{ID: "g2", PrimaryFilename: "beta.sh", Public: false},
		{ID: "g3", PrimaryFilename: "gamma.go", Public: false},
	}

	tests := []struct {
		name  string
		mode  FilterMode
		query string
		want  []string
	}{
		{name: "all", mode: FilterAll, want: []string{"g1", "g2", "g3"}},
		{name: "public", mode: FilterPublic, want: []string{"g1"}},
		{name: "secret", mode: FilterSecret, want: []string{"g2", "g3"}},
		{name: "secret with query", mode: FilterSecret, query: "go", want: []string{"g3"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rows := FilterGistsByMode(gists, tc.mode, tc.query)
			got := make([]string, 0, len(rows))
			for _, r := range rows {
				got = append(got, r.ID)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("FilterGistsByMode(%v, %q) = %v, want %v", tc.mode, tc.query, got, tc.want)
			}
		})
	}
}
