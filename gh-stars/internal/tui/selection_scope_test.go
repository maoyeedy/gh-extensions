package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestSelectionPinsFocusedList: a bulk selection belongs to the list it was
// made in, so list-pane navigation neither clears nor retargets it
// (docs/tui/interaction.md, Selection).
func TestSelectionPinsFocusedList(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		keys []tea.KeyPressMsg
	}{
		{name: "down", keys: []tea.KeyPressMsg{specialKey(tea.KeyDown)}},
		{name: "end", keys: []tea.KeyPressMsg{specialKey(tea.KeyEnd)}},
		{name: "home", keys: []tea.KeyPressMsg{specialKey(tea.KeyHome)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := threeListsSvc()
			m := newLoadedModelWithRepos(t, svc)
			for _, id := range []string{"UL_2", "UL_3"} {
				m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: id})
			}
			m = updateWithMsg(m, specialKey(tea.KeyRight))
			m = updateWithMsg(m, tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
			if len(m.selected) != 1 {
				t.Fatalf("setup: selected = %v, want 1 repo", m.selected)
			}
			m = updateWithMsg(m, specialKey(tea.KeyLeft))
			for _, k := range tt.keys {
				m = updateWithMsg(m, k)
			}
			m = updateWithMsg(m, specialKey(tea.KeyRight))
			if m.focusedList.ID != "UL_1" || len(m.selected) != 1 {
				t.Fatalf("focused %s, selected %v; want UL_1 with 1 repo",
					m.focusedList.ID, m.selected)
			}
		})
	}
}
