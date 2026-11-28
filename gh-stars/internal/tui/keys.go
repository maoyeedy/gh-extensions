package tui

// helpGroup is a named group of key bindings for the full help view.
type helpGroup struct {
	title    string
	bindings []binding
}

type keyMap struct {
	Up      binding
	Down    binding
	PgUp    binding
	PgDn    binding
	Home    binding
	End     binding
	Enter   binding
	Back    binding
	Left    binding
	Right   binding
	Quit    binding
	Sort    binding
	Refresh binding
	Help    binding

	CopyURL binding
	Delete  binding
	Preview binding
	Search  binding
	Select  binding
}

var keys = keyMap{
	Up:      newBinding([]string{"up", "k"}, "up/k", "up", "move up"),
	Down:    newBinding([]string{"down", "j"}, "down/j", "down", "move down"),
	PgUp:    newBinding([]string{"pgup"}, "pgup", "pgup", "page up"),
	PgDn:    newBinding([]string{"pgdown"}, "pgdn", "pgdn", "page down"),
	Home:    newBinding([]string{"home"}, "home", "top", "top"),
	End:     newBinding([]string{"end"}, "end", "bottom", "bottom"),
	Enter:   newBinding([]string{"enter"}, "enter", "open", "open repos / browser"),
	Back:    newBinding([]string{"esc"}, "esc", "back", "clear / back"),
	Left:    newBinding([]string{"left"}, "left", "lists", "focus lists"),
	Right:   newBinding([]string{"right"}, "right", "repos", "focus repos"),
	Quit:    newBinding([]string{"ctrl+q", "ctrl+c"}, "ctrl+q", "quit", "quit"),
	Sort:    newBinding([]string{"s"}, "s", "sort", "cycle sort"),
	Refresh: newBinding([]string{"ctrl+r"}, "ctrl+r", "refresh", "refresh"),
	Help:    newBinding([]string{"?"}, "?", "help", "toggle help"),

	CopyURL: newBinding([]string{"ctrl+y"}, "ctrl+y", "copy", "copy url"),
	Delete:  newBinding([]string{"ctrl+d"}, "ctrl+d", "delete", "delete list / remove repo"),
	Preview: newBinding([]string{"p"}, "p", "details", "details"),
	Search:  newBinding([]string{"/"}, "/", "search", "search"),
	Select:  newBinding([]string{"space"}, "space", "select", "select repo (bulk)"),
}

// helpGroups returns the action binding groups for the ? help overlay,
// omitting navigation keys to keep the overlay scannable.
func (k keyMap) helpGroups() []helpGroup {
	return []helpGroup{
		{
			title: "Global",
			bindings: []binding{
				k.Search, k.Sort, k.Preview, k.CopyURL, k.Refresh, k.Help, k.Quit,
			},
		},
		{
			title: "Lists & Repos",
			bindings: []binding{
				k.Enter, k.Select, k.Delete, k.Back,
			},
		},
	}
}
