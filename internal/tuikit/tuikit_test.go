package tuikit

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/internal/ui"
)

func TestBindingMatchesAndHint(t *testing.T) {
	b := NewBinding([]string{"enter", "o"}, "enter", "open", "open in browser")
	if !Matches(tea.KeyPressMsg{Code: tea.KeyEnter}, b) {
		t.Error("enter should match")
	}
	if Matches(tea.KeyPressMsg{Code: 'x', Text: "x"}, b) {
		t.Error("x should not match")
	}
	if got, want := b.Hint(), (ui.Hint{ID: "cmd:enter", Key: "enter", Word: "open"}); got != want {
		t.Errorf("Hint() = %+v, want %+v", got, want)
	}
	withID := b.WithFootKey("o").WithID("open")
	if got, want := withID.Hint(), (ui.Hint{ID: "cmd:open", Key: "o", Word: "open"}); got != want {
		t.Errorf("Hint() = %+v, want %+v", got, want)
	}
}

func TestHelpGroupHints(t *testing.T) {
	g := HelpGroup{Title: "Gist", Bindings: []Binding{
		NewBinding([]string{"enter"}, "enter", "open", "open in browser"),
		NewBinding(nil, "x", "x", "disabled"),
		NewBinding([]string{"y"}, "y", "y", ""),
	}}
	got := g.Hints()
	if len(got) != 1 || got[0].Key != "enter" || got[0].Word != "open in browser" {
		t.Errorf("Hints() = %+v", got)
	}
}

func TestTruncateCodeLine(t *testing.T) {
	if got := TruncateCodeLine("\x1b[31mabcdef\x1b[0m", 4); ui.Width(got) != 4 {
		t.Errorf("TruncateCodeLine width = %d (%q)", ui.Width(got), got)
	}
}

func TestPasteLineStripANSIAndToastDuration(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"single line", "abc", "abc"},
		{"first line only", "one\r\ntwo", "one"},
		{"leading newline", "\n\none\n", "one"},
		{"escape sequence", "\x1b[31mred\x1b[0m", "red"},
		{"control characters", "a\tb\x00c", "a bc"},
		{"CJK", "\u4e2d\u6587", "\u4e2d\u6587"},
		{"only newlines", "\r\n", ""},
	}
	for _, tt := range cases {
		if got := PasteLine(tt.in); got != tt.want {
			t.Errorf("PasteLine(%q)=%q want %q", tt.in, got, tt.want)
		}
	}
	if got := StripANSI("\x1b[31mred\x1b[0m ok"); got != "red ok" {
		t.Errorf("StripANSI = %q", got)
	}
	if ToastDuration(false) != 3*time.Second || ToastDuration(true) != 8*time.Second {
		t.Errorf("ToastDuration = %v/%v", ToastDuration(false), ToastDuration(true))
	}
	if strings.Contains(StripANSI("plain"), "\x1b") {
		t.Error("plain text changed")
	}
}
