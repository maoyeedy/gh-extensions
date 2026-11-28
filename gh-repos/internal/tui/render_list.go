package tui

import (
	"fmt"
	"strings"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/app"
)

const (
	paneRuleGlyph   = "\u2500"
	focusGlyph      = "\u25b8"
	minListVisWidth = 34
)

func (m model) renderListPane(width, height int) string {
	var lines []string

	titleText := fmt.Sprintf("Repos (%d)", len(m.filtered))
	var baseTitle string
	if m.activePane == paneList {
		baseTitle = stylePaneTitleFocused.Render(focusGlyph + " " + titleText)
	} else {
		baseTitle = stylePaneTitleDim.Render("  " + titleText)
	}
	chip := m.listTitleChip()
	spin := ""
	if m.loading || m.deleting {
		spin = " " + stylePaneSubtitle.Render(spinnerFrames[m.spinnerFrame])
	}
	title := baseTitle + spin
	if chip != "" {
		withChip := baseTitle + " " + chip + spin
		if lipgloss.Width(stripANSI(withChip)) <= width {
			title = withChip
		}
	}
	if lipgloss.Width(stripANSI(title)) > width && width > 0 {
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
	case m.loading && len(m.repos) == 0:
		lines = append(lines, styleEmptyState.Render("Loading repos..."))
	case len(m.filtered) == 0:
		msg := "No repos found."
		switch {
		case m.searchQuery != "":
			msg = fmt.Sprintf("No matches for %q.", m.searchQuery)
		case m.filterMode != app.FilterAll:
			msg = fmt.Sprintf("No %s repos.", m.filterMode.Label())
		}
		lines = append(lines, styleEmptyState.Render(truncateToWidth(msg, width)))
	default:
		start := m.listOffset
		end := min(len(m.filtered), m.listOffset+bodyH)
		visColW := 7
		for i := start; i < end; i++ {
			if w := len(m.filtered[i].EffectiveVisibility()); w > visColW {
				visColW = w
			}
		}
		showVis := width >= minListVisWidth
		for i := start; i < end; i++ {
			lines = append(lines, m.renderListRow(i, width, visColW, showVis))
		}
	}

	for len(lines) < height {
		lines = append(lines, "")
	}
	return strings.Join(lines[:height], "\n")
}

func (m model) listTitleChip() string {
	if len(m.selected) > 0 {
		return styleChecked.Render(fmt.Sprintf("[%d selected]", len(m.selected)))
	}
	if m.sortKey != sortPushed {
		return stylePaneSubtitle.Render("sort: " + m.sortKey.Label())
	}
	return ""
}

func (m model) renderListRow(idx, width, visColW int, showVis bool) string {
	r := m.filtered[idx]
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
	if _, ok := m.selected[r.FullName]; ok {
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

	prefixW := lipgloss.Width(stripANSI(prefix)) + lipgloss.Width(stripANSI(check))
	if !showVis {
		title := truncateToWidth(r.DisplayTitle(), max(1, width-prefixW))
		return prefix + check + renderTitle(title)
	}

	visLabel := r.EffectiveVisibility()
	paddedVis := fmt.Sprintf("%-*s", visColW, visLabel)
	var rightCore string
	if visLabel == "public" {
		rightCore = styleRowPublic.Render(paddedVis)
	} else {
		rightCore = styleRowPrivate.Render(paddedVis)
	}

	rightW := lipgloss.Width(stripANSI(rightCore))
	nameBudget := width - prefixW - rightW - 1
	if nameBudget < 8 {
		// Drop visibility cleanly on very narrow widths so names stay readable.
		title := truncateToWidth(r.DisplayTitle(), max(1, width-prefixW))
		return prefix + check + renderTitle(title)
	}

	title := truncateToWidth(r.DisplayTitle(), nameBudget)
	gap := max(1, width-prefixW-lipgloss.Width(stripANSI(title))-rightW)
	return prefix + check + renderTitle(title) + strings.Repeat(" ", gap) + rightCore
}
