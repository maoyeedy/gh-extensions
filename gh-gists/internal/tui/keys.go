package tui

import "github.com/maoyeedy/gh-extensions/internal/tuikit"

type keyMap struct {
	Up          tuikit.Binding
	Down        tuikit.Binding
	Left        tuikit.Binding
	Right       tuikit.Binding
	PgUp        tuikit.Binding
	PgDn        tuikit.Binding
	Home        tuikit.Binding
	End         tuikit.Binding
	Back        tuikit.Binding
	Search      tuikit.Binding
	Select      tuikit.Binding
	Filter      tuikit.Binding
	Edit        tuikit.Binding
	Open        tuikit.Binding
	CopyContent tuikit.Binding
	CopyURL     tuikit.Binding
	Delete      tuikit.Binding
	Refresh     tuikit.Binding
	Help        tuikit.Binding
	Quit        tuikit.Binding
}

var keys = keyMap{
	Up:          tuikit.NewBinding([]string{"up", "k"}, "up/k", "up", "move up"),
	Down:        tuikit.NewBinding([]string{"down", "j"}, "down/j", "down", "move down"),
	Left:        tuikit.NewBinding([]string{"left"}, "left", "list", "focus list"),
	Right:       tuikit.NewBinding([]string{"right"}, "right", "preview", "focus preview"),
	PgUp:        tuikit.NewBinding([]string{"pgup"}, "pgup", "pgup", "page up"),
	PgDn:        tuikit.NewBinding([]string{"pgdown"}, "pgdn", "pgdn", "page down"),
	Home:        tuikit.NewBinding([]string{"home"}, "home", "top", "top"),
	End:         tuikit.NewBinding([]string{"end"}, "end", "bottom", "bottom"),
	Back:        tuikit.NewBinding([]string{"esc"}, "esc", "back", "Go back or clear"),
	Search:      tuikit.NewBinding([]string{"/"}, "/", "search", "Search gists"),
	Select:      tuikit.NewBinding([]string{"space"}, "space", "select", "Select"),
	Filter:      tuikit.NewBinding([]string{"f"}, "f", "filter", "Change filter"),
	Edit:        tuikit.NewBinding([]string{"e"}, "e", "edit", "Edit"),
	Open:        tuikit.NewBinding([]string{"enter", "o"}, "enter", "open", "Open in browser"),
	CopyContent: tuikit.NewBinding([]string{"c"}, "c", "copy content", "Copy content"),
	CopyURL:     tuikit.NewBinding([]string{"ctrl+y"}, "ctrl+y", "copy URL", "Copy URL"),
	Delete:      tuikit.NewBinding([]string{"ctrl+d"}, "ctrl+d", "delete", "Delete"),
	Refresh:     tuikit.NewBinding([]string{"ctrl+r"}, "ctrl+r", "refresh", "Refresh"),
	Help:        tuikit.NewBinding([]string{"?"}, "?", "help", "Help"),
	Quit:        tuikit.NewBinding([]string{"ctrl+q", "ctrl+c"}, "ctrl+q", "quit", "Quit"),
}

func (k keyMap) helpGroups() []tuikit.HelpGroup {
	return []tuikit.HelpGroup{
		{Title: "Global", Bindings: []tuikit.Binding{k.Search, k.Filter, k.Refresh, k.Help, k.Quit}},
		{
			Title:    "Gist",
			Bindings: []tuikit.Binding{k.Open, k.CopyContent, k.CopyURL, k.Edit, k.Select, k.Delete, k.Back},
		},
	}
}
