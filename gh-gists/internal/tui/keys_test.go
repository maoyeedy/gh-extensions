package tui

import (
	"testing"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

func TestKeysAndHelpGroups(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		key  string
		bind tuikit.Binding
		want bool
	}{
		{name: "up arrow", key: "up", bind: keys.Up, want: true},
		{name: "k moves up", key: "k", bind: keys.Up, want: true},
		{name: "down arrow", key: "down", bind: keys.Down, want: true},
		{name: "j moves down", key: "j", bind: keys.Down, want: true},
		{name: "left switches pane", key: "left", bind: keys.Left, want: true},
		{name: "right switches pane", key: "right", bind: keys.Right, want: true},
		{name: "pgup", key: "pgup", bind: keys.PgUp, want: true},
		{name: "pgdown", key: "pgdown", bind: keys.PgDn, want: true},
		{name: "home", key: "home", bind: keys.Home, want: true},
		{name: "end", key: "end", bind: keys.End, want: true},
		{name: "enter opens", key: "enter", bind: keys.Open, want: true},
		{name: "esc back", key: "esc", bind: keys.Back, want: true},
		{name: "slash search", key: "/", bind: keys.Search, want: true},
		{name: "space select", key: "space", bind: keys.Select, want: true},
		{name: "f filter", key: "f", bind: keys.Filter, want: true},
		{name: "e edit", key: "e", bind: keys.Edit, want: true},
		{name: "o open", key: "o", bind: keys.Open, want: true},
		{name: "ctrl+y copy", key: "ctrl+y", bind: keys.CopyURL, want: true},
		{name: "ctrl+d delete", key: "ctrl+d", bind: keys.Delete, want: true},
		{name: "ctrl+r refresh", key: "ctrl+r", bind: keys.Refresh, want: true},
		{name: "question help", key: "?", bind: keys.Help, want: true},
		{name: "ctrl+q quits", key: "ctrl+q", bind: keys.Quit, want: true},
		{name: "ctrl+c quits", key: "ctrl+c", bind: keys.Quit, want: true},
		{name: "bare q does not quit", key: "q", bind: keys.Quit, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tuikit.Matches(keyMsg(tc.key), tc.bind); got != tc.want {
				t.Fatalf("Matches(%q) = %v, want %v", tc.key, got, tc.want)
			}
		})
	}

	groups := keys.helpGroups()
	if len(groups) != 2 || groups[0].Title != "Global" || groups[1].Title != "Gist" {
		t.Fatalf("unexpected help groups: %+v", groups)
	}
	navHelpKeys := map[string]struct{}{
		"up/k": {}, "down/j": {}, "left": {}, "right": {},
		"pgup": {}, "pgdn": {}, "home": {}, "end": {},
	}
	for _, g := range groups {
		for _, b := range g.Bindings {
			if _, ok := navHelpKeys[b.Help().Key]; ok {
				t.Fatalf("navigation binding %q should be omitted from help overlay", b.Help().Key)
			}
		}
	}
}
