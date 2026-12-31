package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

// nextReq numbers every request so an older answer can be dropped.
func (m *model) nextReq() int {
	m.reqSeq++
	return m.reqSeq
}

func (m model) loadReposCmdAt(seq int) tea.Cmd {
	return func() tea.Msg {
		repos, err := m.app.ListRepos(m.ctx)
		return reposLoadedMsg{seq: seq, repos: repos, err: err}
	}
}

func (m *model) startListLoad() tea.Cmd {
	seq := m.nextReq()
	m.listSeq = seq
	return m.loadReposCmdAt(seq)
}

func (m *model) loadReposCmd() tea.Cmd { return m.startListLoad() }

func (m *model) ensureFocusedDetailCmd() tea.Cmd {
	r, ok := m.focusedRepo()
	if !ok {
		return nil
	}
	if _, cached := m.detailCache[r.FullName]; cached || m.detailLoading[r.FullName] {
		return nil
	}
	m.detailLoading[r.FullName] = true
	seq := m.nextReq()
	m.detailSeq[r.FullName] = seq
	owner, name, full := r.Owner, r.Name, r.FullName
	return tea.Batch(m.spin.Tick, func() tea.Msg {
		d, err := m.app.GetRepoDetail(m.ctx, owner, name)
		return repoDetailLoadedMsg{seq: seq, fullName: full, detail: d, err: err}
	})
}

func (m model) triggerRefresh() (tea.Model, tea.Cmd) {
	m.app.Invalidate()
	clear(m.detailCache)
	clear(m.detailLoading)
	clear(m.detailErr)
	clear(m.detailSeq)
	m.loading = true
	m.err = nil
	listCmd := m.startListLoad()
	return m, tea.Batch(m.spin.Tick, listCmd)
}

func (m model) triggerCopyURL() (tea.Model, tea.Cmd) {
	r, ok := m.focusedRepo()
	if !ok {
		return m, m.setStatus("No repository selected.", true)
	}
	if r.HTMLURL == "" {
		return m, m.setStatus("This repository has no URL.", true)
	}
	if m.opts.CopyClipboard == nil {
		return m, m.setStatus("clipboard is not configured", true)
	}
	if err := m.opts.CopyClipboard(r.HTMLURL); err != nil {
		return m, m.setStatus(err.Error(), true)
	}
	return m, m.setStatus("Copied repo URL.", false)
}

func (m model) triggerOpenBrowser() (tea.Model, tea.Cmd) {
	r, ok := m.focusedRepo()
	if !ok {
		return m, m.setStatus("No repository selected.", true)
	}
	if m.opening {
		return m, m.setStatus("The browser is already opening.", false)
	}
	if r.HTMLURL == "" {
		return m, m.setStatus("This repository has no URL.", true)
	}
	if m.opts.OpenBrowser == nil {
		return m, m.setStatus("browser launcher is not configured", true)
	}
	fn, url := m.opts.OpenBrowser, r.HTMLURL
	m.opening = true
	return m, tea.Batch(m.setStatus("Opening in browser...", false), func() tea.Msg {
		return openBrowserDoneMsg{err: fn(url)}
	})
}

func (m model) openRepoDetails() (tea.Model, tea.Cmd) {
	r, ok := m.focusedRepo()
	if !ok {
		return m, nil
	}
	m.modal = &modal{kind: modalRepoDetail, repo: r}
	return m, nil
}

var _ = domain.RepoRow{}
