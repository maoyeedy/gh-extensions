package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestPasteFillsActiveSearch: a paste extends the live query, never acts as a
// key, and is ignored outside search (docs/tui/interaction.md).
func TestPasteFillsActiveSearch(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		keys       []string
		paste      string
		wantQuery  string
		wantActive bool
	}{
		{"appends", []string{"/", "a"}, "bc", "abc", true},
		{"newline is not enter", []string{"/"}, "one\r\ntwo", "one", true},
		{"key name is text", []string{"/"}, "enter", "enter", true},
		{"outside search", nil, "abc", "", false},
		{"modal open", []string{"?"}, "abc", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := newLoadedModel(t, sampleRepoService(), 100, 24)
			for _, k := range tt.keys {
				m = updateWithMsg(t, m, keyMsg(k))
			}
			m = updateWithMsg(t, m, tea.PasteMsg{Content: tt.paste})
			if m.searchQuery != tt.wantQuery || m.searchActive != tt.wantActive {
				t.Fatalf("query = %q (active=%v), want %q (active=%v)",
					m.searchQuery, m.searchActive, tt.wantQuery, tt.wantActive)
			}
		})
	}
}
