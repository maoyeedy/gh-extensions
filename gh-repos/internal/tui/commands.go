package tui

import "github.com/maoyeedy/gh-extensions/internal/tuikit"

type command struct {
	id    string
	label string
	keys  tuikit.Binding
}

const (
	cmdOpen    = "open"
	cmdCopyURL = "copy"
	cmdSearch  = "search"
	cmdFilter  = "filter"
	cmdSort    = "sort"
	cmdPreview = "details"
	cmdBack    = "back"
	cmdClear   = "search-clear"
	cmdDone    = "search-done"
	cmdRefresh = "refresh"
	cmdHelp    = "help"
	cmdQuit    = "quit"
)

var commands = []command{
	{id: cmdOpen, label: "Open", keys: keys.Open},
	{id: cmdCopyURL, label: "Copy URL", keys: keys.CopyURL},
	{id: cmdSearch, label: "Search repositories", keys: keys.Search},
	{id: cmdFilter, label: "Filter", keys: keys.Filter},
	{id: cmdSort, label: "Sort", keys: keys.Sort},
	{id: cmdPreview, label: "Details", keys: keys.Preview},
	{id: cmdRefresh, label: "Refresh", keys: keys.Refresh},
	{id: cmdHelp, label: "Help", keys: keys.Help},
	{id: cmdQuit, label: "Quit", keys: keys.Quit},
}

func lookup(id string) command {
	for _, c := range commands {
		if c.id == id {
			return c
		}
	}
	return command{}
}

func (m model) hints() []tuikit.Binding {
	if len(m.filtered) == 0 {
		return []tuikit.Binding{
			keys.Search.WithID(cmdSearch),
			keys.Refresh.WithID(cmdRefresh),
		}
	}
	if m.focus == paneDetail {
		return []tuikit.Binding{
			keys.Open.WithID(cmdOpen),
			keys.CopyURL.WithID(cmdCopyURL),
			keys.Back.WithID(cmdBack),
		}
	}
	return []tuikit.Binding{
		keys.Open.WithID(cmdOpen),
		keys.Search.WithID(cmdSearch),
		keys.Sort.WithID(cmdSort),
		keys.Filter.WithID(cmdFilter),
	}
}
