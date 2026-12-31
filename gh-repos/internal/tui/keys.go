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
	Sort    tuikit.Binding
	Filter  tuikit.Binding
	Preview tuikit.Binding
	Open    tuikit.Binding
	CopyURL tuikit.Binding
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
	Back:    tuikit.NewBinding([]string{"esc"}, "esc", "back", "Go back or clear"),
	Search:  tuikit.NewBinding([]string{"/"}, "/", "search", "Search repositories"),
	Sort:    tuikit.NewBinding([]string{"s"}, "s", "sort", "Change sort order"),
	Filter:  tuikit.NewBinding([]string{"f"}, "f", "filter", "Change filter"),
	Preview: tuikit.NewBinding([]string{"p"}, "p", "details", "Details"),
	Open:    tuikit.NewBinding([]string{"enter", "o"}, "enter", "open", "Open in browser"),
	CopyURL: tuikit.NewBinding([]string{"ctrl+y"}, "ctrl+y", "copy URL", "Copy URL"),
	Refresh: tuikit.NewBinding([]string{"ctrl+r"}, "ctrl+r", "refresh", "Refresh"),
	Help:    tuikit.NewBinding([]string{"?"}, "?", "help", "Help"),
	Quit:    tuikit.NewBinding([]string{"ctrl+q", "ctrl+c"}, "ctrl+q", "quit", "Quit"),
}

// helpGroups returns the action binding groups for the ? help dialog.
func (k keyMap) helpGroups() []tuikit.HelpGroup {
	return []tuikit.HelpGroup{
		{Title: "Global", Bindings: []tuikit.Binding{k.Search, k.Sort, k.Filter, k.Refresh, k.Help, k.Quit}},
		{Title: "Repository", Bindings: []tuikit.Binding{k.Open, k.CopyURL, k.Preview, k.Back}},
	}
}
