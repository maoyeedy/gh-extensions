package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/app"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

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
	if notice, small := tuikit.TooSmallView(m.width, m.height); small {
		return notice
	}
	if m.modal != nil {
		mo := m.modal
		mo.height = m.height
		box := tuikit.RenderModalBox(m.width, func(innerW int) string {
			mo.width = innerW
			return mo.view(m.now())
		})
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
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
		body = tuikit.JoinPanes(leftPane, rightPane, g.leftWidth, contentH)
	}

	return m.renderHeader() + "\n" + body + "\n" + m.renderFooterView()
}

func (m model) renderHeader() string {
	if m.searchActive {
		// Keep the prompt and the "_" cursor visible: an over-budget query
		// keeps its typed tail behind "..." (docs/tui/layout.md).
		prompt := styleSearchPrompt.Render("/ ")
		budget := max(0, m.width-lipgloss.Width(prompt))
		return prompt + tuikit.TruncateToWidthTail(m.searchQuery+"_", budget)
	}
	left := styleAppTitle.Render("gh repos")
	if m.filterMode != app.FilterAll {
		left += "  " + stylePaneSubtitle.Render("filter: "+m.filterMode.Label())
	}
	if m.searchQuery != "" {
		left += "  " + stylePaneSubtitle.Render(fmt.Sprintf("search: %q", m.searchQuery))
	} else {
		left += "  " + stylePaneSubtitle.Render("/ search...")
	}
	return tuikit.TruncateToWidth(left, m.width)
}
