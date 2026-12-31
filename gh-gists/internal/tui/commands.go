package tui

import "github.com/maoyeedy/gh-extensions/internal/tuikit"

type command struct {
	id    string
	label string
	hint  string
	keys  tuikit.Binding
}

const (
	cmdOpen    = "open"
	cmdCopyURL = "copy"
	cmdEdit    = "edit"
	cmdDelete  = "delete"
	cmdSearch  = "search"
	cmdFilter  = "filter"
	cmdSelect  = "select"
	cmdBack    = "back"
	cmdClear   = "search-clear"
	cmdDone    = "search-done"
	cmdRefresh = "refresh"
	cmdHelp    = "help"
	cmdQuit    = "quit"
)

var commands = []command{
	{id: cmdOpen, label: "Open", hint: "open", keys: keys.Open},
	{id: cmdCopyURL, label: "Copy URL", hint: "copy", keys: keys.CopyURL},
	{id: cmdEdit, label: "Edit", hint: "edit", keys: keys.Edit},
	{id: cmdDelete, label: "Delete", hint: "delete", keys: keys.Delete},
	{id: cmdSearch, label: "Search gists", hint: "search", keys: keys.Search},
	{id: cmdFilter, label: "Filter", hint: "filter", keys: keys.Filter},
	{id: cmdSelect, label: "Select", hint: "select", keys: keys.Select},
	{id: cmdRefresh, label: "Refresh", hint: "refresh", keys: keys.Refresh},
	{id: cmdHelp, label: "Help", hint: "help", keys: keys.Help},
	{id: cmdQuit, label: "Quit", hint: "quit", keys: keys.Quit},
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
			keys.Filter.WithID(cmdFilter),
			keys.Refresh.WithID(cmdRefresh),
		}
	}
	if len(m.selected) > 0 {
		return []tuikit.Binding{
			keys.Delete.WithID(cmdDelete),
			keys.Select.WithID(cmdSelect),
			keys.Back.WithID(cmdBack),
		}
	}
	if m.focus == paneDetail {
		return []tuikit.Binding{
			keys.Open.WithID(cmdOpen),
			keys.Edit.WithID(cmdEdit),
			keys.CopyURL.WithID(cmdCopyURL),
			keys.Back.WithID(cmdBack),
		}
	}
	return []tuikit.Binding{
		keys.Open.WithID(cmdOpen),
		keys.Search.WithID(cmdSearch),
		keys.Filter.WithID(cmdFilter),
		keys.Select.WithID(cmdSelect),
	}
}
