package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/app"
)

const paneSeparatorGlyph = "\u2502"

func (m model) View() tea.View {
	content := m.renderContent()
	v := tea.NewView(content)
	v.AltScreen = true
	// Cell-motion mode is the smallest mode that reports the wheel; it lets the
	// wheel honour the OS lines-per-notch and the pane under the pointer.
	// shift+drag still selects text in the terminal.
	v.MouseMode = tea.MouseModeCellMotion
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
		return lipgloss.Place(
			m.width,
			m.height,
			lipgloss.Center,
			lipgloss.Center,
			m.renderModalBox(),
		)
	}
	return m.renderLayout()
}

func (m model) renderLayout() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	contentH := max(1, m.height-2)
	g := calcPaneGeometry(m.width)

	var body string
	if g.singlePane {
		if m.activePane == paneList {
			body = m.renderListPane(m.width, contentH)
		} else {
			body = m.renderPreviewPane(m.width, contentH)
		}
	} else {
		leftPane := m.renderListPane(g.leftWidth, contentH)
		rightPane := m.renderPreviewPane(g.detailWidth, contentH)
		separator := " " + styleSeparator.Render(paneSeparatorGlyph) + " "
		leftLines := strings.Split(leftPane, "\n")
		rightLines := strings.Split(rightPane, "\n")
		rows := make([]string, contentH)
		for i := range contentH {
			var l, r string
			if i < len(leftLines) {
				l = leftLines[i]
			}
			if i < len(rightLines) {
				r = rightLines[i]
			}
			rows[i] = padRight(l, g.leftWidth) + separator + r
		}
		body = strings.Join(rows, "\n")
	}

	return m.renderHeader() + "\n" + body + "\n" + m.renderFooterView()
}

func (m model) renderHeader() string {
	left := styleAppTitle.Render("gh gists")
	if m.filterMode != app.FilterAll {
		left += "  " + stylePaneSubtitle.Render("filter: "+m.filterMode.Label())
	}
	if !m.searchActive && m.searchQuery != "" {
		left += "  " + stylePaneSubtitle.Render(fmt.Sprintf("search: %q", m.searchQuery))
	}
	return truncateToWidth(left, m.width)
}
