package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/internal/wheel"
)

// TestClickListWhileSelectionFrozenKeepsTarget: a mouse click cannot retarget a
// selection's list; ctrl+d still removes the repos from the list they belong to.
func TestClickListWhileSelectionFrozenKeepsTarget(t *testing.T) {
	t.Parallel()
	m := loadedThreeLists(t)
	m.width, m.height = 120, 24
	m = updateWithMsg(m, specialKey(tea.KeyRight))
	m = updateWithMsg(m, specialKey(tea.KeySpace))
	if len(m.selected) != 1 {
		t.Fatalf("setup: selected = %v, want 1 repo", m.selected)
	}
	m = updateWithMsg(m, specialKey(tea.KeyLeft))
	r, ok := m.frame().Find("list:2")
	if !ok {
		t.Fatal("list:2 not on screen")
	}
	m = updateWithMsg(m, tea.MouseClickMsg{X: r.Min.X + 2, Y: r.Min.Y, Button: tea.MouseLeft})
	if m.focusedList == nil || m.focusedList.ID != "UL_1" {
		t.Fatalf("focusedList = %v, want UL_1", m.focusedList)
	}
	if m.listCursor != 1 {
		t.Fatalf("listCursor = %d, want 1", m.listCursor)
	}
	if m.statusMsg == "" || !m.statusIsErr || !strings.Contains(m.statusMsg, "selection") {
		t.Fatalf("status = %q (err=%v), want a reason mentioning the selection", m.statusMsg, m.statusIsErr)
	}
	if len(m.selected) != 1 {
		t.Fatalf("selection changed: %v", m.selected)
	}

	m = updateWithMsg(m, specialKey(tea.KeyRight))
	m = updateWithMsg(m, ctrlKey('d'))
	if m.modal == nil {
		t.Fatal("ctrl+d should open the bulk remove dialog")
	}
	if m.modal.list.ID != "UL_1" || !strings.Contains(m.modal.title, `from "zeta"`) {
		t.Fatalf("modal targets %q / %q, want UL_1 zeta", m.modal.list.ID, m.modal.title)
	}
}

// TestClickRepoPaneEndsListSearchKeepingQuery: clicking outside the field ends
// live search input on the pane that had it and keeps its query.
func TestClickRepoPaneEndsListSearchKeepingQuery(t *testing.T) {
	t.Parallel()
	m := loadedThreeLists(t)
	m.width, m.height = 120, 24
	m = typeKeys(m, "/alp")
	if !m.listSearchActive || m.listSearchQuery != "alp" {
		t.Fatalf("setup: active=%v query=%q", m.listSearchActive, m.listSearchQuery)
	}
	r, ok := m.frame().Find("repo:0")
	if !ok {
		t.Fatal("repo:0 not on screen")
	}
	m = updateWithMsg(m, tea.MouseClickMsg{X: r.Min.X + 2, Y: r.Min.Y, Button: tea.MouseLeft})
	if m.listSearchActive || m.repoSearchActive {
		t.Fatalf("search flags = %v/%v, want both false", m.listSearchActive, m.repoSearchActive)
	}
	if m.listSearchQuery != "alp" || len(m.displayedLists) != 1 || m.displayedLists[0].Name != "Alpha" {
		t.Fatalf("list query = %q (%d shown), want committed %q", m.listSearchQuery, len(m.displayedLists), "alp")
	}
	if m.activePane != paneDetail {
		t.Fatalf("activePane = %v, want paneDetail", m.activePane)
	}
	m = updateWithMsg(m, keyPress('j'))
	if m.listSearchQuery != "alp" || m.repoSearchQuery != "" {
		t.Fatalf("typing after click changed queries: %q / %q", m.listSearchQuery, m.repoSearchQuery)
	}
}

// TestClickListPaneEndsRepoSearchKeepingQuery mirrors the other pane.
func TestClickListPaneEndsRepoSearchKeepingQuery(t *testing.T) {
	t.Parallel()
	m := loadedThreeLists(t)
	m.width, m.height = 120, 24
	m = updateWithMsg(m, specialKey(tea.KeyRight))
	m = typeKeys(m, "/b")
	if !m.repoSearchActive || m.repoSearchQuery != "b" {
		t.Fatalf("setup: active=%v query=%q", m.repoSearchActive, m.repoSearchQuery)
	}
	r, ok := m.frame().Find("list:2")
	if !ok {
		t.Fatal("list:2 not on screen")
	}
	m = updateWithMsg(m, tea.MouseClickMsg{X: r.Min.X + 2, Y: r.Min.Y, Button: tea.MouseLeft})
	if m.listSearchActive || m.repoSearchActive {
		t.Fatalf("search flags = %v/%v, want both false", m.listSearchActive, m.repoSearchActive)
	}
	if m.repoSearchQuery != "b" {
		t.Fatalf("repoSearchQuery = %q, want committed b", m.repoSearchQuery)
	}
	if m.activePane != paneList {
		t.Fatalf("activePane = %v, want paneList", m.activePane)
	}
}

// TestWheelStepUsesOSLinesAndPage: the wheel scrolls its configured step and
// treats a page request as one screen less one line of context.
func TestWheelStepUsesOSLinesAndPage(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		wheelLines int
		want       int
	}{
		{"three lines", 3, 3},
		{"one page", wheel.Page, 18}, // 120x24 has 19 visible rows
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := largeSvc(40)
			m := newTestModel(svc)
			m.width, m.height = 120, 24
			m.wheelLines = tt.wheelLines
			m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
			m.activePane = paneDetail
			m.focusedList = &m.lists[0]
			m = updateWithMsg(m, reposLoadedMsg{
				repos: svc.repos, listID: m.focusedList.ID, gen: m.preloader.generation,
			})

			m2 := updateWithMsg(m, tea.MouseWheelMsg{X: 80, Y: 10, Button: tea.MouseWheelDown})
			if m2.repoOffset != tt.want {
				t.Fatalf("repoOffset = %d, want %d after one wheel notch", m2.repoOffset, tt.want)
			}
			if m2.repoCursor < m2.repoOffset || m2.repoCursor >= m2.repoOffset+m2.layout().Rows {
				t.Fatalf("cursor %d not visible in window starting %d", m2.repoCursor, m2.repoOffset)
			}
			m3 := updateWithMsg(m2, tea.MouseWheelMsg{X: 80, Y: 10, Button: tea.MouseWheelUp})
			if m3.repoOffset != 0 {
				t.Fatalf("repoOffset after wheel up = %d, want 0", m3.repoOffset)
			}
		})
	}
}
