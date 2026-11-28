package tui

import (
	"fmt"
	"strings"
	"time"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/humanize"
)

const (
	paneRuleGlyph      = "\u2500"
	focusGlyph         = "\u25b8"
	visibilityColWidth = 6
	minListVisWidth    = 34
)

func (m model) renderListPane(width, height int) string {
	var lines []string

	titleText := fmt.Sprintf("Gists (%d)", len(m.filtered))
	var title string
	if m.activePane == paneList {
		title = stylePaneTitleFocused.Render(focusGlyph + " " + titleText)
	} else {
		title = stylePaneTitleDim.Render("  " + titleText)
	}
	if len(m.selected) > 0 {
		title += " " + styleChecked.Render(fmt.Sprintf("[%d selected]", len(m.selected)))
	}
	if m.loading || m.deleting {
		title += " " + stylePaneSubtitle.Render(spinnerFrames[m.spinnerFrame])
	}
	if lipgloss.Width(title) > width && width > 0 {
		title = lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(title)
	}
	lines = append(lines, title)

	if m.searchActive {
		prompt := styleSearchPrompt.Render("/ ") + m.searchQuery + "_"
		lines = append(lines, truncateToWidth(prompt, width))
	} else {
		lines = append(lines, styleSeparator.Render(strings.Repeat(paneRuleGlyph, max(1, width))))
	}

	bodyH := max(1, height-len(lines))

	switch {
	case m.err != nil:
		lines = append(lines, strings.Split(renderPaneError(m.err.Error(), width), "\n")...)
	case m.loading && len(m.gists) == 0:
		lines = append(lines, styleEmptyState.Render("Loading gists..."))
	case len(m.filtered) == 0:
		msg := "No gists found."
		if m.searchQuery != "" {
			msg = fmt.Sprintf("No matches for %q.", m.searchQuery)
		}
		lines = append(lines, styleEmptyState.Render(truncateToWidth(msg, width)))
	default:
		now := m.now()
		start := m.listOffset
		end := min(len(m.filtered), m.listOffset+bodyH)
		ageColW := 0
		for i := start; i < end; i++ {
			if w := lipgloss.Width(humanize.ShortAge(m.filtered[i].UpdatedAt, now)); w > ageColW {
				ageColW = w
			}
		}
		showVis := width >= minListVisWidth
		for i := start; i < end; i++ {
			lines = append(lines, m.renderListRow(i, width, ageColW, showVis, now))
		}
	}

	for len(lines) < height {
		lines = append(lines, "")
	}
	return strings.Join(lines[:height], "\n")
}

func (m model) renderListRow(idx, width, ageColW int, showVis bool, now time.Time) string {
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

	ageStr := fmt.Sprintf("%*s", ageColW, humanize.ShortAge(g.UpdatedAt, now))
	rightCore := styleRowMeta.Render(ageStr)
	if showVis {
		var vis string
		if g.Public {
			vis = styleRowPublic.Render(fmt.Sprintf("%-*s", visibilityColWidth, "public"))
		} else {
			vis = styleRowSecret.Render(fmt.Sprintf("%-*s", visibilityColWidth, "secret"))
		}
		rightCore += " " + vis
	}

	fileCountPart := ""
	if g.FileCount > 1 {
		fileCountPart = styleRowMeta.Render(fmt.Sprintf("%df", g.FileCount)) + " "
	}

	prefixW := lipgloss.Width(stripANSI(prefix)) + lipgloss.Width(stripANSI(check))
	rightStr := fileCountPart + rightCore
	rightW := lipgloss.Width(stripANSI(rightStr))
	nameBudget := width - prefixW - rightW - 1
	if nameBudget < 8 && fileCountPart != "" {
		rightStr = rightCore
		rightW = lipgloss.Width(stripANSI(rightStr))
		nameBudget = width - prefixW - rightW - 1
	}
	if nameBudget < 8 {
		// Drop metadata cleanly on very narrow widths so titles stay readable.
		title := truncateToWidth(g.DisplayTitle(), max(1, width-prefixW))
		return prefix + check + renderTitle(title)
	}

	title := truncateToWidth(g.DisplayTitle(), nameBudget)
	gap := max(1, width-prefixW-lipgloss.Width(stripANSI(title))-rightW)
	return prefix + check + renderTitle(title) + strings.Repeat(" ", gap) + rightStr
}
