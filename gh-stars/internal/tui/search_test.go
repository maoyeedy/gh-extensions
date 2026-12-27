package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestSearchActivatesOnSlash(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())

	m2 := updateWithMsg(m, keyPress('/'))

	if !m2.listSearchActive {
		t.Error("listSearchActive should be true after /")
	}
}

// TestSearchFiltersListsByQuery verifies that typing narrows displayedLists.
func TestSearchFiltersListsByQuery(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())
	m = updateWithMsg(m, keyPress('/'))

	// Type "alp" - should match "Alpha" from threeListsSvc.
	for _, ch := range "alp" {
		m = updateWithMsg(m, keyPress(ch))
	}

	if len(m.displayedLists) == 0 {
		t.Fatal("displayedLists should have at least one match for 'alp'")
	}
	if m.displayedLists[0].Name != "Alpha" {
		t.Errorf("first result = %q, want Alpha", m.displayedLists[0].Name)
	}
	// non-matching lists should not be displayed
	for _, l := range m.displayedLists {
		if l.Name != "Alpha" {
			t.Errorf("unexpected match %q for query 'alp'", l.Name)
		}
	}
}

// TestSearchEscClearsFilter verifies Esc restores full list.
func TestSearchEscClearsFilter(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModel(t, svc)
	m = updateWithMsg(m, keyPress('/'))
	m = updateWithMsg(m, keyPress('z')) // "z" matches "zeta"
	if len(m.displayedLists) == 0 {
		t.Fatal("need at least one match to test clear")
	}

	m2 := updateWithMsg(m, specialKey(tea.KeyEscape))

	if m2.listSearchActive {
		t.Error("listSearchActive should be false after Esc")
	}
	if m2.listSearchQuery != "" {
		t.Errorf("listSearchQuery = %q, want empty after Esc", m2.listSearchQuery)
	}
	if len(m2.displayedLists) != len(svc.lists)+1 {
		t.Errorf(
			"displayedLists len = %d after Esc, want %d (all)",
			len(m2.displayedLists),
			len(svc.lists)+1,
		)
	}
}

// TestSearchEnterDeactivatesKeepsFilter verifies Enter deactivates search
// but keeps the current filter.
func TestSearchEnterDeactivatesKeepsFilter(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModel(t, svc)
	m = updateWithMsg(m, keyPress('/'))
	// "alpha" uniquely matches only the "Alpha" list (not "zeta" or "beta").
	for _, ch := range "alpha" {
		m = updateWithMsg(m, keyPress(ch))
	}

	m2 := updateWithMsg(m, specialKey(tea.KeyEnter))

	if m2.listSearchActive {
		t.Error("listSearchActive should be false after Enter")
	}
	if m2.listSearchQuery == "" {
		t.Error("listSearchQuery should still be non-empty after Enter")
	}
	// displayedLists should still be filtered - only "Alpha" matches.
	if len(m2.displayedLists) >= len(svc.lists) {
		t.Error("displayedLists should still be filtered after Enter")
	}
}

// TestSearchResetsCursorToZero verifies cursor resets on each keystroke.
func TestSearchResetsCursorToZero(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())
	m.listCursor = 2
	m = updateWithMsg(m, keyPress('/'))
	m = updateWithMsg(m, keyPress('z'))

	if m.listCursor != 0 {
		t.Errorf("listCursor = %d after search input, want 0", m.listCursor)
	}
}

// TestSearchBackspaceRemovesLastChar verifies Backspace trims the query.
func TestSearchBackspaceRemovesLastChar(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())
	m = updateWithMsg(m, keyPress('/'))
	m = updateWithMsg(m, keyPress('a'))
	m = updateWithMsg(m, keyPress('l'))

	if m.listSearchQuery != "al" {
		t.Fatalf("listSearchQuery = %q before backspace, want 'al'", m.listSearchQuery)
	}
	m2 := updateWithMsg(m, specialKey(tea.KeyBackspace))

	if m2.listSearchQuery != "a" {
		t.Errorf("listSearchQuery = %q after backspace, want 'a'", m2.listSearchQuery)
	}
}

