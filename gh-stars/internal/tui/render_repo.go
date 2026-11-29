package tui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

const (
	starGlyph = "\u2605"
	langWidth = 20
)

const (
	repoCursorW       = 2
	repoMarkerW       = 4
	repoStarWidth     = 6
	repoMinNameWithUX = 30
)

type repoFieldLayout struct {
	showStars  bool
	showLang   bool
	showBadges bool
	nameAvail  int
}

// calcRepoFieldLayout decides which repo columns fit at pane width w. Stars
// and language appear while the name column keeps a budget of
// repoMinNameWithUX, and hide before names would clip below it.
func calcRepoFieldLayout(w int, hasSel bool) repoFieldLayout {
	fixedW := repoCursorW
	if hasSel {
		fixedW += repoMarkerW
	}

	showStars := w-fixedW-repoStarWidth-2 >= repoMinNameWithUX
	if showStars {
		fixedW += repoStarWidth + 2
	}

	showLang := w-fixedW-langWidth-2 >= repoMinNameWithUX
	nameAvail := w - fixedW
	if showLang {
		nameAvail -= langWidth + 2
	}
	if nameAvail < 1 {
		nameAvail = 1
	}

	return repoFieldLayout{
		showStars:  showStars,
		showLang:   showLang,
		showBadges: nameAvail >= repoMinNameWithUX,
		nameAvail:  nameAvail,
	}
}

