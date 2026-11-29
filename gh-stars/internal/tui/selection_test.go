package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestSelectTogglesRepo(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newTestModel(svc)
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: "UL_1"})
	m.repoCursor = 0 // "owner/b-repo"

	m2 := updateWithMsg(m, keyPress(' '))

	nwo := m2.displayedRepos[0].NameWithOwner
	if _, ok := m2.selected[nwo]; !ok {
		t.Errorf("repo %q should be selected after space", nwo)
	}

	// Second space unmarks.
	m3 := updateWithMsg(m2, keyPress(' '))
	if _, ok := m3.selected[nwo]; ok {
		t.Errorf("repo %q should be unselected after second space", nwo)
	}
}

// TestSelectNoOpInListPane verifies space is a no-op in the list pane.
func TestSelectNoOpInListPane(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())
	// activePane is paneList by default

	m2 := updateWithMsg(m, keyPress(' '))

	if len(m2.selected) != 0 {
		t.Errorf("selected should be empty in list pane, got %d", len(m2.selected))
	}
}

// TestEscClearsSelectionFirst verifies Esc clears selection before navigating back.
func TestEscClearsSelectionFirst(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newTestModel(svc)
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: "UL_1"})
	m = updateWithMsg(m, keyPress(' ')) // mark one repo

	if len(m.selected) == 0 {
		t.Fatal("precondition: selected should be non-empty")
	}

	m2 := updateWithMsg(m, specialKey(tea.KeyEsc))

	if len(m2.selected) != 0 {
		t.Errorf("selected should be cleared after Esc, got %d", len(m2.selected))
	}
	// Should stay in repo pane (not navigate back).
	if m2.activePane != paneDetail {
		t.Errorf(
			"active = %v, want paneDetail (Esc should clear selection, not navigate)",
			m2.activePane,
		)
	}
}

func TestEscFromListPaneReturnsToSelectionOwnerBeforeClearing(t *testing.T) {
	t.Parallel()

	svc := threeListsSvc()
	m := newTestModel(svc)
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: "UL_1"})
	m = updateWithMsg(m, keyPress(' '))
	m = updateWithMsg(m, specialKey(tea.KeyLeft))
	if m.activePane != paneList || len(m.selected) != 1 {
		t.Fatalf("setup: activePane=%v selected=%d", m.activePane, len(m.selected))
	}

	// First Esc from paneList returns focus to paneDetail without dropping selection.
	m = updateWithMsg(m, specialKey(tea.KeyEscape))
	if m.activePane != paneDetail || len(m.selected) != 1 {
		t.Fatalf(
			"after 1st Esc: pane=%v selected=%d, want paneDetail/1",
			m.activePane,
			len(m.selected),
		)
	}

	// Second Esc in paneDetail clears selection.
	m = updateWithMsg(m, specialKey(tea.KeyEscape))
	if m.activePane != paneDetail || len(m.selected) != 0 {
		t.Fatalf(
			"after 2nd Esc: pane=%v selected=%d, want paneDetail/0",
			m.activePane,
			len(m.selected),
		)
	}

	// Third Esc returns to paneList.
	m = updateWithMsg(m, specialKey(tea.KeyEscape))
	if m.activePane != paneList {
		t.Fatalf("after 3rd Esc: pane=%v, want paneList", m.activePane)
	}
}

func TestDeleteRepoInVirtualUnlistedSetsErrorToast(t *testing.T) {
	t.Parallel()

	svc := threeListsSvc()
	m := newLoadedModelWithRepos(t, svc)
	m.activePane = paneDetail
	unlisted := withVirtualLists(m.lists, 1)[0]
	m.focusedList = &unlisted
	m.displayedRepos = svc.repos

	m2 := updateWithMsg(m, ctrlKey('d'))
	if m2.modal != nil {
		t.Fatal("ctrl+d in virtual Unlisted must not open a modal")
	}
	if !m2.statusIsErr {
		t.Errorf("statusIsErr = false, want true (statusMsg=%q)", m2.statusMsg)
	}
}
