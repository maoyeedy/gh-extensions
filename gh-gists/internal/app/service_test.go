package app

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

type fakeGitHubService struct {
	mu         sync.Mutex
	gists      []domain.GistRow
	deleted    []string
	deleteErrs map[string]error
}

func (f *fakeGitHubService) ListGists(_ context.Context) ([]domain.GistRow, error) {
	return f.gists, nil
}

func (f *fakeGitHubService) GetGist(_ context.Context, id string) (domain.GistRow, error) {
	for _, g := range f.gists {
		if g.ID == id {
			return g, nil
		}
	}
	return domain.GistRow{}, &domain.NotFoundError{Resource: "gist", ID: id}
}

func (f *fakeGitHubService) DeleteGist(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err, ok := f.deleteErrs[id]; ok {
		return err
	}
	f.deleted = append(f.deleted, id)
	return nil
}

func TestFilterGists(t *testing.T) {
	t.Parallel()

	fixture := []domain.GistRow{
		{
			ID:              "g1",
			PrimaryFilename: "deploy.sh",
			Description:     "Production helper",
			Files: []domain.GistFile{
				{Filename: "deploy.sh", Language: "Shell"},
			},
		},
		{
			ID:              "g2",
			PrimaryFilename: "notes.md",
			Description:     "Meeting agenda",
			Files: []domain.GistFile{
				{Filename: "notes.md", Language: "Markdown"},
				{Filename: "query.sql", Language: "SQL"},
			},
		},
	}

	tests := []struct {
		name    string
		query   string
		wantIDs []string
	}{
		{name: "blank query returns all", query: "  ", wantIDs: []string{"g1", "g2"}},
		{name: "matches primary filename", query: "DEPLOY", wantIDs: []string{"g1"}},
		{name: "matches secondary file language", query: "sql", wantIDs: []string{"g2"}},
		{name: "matches description", query: "agenda", wantIDs: []string{"g2"}},
		{name: "matches id", query: "g1", wantIDs: []string{"g1"}},
		{name: "no match returns nil", query: "nonexistent", wantIDs: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := FilterGists(fixture, tc.query)
			var gotIDs []string
			for _, g := range got {
				gotIDs = append(gotIDs, g.ID)
			}
			if !slices.Equal(gotIDs, tc.wantIDs) {
				t.Fatalf("FilterGists(%q) IDs = %v, want %v", tc.query, gotIDs, tc.wantIDs)
			}
		})
	}
}

func TestDeleteGistsPartialFailure(t *testing.T) {
	t.Parallel()

	boom := errors.New("server error")
	fake := &fakeGitHubService{
		deleteErrs: map[string]error{"g2": boom},
	}
	svc := NewGistService(fake)

	res := svc.DeleteGists(context.Background(), []string{"g1", "g2", "g3"})
	slices.Sort(res.Succeeded)
	if !slices.Equal(res.Succeeded, []string{"g1", "g3"}) {
		t.Fatalf("Succeeded = %v, want [g1 g3]", res.Succeeded)
	}
	if len(res.Failed) != 1 || !errors.Is(res.Failed["g2"], boom) {
		t.Fatalf("Failed = %v, want map[g2:boom]", res.Failed)
	}
}
