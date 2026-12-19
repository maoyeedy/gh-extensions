package tui

import (
	"fmt"
	"strings"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/app"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

const (
	visibilityColWidth = 6
	minListVisWidth    = 34
)

func (m model) renderListPane(width, height int) string {
	var lines []string

	titleText := fmt.Sprintf("Gists (%d)", len(m.filtered))
	var title string
	if m.activePane == paneList {
		title = stylePaneTitleFocused.Render(tuikit.FocusGlyph + " " + titleText)
	} else {
		title = stylePaneTitleDim.Render("  " + titleText)
	}
	if len(m.selected) > 0 {
		title += " " + styleChecked.Render(fmt.Sprintf("[%d selected]", len(m.selected)))
	}
	if m.loading || m.deleting {
		title += " " + stylePaneSubtitle.Render(tuikit.SpinnerFrames[m.spinnerFrame])
	}
	if lipgloss.Width(title) > width && width > 0 {
		title = lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(title)
	}
	lines = append(lines, title)

	if m.searchActive {
		// Keep the prompt and the "_" cursor visible: an over-budget query
		// keeps its typed tail behind "..." (docs/tui/layout.md).
		prompt := styleSearchPrompt.Render("/ ")
		budget := max(0, width-lipgloss.Width(prompt))
		lines = append(lines, prompt+tuikit.TruncateToWidthTail(m.searchQuery+"_", budget))
	} else {
		lines = append(
			lines,
			styleSeparator.Render(strings.Repeat(tuikit.PaneRuleGlyph, max(1, width))),
		)
	}

	bodyH := max(1, height-len(lines))

	switch {
	case m.err != nil:
		lines = append(lines, strings.Split(tuikit.RenderPaneError(m.err.Error(), width), "\n")...)
	case m.loading && len(m.gists) == 0:
		lines = append(lines, styleEmptyState.Render("Loading gists..."))
	case len(m.filtered) == 0:
		msg := "No gists found."
		switch {
		case m.searchQuery != "":
			msg = fmt.Sprintf("No matches for %q.", m.searchQuery)
		case m.filterMode != app.FilterAll:
			msg = fmt.Sprintf("No %s gists.", m.filterMode.Label())
		}
		lines = append(lines, styleEmptyState.Render(tuikit.TruncateToWidth(msg, width)))
	default:
		start := m.listOffset
		end := min(len(m.filtered), m.listOffset+bodyH)
		showVis := width >= minListVisWidth
		rightW := 0
		if showVis {
			// Both visibility badges share one display width, so the
			// flush-right column width is loop-invariant: measure the plain
			// padded badge once per pane (lipgloss.Width ignores ANSI, so this
			// equals the styled badge width) instead of once per row.
			rightW = lipgloss.Width(padRight("public", visibilityColWidth))
		}
		for i := start; i < end; i++ {
			lines = append(lines, m.renderListRow(i, width, rightW, showVis))
		}
	}

	for len(lines) < height {
		lines = append(lines, "")
	}
	return strings.Join(lines[:height], "\n")
}

func (m model) renderListRow(idx, width, rightW int, showVis bool) string {
	g := m.filtered[idx]
	focused := idx == m.listCursor

	prefix := "  "
	if focused {
		if m.activePane == paneList {
			prefix = styleCursorActive.Render("> ")
		} else {
			prefix = styleCursorInactive.Render("> ")
		}
	}

	check := ""
	if _, ok := m.selected[g.ID]; ok {
		check = styleChecked.Render("[x]") + " "
	}

	renderTitle := func(text string) string {
		if focused {
			if m.activePane == paneList {
				return styleRowNameFocused.Render(text)
			}
			return styleRowNameSelectedDim.Render(text)
		}
		return styleRowName.Render(text)
	}

	prefixW := lipgloss.Width(prefix) + lipgloss.Width(check)
	if !showVis {
		title := tuikit.TruncateToWidth(g.DisplayTitle(), max(1, width-prefixW))
		return prefix + check + renderTitle(title)
	}

	var rightCore string
	if g.Public {
		rightCore = styleRowPublic.Render(padRight("public", visibilityColWidth))
	} else {
		rightCore = styleRowSecret.Render(padRight("secret", visibilityColWidth))
	}

	nameBudget := width - prefixW - rightW - 1
	if nameBudget < 8 {
		// Drop visibility cleanly on very narrow widths so titles stay readable.
		title := tuikit.TruncateToWidth(g.DisplayTitle(), max(1, width-prefixW))
		return prefix + check + renderTitle(title)
	}

	title := tuikit.TruncateToWidth(g.DisplayTitle(), nameBudget)
	gap := max(1, width-prefixW-lipgloss.Width(title)-rightW)
	return prefix + check + renderTitle(title) + strings.Repeat(" ", gap) + rightCore
}

// padRight pads s with trailing spaces up to width w cells, matching fmt's
// %-*s verb for ASCII text; it never truncates.
func padRight(s string, w int) string {
	if len(s) >= w {
		return s
	}
	return s + strings.Repeat(" ", w-len(s))
}
