package tui

import "github.com/maoyeedy/gh-extensions/internal/tuikit"

type command struct {
	id    string
	label string
	keys  tuikit.Binding
}

const (
	cmdOpen        = "open"
	cmdCopyContent = "copy-content"
	cmdCopyURL     = "copy"
	cmdEdit        = "edit"
	cmdDelete      = "delete"
	cmdSearch      = "search"
	cmdFilter      = "filter"
	cmdSelect      = "select"
	cmdBack        = "back"
	cmdClear       = "search-clear"
	cmdDone        = "search-done"
	cmdRefresh     = "refresh"
	cmdHelp        = "help"
	cmdQuit        = "quit"
)

var commands = []command{
	{id: cmdOpen, label: "Open", keys: keys.Open},
	{id: cmdCopyContent, label: "Copy content", keys: keys.CopyContent},
	{id: cmdCopyURL, label: "Copy URL", keys: keys.CopyURL},
	{id: cmdEdit, label: "Edit", keys: keys.Edit},
	{id: cmdDelete, label: "Delete", keys: keys.Delete},
	{id: cmdSearch, label: "Search gists", keys: keys.Search},
	{id: cmdFilter, label: "Filter", keys: keys.Filter},
	{id: cmdSelect, label: "Select", keys: keys.Select},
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
			keys.CopyContent.WithID(cmdCopyContent),
			keys.Edit.WithID(cmdEdit),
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
