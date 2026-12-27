package tui

import (
	"strings"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

// TestDeletePromptKeepsWarning: the confirm states irreversibility at every
// supported width, however long the title is (docs/tui/modals.md).
func TestDeletePromptKeepsWarning(t *testing.T) {
	t.Parallel()
	const id = "0123456789abcdef0123456789abcdef"
	tests := []struct {
		name   string
		width  int
		title  string
		wantID bool
	}{
		{"100 columns", 100, "a-22-character-name.go", true},
		{"80 columns", 80, "a-22-character-name.go", true},
		{"80 columns, long title", 80, strings.Repeat("long-", 30) + ".go", true},
		{"40 columns", 40, "a-22-character-name.go", false}, // the ID alone is wider than the box
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := sampleGistService()
			svc.gists = []domain.GistRow{{ID: id, Files: []domain.GistFile{{Filename: tt.title}}}}
			m := newLoadedModel(t, svc, tt.width, 24)
			m = updateWithMsg(t, m, keyMsg("ctrl+d"))
			got := stripANSI(m.renderContent())
			if !strings.Contains(got, "This cannot be undone.") {
				t.Fatalf("prompt lost the warning:\n%s", got)
			}
			if tt.wantID && !strings.Contains(got, "("+id+")?") {
				t.Fatalf("prompt lost the gist ID:\n%s", got)
			}
		})
	}
}

// TestBulkDeleteDisclosesHiddenSelection: the confirm says how many selected
// gists the search or filter hides, because their loss is permanent.
func TestBulkDeleteDisclosesHiddenSelection(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		width int
		keys  []string
		want  string // "" means no hidden line
	}{
		{"none hidden", 100, []string{"space"}, ""},
		{"hidden by search", 100, []string{"space", "/", "r", "u", "n", "enter"}, "1 hidden from view."},
		{"hidden by filter", 100, []string{"space", "down", "space", "f"}, "1 hidden from view."},
		{"narrow", 40, []string{"space", "/", "r", "u", "n", "enter"}, "1 hidden from view."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := newLoadedModel(t, sampleGistService(), tt.width, 24)
			for _, k := range append(tt.keys, "ctrl+d") {
				m = updateWithMsg(t, m, keyMsg(k))
			}
			if m.modal == nil {
				t.Fatal("ctrl+d should open the confirm modal")
			}
			got := stripANSI(m.renderContent())
			if tt.want == "" && strings.Contains(got, "hidden from view") {
				t.Fatalf("nothing is hidden, got:\n%s", got)
			}
			if !strings.Contains(got, tt.want) || !strings.Contains(got, "This cannot be undone.") {
				t.Fatalf("want %q and the warning, got:\n%s", tt.want, got)
			}
		})
	}
}
