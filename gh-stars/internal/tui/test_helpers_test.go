package tui

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-stars/internal/githubapi"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

func stripANSI(s string) string { return tuikit.StripANSI(s) }

// noTick replaces tea.Tick so draining a command never waits on a real timer.
// Expiry messages are delivered explicitly by the tests that need them.
func noTick(time.Duration, func(time.Time) tea.Msg) tea.Cmd {
	return nil
}

// fakeService implements githubapi.Service with canned responses.
type fakeService struct {
	lists        []domain.StarList
	repos        []domain.Repository
	starred      []domain.Repository
	listErr      error
	reposErr     error
	starredErr   error
	listCalls    int
	starredCalls int
}

func (f *fakeService) ListStarLists(
	_ context.Context,
	_ ...domain.ListOptions,
) ([]domain.StarList, error) {
	f.listCalls++
	return f.lists, f.listErr
}

func (f *fakeService) ListRepositories(
	_ context.Context,
	_ string,
	_ ...domain.ListOptions,
) ([]domain.Repository, error) {
	return f.repos, f.reposErr
}

func (f *fakeService) ListStarredRepositories(
	_ context.Context,
	_ ...domain.ListOptions,
) ([]domain.Repository, error) {
	f.starredCalls++
	return f.starred, f.starredErr
}

func (f *fakeService) GetRepositoryMemberships(
	_ context.Context,
	_ string,
) (string, []string, error) {
	return "", nil, nil
}

func (f *fakeService) DeleteStarList(_ context.Context, _ string) error { return nil }
func (f *fakeService) UpdateRepositoryLists(_ context.Context, _ string, _ []string) error {
	return nil
}

type fakeInvalidatableService struct {
	fakeService
	invalidateCalls int
}

func (f *fakeInvalidatableService) Invalidate() { f.invalidateCalls++ }

func threeListsSvc() *fakeService {
	return &fakeService{
		lists: []domain.StarList{
			{
				ID:          "UL_1",
				Name:        "zeta",
				RepoCount:   1,
				LastAddedAt: "2024-05-03T00:00:00Z",
				URL:         "https://example.com/1",
			},
			{
				ID:          "UL_2",
				Name:        "Alpha",
				RepoCount:   5,
				LastAddedAt: "2024-05-02T00:00:00Z",
				URL:         "https://example.com/2",
			},
			{
				ID:          "UL_3",
				Name:        "beta",
				RepoCount:   3,
				LastAddedAt: "2024-05-01T00:00:00Z",
				URL:         "https://example.com/3",
			},
		},
		repos: []domain.Repository{
			{
				ID:             "R_1",
				NameWithOwner:  "owner/b-repo",
				StargazerCount: 10,
				PushedAt:       "2024-05-02T00:00:00Z",
				URL:            "https://github.com/owner/b-repo",
			},
			{
				ID:             "R_2",
				NameWithOwner:  "owner/a-repo",
				StargazerCount: 50,
				PushedAt:       "2024-05-03T00:00:00Z",
				URL:            "https://github.com/owner/a-repo",
			},
		},
	}
}

func keyPress(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code, Text: string(code)}
}

func specialKey(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code}
}

func ctrlKey(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code, Mod: tea.ModCtrl}
}

func newTestModel(svc githubapi.Service) model {
	return newModel(context.Background(), svc, Options{
		OpenBrowser: func(_ string) error { return nil },
		Tick:        noTick,
		Now:         fixedTestNow,
		Colors:      ui.Colors{NoColor: true, Profile: colorprofile.ASCII},
	})
}

func updateWithMsg(m model, msg tea.Msg) model {
	next, _ := m.Update(msg)
	return next.(model)
}

// testSvc is any test fake embedding fakeService. fake() exposes the embedded
// fixture so the load builders below construct their messages from the same
// lists/repos data the converted test bodies referenced as svc.lists/svc.repos.
type testSvc interface {
	githubapi.Service
	fake() *fakeService
}

func (f *fakeService) fake() *fakeService { return f }

// newLoadedModel returns a newTestModel for svc with the listsLoadedMsg the
// bodies built inline (svc.lists payload, delivered through the update driver).
func newLoadedModel(t *testing.T, svc testSvc) model {
	t.Helper()
	m := newTestModel(svc)
	return updateWithMsg(m, listsLoadedMsg{lists: svc.fake().lists})
}

