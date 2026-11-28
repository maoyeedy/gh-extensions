package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestNavigationTabsFullscreenAndSearch(t *testing.T) {
	t.Parallel()

	t.Run("pane-scoped vertical nav, file tabs, fullscreen, and esc chain", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleGistService(), 100, 24)
		if m.activePane != paneList || m.listCursor != 0 {
			t.Fatalf("initial state: pane=%v cursor=%d", m.activePane, m.listCursor)
		}

		// Move down and back up in list pane.
		m = updateWithMsg(t, m, keyMsg("j"))
		if m.listCursor != 1 {
			t.Fatalf("cursor after j = %d, want 1", m.listCursor)
		}
		m = updateWithMsg(t, m, keyMsg("k"))
		if m.listCursor != 0 {
			t.Fatalf("cursor after k = %d, want 0", m.listCursor)
		}

		// tab/shift+tab switches file tabs even while focused on paneList.
		m = updateWithMsg(t, m, keyMsg("tab"))
		if m.activeFileIdx != 1 {
			t.Fatalf("activeFileIdx after tab from list = %d, want 1", m.activeFileIdx)
		}
		m = updateWithMsg(t, m, keyMsg("shift+tab"))
		if m.activeFileIdx != 0 {
			t.Fatalf("activeFileIdx after shift+tab from list = %d, want 0", m.activeFileIdx)
		}

		// Switch to right pane and cycle file tabs.
		m = updateWithMsg(t, m, keyMsg("right"))
		if m.activePane != paneDetail {
			t.Fatalf("activePane after right = %v, want paneDetail", m.activePane)
		}
		m = updateWithMsg(t, m, keyMsg("tab"))
		if m.activeFileIdx != 1 {
			t.Fatalf("activeFileIdx after tab = %d, want 1", m.activeFileIdx)
		}
		m = updateWithMsg(t, m, keyMsg("shift+tab"))
		if m.activeFileIdx != 0 {
			t.Fatalf("activeFileIdx after shift+tab = %d, want 0", m.activeFileIdx)
		}

		// Enter toggles fullscreen; esc returns from fullscreen then to list.
		m = updateWithMsg(t, m, keyMsg("enter"))
		if !m.fullscreen {
			t.Fatalf("expected fullscreen=true after enter")
		}
		m = updateWithMsg(t, m, keyMsg("esc"))
		if m.fullscreen || m.activePane != paneDetail {
			t.Fatalf("after 1st esc: fullscreen=%v activePane=%v", m.fullscreen, m.activePane)
		}
		m = updateWithMsg(t, m, keyMsg("esc"))
		if m.activePane != paneList {
			t.Fatalf("after 2nd esc: activePane=%v, want paneList", m.activePane)
		}
	})

	t.Run("search filters live and esc clears", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleGistService(), 100, 24)
		m = updateWithMsg(t, m, keyMsg("/"))
		m = updateWithMsg(t, m, keyMsg("r"))
		m = updateWithMsg(t, m, keyMsg("u"))
		m = updateWithMsg(t, m, keyMsg("n"))
		if len(m.filtered) != 1 || m.filtered[0].ID != "g3" {
			t.Fatalf("filtered = %+v, want only g3", m.filtered)
		}

		// Enter commits filter and exits search input mode.
		m = updateWithMsg(t, m, keyMsg("enter"))
		if m.searchActive || len(m.filtered) != 1 {
			t.Fatalf("after enter: searchActive=%v len=%d", m.searchActive, len(m.filtered))
		}

		// Esc at list pane clears committed filter.
		m = updateWithMsg(t, m, keyMsg("esc"))
		if len(m.filtered) != 3 {
			t.Fatalf("after esc: len(filtered)=%d, want 3", len(m.filtered))
		}
	})

	t.Run(
		"esc returns to the selection's pane, then clears search before selection",
		func(t *testing.T) {
			t.Parallel()

			m := newLoadedModel(t, sampleGistService(), 100, 24)
			m = updateWithMsg(t, m, keyMsg("space"))
			for _, k := range []string{"/", "r", "u", "n", "enter", "right"} {
				m = updateWithMsg(t, m, keyMsg(k))
			}
			if len(m.selected) != 1 || len(m.filtered) != 1 || m.activePane != paneDetail {
				t.Fatalf(
					"setup: selected=%d filtered=%d pane=%v",
					len(m.selected),
					len(m.filtered),
					m.activePane,
				)
			}

			steps := []struct {
				pane     pane
				filtered int
				selected int
			}{
				{paneList, 1, 1},
				{paneList, 3, 1},
				{paneList, 3, 0},
			}
			for i, want := range steps {
				m = updateWithMsg(t, m, keyMsg("esc"))
				if m.activePane != want.pane || len(m.filtered) != want.filtered ||
					len(m.selected) != want.selected {
					t.Fatalf("esc %d: pane=%v filtered=%d selected=%d, want %+v",
						i+1, m.activePane, len(m.filtered), len(m.selected), want)
				}
			}
		},
	)

	t.Run("ctrl+q quits and bare q does not", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleGistService(), 80, 24)
		_, qCmd := m.Update(keyMsg("q"))
		if qCmd != nil {
			t.Fatalf("bare q should be ignored")
		}
		_, quitCmd := m.Update(keyMsg("ctrl+q"))
		if quitCmd == nil {
			t.Fatalf("ctrl+q should return tea.Quit cmd")
		}
		if _, isQuit := quitCmd().(tea.QuitMsg); !isQuit {
			t.Fatalf("ctrl+q cmd did not produce tea.QuitMsg")
		}
	})
}
