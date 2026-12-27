package tui

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
)

func (m model) loadGistsCmd() tea.Cmd {
	return func() tea.Msg {
		gists, err := m.app.ListGists(m.ctx)
		return gistsLoadedMsg{gists: gists, err: err}
	}
}

func (m *model) ensureFocusedDetailCmd() tea.Cmd {
	g, ok := m.focusedGist()
	if !ok {
		return nil
	}
	if _, cached := m.detailCache[g.ID]; cached {
		return nil
	}
	if m.detailLoading[g.ID] {
		return nil
	}
	return m.loadDetailCmd(g.ID)
}

func (m *model) loadDetailCmd(id string) tea.Cmd {
	return m.loadDetailAfterEditCmd(id, nil)
}

// loadDetailAfterEditCmd reloads a gist and carries its pre-edit update time,
// because gh exits 0 whether or not the editor changed anything.
func (m *model) loadDetailAfterEditCmd(id string, editedFrom *time.Time) tea.Cmd {
	m.detailLoading[id] = true
	return tea.Batch(m.restartSpinner(), func() tea.Msg {
		gist, err := m.app.GetGist(m.ctx, id)
		return gistDetailLoadedMsg{id: id, gist: gist, err: err, editedFrom: editedFrom}
	})
}

// knownUpdatedAt is the newest update time already loaded for a gist.
func (m model) knownUpdatedAt(id string) time.Time {
	at := m.detailCache[id].UpdatedAt
	for _, g := range m.gists {
		if g.ID == id && g.UpdatedAt.After(at) {
			at = g.UpdatedAt
		}
	}
	return at
}

func (m model) triggerRefresh() (tea.Model, tea.Cmd) {
	m.app.Invalidate()
	clear(m.detailCache)
	clear(m.detailLoading)
	clear(m.detailErr)
	m.invalidatePreviewLines()
	m.loading = true
	m.err = nil
	return m, tea.Batch(m.restartSpinner(), m.loadGistsCmd())
}

func (m model) triggerCopyURL() (tea.Model, tea.Cmd) {
	g, ok := m.focusedGist()
	if !ok || g.HTMLURL == "" {
		return m, nil
	}
	if m.opts.CopyClipboard == nil {
		return m, m.setStatus("clipboard is not configured", true)
	}
	if err := m.opts.CopyClipboard(g.HTMLURL); err != nil {
		return m, m.setStatus(err.Error(), true)
	}
	return m, m.setStatus("Copied gist URL.", false)
}

func (m model) triggerOpenBrowser() (tea.Model, tea.Cmd) {
	g, ok := m.focusedGist()
	if !ok || g.HTMLURL == "" {
		return m, nil
	}
	if m.opts.OpenBrowser == nil {
		return m, m.setStatus("browser launcher is not configured", true)
	}
	openFn := m.opts.OpenBrowser
	url := g.HTMLURL
	return m, func() tea.Msg {
		return openBrowserDoneMsg{err: openFn(url)}
	}
}

func (m model) triggerEdit() (tea.Model, tea.Cmd) {
	g, ok := m.focusedGist()
	if !ok {
		return m, nil
	}
	if len(g.Files) == 0 {
		return m, nil
	}
	// One file: edit it directly. Several: let gh prompt for which one.
	filename := ""
	if len(g.Files) == 1 {
		filename = g.Files[0].Filename
	}
	cmd := m.editCmd(g.ID, filename)
	gistID := g.ID
	return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
		return editDoneMsg{gistID: gistID, err: err}
	})
}

func (m model) triggerDeletePrompt() (tea.Model, tea.Cmd) {
	if len(m.selected) > 0 {
		ids := m.selectedIDsInOrder()
		m.modal = newDeleteConfirmModal(ids, "", true, m.hiddenSelectedCount())
		return m, nil
	}
	g, ok := m.focusedGist()
	if !ok {
		return m, nil
	}
	m.modal = newDeleteConfirmModal([]string{g.ID}, g.DisplayTitle(), false, 0)
	return m, nil
}

func (m model) executeDelete(ids []string, bulk bool) (tea.Model, tea.Cmd) {
	if len(ids) == 0 {
		return m, nil
	}
	m.deleting = true
	return m, tea.Batch(m.restartSpinner(), func() tea.Msg {
		if !bulk && len(ids) == 1 {
			if err := m.app.DeleteGist(m.ctx, ids[0]); err != nil {
				return deleteDoneMsg{failed: map[string]error{ids[0]: err}}
			}
			return deleteDoneMsg{deleted: []string{ids[0]}}
		}
		res := m.app.DeleteGists(m.ctx, ids)
		return deleteDoneMsg{deleted: res.Succeeded, failed: res.Failed}
	})
}

func formatDeleteSummary(deleted []string, failed map[string]error) string {
	if len(failed) == 0 {
		if len(deleted) == 1 {
			return "Deleted gist " + deleted[0] + "."
		}
		return fmt.Sprintf("Deleted %d gists.", len(deleted))
	}
	if len(deleted) == 0 {
		return fmt.Sprintf("Failed to delete %d gist(s).", len(failed))
	}
	return fmt.Sprintf("Deleted %d, failed %d gist(s).", len(deleted), len(failed))
}
