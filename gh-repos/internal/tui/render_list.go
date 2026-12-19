package tui

import (
	"fmt"
	"strconv"
	"strings"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/app"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

const minListVisWidth = 34

func (m model) renderListPane(width, height int) string {
	var lines []string

	titleText := "Repos (" + strconv.Itoa(len(m.filtered)) + ")"
	var baseTitle string
	if m.activePane == paneList {
		baseTitle = stylePaneTitleFocused.Render(tuikit.FocusGlyph + " " + titleText)
	} else {
		baseTitle = stylePaneTitleDim.Render("  " + titleText)
	}
	chip := m.listTitleChip()
	spin := ""
	if m.loading {
		spin = " " + stylePaneSubtitle.Render(tuikit.SpinnerFrames[m.spinnerFrame])
	}
	title := baseTitle + spin
	if chip != "" {
		withChip := baseTitle + " " + chip + spin
		if lipgloss.Width(withChip) <= width {
			title = withChip
		}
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
		lines = append(lines, styleEmptyState.Render(tuikit.TruncateToWidth(msg, width)))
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
	if m.sortKey != sortPushed {
		return stylePaneSubtitle.Render("sort: " + m.sortKey.Label())
	}
	return ""
}

func (m model) renderListRow(idx, width, visColW int, showVis bool) string {
	r := m.filtered[idx]
	focused := idx == m.listCursor

	prefix := "  "
	// The unfocused prefix is the literal "  " (2 cells); only the cursor
	// row's styled prefix needs a measurement.
	prefixW := 2
	if focused {
		if m.activePane == paneList {
			prefix = styleCursorActive.Render("> ")
		} else {
			prefix = styleCursorInactive.Render("> ")
		}
		prefixW = lipgloss.Width(prefix)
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

	if !showVis {
		title := tuikit.TruncateToWidth(r.DisplayTitle(), max(1, width-prefixW))
		return prefix + renderTitle(title)
	}

	visLabel := r.EffectiveVisibility()
	// visColW is the max byte length of the visible labels and GitHub
	// visibility values are ASCII, so byte padding matches fmt's %-*s.
	paddedVis := visLabel + strings.Repeat(" ", visColW-len(visLabel))
	var rightCore string
	if visLabel == "public" {
		rightCore = styleRowPublic.Render(paddedVis)
	} else {
		rightCore = styleRowPrivate.Render(paddedVis)
	}

	rightW := lipgloss.Width(rightCore)
	nameBudget := width - prefixW - rightW - 1
	if nameBudget < 8 {
		// Drop visibility cleanly on very narrow widths so names stay readable.
		title := tuikit.TruncateToWidth(r.DisplayTitle(), max(1, width-prefixW))
		return prefix + renderTitle(title)
	}

	title := tuikit.TruncateToWidth(r.DisplayTitle(), nameBudget)
	gap := max(1, width-prefixW-lipgloss.Width(title)-rightW)
	return prefix + renderTitle(title) + strings.Repeat(" ", gap) + rightCore
}
