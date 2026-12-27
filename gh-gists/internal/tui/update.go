package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ensureListCursorVisible()
		return m, nil

	case tuikit.SpinnerTickMsg:
		if msg.Tag != m.spinnerTag || !m.anySpinnerActive() {
			return m, nil
		}
		m.spinnerFrame = (m.spinnerFrame + 1) % len(tuikit.SpinnerFrames)
		tag := m.spinnerTag
		return m, m.opts.Tick(tuikit.SpinnerFPS, func(time.Time) tea.Msg {
			return tuikit.SpinnerTickMsg{Tag: tag}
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
		m.invalidatePreviewLines()
		m.applyFilter()
		m.clampCursor()
		return m, m.ensureFocusedDetailCmd()

	case gistDetailLoadedMsg:
		delete(m.detailLoading, msg.id)
		if msg.err != nil {
			m.detailErr[msg.id] = msg.err
			if msg.editedFrom != nil {
				return m, m.setStatus("reload after edit failed: "+msg.err.Error(), true)
			}
			return m, nil
		}
		delete(m.detailErr, msg.id)
		m.detailCache[msg.id] = msg.gist
		m.invalidatePreviewLines(msg.id)
		if msg.editedFrom != nil {
			if msg.gist.UpdatedAt.After(*msg.editedFrom) {
				return m, m.setStatus("Updated gist "+msg.id+".", false)
			}
			return m, m.setStatus("No changes to gist "+msg.id+".", false)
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
		editedFrom := m.knownUpdatedAt(msg.gistID)
		delete(m.detailCache, msg.gistID)
		delete(m.detailErr, msg.gistID)
		m.invalidatePreviewLines(msg.gistID)
		m.loading = true
		return m, tea.Batch(
			m.restartSpinner(),
			m.loadGistsCmd(),
			m.loadDetailAfterEditCmd(msg.gistID, &editedFrom),
		)

	case deleteDoneMsg:
		m.deleting = false
		for _, id := range msg.deleted {
			delete(m.selected, id)
			delete(m.detailCache, id)
			delete(m.detailErr, id)
		}
		m.invalidatePreviewLines(msg.deleted...)
		m.app.Invalidate()
		m.loading = true
		statusCmd := m.setStatus(formatDeleteSummary(msg.deleted, msg.failed), len(msg.failed) > 0)
		return m, tea.Batch(statusCmd, m.restartSpinner(), m.loadGistsCmd())

	case tea.KeyPressMsg:
		return m.handleKey(msg)

	case tea.PasteMsg:
		return m.handlePaste(msg)

	case tea.MouseWheelMsg:
		return m.handleWheel(msg)

	case tea.MouseClickMsg:
		return m.handleClick(msg)
	}
	return m, nil
}
