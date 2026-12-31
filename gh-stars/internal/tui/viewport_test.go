package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

func TestViewportPgDnMovesReposCursorByPageHeight(t *testing.T) {
	t.Parallel()
	svc := largeSvc(50)
	m := newTestModel(svc)
	m.height = 25 // layout rows = 20 -> step = 19
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: "UL_1"})

	m2 := updateWithMsg(m, specialKey(tea.KeyPgDown))

	// height 25 -> pane height 20; a page step is 19 rows.
	if m2.repoCursor != 19 {
		t.Errorf("repoCursor = %d, want 19 after PgDn", m2.repoCursor)
	}
}

// TestViewportHomeJumpsToTop verifies Home resets cursor and offset to 0.
func TestViewportHomeJumpsToTop(t *testing.T) {
	t.Parallel()
	svc := largeSvc(50)
	m := newTestModel(svc)
	m.height = 25
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: "UL_1"})
	// Move off the top first; End positioning is TestViewportEndJumpsToBottom's claim.
	m = updateWithMsg(m, specialKey(tea.KeyEnd))
	// now go back to top
	m2 := updateWithMsg(m, specialKey(tea.KeyHome))
	if m2.repoCursor != 0 {
		t.Errorf("Home: repoCursor = %d, want 0", m2.repoCursor)
	}
	if m2.repoOffset != 0 {
		t.Errorf("Home: repoOffset = %d, want 0", m2.repoOffset)
	}
}

// TestViewportEndJumpsToBottom verifies End jumps cursor to last item and
// slides offset so the cursor is visible.
func TestViewportEndJumpsToBottom(t *testing.T) {
	t.Parallel()
	svc := largeSvc(50)
	m := newTestModel(svc)
	m.height = 25
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: "UL_1"})

	m2 := updateWithMsg(m, specialKey(tea.KeyEnd))

	if m2.repoCursor != 49 {
		t.Errorf("End: repoCursor = %d, want 49", m2.repoCursor)
	}
	// height 25 -> pane height 20; the offset slides so rows 30..49 show.
	if m2.repoOffset != 30 {
		t.Errorf("End: repoOffset = %d, want 30", m2.repoOffset)
	}
}

// TestViewportOffsetSlidesToKeepCursorVisible verifies that moving the cursor
// down past the visible window advances the offset.
func TestViewportOffsetSlidesToKeepCursorVisible(t *testing.T) {
	t.Parallel()
	svc := largeSvc(50)
	m := newTestModel(svc)
	m.height = 10 // layout rows = 5
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: "UL_1"})

	// move cursor to row 8 (past visible window of 7)
	for range 8 {
		m = updateWithMsg(m, specialKey(tea.KeyDown))
	}

	if m.repoCursor != 8 {
		t.Fatalf("repoCursor = %d, want 8", m.repoCursor)
	}
	if m.repoOffset == 0 {
		t.Errorf("repoOffset should have slid, still 0")
	}
	// cursor must be within [offset, offset+paneH-1]
	paneH := m.layout().Rows
	if m.repoCursor < m.repoOffset || m.repoCursor >= m.repoOffset+paneH {
		t.Errorf(
			"cursor %d not in visible window [%d, %d)",
			m.repoCursor, m.repoOffset, m.repoOffset+paneH,
		)
	}
}

// TestViewportCursorVisibleInRender verifies that after End the rendered pane
// shows the last repo name.
func TestViewportCursorVisibleInRender(t *testing.T) {
	t.Parallel()
	svc := largeSvc(50)
	m := newTestModel(svc)
	m.height = 25
	m.width = 100
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: "UL_1"})
	m = updateWithMsg(m, specialKey(tea.KeyEnd))

	paneH := m.height - 2
	rendered := repoPane(m, 50, paneH)
	if !strings.Contains(stripANSI(rendered), "owner/repo-49") {
		t.Errorf("rendered pane after End should show repo-49, got:\n%s", rendered)
	}
}

// TestViewportListPanePgDn verifies PgDn works in list pane too.
func TestViewportListPanePgDn(t *testing.T) {
	t.Parallel()
	n := 20
	lists := make([]domain.StarList, n)
	for i := range n {
		lists[i] = domain.StarList{
			ID:   fmt.Sprintf("UL_%d", i),
			Name: fmt.Sprintf("list-%02d", i),
		}
	}
	svc := &fakeService{lists: lists}
	m := newTestModel(svc)
	m.height = 12
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})

	m2 := updateWithMsg(m, specialKey(tea.KeyPgDown))

	// The first real list sits at cursor 1 (index 0 is the virtual
	// Unlisted entry); height 12 -> pane height 7 -> step 6.
	if m2.listCursor != 7 {
		t.Errorf("listCursor = %d after PgDn, want 7", m2.listCursor)
	}
	if m2.listOffset == 0 && m2.listCursor >= 7 {
		t.Errorf("listOffset should have slid, still 0 with cursor %d", m2.listCursor)
	}
}

// TestLastRowReachableAt120x24 reproduces the off-by-one viewport height:
// 40 repos, 39 downs, the last row must be drawn above the footer.
func TestLastRowReachableAt120x24(t *testing.T) {
	t.Parallel()
	svc := largeSvc(40)
	m := newTestModel(svc)
	m.width, m.height = 120, 24
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: m.focusedList.ID, gen: m.preloader.generation})
	for range 39 {
		m = updateWithMsg(m, specialKey(tea.KeyDown))
	}
	if m.repoCursor != 39 {
		t.Fatalf("repoCursor = %d, want 39", m.repoCursor)
	}
	if want := 39 - m.layout().Rows + 1; m.repoOffset != want {
		t.Fatalf("repoOffset = %d, want %d", m.repoOffset, want)
	}
	if got := stripFrame(m.View().Content); !strings.Contains(got, "owner/repo-39") {
		t.Errorf("last row not drawn:\n%s", got)
	}
}
