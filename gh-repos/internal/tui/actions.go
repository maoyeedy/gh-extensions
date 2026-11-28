package tui

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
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

func (m model) triggerDeletePrompt() (tea.Model, tea.Cmd) {
	if len(m.selected) > 0 {
		repos := m.selectedReposInOrder()
		m.modal = newDeleteConfirmModal(repos, true)
		return m, nil
	}
	r, ok := m.focusedRepo()
	if !ok {
		return m, nil
	}
	m.modal = newDeleteConfirmModal([]domain.RepoRow{r}, false)
	return m, nil
}

func (m model) selectedReposInOrder() []domain.RepoRow {
	var out []domain.RepoRow
	seen := make(map[string]struct{}, len(m.selected))
	for _, r := range m.repos {
		if _, ok := m.selected[r.FullName]; ok {
			out = append(out, r)
			seen[r.FullName] = struct{}{}
		}
	}
	if len(out) == len(m.selected) {
		return out
	}
	var extra []string
	for fullName := range m.selected {
		if _, ok := seen[fullName]; !ok {
			extra = append(extra, fullName)
		}
	}
	slices.Sort(extra)
	for _, fullName := range extra {
		owner, name, _ := splitFullName(fullName)
		out = append(out, domain.RepoRow{
			Owner:    owner,
			Name:     name,
			FullName: fullName,
		})
	}
	return out
}

func splitFullName(fullName string) (string, string, bool) {
	for i := range len(fullName) {
		if fullName[i] == '/' {
			return fullName[:i], fullName[i+1:], true
		}
	}
	return "", fullName, false
}

func (m model) executeDelete(repos []domain.RepoRow, bulk bool) (tea.Model, tea.Cmd) {
	if len(repos) == 0 {
		return m, nil
	}
	m.deleting = true
	return m, tea.Batch(m.restartSpinner(), func() tea.Msg {
		if !bulk && len(repos) == 1 {
			r := repos[0]
			if err := m.app.DeleteRepo(m.ctx, r.Owner, r.Name); err != nil {
				return deleteDoneMsg{failed: map[string]error{r.FullName: err}}
			}
			return deleteDoneMsg{deleted: []string{r.FullName}}
		}
		res := m.app.DeleteRepos(m.ctx, repos)
		return deleteDoneMsg{deleted: res.Succeeded, failed: res.Failed}
	})
}

func formatDeleteSummary(deleted []string, failed map[string]error) string {
	if len(failed) == 0 {
		if len(deleted) == 1 {
			return "Deleted " + deleted[0] + "."
		}
		return fmt.Sprintf("Deleted %d repositories.", len(deleted))
	}
	if len(deleted) == 0 {
		return fmt.Sprintf("Failed to delete %d repositor(ies).", len(failed))
	}
	return fmt.Sprintf("Deleted %d, failed %d repositor(ies).", len(deleted), len(failed))
}