func (m model) renderRepoPane(w, h int) string {
	if h <= 0 {
		return ""
	}
	totalH := h
	out := make([]string, 0, totalH)

	// The count appears only when the pane has data; while loading or on
	// error the title stays bare rather than claiming zero repos.
	reposLoaded := false
	if e := m.repoPaneCacheEntry(); e != nil && e.state == repoCacheLoaded {
		reposLoaded = true
	}
	// Selection state outranks the sort chip in the title row's right slot.
	chip := m.sortChip(paneDetail)
	if n := len(m.selected); n > 0 {
		chip = fmt.Sprintf("%d selected", n)
	}
	out = append(
		out,
		paneTitle("Repos", len(m.displayedRepos), reposLoaded, w, m.activePane == paneDetail, chip),
	)
	h--
	if h <= 0 {
		return strings.Join(out, "\n")
	}

	// Search bar (active search in repo pane), with the match count the
	// list pane shows: N displayed / M total, right-aligned.
	if m.repoSearchActive && m.activePane == paneDetail {
		prefix := styleSearchPrompt.Render("/") + " "
		prefixW := lipgloss.Width(prefix)

		countStr := ""
		countW := 0
		total := len(m.currentRepos())
		displayed := len(m.displayedRepos)
		candidate := fmt.Sprintf("%d/%d", displayed, total)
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

		qDisplay := m.repoSearchQuery
		if lipgloss.Width(qDisplay) > queryBudget {
			// Truncate from left.
			tail := ""
			for _, r := range qDisplay {
				candidate := "..." + tail + string(r)
				if lipgloss.Width(candidate) <= queryBudget {
					tail += string(r)
				}
			}
			qDisplay = "..." + tail
		}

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

	// No list focused yet.
	if m.focusedList == nil {
		out = append(out, stylePaneSubtitle.Render("(no list selected)"))
		for len(out) < totalH {
			out = append(out, "")
		}
		return strings.Join(out, "\n")
	}

	// Loading/error state: check focused list's cache entry.
	if m.focusedList != nil {
		entry := m.repoPaneCacheEntry()
		if entry != nil && entry.state == repoCacheError {
			out = append(out, strings.Split(tuikit.RenderPaneError(entry.err.Error(), w), "\n")...)
			for len(out) < totalH {
				out = append(out, "")
			}
			return strings.Join(out, "\n")
		}
		if entry == nil || entry.state == repoCacheLoading {
			out = append(out, "loading "+tuikit.SpinnerFrames[m.spinnerFrame])
			for len(out) < totalH {
				out = append(out, "")
			}
			return strings.Join(out, "\n")
		}
	}

	// Empty state.
	if len(m.displayedRepos) == 0 {
		label := "(no repos)"
		if m.repoSearchQuery != "" {
			q := m.repoSearchQuery
			if utf8.RuneCountInString(q) > 20 {
				q = string([]rune(q)[:20]) + "..."
			}
			label = "(no matches for \"" + q + "\")"
		}
		out = append(out, stylePaneSubtitle.Render(label))
		for len(out) < totalH {
			out = append(out, "")
		}
		return strings.Join(out, "\n")
	}

	hasSel := len(m.selected) > 0

	start := m.repoOffset
	layout := calcRepoFieldLayout(w, hasSel)

	if m.repoCursor < start {
		start = m.repoCursor
	} else if m.repoCursor >= start+h {
		start = m.repoCursor - h + 1
	}
	start = clampInt(start, 0, max(0, len(m.displayedRepos)-h))
	end := min(start+h, len(m.displayedRepos))

	// Convert visible repos to RepoRow for rendering with pre-computed fields.
	repoRows := make([]domain.RepoRow, end-start)
	for j := 0; j < end-start; j++ {
		repoRows[j] = repoToRow(m.displayedRepos[start+j])
	}

	for i, row := range repoRows {
		isCursor := start+i == m.repoCursor
		_, checked := m.selected[row.NameWithOwner]

		// -- Cursor prefix (2 chars) --
		var cursorStr string
		if isCursor {
			if m.activePane == paneDetail {
				cursorStr = styleCursorActive.Render("> ")
			} else {
				cursorStr = styleCursorInactive.Render("> ")
			}
		} else {
			cursorStr = "  "
		}

		// -- Selection gutter (4 chars, only when hasSel): checked rows
		// carry the marker; unchecked rows keep the bare gutter. --
		var markerStr string
		if hasSel {
			if checked {
				markerStr = styleChecked.Render("[x]") + " "
			} else {
				markerStr = strings.Repeat(" ", repoMarkerW)
			}
		}

		// -- Stars field --
		var starsStr string
		if layout.showStars {
			countRaw := humanize.FormatStars(row.StargazerCount)
			// Right-align count within (repoStarWidth - 2) then append " " + glyph.
			countFieldW := max(
				// space + glyph
				repoStarWidth-2, 1)
			paddedCount := tuikit.PadLeft(countRaw, countFieldW)
			starsStr = starStyle(row.StargazerCount).Render(paddedCount+" "+starGlyph) + "  "
		}

		// -- Language field (right-aligned at end) --
		var langStr string
		if layout.showLang {
			lang := row.Language
			if lang == "" {
				langStr = "  " + stylePaneSubtitle.Render(tuikit.PadLeft("-", langWidth))
			} else {
				lw := lipgloss.Width(lang)
				if lw > langWidth {
					// Truncate with ellipsis.
					runes := []rune(lang)
					for len(runes) > 0 && lipgloss.Width(string(runes))+3 > langWidth {
						runes = runes[:len(runes)-1]
					}
					lang = string(runes) + "..."
				}
				langStr = "  " + styleRepoLanguage.Render(tuikit.PadLeft(lang, langWidth))
			}
		}

		// -- Badges --
		var badgesRaw string
		if layout.showBadges {
			if row.IsFork {
				badgesRaw += " fork"
			}
			if row.IsArchived {
				badgesRaw += " archived"
			}
		}

		// -- Name: truncate raw, then style --
		nameRaw := row.NameWithOwner
		// Reserve space for badges if they exist.
		badgesW := lipgloss.Width(badgesRaw)
		nameMaxW := layout.nameAvail
		if badgesW > 0 && layout.nameAvail > badgesW+repoMinNameWithUX {
			nameMaxW = layout.nameAvail - badgesW
		} else {
			// Not enough room for badges.
			badgesRaw = ""
		}

		nameRaw = tuikit.TruncateToWidth(nameRaw, nameMaxW)

		owner, repo, hasSep := strings.Cut(nameRaw, "/")
		var nameStr string
		if hasSep {
			var repoStyle lipgloss.Style
			if isCursor {
				if m.activePane == paneDetail {
					repoStyle = styleRepoNameFocused
				} else {
					repoStyle = styleRepoName
				}
			} else {
				repoStyle = styleRepoName
			}
			nameStr = styleRepoOwner.Render(
				owner,
			) + styleRepoOwner.Render(
				"/",
			) + repoStyle.Render(
				repo,
			)
		} else {
			if isCursor {
				if m.activePane == paneDetail {
					nameStr = styleRepoNameFocused.Render(nameRaw)
				} else {
					nameStr = styleRepoName.Render(nameRaw)
				}
			} else {
				nameStr = styleRepoName.Render(nameRaw)
			}
		}

		var badgesStr string
		if badgesRaw != "" {
			badgesStr = styleRepoBadge.Render(badgesRaw)
		}

		// -- Pad name to fill available width so lang sits at consistent column --
		nameFilled := tuikit.PadRight(nameStr+badgesStr, layout.nameAvail)

		// -- Assemble row (lang at end, right-aligned) --
		row := cursorStr + markerStr + starsStr + nameFilled + langStr

		out = append(out, row)
	}

	for len(out) < totalH {
		out = append(out, "")
	}
	return strings.Join(out, "\n")
}

func starStyle(count int) lipgloss.Style {
	switch {
	case count >= 1000:
		return styleRepoStarsHigh
	case count >= 100:
		return styleRepoStars
	default:
		return stylePaneSubtitle
	}
}

// repoToRow converts a domain.Repository to a domain.RepoRow for rendering.
func repoToRow(repo domain.Repository) domain.RepoRow {
	owner, name, _ := strings.Cut(repo.NameWithOwner, "/")
	return domain.RepoRow{
		Owner:          owner,
		Name:           name,
		NameWithOwner:  repo.NameWithOwner,
		StargazerCount: repo.StargazerCount,
		Language:       repo.Language,
		IsFork:         repo.IsFork,
		IsArchived:     repo.IsArchived,
		URL:            repo.URL,
		Description:    repo.Description,
		PushedAt:       repo.PushedAt,
	}
}

// truncateToWidth truncates a raw (unstyled) string so its visual width is at
