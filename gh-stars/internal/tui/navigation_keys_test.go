package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestCursorKeysMoveOneRowAndClamp verifies arrow and vim cursor keys move the
// list cursor exactly one row and clamp at the first and last rows.
func TestCursorKeysMoveOneRowAndClamp(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		start int
		key   tea.KeyPressMsg
		want  int
	}{
		{"arrow down moves cursor one row", 1, specialKey(tea.KeyDown), 2},
		{"arrow down clamps at last row", 3, specialKey(tea.KeyDown), 3},
		{"arrow up clamps at first row", 0, specialKey(tea.KeyUp), 0},
		{"vim j moves cursor down one row", 1, keyPress('j'), 2},
		{"vim k moves cursor up one row", 2, keyPress('k'), 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := newLoadedModel(t, threeListsSvc())
			m.listCursor = tt.start

			m2 := updateWithMsg(m, tt.key)

			if m2.listCursor != tt.want {
				t.Errorf("listCursor = %d, want %d", m2.listCursor, tt.want)
			}
		})
	}
}

// TestDrillIntoListOnEnter verifies that Enter in list pane switches to
// repo pane and sets loading.
func TestDrillIntoListOnEnter(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())

	m2 := updateWithMsg(m, specialKey(tea.KeyEnter))

	if m2.activePane != paneDetail {
		t.Errorf("active = %v, want paneDetail", m2.activePane)
	}
	if !m2.anyPending() {
		t.Error("anyPending should be true after drilling into list")
	}
}

// TestBackFromRepoPane verifies Esc in repo pane returns focus to list pane
// while preserving the loaded repos and focusedList.
func TestBackFromRepoPane(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newTestModel(svc)
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	// Populate cache for the focused list.
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: "UL_1"})
	m.activePane = paneDetail // reposLoadedMsg may not change active pane

	m2 := updateWithMsg(m, specialKey(tea.KeyEscape))

	if m2.activePane != paneList {
		t.Errorf("active = %v after esc from repo pane, want paneList", m2.activePane)
	}
	if m2.focusedList == nil {
		t.Error("focusedList should be preserved after back")
	}
	if len(m2.currentRepos()) == 0 {
		t.Error("repos should be preserved after back")
	}
}

// TestEscFromListPaneDoesNotQuit verifies Esc at root (paneList) is a safe no-op.
func TestEscFromListPaneDoesNotQuit(t *testing.T) {
	t.Parallel()
	svc := &fakeService{}
	m := newTestModel(svc)
	m.activePane = paneList

	_, cmd := m.Update(specialKey(tea.KeyEscape))
	if cmd != nil {
		if _, ok := cmd().(tea.QuitMsg); ok {
			t.Fatal("esc at root list pane must never quit")
		}
	}
}

// TestQuitKeySendsQuit verifies ctrl+q and ctrl+c send quit, while bare q does not.
func TestQuitKeySendsQuit(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		key      tea.KeyPressMsg
		wantQuit bool
	}{
		{"ctrl+q quits", ctrlKey('q'), true},
		{"ctrl+c quits", ctrlKey('c'), true},
		{"bare q does not quit", keyPress('q'), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := newTestModel(&fakeService{})
			_, cmd := m.Update(tt.key)
			if tt.wantQuit {
				if cmd == nil {
					t.Fatal("expected quit cmd, got nil")
				}
				if _, ok := cmd().(tea.QuitMsg); !ok {
					t.Errorf("expected QuitMsg from %s", tt.name)
				}
				return
			}
			if cmd != nil {
				if _, ok := cmd().(tea.QuitMsg); ok {
					t.Errorf("%s must not emit QuitMsg", tt.name)
				}
			}
		})
	}
}

// TestHelpToggle verifies ? opens the help modal and toggles it closed again;
// esc closes it too. Both repos share this keymap.
func TestHelpToggle(t *testing.T) {
	t.Parallel()
	svc := &fakeService{}
	m := newTestModel(svc)

	m2 := updateWithMsg(m, keyPress('?'))
	if m2.modal == nil || m2.modal.kind != modalHelp {
		t.Error("modal should be a help modal after first ?")
	}

	// Second ? closes the help modal, like gh-gists.
	m3 := updateWithMsg(m2, keyPress('?'))
	if m3.modal != nil {
		t.Error("modal should be nil after second ?")
	}

	// Esc closes the modal.
	m4 := updateWithMsg(m2, specialKey(tea.KeyEscape))
	if m4.modal != nil {
		t.Error("modal should be nil after esc")
	}
}

// TestHelpModalScrolls verifies that line keys and page keys scroll the help
// modal content and clamp at the top.
func TestHelpModalScrolls(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		key  tea.KeyPressMsg
		back tea.KeyPressMsg
		want int
	}{
		{"line keys", specialKey(tea.KeyDown), specialKey(tea.KeyUp), 1},
		{"page keys", specialKey(tea.KeyPgDown), specialKey(tea.KeyPgUp), 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := &fakeService{}
			m := newTestModel(svc)
			m.modal = newHelpModal()

			if m.modal.scrollOffset != 0 {
				t.Errorf("initial scrollOffset = %d, want 0", m.modal.scrollOffset)
			}

			down, _ := m.modal.update(tt.key)
			if down.scrollOffset != tt.want {
				t.Errorf(
					"after %s: scrollOffset = %d, want %d",
					tt.name,
					down.scrollOffset,
					tt.want,
				)
			}

			up, _ := down.update(tt.back)
			if up.scrollOffset != 0 {
				t.Errorf("after %s back: scrollOffset = %d, want 0", tt.name, up.scrollOffset)
			}

			// Back at the top stays at the top.
			clamped, _ := up.update(tt.back)
			if clamped.scrollOffset != 0 {
				t.Errorf("%s at 0: scrollOffset = %d, want 0", tt.name, clamped.scrollOffset)
			}
		})
	}
}

