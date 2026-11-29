package tui

import (
	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

func (m model) View() tea.View {
	content := m.renderContent()
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func (m model) renderContent() string {
	if notice, small := tuikit.TooSmallView(m.width, m.height); small {
		return notice
	}
	if m.modal != nil {
		box := m.renderModalBox()
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
	}
	return m.renderLayout()
}

func (m model) renderModalBox() string {
	mo := m.modal
	mo.height = m.height
	return tuikit.RenderModalBox(m.width, func(innerW int) string {
		mo.width = innerW
		return mo.view(m.now())
	})
}

func (m model) renderLayout() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	contentH := m.height - 2

	g := calcPaneGeometry(m.width)
	var body string
	if g.singlePane {
		if m.activePane == paneList {
			body = m.renderListPane(m.width, contentH)
		} else {
			body = m.renderRepoPane(m.width, contentH)
		}
	} else {
		leftPane := m.renderListPane(g.leftWidth, contentH)
		rightPane := m.renderRepoPane(g.detailWidth, contentH)
		body = tuikit.JoinPanes(leftPane, rightPane, g.leftWidth, contentH)
	}

	footer := renderFooter(
		m.activePane,
		m.listSearchActive,
		m.repoSearchActive,
		m.selected,
		m.statusMsg,
		m.statusIsErr,
		m.statusExpiry,
		m.now(),
		m.width,
	)
	return m.renderHeader() + "\n" + body + "\n" + footer
}
