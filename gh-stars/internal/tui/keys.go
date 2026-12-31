package tui

import "github.com/maoyeedy/gh-extensions/internal/tuikit"

type keyMap struct {
	Up      tuikit.Binding
	Down    tuikit.Binding
	PgUp    tuikit.Binding
	PgDn    tuikit.Binding
	Home    tuikit.Binding
	End     tuikit.Binding
	Enter   tuikit.Binding
	Back    tuikit.Binding
	Left    tuikit.Binding
	Right   tuikit.Binding
	Quit    tuikit.Binding
	Sort    tuikit.Binding
	Refresh tuikit.Binding
	Help    tuikit.Binding

	CopyURL tuikit.Binding
	Delete  tuikit.Binding
	Preview tuikit.Binding
	Search  tuikit.Binding
	Select  tuikit.Binding
}

var keys = keyMap{
	Up:      tuikit.NewBinding([]string{"up", "k"}, "up/k", "up", "move up"),
	Down:    tuikit.NewBinding([]string{"down", "j"}, "down/j", "down", "move down"),
	PgUp:    tuikit.NewBinding([]string{"pgup"}, "pgup", "pgup", "page up"),
	PgDn:    tuikit.NewBinding([]string{"pgdown"}, "pgdn", "pgdn", "page down"),
	Home:    tuikit.NewBinding([]string{"home"}, "home", "top", "top"),
	End:     tuikit.NewBinding([]string{"end"}, "end", "bottom", "bottom"),
	Enter:   tuikit.NewBinding([]string{"enter"}, "enter", "open", "Open"),
	Back:    tuikit.NewBinding([]string{"esc"}, "esc", "back", "Go back or clear"),
	Left:    tuikit.NewBinding([]string{"left"}, "left", "lists", "focus lists"),
	Right:   tuikit.NewBinding([]string{"right"}, "right", "repos", "focus repos"),
	Quit:    tuikit.NewBinding([]string{"ctrl+q", "ctrl+c"}, "ctrl+q", "quit", "Quit"),
	Sort:    tuikit.NewBinding([]string{"s"}, "s", "sort", "Change sort order"),
	Refresh: tuikit.NewBinding([]string{"ctrl+r"}, "ctrl+r", "refresh", "Refresh"),
	Help:    tuikit.NewBinding([]string{"?"}, "?", "help", "Help"),

	CopyURL: tuikit.NewBinding([]string{"ctrl+y"}, "ctrl+y", "copy URL", "Copy URL"),
	Delete:  tuikit.NewBinding([]string{"ctrl+d"}, "ctrl+d", "delete", "Delete list or remove repository"),
	Preview: tuikit.NewBinding([]string{"p"}, "p", "details", "Details"),
	Search:  tuikit.NewBinding([]string{"/"}, "/", "search", "Search"),
	Select:  tuikit.NewBinding([]string{"space"}, "space", "select", "Select repository"),
}

// helpGroups returns the action binding groups for the ? help overlay,
// omitting navigation keys to keep the overlay scannable.
func (k keyMap) helpGroups() []tuikit.HelpGroup {
	return []tuikit.HelpGroup{
		{
			Title: "Global",
			Bindings: []tuikit.Binding{
				k.Search, k.Sort, k.Preview, k.CopyURL, k.Refresh, k.Help, k.Quit,
			},
		},
		{
			Title: "Lists & Repos",
			Bindings: []tuikit.Binding{
				k.Enter, k.Select, k.Delete, k.Back,
			},
		},
	}
}
