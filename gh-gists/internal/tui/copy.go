package tui

import (
	"strconv"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

// triggerCopyContent copies the source of the focused gist. A gist with
// several files asks which one, because files joined together cannot be used.
func (m model) triggerCopyContent() (tea.Model, tea.Cmd) {
	g, ok := m.focusedGist()
	switch {
	case !ok:
		return m, m.setStatus("No gist selected", true)
	case m.detailErr[g.ID] != nil:
		return m, m.setStatus("Could not copy content: "+m.detailErr[g.ID].Error(), true)
	case !m.hasCachedDetail(g.ID):
		return m, m.setStatus("Still loading this gist", true)
	case len(g.Files) == 0:
		return m, m.setStatus("This gist has no files", true)
	case len(g.Files) == 1:
		return m, m.copyFile(g.Files[0])
	}
	m.modal = m.newCopyFileModal(g.Files)
	return m, nil
}

// copyFile refuses a file GitHub sent only in part.
func (m *model) copyFile(file domain.GistFile) tea.Cmd {
	name := cleanSingleLine(file.Filename)
	if file.Truncated {
		return m.setStatus("Could not copy "+name+": it is over 1 MB", true)
	}
	return tuikit.Copy(m.opts.CopyClipboard, file.Content, name)
}

// newCopyFileModal opens the list of files under the button, or under the
// selected row when the button is not on screen.
func (m model) newCopyFileModal(files []domain.GistFile) *modal {
	items := make([]ui.MenuItem, len(files))
	for i, file := range files {
		items[i] = ui.MenuItem{ID: strconv.Itoa(i), Label: ui.Truncate(cleanSingleLine(file.Filename), 48)}
	}
	// Without the footer, whose hint answers to the same name as the button.
	f, lay := ui.NewFrame(m.w, m.h), m.layout()
	m.drawList(f, lay)
	m.drawDetails(f, lay)
	at, ok := f.Find("cmd:" + cmdCopyContent)
	if !ok {
		at, _ = f.Find("gist:" + strconv.Itoa(m.listCursor))
	}
	return &modal{
		kind:  modalCopyFile,
		files: files,
		menu:  ui.NewMenu(items, at.Min.X, at.Min.Y, m.w, m.h),
	}
}

func (m model) handleCopyFileKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "up", "k":
		m.modal.menu.Move(-1)
	case "down", "j":
		m.modal.menu.Move(1)
	case "enter":
		return m.pickCopyFile(m.modal.menu.Selected())
	case "esc", "q", keys.CopyContent.Help().Key:
		m.modal = nil
	}
	return m, nil
}

// pickCopyFile copies the file of a menu row. Anything else closes the menu.
func (m model) pickCopyFile(id string) (tea.Model, tea.Cmd) {
	files := m.modal.files
	m.modal = nil
	if i, err := strconv.Atoi(id); err == nil && i >= 0 && i < len(files) {
		return m, m.copyFile(files[i])
	}
	return m, nil
}
