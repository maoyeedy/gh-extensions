package tui

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

// nextReq numbers every request so an older answer can be dropped.
func (m *model) nextReq() int {
	m.reqSeq++
	return m.reqSeq
}

func (m model) loadGistsCmdAt(seq int) tea.Cmd {
	return func() tea.Msg {
		gists, err := m.app.ListGists(m.ctx)
		return gistsLoadedMsg{seq: seq, gists: gists, err: err}
	}
}

func (m *model) startListLoad() tea.Cmd {
	seq := m.nextReq()
	m.listSeq = seq
	return m.loadGistsCmdAt(seq)
}

func (m *model) loadGistsCmd() tea.Cmd { return m.startListLoad() }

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

func (m *model) loadDetailAfterEditCmd(id string, edit *editReq) tea.Cmd {
	m.detailLoading[id] = true
	seq := m.nextReq()
	m.detailSeq[id] = seq
	if edit != nil {
		edit.seq = seq
	}
	return tea.Batch(m.spin.Tick, func() tea.Msg {
		gist, err := m.app.GetGist(m.ctx, id)
		return gistDetailLoadedMsg{seq: seq, id: id, gist: gist, err: err, edit: edit}
	})
}

// gistContent fingerprints what an edit can change, leaving timestamps out so
// a write shown in the same second still counts.
func gistContent(g domain.GistRow) string {
	var b strings.Builder
	b.WriteString(g.Description)
	b.WriteByte(0)
	b.WriteString(strconv.FormatBool(g.Public))
	for _, f := range g.Files {
		b.WriteByte(0)
		b.WriteString(f.Filename)
		b.WriteByte(1)
		b.WriteString(f.Language)
		b.WriteByte(1)
		b.WriteString(strconv.FormatBool(f.Truncated))
		b.WriteByte(1)
		b.WriteString(strconv.FormatInt(f.Size, 10))
		b.WriteByte(1)
		b.WriteString(f.Content)
	}
	return b.String()
}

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
	clear(m.detailSeq)
	m.invalidatePreviewLines()
	m.loading = true
	m.err = nil
	listCmd := m.startListLoad()
	return m, tea.Batch(m.spin.Tick, listCmd)
}

func (m model) triggerCopyURL() (tea.Model, tea.Cmd) {
	g, ok := m.focusedGist()
	if !ok {
		return m, m.setStatus("No gist selected", true)
	}
	if g.HTMLURL == "" {
		return m, m.setStatus("This gist has no URL", true)
	}
	return m, tuikit.Copy(m.opts.CopyClipboard, g.HTMLURL, "URL")
}

func (m model) triggerOpenBrowser() (tea.Model, tea.Cmd) {
	g, ok := m.focusedGist()
	if !ok {
		return m, m.setStatus("No gist selected", true)
	}
	if m.opening {
		return m, m.setStatus("The browser is already opening", false)
	}
	if g.HTMLURL == "" {
		return m, m.setStatus("This gist has no URL", true)
	}
	if m.opts.OpenBrowser == nil {
		return m, m.setStatus("Could not open the browser", true)
	}
	fn, url := m.opts.OpenBrowser, g.HTMLURL
	m.opening = true
	return m, tea.Batch(m.setStatus("Opening in browser...", false), func() tea.Msg {
		return openBrowserDoneMsg{err: fn(url)}
	})
}

func (m model) triggerEdit() (tea.Model, tea.Cmd) {
	g, ok := m.focusedGist()
	if !ok {
		return m, m.setStatus("No gist selected", true)
	}
	if len(g.Files) == 0 {
		return m, m.setStatus("This gist has no files", true)
	}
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
	if m.deleting {
		return m, m.setStatus("Still deleting", true)
	}
	if len(m.selected) > 0 {
		ids := m.selectedIDsInOrder()
		m.modal = newDeleteConfirmModal(ids, "", m.hiddenSelectedCount())
		return m, nil
	}
	g, ok := m.focusedGist()
	if !ok {
		return m, m.setStatus("No gist selected", true)
	}
	m.modal = newDeleteConfirmModal([]string{g.ID}, cleanSingleLine(g.DisplayTitle()), 0)
	return m, nil
}

func (m model) executeDelete(ids []string, bulk bool) (tea.Model, tea.Cmd) {
	if len(ids) == 0 {
		return m, nil
	}
	if m.deleting {
		return m, m.setStatus("Still deleting", true)
	}
	m.deleting = true
	return m, tea.Batch(m.spin.Tick, func() tea.Msg {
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

func gistCount(n int) string {
	if n == 1 {
		return "1 gist"
	}
	return strconv.Itoa(n) + " gists"
}

func formatDeleteSummary(deleted []string, failed map[string]error) string {
	if len(failed) == 0 {
		return "Deleted " + gistCount(len(deleted))
	}
	reason := failed[slices.Min(slices.Collect(maps.Keys(failed)))].Error()
	if len(deleted) == 0 {
		return "Could not delete " + gistCount(len(failed)) + ": " + reason
	}
	return fmt.Sprintf("Deleted %d, could not delete %d: %s", len(deleted), len(failed), reason)
}
