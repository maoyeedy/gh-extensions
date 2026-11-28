package tui

import (
	"context"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

type fakeTUIService struct {
	mu          sync.Mutex
	repos       []domain.RepoRow
	details     map[string]domain.RepoDetail
	listErr     error
	detailErr   error
	deleteErrs  map[string]error
	deleted     []string
	listCalls   int
	detailCalls []string
	invalidated int
}

func (f *fakeTUIService) ListRepos(_ context.Context) ([]domain.RepoRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listCalls++
	if f.listErr != nil {
		return nil, f.listErr
	}
	out := make([]domain.RepoRow, len(f.repos))
	copy(out, f.repos)
	return out, nil
}

func (f *fakeTUIService) GetRepoDetail(
	_ context.Context,
	owner, name string,
) (domain.RepoDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	full := owner + "/" + name
	f.detailCalls = append(f.detailCalls, full)
	if f.detailErr != nil {
		return domain.RepoDetail{}, f.detailErr
	}
	if d, ok := f.details[full]; ok {
		return d, nil
	}
	return domain.RepoDetail{}, &domain.NotFoundError{Resource: "repository", ID: full}
}

func (f *fakeTUIService) DeleteRepo(_ context.Context, owner, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	full := owner + "/" + name
	if err, ok := f.deleteErrs[full]; ok {
		return err
	}
	f.deleted = append(f.deleted, full)
	var next []domain.RepoRow
	for _, r := range f.repos {
		if r.FullName != full {
			next = append(next, r)
		}
	}
	f.repos = next
	return nil
}

func (f *fakeTUIService) Invalidate() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.invalidated++
}

func fixedTestNow() time.Time {
	return time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)
}

func sampleRepoService() *fakeTUIService {
	now := fixedTestNow()
	return &fakeTUIService{
		repos: []domain.RepoRow{
			{
				ID:             1,
				Owner:          "alice",
				Name:           "alpha-cli",
				FullName:       "alice/alpha-cli",
				Description:    "Fast CLI tool",
				Private:        false,
				Visibility:     "public",
				Language:       "Go",
				License:        "MIT",
				StargazerCount: 120,
				SizeKB:         50,
				Topics:         []string{"cli", "go"},
				HTMLURL:        "https://github.com/alice/alpha-cli",
				UpdatedAt:      now.Add(-3 * time.Hour),
				PushedAt:       now.Add(-2 * time.Hour),
			},
			{
				ID:             2,
				Owner:          "alice",
				Name:           "beta-vault",
				FullName:       "alice/beta-vault",
				Description:    "Private notes repo",
				Private:        true,
				Visibility:     "private",
				Language:       "Rust",
				StargazerCount: 3,
				SizeKB:         128,
				HTMLURL:        "https://github.com/alice/beta-vault",
				UpdatedAt:      now.Add(-24 * time.Hour),
				PushedAt:       now.Add(-48 * time.Hour),
			},
			{
				ID:             3,
				Owner:          "alice",
				Name:           "gamma-fork",
				FullName:       "alice/gamma-fork",
				Description:    "Archived mirror",
				Private:        false,
				Visibility:     "public",
				Fork:           true,
				Archived:       true,
				Language:       "Python",
				StargazerCount: 15,
				SizeKB:         1024,
				HTMLURL:        "https://github.com/alice/gamma-fork",
				UpdatedAt:      now.Add(-72 * time.Hour),
				PushedAt:       now.Add(-96 * time.Hour),
			},
		},
		details: map[string]domain.RepoDetail{
			"alice/alpha-cli": {
				FullName:      "alice/alpha-cli",
				ReadmeName:    "README.md",
				ReadmeContent: "# Alpha CLI\n\nUsage instructions.\n",
				ReadmeSize:    34,
				RootEntries: []domain.RootEntry{
					{Name: "cmd", Type: "dir"},
					{Name: "README.md", Type: "file", Size: 34},
					{Name: "go.mod", Type: "file", Size: 240},
				},
			},
			"alice/beta-vault": {
				FullName: "alice/beta-vault",
				RootEntries: []domain.RootEntry{
					{Name: "notes", Type: "dir"},
					{Name: "vault.toml", Type: "file", Size: 512},
				},
			},
			"alice/gamma-fork": {
				FullName:        "alice/gamma-fork",
				ReadmeName:      "README.rst",
				ReadmeContent:   "Truncated readme head\n",
				ReadmeSize:      2000000,
				ReadmeTruncated: true,
				RootEntries: []domain.RootEntry{
					{Name: "README.rst", Type: "file", Size: 2000000},
				},
			},
		},
	}
}

// noTick replaces tea.Tick so draining commands never waits on a real timer.
func noTick(time.Duration, func(time.Time) tea.Msg) tea.Cmd {
	return nil
}

func newLoadedModel(t *testing.T, svc *fakeTUIService, w, h int, opts ...func(*Options)) model {
	t.Helper()
	o := Options{
		NoColor: true,
		Now:     fixedTestNow,
		Tick:    noTick,
	}
	for _, fn := range opts {
		fn(&o)
	}
	m := newModel(context.Background(), svc, o)
	m = updateWithMsg(t, m, tea.WindowSizeMsg{Width: w, Height: h})
	m = drainLoadCmds(t, m, m.loadReposCmd())
	return m
}

func updateWithMsg(t *testing.T, m model, msg tea.Msg) model {
	t.Helper()
	next, cmd := m.Update(msg)
	nm := next.(model)
	return drainLoadCmds(t, nm, cmd)
}

func drainLoadCmds(t *testing.T, m model, cmd tea.Cmd) model {
	t.Helper()
	for _, msg := range executeBatch(cmd) {
		switch msg.(type) {
		case spinnerTickMsg, statusExpiredMsg:
			continue
		}
		next, nextCmd := m.Update(msg)
		m = next.(model)
		if nextCmd != nil {
			m = drainLoadCmds(t, m, nextCmd)
		}
	}
	return m
}

func executeBatch(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if msg == nil {
		return nil
	}
	if batch, ok := msg.(tea.BatchMsg); ok {
		var results []tea.Msg
		for _, c := range batch {
			results = append(results, executeBatch(c)...)
		}
		return results
	}
	return []tea.Msg{msg}
}

func keyMsg(s string) tea.KeyPressMsg {
	switch s {
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "pgup":
		return tea.KeyPressMsg{Code: tea.KeyPgUp}
	case "pgdown":
		return tea.KeyPressMsg{Code: tea.KeyPgDown}
	case "home":
		return tea.KeyPressMsg{Code: tea.KeyHome}
	case "end":
		return tea.KeyPressMsg{Code: tea.KeyEnd}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "ctrl+y":
		return tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl}
	case "ctrl+d":
		return tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl}
	case "ctrl+r":
		return tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl}
	case "ctrl+q":
		return tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	case "ctrl+b":
		return tea.KeyPressMsg{Code: 'b', Mod: tea.ModCtrl}
	case "ctrl+f":
		return tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl}
	default:
		runes := []rune(s)
		return tea.KeyPressMsg{Code: runes[0], Text: s}
	}
}
