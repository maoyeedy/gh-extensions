package tui

import (
	"strings"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

// TestDeletePromptKeepsWarning: the confirm states irreversibility at every
// supported width, however long the title is.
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
		{"40 columns", 40, "a-22-character-name.go", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := &fakeTUIService{gists: []domain.GistRow{{
				ID: id, Public: true, FileCount: 1, PrimaryFilename: tt.title,
				Files: []domain.GistFile{{Filename: tt.title, Size: 10}},
			}}}
			f := newFixture(t, svc, tt.width, 24, lightColors)
			f.keys("ctrl+d")
			got := stripFrame(f.view())
			if !strings.Contains(got, "This cannot be undone.") {
				t.Fatalf("prompt lost the warning:\n%s", got)
			}
			if strings.Contains(got, "?") && strings.Contains(got, "("+id+")") && !strings.Contains(got, "("+id+")?") {
				t.Fatalf("prompt lost the closing question mark:\n%s", got)
			}
			if tt.wantID && !strings.Contains(got, "("+id+")?") {
				t.Fatalf("prompt lost the gist ID and ?:\n%s", got)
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
		keys  string
		want  string
	}{
		{"none hidden", 100, "space ctrl+d", ""},
		{"hidden by search", 100, "space / r u n enter ctrl+d", "1 hidden from view."},
		{"hidden by filter", 100, "space down space f ctrl+d", "1 hidden from view."},
		{"narrow", 40, "space / r u n enter ctrl+d", "1 hidden from view."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, sampleGistService(), tt.width, 24, lightColors)
			f.keys(tt.keys)
			if f.m.modal == nil {
				t.Fatal("ctrl+d should open the confirm modal")
			}
			got := stripFrame(f.view())
			if tt.want == "" && strings.Contains(got, "hidden from view") {
				t.Fatalf("nothing is hidden, got:\n%s", got)
			}
			if !strings.Contains(got, tt.want) || !strings.Contains(got, "This cannot be undone.") {
				t.Fatalf("want %q and the warning, got:\n%s", tt.want, got)
			}
		})
	}
}
