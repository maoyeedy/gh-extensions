package tui

import (
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.cfg.colors.Handle(msg) {
		m.applyTheme()
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.fit()
	case tea.InterruptMsg:
		return m, tea.Quit
	case statusExpiredMsg:
		if msg.seq == m.statusSeq {
			m.statusMsg, m.statusIsErr = "", false
		}
	case spinner.TickMsg:
		if m.anySpinnerActive() {
			var cmd tea.Cmd
			m.spin, cmd = m.spin.Update(msg)
			return m, cmd
		}
	case reposLoadedMsg:
		if msg.seq != m.listSeq {
			return m, nil
		}
		m.loading = false
		if msg.err != nil {
			if len(m.repos) > 0 {
				return m, m.setStatus("Could not refresh: "+msg.err.Error(), true)
			}
			m.err = msg.err
			return m, nil
		}
		m.err = nil
		m.repos = msg.repos
		m.applyFilterAndSort()
		return m, m.ensureFocusedDetailCmd()
	case repoDetailLoadedMsg:
		if msg.seq != m.detailSeq[msg.fullName] {
			return m, nil
		}
		delete(m.detailLoading, msg.fullName)
		if msg.err != nil {
			m.detailErr[msg.fullName] = msg.err
			return m, nil
		}
		delete(m.detailErr, msg.fullName)
		m.detailCache[msg.fullName] = msg.detail
		clear(m.readmeCache)
		if r, ok := m.focusedRepo(); ok && r.FullName == msg.fullName {
			m.previewOffset = 0
		}
	case tuikit.CopiedMsg:
		return m, m.setStatus(msg.Status())
	case openBrowserDoneMsg:
		m.opening = false
		if msg.err != nil {
			return m, m.setStatus("Could not open the browser: "+msg.err.Error(), true)
		}
		if m.statusMsg == "Opening in browser..." || m.statusMsg == "The browser is already opening" {
			m.statusMsg = ""
		}
	case tea.KeyPressMsg:
		nm, cmd := m.handleKey(msg)
		return nm, cmd
	case tea.PasteMsg:
		return m.handlePaste(msg)
	case tea.MouseClickMsg:
		return m.handleClick(msg)
	case tea.MouseWheelMsg:
		return m.handleWheel(msg)
	case tea.MouseMotionMsg:
		m.handleHover(msg.X, msg.Y)
	}
	return m, nil
}
