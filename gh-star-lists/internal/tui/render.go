package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
)

func (m model) View() tea.View {
	content := m.renderContent()
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func (m model) renderContent() string {
	if m.width > 0 && m.height > 0 && (m.width < minTermWidth || m.height < minTermHeight) {
		notice := styleEmptyState.Render(
			fmt.Sprintf("terminal too small (needs %dx%d)", minTermWidth, minTermHeight),
		)
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, notice)
	}
	if m.modal != nil {
		box := m.renderModalBox()
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
	}
	return m.renderLayout()
}

func (m model) renderLayout() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	contentH := m.height - 2

	g := calcPaneGeometry(m.width)
	if g.singlePane {
		var body string
		if m.activePane == paneList {
			body = m.renderListPane(m.width, contentH)
		} else {
			body = m.renderRepoPane(m.width, contentH)
		}
		return m.renderHeader() + "\n" + body + "\n" + renderFooter(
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
	}

	leftPane := m.renderListPane(g.leftWidth, contentH)
	rightPane := m.renderRepoPane(g.detailWidth, contentH)

	// A drawn vertical line (U+2502) with a 1-cell gutter on each side,
	// styled faint so it separates the panes without crowding data.
	separator := " " + styleSeparator.Render(paneSeparatorGlyph) + " "
	rows := make([]string, contentH)
	leftLines := strings.Split(leftPane, "\n")
	rightLines := strings.Split(rightPane, "\n")

	for i := 0; i < contentH; i++ {
		l := ""
		r := ""
		if i < len(leftLines) {
			l = leftLines[i]
		}
		if i < len(rightLines) {
			r = rightLines[i]
		}
		l = padRight(l, g.leftWidth)
		rows[i] = l + separator + r
	}

	header := m.renderHeader()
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
	body := strings.Join(rows, "\n")
	return header + "\n" + body + "\n" + footer
}

// paneSeparatorGlyph is the Unicode box-drawing vertical line (U+2502)
// drawn between the list and repo panes, mirroring starGlyph's escaped form.
const paneSeparatorGlyph = "\u2502"

func padRight(s string, width int) string {
	vis := lipgloss.Width(s)
	if vis > width {
		s = lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(s)
		vis = lipgloss.Width(s)
	}
	if vis == width {
		return s
	}
	return s + strings.Repeat(" ", width-vis)
}

func padLeft(s string, width int) string {
	vis := lipgloss.Width(s)
	if vis >= width {
		return s
	}
	return strings.Repeat(" ", width-vis) + s
}
