package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ensureListCursorVisible()
		return m, nil

	case spinnerTickMsg:
		if msg.tag != m.spinnerTag || !m.anySpinnerActive() {
			return m, nil
		}
		m.spinnerFrame = (m.spinnerFrame + 1) % len(spinnerFrames)
		tag := m.spinnerTag
		return m, m.opts.Tick(spinnerFPS, func(time.Time) tea.Msg {
			return spinnerTickMsg{tag: tag}
		})

	case statusExpiredMsg:
		if msg.seq == m.statusSeq {
			m.statusMsg = ""
			m.statusIsErr = false
		}
		return m, nil

	case reposLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.err = nil
		m.repos = msg.repos
		m.applyFilterAndSort()
		m.clampCursor()
		return m, m.ensureFocusedDetailCmd()

	case repoDetailLoadedMsg:
		delete(m.detailLoading, msg.fullName)
		if msg.err != nil {
			m.detailErr[msg.fullName] = msg.err
			return m, nil
		}
		delete(m.detailErr, msg.fullName)
		m.detailCache[msg.fullName] = msg.detail
		if r, ok := m.focusedRepo(); ok && r.FullName == msg.fullName {
			m.previewOffset = 0
			if (m.fullscreen || m.hasPreFullscreenTab) && msg.detail.ReadmeContent != "" {
				m.previewTab = tabReadme
			} else {
				m.previewTab = tabFiles
			}
		}
		return m, nil

	case openBrowserDoneMsg:
		if msg.err != nil {
			return m, m.setStatus(msg.err.Error(), true)
		}
		return m, nil

	case deleteDoneMsg:
		m.deleting = false
		for _, fullName := range msg.deleted {
			delete(m.selected, fullName)
			delete(m.detailCache, fullName)
			delete(m.detailErr, fullName)
		}
		m.app.Invalidate()
		m.loading = true
		statusCmd := m.setStatus(formatDeleteSummary(msg.deleted, msg.failed), len(msg.failed) > 0)
		return m, tea.Batch(statusCmd, m.restartSpinner(), m.loadReposCmd())

	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}
