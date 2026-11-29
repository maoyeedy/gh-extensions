package tui

import "github.com/maoyeedy/gh-extensions/internal/tuikit"

type keyMap struct {
	Up      tuikit.Binding
	Down    tuikit.Binding
	Left    tuikit.Binding
	Right   tuikit.Binding
	PgUp    tuikit.Binding
	PgDn    tuikit.Binding
	Home    tuikit.Binding
	End     tuikit.Binding
	Back    tuikit.Binding
	Search  tuikit.Binding
	Select  tuikit.Binding
	Filter  tuikit.Binding
	Edit    tuikit.Binding
	Open    tuikit.Binding
	CopyURL tuikit.Binding
	Delete  tuikit.Binding
	Refresh tuikit.Binding
	Help    tuikit.Binding
	Quit    tuikit.Binding
}

var keys = keyMap{
	Up:      tuikit.NewBinding([]string{"up", "k"}, "up/k", "up", "move up"),
	Down:    tuikit.NewBinding([]string{"down", "j"}, "down/j", "down", "move down"),
	Left:    tuikit.NewBinding([]string{"left"}, "left", "list", "focus list"),
	Right:   tuikit.NewBinding([]string{"right"}, "right", "preview", "focus preview"),
	PgUp:    tuikit.NewBinding([]string{"pgup"}, "pgup", "pgup", "page up"),
	PgDn:    tuikit.NewBinding([]string{"pgdown"}, "pgdn", "pgdn", "page down"),
	Home:    tuikit.NewBinding([]string{"home"}, "home", "top", "top"),
	End:     tuikit.NewBinding([]string{"end"}, "end", "bottom", "bottom"),
	Back:    tuikit.NewBinding([]string{"esc"}, "esc", "back", "back / clear"),
	Search:  tuikit.NewBinding([]string{"/"}, "/", "search", "search gists"),
	Select:  tuikit.NewBinding([]string{"space"}, "space", "select", "select gist (bulk)"),
	Filter:  tuikit.NewBinding([]string{"f"}, "f", "filter", "cycle filter"),
	Edit:    tuikit.NewBinding([]string{"e"}, "e", "edit", "edit gist in gh"),
	Open:    tuikit.NewBinding([]string{"enter", "o"}, "enter/o", "open", "open in browser"),
	CopyURL: tuikit.NewBinding([]string{"ctrl+y"}, "ctrl+y", "copy", "copy gist url"),
	Delete:  tuikit.NewBinding([]string{"ctrl+d"}, "ctrl+d", "delete", "delete gist(s)"),
	Refresh: tuikit.NewBinding([]string{"ctrl+r"}, "ctrl+r", "", "refresh gists"),
	Help:    tuikit.NewBinding([]string{"?"}, "?", "help", "toggle help"),
	Quit:    tuikit.NewBinding([]string{"ctrl+q", "ctrl+c"}, "ctrl+q", "quit", "quit"),
}

// helpGroups returns the action binding groups for the ? help overlay,
// omitting navigation keys to keep the overlay scannable.
func (k keyMap) helpGroups() []tuikit.HelpGroup {
	return []tuikit.HelpGroup{
		{
			Title: "Global",
			Bindings: []tuikit.Binding{
				k.Search, k.Filter, k.Refresh, k.Help, k.Quit,
			},
		},
		{
			Title: "Gist",
			Bindings: []tuikit.Binding{
				k.Open, k.CopyURL, k.Edit, k.Select, k.Delete, k.Back,
			},
		},
	}
}
