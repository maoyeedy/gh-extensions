package tui

type helpGroup struct {
	title    string
	bindings []binding
}

type keyMap struct {
	Up       binding
	Down     binding
	Left     binding
	Right    binding
	PgUp     binding
	PgDn     binding
	Home     binding
	End      binding
	NextFile binding
	PrevFile binding
	Enter    binding
	Back     binding
	Search   binding
	Select   binding
	Filter   binding
	Edit     binding
	Open     binding
	CopyURL  binding
	Delete   binding
	Refresh  binding
	Help     binding
	Quit     binding
}

var keys = keyMap{
	Up:       newBinding([]string{"up", "k"}, "up/k", "up", "move up"),
	Down:     newBinding([]string{"down", "j"}, "down/j", "down", "move down"),
	Left:     newBinding([]string{"left"}, "left", "list", "focus list"),
	Right:    newBinding([]string{"right"}, "right", "files", "focus preview"),
	PgUp:     newBinding([]string{"pgup"}, "pgup", "pgup", "page up"),
	PgDn:     newBinding([]string{"pgdown"}, "pgdn", "pgdn", "page down"),
	Home:     newBinding([]string{"home"}, "home", "top", "top"),
	End:      newBinding([]string{"end"}, "end", "bottom", "bottom"),
	NextFile: newBinding([]string{"tab"}, "tab", "file", "next file tab"),
	PrevFile: newBinding([]string{"shift+tab"}, "shift+tab", "file", "previous file tab"),
	Enter:    newBinding([]string{"enter"}, "enter", "", "fullscreen preview"),
	Back:     newBinding([]string{"esc"}, "esc", "back", "back / clear"),
	Search:   newBinding([]string{"/"}, "/", "search", "search gists"),
	Select:   newBinding([]string{"space"}, "space", "select", "select gist (bulk)"),
	Filter:   newBinding([]string{"f"}, "f", "filter", "cycle filter"),
	Edit:     newBinding([]string{"e"}, "e", "edit", "edit active file"),
	Open:     newBinding([]string{"o"}, "o", "open", "open in browser"),
	CopyURL:  newBinding([]string{"ctrl+y"}, "ctrl+y", "copy", "copy gist url"),
	Delete:   newBinding([]string{"ctrl+d"}, "ctrl+d", "delete", "delete gist(s)"),
	Refresh:  newBinding([]string{"ctrl+r"}, "ctrl+r", "", "refresh gists"),
	Help:     newBinding([]string{"?"}, "?", "help", "toggle help"),
	Quit:     newBinding([]string{"ctrl+q", "ctrl+c"}, "ctrl+q", "quit", "quit"),
}

// helpGroups returns the action binding groups for the ? help overlay,
// omitting navigation keys to keep the overlay scannable.
func (k keyMap) helpGroups() []helpGroup {
	return []helpGroup{
		{
			title: "Global",
			bindings: []binding{
				k.Search, k.Filter, k.CopyURL, k.Edit, k.Open, k.Refresh, k.Help, k.Quit,
			},
		},
		{
			title: "Gists & Files",
			bindings: []binding{
				k.NextFile, k.PrevFile, k.Enter, k.Select, k.Delete, k.Back,
			},
		},
	}
}
