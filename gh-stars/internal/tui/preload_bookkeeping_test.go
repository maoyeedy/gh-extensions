package tui

import (
	"context"
	"errors"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

// TestPreloadSlotsTrackLiveLoads: a failed lists reload must not strand
// in-flight preloads, so the rest of the queue still loads.
func TestPreloadSlotsTrackLiveLoads(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		between []any
		want    map[string]repoCacheState
	}{
		{
			name:    "lists reload error during preloads",
			between: []any{errMsg{err: errors.New("rate limited")}},
			want: map[string]repoCacheState{
				"UL_1": repoCacheLoaded,
				"UL_2": repoCacheLoaded,
				"UL_3": repoCacheLoaded,
				"UL_4": repoCacheLoading,
				"UL_5": repoCacheLoading,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := fiveListsSvc()
			m := newLoadedModel(t, svc)
			for _, msg := range tt.between {
				m = updateWithMsg(m, msg)
			}
			for _, id := range []string{"UL_1", "UL_2", "UL_3"} {
				m = updateWithMsg(
					m,
					reposLoadedMsg{repos: svc.repos, listID: id, gen: m.preloader.generation},
				)
			}
			for id, want := range tt.want {
				e := m.preloader.cache[id]
				if e == nil || e.state != want {
					t.Errorf("cache[%s] = %+v, want state %d", id, e, want)
				}
			}
		})
	}
}

// gatedStarredService blocks its first ListStarredRepositories call until
// release is closed, then serves the next response from replies in order.
type gatedStarredService struct {
	fakeService
	entered chan struct{}
	release chan struct{}
	replies [][]domain.Repository
	calls   int
}

func (g *gatedStarredService) ListStarredRepositories(
	_ context.Context, _ ...domain.ListOptions,
) ([]domain.Repository, error) {
	g.calls++
	reply := g.replies[g.calls-1]
	if g.calls == 1 {
		close(g.entered)
		<-g.release
	}
	return reply, nil
}

// TestStarredAtNeverServesPreRefreshData: a starred fetch still running
// when ctrl+r clears the preloader must not be reused by the new generation.
func TestStarredAtNeverServesPreRefreshData(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		want string
	}{
		{name: "refresh during in-flight fetch", want: "2025-01-01T00:00:00Z"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := domain.Repository{NameWithOwner: "owner/a"}
			svc := &gatedStarredService{
				entered: make(chan struct{}),
				release: make(chan struct{}),
				replies: [][]domain.Repository{
					{{NameWithOwner: "owner/a", StarredAt: "2020-01-01T00:00:00Z"}},
					{{NameWithOwner: "owner/a", StarredAt: tt.want}},
				},
			}
			p := newPreloader()
			oldGen := p.generation
			done := make(chan struct{})
			go func() {
				defer close(done)
				_, _ = p.getStarredAt(context.Background(), svc, []domain.Repository{repo}, oldGen)
			}()
			<-svc.entered
			p.clear()
			close(svc.release)
			<-done
			got, err := p.getStarredAt(
				context.Background(),
				svc,
				[]domain.Repository{repo},
				p.generation,
			)
			if err != nil {
				t.Fatal(err)
			}
			if got[0].StarredAt != tt.want {
				t.Fatalf("StarredAt = %q, want %q", got[0].StarredAt, tt.want)
			}
		})
	}
}
