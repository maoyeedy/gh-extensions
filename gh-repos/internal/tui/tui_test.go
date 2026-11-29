package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/app"
)

func TestKeyDispatchAndUnboundKeys(t *testing.T) {
	t.Parallel()

	t.Run("unbound vim, tmux, tab, select and delete keys are no-ops", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 100, 24)
		before := m.listCursor
		for _, k := range []string{"q", "g", "G", "h", "l", "ctrl+b", "ctrl+f", "tab", "space", "ctrl+d"} {
			next, cmd := m.Update(keyMsg(k))
			if cmd != nil {
				t.Fatalf("unbound key %q returned unexpected cmd", k)
			}
			nm := next.(model)
			if nm.listCursor != before || nm.activePane != paneList || nm.modal != nil {
				t.Fatalf("unbound key %q mutated state", k)
			}
		}
	})

	t.Run("navigation, sort, filter, copy, enter and o open, refresh", func(t *testing.T) {
		t.Parallel()

		var opened []string
		var copied []string
		svc := sampleRepoService()
		m := newLoadedModel(t, svc, 100, 24, func(o *Options) {
			o.OpenBrowser = func(u string) error {
				opened = append(opened, u)
				return nil
			}
			o.CopyClipboard = func(u string) error {
				copied = append(copied, u)
				return nil
			}
		})

		m = updateWithMsg(t, m, keyMsg("right"))
		if m.activePane != paneDetail {
			t.Fatalf("activePane = %v, want paneDetail", m.activePane)
		}
		m = updateWithMsg(t, m, keyMsg("left"))
		m = updateWithMsg(t, m, keyMsg("s"))
		if m.sortKey != sortUpdated {
			t.Fatalf("sortKey = %v, want sortUpdated", m.sortKey)
		}
		m = updateWithMsg(t, m, keyMsg("f"))
		if m.filterMode != app.FilterPublic {
			t.Fatalf("filterMode = %v, want FilterPublic", m.filterMode)
		}
		if len(m.filtered) != 2 {
			t.Fatalf("FilterPublic len(filtered) = %d, want 2", len(m.filtered))
		}

		m = updateWithMsg(t, m, keyMsg("ctrl+y"))
		m = updateWithMsg(t, m, keyMsg("o"))
		m = updateWithMsg(t, m, keyMsg("enter"))
		if len(copied) != 1 || len(opened) != 2 {
			t.Fatalf("copied=%v opened=%v, want 1 copy and 2 opens", copied, opened)
		}

		prevListCalls := svc.listCalls
		m = updateWithMsg(t, m, keyMsg("ctrl+r"))
		if svc.listCalls != prevListCalls+1 || svc.invalidated != 1 {
			t.Fatalf("refresh calls=%d invalidated=%d", svc.listCalls, svc.invalidated)
		}
	})
}

func TestEscUnwindOrder(t *testing.T) {
	t.Parallel()

	m := newLoadedModel(t, sampleRepoService(), 100, 24)
	m = updateWithMsg(t, m, keyMsg("/"))
	m = updateWithMsg(t, m, keyMsg("a"))
	m = updateWithMsg(t, m, keyMsg("enter"))
	m = updateWithMsg(t, m, keyMsg("f"))
	m = updateWithMsg(t, m, keyMsg("right"))

	m = updateWithMsg(t, m, keyMsg("esc"))
	if m.activePane != paneList || m.searchQuery != "a" {
		t.Fatalf("first esc: pane=%v query=%q, want paneList/%q", m.activePane, m.searchQuery, "a")
	}
	m = updateWithMsg(t, m, keyMsg("esc"))
	if m.searchQuery != "" || m.filterMode == app.FilterAll {
		t.Fatalf(
			"second esc: query=%q filter=%v, want search cleared only",
			m.searchQuery,
			m.filterMode,
		)
	}
	m = updateWithMsg(t, m, keyMsg("esc"))
	if m.filterMode != app.FilterAll {
		t.Fatalf("third esc: filter=%v, want FilterAll", m.filterMode)
	}
}

func TestCtrlQQuits(t *testing.T) {
	t.Parallel()

	m := newLoadedModel(t, sampleRepoService(), 80, 24)
	_, cmd := m.Update(keyMsg("ctrl+q"))
	if cmd == nil {
		t.Fatal("ctrl+q should return quit cmd")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("ctrl+q cmd returned %T, want tea.QuitMsg", cmd())
	}
}

func TestSearchInputAcceptsJKAndNavigatesWithArrows(t *testing.T) {
	t.Parallel()

	m := newLoadedModel(t, sampleRepoService(), 100, 24)
	m = updateWithMsg(t, m, keyMsg("/"))
	m = updateWithMsg(t, m, keyMsg("down"))
	if m.listCursor != 1 {
		t.Fatalf("cursor after down in search = %d, want 1", m.listCursor)
	}
	m = updateWithMsg(t, m, keyMsg("up"))
	if m.listCursor != 0 {
		t.Fatalf("cursor after up in search = %d, want 0", m.listCursor)
	}
	m = updateWithMsg(t, m, keyMsg("j"))
	m = updateWithMsg(t, m, keyMsg("k"))
	if m.searchQuery != "jk" {
		t.Fatalf("searchQuery = %q, want %q", m.searchQuery, "jk")
	}
	if m.listCursor != 0 {
		t.Fatalf("cursor moved while typing j/k in search: got %d, want 0", m.listCursor)
	}
}