// TestSearchFilterRepoPane verifies filtering works in the repo pane.
func TestSearchFilterRepoPane(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newTestModel(svc)
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: "UL_1"})

	// Query "a-repo": the exact-name match "owner/a-repo" should appear and
	// rank first. The fuzzy algorithm may also surface "owner/b-repo" via
	// single-char edit distance on the "a" token - that is expected behaviour;
	// what matters is the correct repo is present and ranked at the top.
	m = updateWithMsg(m, keyPress('/'))
	for _, ch := range "a-repo" {
		m = updateWithMsg(m, keyPress(ch))
	}

	if len(m.displayedRepos) == 0 {
		t.Fatal("displayedRepos should have at least one match for 'a-repo'")
	}
	if m.displayedRepos[0].NameWithOwner != "owner/a-repo" {
		t.Errorf(
			"top result = %q, want 'owner/a-repo' (exact match should rank first)",
			m.displayedRepos[0].NameWithOwner,
		)
	}
}

func TestDropLastRuneMultiByte(t *testing.T) {
	t.Parallel()
	cases := []struct {
		input string
		want  string
	}{
		{"abc\u4e2d", "abc"},       // CJK ideograph (3 bytes)
		{"\u4e2d\u6587", "\u4e2d"}, // two CJK chars, drop last
		{"a\U0001F600", "a"},       // emoji (4 bytes)
		{"", ""},                   // empty -- no panic
	}
	for _, tc := range cases {
		got := dropLastRune(tc.input)
		if got != tc.want {
			t.Errorf("dropLastRune(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

// TestSearchWhileFilterActiveActionKeys verifies action keys operate on
// displayedRepos when a search filter query is set but search input is committed
// (searchActive == false, searchQuery != "").
func TestSearchWhileFilterActiveActionKeys(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModelWithRepos(t, svc)
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]

	// Commit a filter query via Enter (searchActive=false, query kept).
	m.repoSearchQuery = string([]rune(svc.repos[0].NameWithOwner)[:1]) // first char of first repo
	m.repoSearchActive = false
	m = m.rebuildDisplayed()
	if len(m.displayedRepos) == 0 {
		t.Fatal("filter removed all repos -- fixture mismatch")
	}

	// Press ctrl+d (Delete): should open a modal targeting displayedRepos[cursor].
	m2 := updateWithMsg(m, ctrlKey('d'))
	if m2.modal == nil {
		t.Error("expected modal to open when pressing ctrl+d with filter active")
	}
}

func TestSearchAcceptsJKAndEscClearsCommittedQuery(t *testing.T) {
	t.Parallel()

	for _, paneCase := range []struct {
		name string
		pane pane
	}{
		{name: "list pane", pane: paneList},
		{name: "repo pane", pane: paneDetail},
	} {
		t.Run(paneCase.name, func(t *testing.T) {
			t.Parallel()
			m := newLoadedModelWithRepos(t, threeListsSvc())
			m.activePane = paneCase.pane
			if paneCase.pane == paneDetail {
				m.focusedList = &m.lists[0]
			}

			m = updateWithMsg(m, keyPress('/'))
			listStart := m.listCursor // the open list, not row 0
			m = updateWithMsg(m, specialKey(tea.KeyDown))
			if paneCase.pane == paneList && m.listCursor != listStart+1 {
				t.Fatalf("listCursor after down = %d, want %d", m.listCursor, listStart+1)
			}
			if paneCase.pane == paneDetail && m.repoCursor != 1 {
				t.Fatalf("repoCursor after down = %d, want 1", m.repoCursor)
			}
			m = updateWithMsg(m, specialKey(tea.KeyUp))

			m = updateWithMsg(m, keyPress('j'))
			m = updateWithMsg(m, keyPress('k'))

			if paneCase.pane == paneList {
				if m.listSearchQuery != "jk" {
					t.Fatalf("listSearchQuery = %q, want %q", m.listSearchQuery, "jk")
				}
				if m.listCursor != 0 {
					t.Fatalf("listCursor moved while typing j/k: got %d, want 0", m.listCursor)
				}
			} else {
				if m.repoSearchQuery != "jk" {
					t.Fatalf("repoSearchQuery = %q, want %q", m.repoSearchQuery, "jk")
				}
				if m.repoCursor != 0 {
					t.Fatalf("repoCursor moved while typing j/k: got %d, want 0", m.repoCursor)
				}
			}

			// Commit search with Enter, then clear committed query with Esc.
			m = updateWithMsg(m, specialKey(tea.KeyEnter))
			m = updateWithMsg(m, specialKey(tea.KeyEscape))
			if m.listSearchQuery != "" || m.repoSearchQuery != "" {
				t.Fatalf(
					"Esc should clear committed search query, got list=%q repo=%q",
					m.listSearchQuery,
					m.repoSearchQuery,
				)
			}
		})
	}
}