// newLoadedModelWithClock is newLoadedModel built on an injected clock.
func newLoadedModelWithClock(t *testing.T, svc testSvc, now func() time.Time) model {
	t.Helper()
	m := newModel(context.Background(), svc, Options{
		OpenBrowser: func(_ string) error { return nil },
		Tick:        noTick,
		Now:         now,
		Colors:      ui.Colors{NoColor: true, Profile: colorprofile.ASCII},
	})
	return updateWithMsg(m, listsLoadedMsg{lists: svc.fake().lists})
}

// newLoadedModelWithRepos additionally delivers the reposLoadedMsg the bodies
// built inline right after the lists load: svc.repos for the first list (the
// one the lists load leaves loading) at the current generation.
func newLoadedModelWithRepos(t *testing.T, svc testSvc) model {
	t.Helper()
	m := newLoadedModel(t, svc)
	return updateWithMsg(m, reposLoadedMsg{
		repos:  svc.fake().repos,
		listID: svc.fake().lists[0].ID,
	})
}

// executeBatch runs a cmd (which may be a BatchMsg) and collects all tea.Msg results.
// This is used in tests that need to inspect what messages a batch produces.
func executeBatch(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		var results []tea.Msg
		for _, c := range batch {
			results = append(results, executeBatch(c)...)
		}
		return results
	}
	return []tea.Msg{msg}
}

func largeSvc(n int) *fakeService {
	repos := make([]domain.Repository, n)
	for i := range n {
		repos[i] = domain.Repository{
			ID:            fmt.Sprintf("R_%d", i),
			NameWithOwner: fmt.Sprintf("owner/repo-%02d", i),
			URL:           fmt.Sprintf("https://github.com/owner/repo-%02d", i),
		}
	}
	return &fakeService{
		lists: []domain.StarList{
			{ID: "UL_1", Name: "big", RepoCount: n},
		},
		repos: repos,
	}
}

func repoPane(m model, w, h int) string {
	m.width, m.height = w, h+3
	return m.renderContent()
}

// renderListDetail draws the list detail dialog for list in a plain frame.
func renderListDetail(list domain.StarList) string {
	m := newTestModel(&fakeService{})
	m.width, m.height = 120, 30
	m.modal = newListDetailModal(list)
	return stripFrame(m.View().Content)
}

func fiveListsSvc() *fakeService {
	lists := []domain.StarList{
		{ID: "UL_1", Name: "list-one", RepoCount: 2},
		{ID: "UL_2", Name: "list-two", RepoCount: 2},
		{ID: "UL_3", Name: "list-three", RepoCount: 2},
		{ID: "UL_4", Name: "list-four", RepoCount: 2},
		{ID: "UL_5", Name: "list-five", RepoCount: 2},
	}
	repos := []domain.Repository{
		{ID: "R_1", NameWithOwner: "owner/repo-a", StargazerCount: 1},
		{ID: "R_2", NameWithOwner: "owner/repo-b", StargazerCount: 2},
	}
	return &fakeService{lists: lists, repos: repos}
}

type recordingFakeService struct {
	fakeService
	deleteCalls []string
	deleteErr   error
}

func (f *recordingFakeService) DeleteStarList(_ context.Context, id string) error {
	f.deleteCalls = append(f.deleteCalls, id)
	return f.deleteErr
}

type repoMutationFakeService struct {
	fakeService
	mu                sync.Mutex
	membershipsResult struct {
		repoID  string
		listIDs []string
		err     error
	}
	membershipsCalls []string
	updateListsCalls []struct {
		repoID  string
		listIDs []string
	}
}

func (f *repoMutationFakeService) GetRepositoryMemberships(
	_ context.Context, nameWithOwner string,
) (string, []string, error) {
	f.mu.Lock()
	f.membershipsCalls = append(f.membershipsCalls, nameWithOwner)
	f.mu.Unlock()
	return f.membershipsResult.repoID, f.membershipsResult.listIDs, f.membershipsResult.err
}

func (f *repoMutationFakeService) UpdateRepositoryLists(
	_ context.Context, repoID string, listIDs []string,
) error {
	f.mu.Lock()
	f.updateListsCalls = append(f.updateListsCalls, struct {
		repoID  string
		listIDs []string
	}{repoID, listIDs})
	f.mu.Unlock()
	return nil
}
