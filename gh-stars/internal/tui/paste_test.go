package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestPasteFillsActiveSearch: a paste extends the focused pane's live query,
// never acts as a key, and is ignored outside search (docs/tui/interaction.md).
func TestPasteFillsActiveSearch(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		pane     pane
		keys     string
		paste    string
		wantList string
		wantRepo string
	}{
		{"lists pane", paneList, "/b", "eta\nzeta", "beta", ""},
		{"repos pane", paneDetail, "/b", "-repo\r\nx", "", "b-repo"},
		{"key name is text", paneList, "/", "enter", "enter", ""},
		{"outside search", paneList, "", "beta", "", ""},
		{"modal open", paneList, "?", "beta", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := loadedThreeLists(t)
			m.activePane = tt.pane
			m = typeKeys(m, tt.keys)
			m = updateWithMsg(m, tea.PasteMsg{Content: tt.paste})
			if m.listSearchQuery != tt.wantList || m.repoSearchQuery != tt.wantRepo {
				t.Fatalf("queries = %q, %q; want %q, %q",
					m.listSearchQuery, m.repoSearchQuery, tt.wantList, tt.wantRepo)
			}
			if tt.wantList == "beta" && m.focusedList.ID != "UL_3" {
				t.Fatalf("focused %s, want UL_3: a pasted query opens its match", m.focusedList.ID)
			}
		})
	}
}
