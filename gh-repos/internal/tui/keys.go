package tui

type helpGroup struct {
	title    string
	bindings []binding
}

type keyMap struct {
	Up      binding
	Down    binding
	Left    binding
	Right   binding
	PgUp    binding
	PgDn    binding
	Home    binding
	End     binding
	NextTab binding
	PrevTab binding
	Enter   binding
	Back    binding
	Search  binding
	Select  binding
	Sort    binding
	Filter  binding
	Open    binding
	CopyURL binding
	Delete  binding
	Refresh binding
	Help    binding
	Quit    binding
}

var keys = keyMap{
	Up:      newBinding([]string{"up", "k"}, "up/k", "up", "move up"),
	Down:    newBinding([]string{"down", "j"}, "down/j", "down", "move down"),
	Left:    newBinding([]string{"left"}, "left", "list", "focus list"),
	Right:   newBinding([]string{"right"}, "right", "preview", "focus preview"),
	PgUp:    newBinding([]string{"pgup"}, "pgup", "pgup", "page up"),
	PgDn:    newBinding([]string{"pgdown"}, "pgdn", "pgdn", "page down"),
	Home:    newBinding([]string{"home"}, "home", "top", "top"),
	End:     newBinding([]string{"end"}, "end", "bottom", "bottom"),
	NextTab: newBinding([]string{"tab"}, "tab", "tab", "next tab"),
	PrevTab: newBinding([]string{"shift+tab"}, "shift+tab", "tab", "previous tab"),
	Enter:   newBinding([]string{"enter"}, "enter", "", "fullscreen preview"),
	Back:    newBinding([]string{"esc"}, "esc", "back", "back / clear"),
	Search:  newBinding([]string{"/"}, "/", "search", "search repos"),
	Select:  newBinding([]string{"space"}, "space", "select", "select repo (bulk)"),
	Sort:    newBinding([]string{"s"}, "s", "sort", "cycle sort order"),
	Filter:  newBinding([]string{"f"}, "f", "filter", "cycle filter"),
	Open:    newBinding([]string{"o"}, "o", "open", "open in browser"),
	CopyURL: newBinding([]string{"ctrl+y"}, "ctrl+y", "copy", "copy repo url"),
	Delete:  newBinding([]string{"ctrl+d"}, "ctrl+d", "delete", "delete repo(s)"),
	Refresh: newBinding([]string{"ctrl+r"}, "ctrl+r", "", "refresh repos"),
	Help:    newBinding([]string{"?"}, "?", "help", "toggle help"),
	Quit:    newBinding([]string{"ctrl+q", "ctrl+c"}, "ctrl+q", "quit", "quit"),
}

// helpGroups returns the action binding groups for the ? help overlay,
// omitting navigation keys to keep the overlay scannable.
func (k keyMap) helpGroups() []helpGroup {
	return []helpGroup{
		{
			title: "Global",
			bindings: []binding{
				k.Search, k.Sort, k.Filter, k.CopyURL, k.Open, k.Refresh, k.Help, k.Quit,
			},
		},
		{
			title: "Repos & Preview",
			bindings: []binding{
				k.NextTab, k.PrevTab, k.Enter, k.Select, k.Delete, k.Back,
			},
		},
	}
}
