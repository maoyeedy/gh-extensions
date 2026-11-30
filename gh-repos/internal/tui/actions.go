package tui

import (
	tea "charm.land/bubbletea/v2"
)

func (m model) loadReposCmd() tea.Cmd {
	return func() tea.Msg {
		repos, err := m.app.ListRepos(m.ctx)
		return reposLoadedMsg{repos: repos, err: err}
	}
}

func (m *model) ensureFocusedDetailCmd() tea.Cmd {
	r, ok := m.focusedRepo()
	if !ok {
		return nil
	}
	if _, cached := m.detailCache[r.FullName]; cached {
		return nil
	}
	if m.detailLoading[r.FullName] {
		return nil
	}
	return m.loadDetailCmd(r.Owner, r.Name, r.FullName)
}

func (m *model) loadDetailCmd(owner, name, fullName string) tea.Cmd {
	m.detailLoading[fullName] = true
	return tea.Batch(m.restartSpinner(), func() tea.Msg {
		detail, err := m.app.GetRepoDetail(m.ctx, owner, name)
		return repoDetailLoadedMsg{fullName: fullName, detail: detail, err: err}
	})
}

func (m model) triggerRefresh() (tea.Model, tea.Cmd) {
	m.app.Invalidate()
	clear(m.detailCache)
	clear(m.detailLoading)
	clear(m.detailErr)
	m.loading = true
	m.err = nil
	return m, tea.Batch(m.restartSpinner(), m.loadReposCmd())
}

func (m model) triggerCopyURL() (tea.Model, tea.Cmd) {
	r, ok := m.focusedRepo()
	if !ok || r.HTMLURL == "" {
		return m, nil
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
	if !ok || r.HTMLURL == "" {
		return m, nil
	}
	if m.opts.OpenBrowser == nil {
		return m, m.setStatus("browser launcher is not configured", true)
	}
	openFn := m.opts.OpenBrowser
	url := r.HTMLURL
	return m, func() tea.Msg {
		return openBrowserDoneMsg{err: openFn(url)}
	}
}

// openRepoDetails shows the focused repo's metadata in a modal; it reads from
// the loaded row, so no detail fetch is triggered.
func (m model) openRepoDetails() (tea.Model, tea.Cmd) {
	r, ok := m.focusedRepo()
	if !ok {
		return m, nil
	}
	m.modal = newRepoDetailModal(r)
	return m, nil
}
