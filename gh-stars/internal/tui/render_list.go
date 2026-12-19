package tui

import (
	"strconv"
	"strings"
	"unicode/utf8"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

func (m model) renderListPane(w, h int) string {
	if h <= 0 {
		return ""
	}
	totalH := h
	out := make([]string, 0, totalH)

	// The count appears only once lists have loaded; during loading or on
	// error the title stays bare rather than claiming zero lists.
	out = append(
		out,
		paneTitle(
			"Lists",
			len(m.displayedLists),
			!m.listsLoading && m.err == nil,
			w,
			m.activePane == paneList,
			m.sortChip(paneList),
		),
	)
	h--
	if h <= 0 {
		return strings.Join(out, "\n")
	}

	if m.listSearchActive && m.activePane == paneList {
		// Build search bar with optional N/total count on the right.
		prefix := styleSearchPrompt.Render("/") + " "
		prefixW := lipgloss.Width(prefix)

		countStr := ""
		countW := 0
		// The search total spans the same universe the pane title counts:
		// the virtual Unlisted row plus the real lists.
		total := len(withVirtualLists(m.lists, m.unlistedRepoCount()))
		displayed := len(m.displayedLists)
		candidate := strconv.Itoa(displayed) + "/" + strconv.Itoa(total)
		candidateW := lipgloss.Width(candidate)
		// Show count only when at least 4 columns remain for the query after prefix + count + gap.
		if prefixW+4+2+candidateW <= w {
			countStr = stylePaneSubtitle.Render(candidate)
			countW = candidateW
		}

		// Remaining width for query display.
		queryBudget := w - prefixW - countW
		if countW > 0 {
			queryBudget -= 2 // gap between query and count
		}
		if queryBudget < 0 {
			queryBudget = 0
		}

		qDisplay := fitQueryDisplay(m.listSearchQuery, queryBudget)

		bar := prefix + qDisplay
		if countStr != "" {
			barW := lipgloss.Width(bar)
			gap := max(w-barW-countW, 1)
			bar = bar + strings.Repeat(" ", gap) + countStr
		}
		out = append(out, tuikit.PadRight(bar, w))
	} else {
		out = append(out, styleSeparator.Render(strings.Repeat(tuikit.PaneRuleGlyph, max(1, w))))
	}
	h--
	if h <= 0 {
		return strings.Join(out, "\n")
	}

	// A failed lists load is reported in place, keeping the frame (header,
	// footer, repo pane) alive and offering the refresh recovery key.
	if m.err != nil {
		out = append(out, strings.Split(tuikit.RenderPaneError(m.err.Error(), w), "\n")...)
		for len(out) < totalH {
			out = append(out, "")
		}
		return strings.Join(out, "\n")
	}

	if m.listsLoading && m.focusedList == nil {
		out = append(out, "loading "+tuikit.SpinnerFrames[m.spinnerFrame])
		for len(out) < totalH {
			out = append(out, "")
		}
		return strings.Join(out, "\n")
	}

	if len(m.displayedLists) == 0 {
		// displayedLists always holds at least the virtual Unlisted row
		// unless a search filtered everything out, so this is the
		// no-matches state; the query is always non-empty here.
		q := m.listSearchQuery
		if utf8.RuneCountInString(q) > 20 {
			q = string([]rune(q)[:20]) + "..."
		}
		out = append(out, styleEmptyState.Render("(no matches for \""+q+"\")"))
		for len(out) < totalH {
			out = append(out, "")
		}
		return strings.Join(out, "\n")
	}

	const cursorWidth = 2 // "> " or "  "
	start := m.listOffset
	if m.listCursor < start {
		start = m.listCursor
	} else if m.listCursor >= start+h {
		start = m.listCursor - h + 1
	}
	start = clampInt(start, 0, max(0, len(m.displayedLists)-h))
	end := min(start+h, len(m.displayedLists))

	// Convert to ListRow for rendering with pre-computed fields.
	listRows := make([]domain.ListRow, end-start)
	for j := 0; j < end-start; j++ {
		listRows[j] = listToRow(m.displayedLists[start+j])
	}

	for i, row := range listRows {
		cursor := "  "
		isCursor := start+i == m.listCursor

		countRaw := row.RepoCountStr
		countStyled := stylePaneSubtitle.Render(countRaw)
		countW := lipgloss.Width(countRaw)

		// Available for name: total - cursor - spacer(1) - count.
		maxNameW := max(w-cursorWidth-1-countW, 1)

		name := tuikit.TruncateToWidth(row.Name, maxNameW)

		if isCursor {
			cursor = "> "
			if m.activePane == paneList {
				name = styleCursorActive.Render(name)
			} else {
				name = styleCursorInactive.Render(name)
			}
		}

		rendered := cursor + name
		rowW := lipgloss.Width(rendered)
		space := max(w-rowW-countW, 1)
		out = append(out, rendered+strings.Repeat(" ", space)+countStyled)
	}
	for len(out) < totalH {
		out = append(out, "")
	}
	return strings.Join(out, "\n")
}

// fitQueryDisplay clips an over-budget search query for the search bar: it
// prepends "..." and keeps as much of the query's left end as fits the
// budget. Single pass -- the running width is tracked instead of
// re-measuring "..."+tail per rune, which is quadratic in the query length.
// For plain ASCII the result is exactly "..." plus the leading runes that
// fit; wide or combining runes that do not fit are skipped, as before.
func fitQueryDisplay(q string, budget int) string {
	if lipgloss.Width(q) <= budget {
		return q
	}
	var sb strings.Builder
	sb.WriteString("...")
	w := 3 // width of "..."
	for _, r := range q {
		rs := string(r)
		cw := lipgloss.Width(rs)
		if w+cw <= budget {
			sb.WriteString(rs)
			w += cw
		}
	}
	return sb.String()
}

// paneTitle renders a pane's title row: focusGlyph + bold cyan when focused,
// two spaces + faint otherwise, with an optional count and an optional
// right-aligned faint chip (sort or selection state) that is dropped when the
// two cannot share the row.
func paneTitle(label string, count int, countShown bool, w int, focused bool, chip string) string {
	title := label
	if countShown {
		title = label + " (" + strconv.Itoa(count) + ")"
	}
	var rendered string
	if focused {
		rendered = stylePaneTitleFocused.Render(
			tuikit.TruncateToWidth(tuikit.FocusGlyph+" "+title, w),
		)
	} else {
		rendered = stylePaneTitleDim.Render(tuikit.TruncateToWidth("  "+title, w))
	}
	if chip == "" {
		return tuikit.PadRight(rendered, w)
	}
	chipRendered := stylePaneSubtitle.Render(chip)
	chipW := lipgloss.Width(chip)
	if lipgloss.Width(rendered)+1+chipW > w {
		return tuikit.PadRight(rendered, w)
	}
	// Pad the title to w-chipW so the chip sits at the right edge with at
	// least one column of gap (guaranteed by the fit check above).
	return tuikit.PadRight(rendered, w-chipW) + chipRendered
}

// listToRow converts a domain.StarList to a domain.ListRow for rendering.
func listToRow(list domain.StarList) domain.ListRow {
	countStr := "-"
	if list.RepoCount >= 0 {
		countStr = strconv.Itoa(list.RepoCount)
	}
	return domain.ListRow{
		RepoCountStr: countStr,
		Name:         list.Name,
		ID:           list.ID,
		RepoCount:    list.RepoCount,
		URL:          list.URL,
	}
}
