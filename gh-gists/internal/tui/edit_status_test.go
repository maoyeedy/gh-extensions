package tui

import (
	"errors"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

// TestEditStatusReportsWhatChanged: gh exits 0 whether or not the editor saved
// a change, so the toast follows the reloaded gist, not the exit code.
func TestEditStatusReportsWhatChanged(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		after   func(*fakeTUIService)
		want    string
		wantErr bool
		ticks   int
	}{
		{"saved", func(s *fakeTUIService) {
			g := s.details["g1"]
			g.UpdatedAt = g.UpdatedAt.Add(time.Second)
			s.details = map[string]domain.GistRow{"g1": g}
		}, "Updated alpha.go", false, 0},
		{"content changed in the same second", func(s *fakeTUIService) {
			g := s.details["g1"]
			files := append([]domain.GistFile(nil), g.Files...)
			files[0].Content = "changed in the same second\n"
			g.Files = files
			s.details = map[string]domain.GistRow{"g1": g}
		}, "Updated alpha.go", false, 0},
		{"closed without a change", func(*fakeTUIService) {}, "No changes to alpha.go", false, 3},
		{"reload fails", func(s *fakeTUIService) {
			s.getErr = errors.New("offline")
		}, "Could not load the edited gist: offline", true, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := sampleGistService()
			ticks := 0
			m := newLoadedModel(t, svc, 100, 24, func(o *Options) {
				o.Tick = func(d time.Duration, fn func(time.Time) tea.Msg) tea.Cmd {
					if d != time.Second {
						return nil
					}
					ticks++
					return func() tea.Msg { return fn(fixedTestNow()) }
				}
			})
			tt.after(svc)
			m = updateWithMsg(t, m, editDoneMsg{gistID: "g1"})
			if m.statusMsg != tt.want || m.statusIsErr != tt.wantErr {
				t.Fatalf("status = %q (isErr=%v), want %q (isErr=%v)",
					m.statusMsg, m.statusIsErr, tt.want, tt.wantErr)
			}
			if ticks != tt.ticks {
				t.Fatalf("retry ticks = %d, want %d", ticks, tt.ticks)
			}
		})
	}
}

func TestEditRetriesWithoutCachingOldContent(t *testing.T) {
	svc := sampleGistService()
	var pending []func(time.Time) tea.Msg
	tick := func(d time.Duration, fn func(time.Time) tea.Msg) tea.Cmd {
		if d == time.Second {
			pending = append(pending, fn)
		}
		return nil
	}
	m := newLoadedModel(t, svc, 100, 24, func(o *Options) { o.Tick = tick })
	pending = nil
	m = updateWithMsg(t, m, editDoneMsg{gistID: "g1"})
	if m.statusMsg != "" {
		t.Fatalf("said %q before re-reading", m.statusMsg)
	}
	if _, cached := m.detailCache["g1"]; cached {
		t.Fatal("cached the unchanged answer during retry")
	}
	if !m.detailLoading["g1"] {
		t.Fatal("stopped showing loading during retry")
	}
	if len(pending) != 1 {
		t.Fatalf("pending retries = %d, want 1", len(pending))
	}
	for i := range 3 {
		if len(pending) == 0 {
			t.Fatalf("retry %d not scheduled", i+1)
		}
		fn := pending[0]
		pending = pending[1:]
		m = updateWithMsg(t, m, fn(fixedTestNow()))
		if i < 2 {
			if m.statusMsg != "" {
				t.Fatalf("said %q after %d retries", m.statusMsg, i+1)
			}
			if _, cached := m.detailCache["g1"]; cached {
				t.Fatalf("cached the unchanged answer after retry %d", i+1)
			}
		}
	}
	if m.statusMsg != "No changes to alpha.go" || m.statusIsErr {
		t.Fatalf("final status = %q (err=%v)", m.statusMsg, m.statusIsErr)
	}
	if m.detailLoading["g1"] {
		t.Error("still loading after giving up")
	}
}
