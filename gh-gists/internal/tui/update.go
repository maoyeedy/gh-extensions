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

	case gistsLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.err = nil
		m.gists = msg.gists
		m.applyFilter()
		m.clampCursor()
		return m, m.ensureFocusedDetailCmd()

	case gistDetailLoadedMsg:
		delete(m.detailLoading, msg.id)
		if msg.err != nil {
			m.detailErr[msg.id] = msg.err
			return m, nil
		}
		delete(m.detailErr, msg.id)
		m.detailCache[msg.id] = msg.gist
		if g, ok := m.focusedGist(); ok && g.ID == msg.id {
			if m.activeFileIdx >= len(msg.gist.Files) {
				m.activeFileIdx = 0
				m.previewOffset = 0
			}
		}
		return m, nil

	case openBrowserDoneMsg:
		if msg.err != nil {
			return m, m.setStatus(msg.err.Error(), true)
		}
		return m, nil

	case editDoneMsg:
		if msg.err != nil {
			return m, m.setStatus("edit failed: "+msg.err.Error(), true)
		}
		m.app.Invalidate()
		delete(m.detailCache, msg.gistID)
		delete(m.detailErr, msg.gistID)
		m.loading = true
		statusCmd := m.setStatus("Updated gist "+msg.gistID+".", false)
		return m, tea.Batch(
			statusCmd,
			m.restartSpinner(),
			m.loadGistsCmd(),
			m.loadDetailCmd(msg.gistID),
		)

	case deleteDoneMsg:
		m.deleting = false
		for _, id := range msg.deleted {
			delete(m.selected, id)
			delete(m.detailCache, id)
			delete(m.detailErr, id)
		}
		m.app.Invalidate()
		m.loading = true
		statusCmd := m.setStatus(formatDeleteSummary(msg.deleted, msg.failed), len(msg.failed) > 0)
		return m, tea.Batch(statusCmd, m.restartSpinner(), m.loadGistsCmd())

	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}
