package app

import (
	"slices"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

func TestFilterRepos(t *testing.T) {
	t.Parallel()

	repos := []domain.RepoRow{
		{
			Name:        "gh-cli",
			FullName:    "alice/gh-cli",
			Description: "Terminal tool",
			Visibility:  "public",
			Language:    "Go",
			Topics:      []string{"tui", "github"},
		},
		{
			Name:        "secret-notes",
			FullName:    "alice/secret-notes",
			Description: "Private vault",
			Private:     true,
			Visibility:  "private",
			Language:    "Rust",
		},
		{
			Name:        "old-fork",
			FullName:    "alice/old-fork",
			Description: "Upstream mirror",
			Visibility:  "public",
			Fork:        true,
			Archived:    true,
			Language:    "TypeScript",
		},
		{
			Name:        "corp-api",
			FullName:    "alice/corp-api",
			Description: "Org internal service",
			Visibility:  "internal",
			Language:    "Python",
		},
	}

	tests := []struct {
		name  string
		mode  FilterMode
		query string
		want  []string
	}{
		{
			name: "all with empty query",
			mode: FilterAll,
			want: []string{"gh-cli", "secret-notes", "old-fork", "corp-api"},
		},
		{
			name: "mode public",
			mode: FilterPublic,
			want: []string{"gh-cli", "old-fork"},
		},
		{
			name: "mode private",
			mode: FilterPrivate,
			want: []string{"secret-notes"},
		},
		{
			name: "mode archived",
			mode: FilterArchived,
			want: []string{"old-fork"},
		},
		{
			name: "mode fork",
			mode: FilterFork,
			want: []string{"old-fork"},
		},
		{
			name:  "token is:private",
			mode:  FilterAll,
			query: "is:private",
			want:  []string{"secret-notes"},
		},
		{
			name:  "token is:internal",
			mode:  FilterAll,
			query: "is:internal",
			want:  []string{"corp-api"},
		},
		{
			name:  "token is:source and is:active",
			mode:  FilterAll,
			query: "is:source is:active",
			want:  []string{"gh-cli", "secret-notes", "corp-api"},
		},
		{
			name:  "token lang:go",
			mode:  FilterAll,
			query: "lang:go",
			want:  []string{"gh-cli"},
		},
		{
			name:  "token language:type prefix match",
			mode:  FilterAll,
			query: "language:type",
			want:  []string{"old-fork"},
		},
		{
			name:  "topic match",
			mode:  FilterAll,
			query: "tui",
			want:  []string{"gh-cli"},
		},
		{
			name:  "combined mode and query",
			mode:  FilterPublic,
			query: "is:archived mirror",
			want:  []string{"old-fork"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			gotRows := FilterRepos(repos, tc.mode, tc.query)
			got := make([]string, 0, len(gotRows))
			for _, r := range gotRows {
				got = append(got, r.Name)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("FilterRepos(%v, %q) = %v, want %v", tc.mode, tc.query, got, tc.want)
			}
		})
	}
}

func TestFilterModeCycleOrder(t *testing.T) {
	t.Parallel()

	want := []FilterMode{
		FilterAll,
		FilterPublic,
		FilterPrivate,
		FilterFork,
		FilterArchived,
		FilterAll,
	}
	cur := FilterAll
	for i, w := range want {
		if cur != w {
			t.Fatalf("step %d: mode = %v (%s), want %v (%s)", i, cur, cur.Label(), w, w.Label())
		}
		cur = cur.Next()
	}
}
