package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

func loadedThreeLists(t *testing.T) model {
	t.Helper()
	svc := threeListsSvc()
	m := newLoadedModelWithRepos(t, svc)
	for _, id := range []string{"UL_2", "UL_3"} {
		m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: id})
	}
	return m
}

func typeKeys(m model, s string) model {
	for _, r := range s {
		m = updateWithMsg(m, keyPress(r))
	}
	return m
}

// TestListSearchFocusesHighlightedList: the open list always matches the
// highlighted row, so ctrl+d can never target a list the user is not looking at.
func TestListSearchFocusesHighlightedList(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		keys []tea.KeyPressMsg
		want string
	}{
		{name: "typing", want: "UL_3"},
		{name: "enter commits", keys: []tea.KeyPressMsg{specialKey(tea.KeyEnter)}, want: "UL_3"},
		{
			name: "enter then open",
			keys: []tea.KeyPressMsg{specialKey(tea.KeyEnter), specialKey(tea.KeyEnter)},
			want: "UL_3",
		},
		{name: "esc clears query", keys: []tea.KeyPressMsg{specialKey(tea.KeyEscape)}, want: "UL_3"},
		{
			name: "esc after commit",
			keys: []tea.KeyPressMsg{specialKey(tea.KeyEnter), specialKey(tea.KeyEscape)},
			want: "UL_3",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := typeKeys(loadedThreeLists(t), "/beta")
			for _, k := range tt.keys {
				m = updateWithMsg(m, k)
			}
			highlighted := m.displayedLists[m.listCursor].ID
			if m.focusedList.ID != tt.want || highlighted != tt.want {
				t.Fatalf("focused %s, highlighted %s; want both %s",
					m.focusedList.ID, highlighted, tt.want)
			}
		})
	}
}

// TestListSearchKeepsSelectionTarget: a list search never retargets a
// selection, even when the highlighted list is not cached yet.
func TestListSearchKeepsSelectionTarget(t *testing.T) {
	t.Parallel()
	m := newLoadedModelWithRepos(t, threeListsSvc())
	m = updateWithMsg(m, specialKey(tea.KeyRight))
	m = updateWithMsg(m, tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	m = updateWithMsg(m, specialKey(tea.KeyLeft))
	m = typeKeys(m, "/alpha")
	m = updateWithMsg(m, specialKey(tea.KeyEnter))
	m.preloader.deleteCacheEntry("UL_2")
	m = updateWithMsg(m, specialKey(tea.KeyRight))
	if m.focusedList.ID != "UL_1" || len(m.selected) != 1 {
		t.Fatalf("focused %s, selected %v; want UL_1 with 1 repo", m.focusedList.ID, m.selected)
	}
}

// TestBulkRemoveDisclosesHiddenSelection: the prompt says how many selected
// repos the current search hides.
func TestBulkRemoveDisclosesHiddenSelection(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		selected []string
		query    string
		want     string
		note     string
	}{
		{"none hidden", []string{"owner/a-repo"}, "", "Remove 1 repository from \"zeta\"?", ""},
		{
			"one hidden",
			[]string{"owner/a-repo", "other/zzqux"},
			"/zzqux",
			"Remove 2 repositories from \"zeta\"?",
			"1 of them is hidden by the search.",
		},
		{
			"all hidden",
			[]string{"owner/a-repo"},
			"/zzqux",
			"Remove 1 repository from \"zeta\"?",
			"1 of them is hidden by the search.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := threeListsSvc()
			svc.repos = append(svc.repos, domain.Repository{ID: "R_3", NameWithOwner: "other/zzqux"})
			m := updateWithMsg(newLoadedModelWithRepos(t, svc), specialKey(tea.KeyRight))
			m.selected = map[string]struct{}{}
			for _, nwo := range tt.selected {
				m.selected[nwo] = struct{}{}
			}
			m = typeKeys(m, tt.query)
			if tt.query != "" { // an active search swallows ctrl+d: commit it first
				m = updateWithMsg(m, specialKey(tea.KeyEnter))
			}
			m = updateWithMsg(m, ctrlKey('d'))
			if m.modal == nil {
				t.Fatal("ctrl+d should open the confirm modal")
			}
			if m.modal.title != tt.want {
				t.Fatalf("title = %q, want %q", m.modal.title, tt.want)
			}
			if !strings.Contains(m.modal.body, tt.note) || tt.note == "" && strings.Contains(m.modal.body, "hidden") {
				t.Fatalf("body = %q, want %q", m.modal.body, tt.note)
			}
		})
	}
}