// TestPrunedKeysAreNoOps verifies that pruned CRUD/vim/legacy keys do nothing
// in either pane.
func TestPrunedKeysAreNoOps(t *testing.T) {
	t.Parallel()
	removed := []struct {
		name string
		key  tea.KeyPressMsg
	}{
		{"q", keyPress('q')},
		{"n", keyPress('n')},
		{"e", keyPress('e')},
		{"d", keyPress('d')},
		{"a", keyPress('a')},
		{"x", keyPress('x')},
		{"m", keyPress('m')},
		{"u", keyPress('u')},
		{"c", keyPress('c')},
		{"C", keyPress('C')},
		{"o", keyPress('o')},
		{"g", keyPress('g')},
		{"G", keyPress('G')},
		{"ctrl+b", ctrlKey('b')},
		{"ctrl+f", ctrlKey('f')},
	}
	for _, p := range []pane{paneList, paneDetail} {
		for _, tc := range removed {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				m := newLoadedModelWithRepos(t, threeListsSvc())
				m.activePane = p
				m.focusedList = &m.lists[0]

				next, cmd := m.Update(tc.key)
				m2 := next.(model)
				if m2.modal != nil {
					t.Errorf("pruned key %s opened modal %+v", tc.name, m2.modal)
				}
				if cmd != nil {
					t.Errorf("pruned key %s produced unexpected cmd", tc.name)
				}
			})
		}
	}
}

// TestCopyURLContextSensitive verifies ctrl+y copies the focused list URL on
// paneList, the focused repo URL on paneDetail, and announces empty URLs cleanly.
func TestCopyURLContextSensitive(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		pane       pane
		listCursor int
		wantCopied string
		wantToast  string
		wantIsErr  bool
	}{
		{
			name:       "list pane copies list URL",
			pane:       paneList,
			listCursor: 1, // UL_1
			wantCopied: "https://example.com/1",
			wantToast:  "Copied list URL.",
			wantIsErr:  false,
		},
		{
			name:       "repo pane copies repo URL",
			pane:       paneDetail,
			listCursor: 1,
			wantCopied: "https://github.com/owner/b-repo",
			wantToast:  "Copied repo URL.",
			wantIsErr:  false,
		},
		{
			name:       "virtual unlisted list has no URL",
			pane:       paneList,
			listCursor: 0, // Unlisted
			wantCopied: "",
			wantToast:  "No URL for this list.",
			wantIsErr:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var copied string
			svc := threeListsSvc()
			m := newLoadedModelWithRepos(t, svc)
			m.copyClipboard = func(s string) error {
				copied = s
				return nil
			}
			m.activePane = tt.pane
			m.listCursor = tt.listCursor

			m2 := updateWithMsg(m, ctrlKey('y'))

			if copied != tt.wantCopied {
				t.Errorf("copied = %q, want %q", copied, tt.wantCopied)
			}
			if m2.statusMsg != tt.wantToast {
				t.Errorf("statusMsg = %q, want %q", m2.statusMsg, tt.wantToast)
			}
			if m2.statusIsErr != tt.wantIsErr {
				t.Errorf("statusIsErr = %v, want %v", m2.statusIsErr, tt.wantIsErr)
			}
		})
	}
}

func TestSelectionClearedOnFocusChange(t *testing.T) {
	t.Parallel()
	m := newLoadedModelWithRepos(t, threeListsSvc())
	m.activePane = paneList
	m.listCursor = 0
	// Populate a selection.
	m.selected = map[string]struct{}{"owner/a-repo": {}}

	// Enter in list pane drills into the list and should clear selection.
	m2 := updateWithMsg(m, specialKey(tea.KeyEnter))

	if len(m2.selected) != 0 {
		t.Errorf("selected should be nil/empty after focus change via Enter, got %v", m2.selected)
	}
}

// TestCursorPreservedOnEnter verifies that repoCursor and repoOffset are
// preserved when entering the repo pane via Enter (same behavior as Right arrow).
func TestCursorPreservedOnEnter(t *testing.T) {
	t.Parallel()
	m := newLoadedModelWithRepos(t, largeSvc(30))
	m.activePane = paneDetail
	m.repoCursor = 15
	m.repoOffset = 10
	// Switch back to list pane, then Enter to drill into same list again.
	m.activePane = paneList
	m.listCursor = 0

	m2 := updateWithMsg(m, specialKey(tea.KeyEnter))

	if m2.repoCursor != 15 {
		t.Errorf("repoCursor = %d after Enter, want 15 (preserved)", m2.repoCursor)
	}
	if m2.repoOffset != 10 {
		t.Errorf("repoOffset = %d after Enter, want 10 (preserved)", m2.repoOffset)
	}
}

func TestEnterListPaneNoLoadWhenCached(t *testing.T) {
	t.Parallel()
	m := newLoadedModelWithRepos(t, threeListsSvc())
	m.activePane = paneList
	m.listCursor = 0
	inflightBefore := m.preloader.inFlight()

	// Press Enter -- should switch to paneDetail with no new load.
	next, cmd := m.Update(specialKey(tea.KeyEnter))
	m2 := next.(model)

	if m2.activePane != paneDetail {
		t.Errorf("active = %v after Enter with cached list, want paneDetail", m2.activePane)
	}
	if cmd != nil {
		// Allow nil cmd (no load) -- if cmd is non-nil, check that inflight didn't increase.
		if m2.preloader.inFlight() > inflightBefore {
			t.Errorf(
				"preloadInFlight increased from %d to %d after Enter with cached list (should not start new load)",
				inflightBefore,
				m2.preloader.inFlight(),
			)
		}
	}
}
