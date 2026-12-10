package tui

import (
	"strings"
	"testing"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

func TestReadmeProseWrapsToPaneWidth(t *testing.T) {
	tests := []struct {
		name  string
		line  string
		width int
		want  []string
	}{
		{"fits stays one line", "Source code", 20, []string{"Source code"}},
		{
			"long prose breaks at words", "Prebuilt binary distribution repository", 20,
			[]string{"Prebuilt binary", "distribution", "repository"},
		},
		{
			"styled prose keeps words", "\x1b[34mSource code lives in\x1b[0m", 12,
			[]string{"Source code", "lives in"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := wrapReadmeLine(tc.line, tc.width)
			if len(got) != len(tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			for i, line := range got {
				if lipgloss.Width(line) > tc.width {
					t.Errorf("line %d %q wider than %d", i, line, tc.width)
				}
				if plain := strings.TrimSpace(tuikit.StripANSI(line)); plain != tc.want[i] {
					t.Errorf("line %d = %q, want %q", i, plain, tc.want[i])
				}
			}
		})
	}
}
