package tui

import (
	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

// renderHeader renders the breadcrumb line: the static app name is quiet
// (faint) and the live context (the focused list) carries the weight (bold).
func (m model) renderHeader() string {
	const appName = "gh stars"
	if m.width <= 0 {
		return ""
	}
	if lipgloss.Width(appName) > m.width {
		// The breadcrumb cannot start; the app name alone fills the row.
		return styleAppTitle.Render(tuikit.TruncateToWidth(appName, m.width))
	}
	if m.focusedList == nil {
		return styleAppTitle.Render(appName)
	}

	appW := lipgloss.Width(appName)
	sep := styleSeparator.Render(" > ")
	sepW := lipgloss.Width(sep)

	// Available budget after app name + separator.
	budget := max(m.width-appW-sepW, 0)

	listName := m.focusedList.Name
	listNameW := lipgloss.Width(listName)
	if listNameW <= budget {
		return styleAppTitle.Render(appName) +
			sep +
			stylePaneTitle.Render(listName)
	}

	// Truncate list name to budget.
	truncated := tuikit.TruncateToWidth(listName, budget)
	return styleAppTitle.Render(appName) +
		sep +
		stylePaneTitle.Render(truncated)
}

// sortChip returns the sort indicator for the given pane's title row, or ""
// when the pane is at its default (GitHub) sort.
func (m model) sortChip(p pane) string {
	if p == paneList {
		switch m.sortLists {
		case sortListsName:
			return "sort: name"
		case sortListsRepos:
			return "sort: repos"
		case sortListsAdded:
			return "sort: added"
		default:
			return ""
		}
	}
	switch m.sortRepos {
	case sortReposName:
		return "sort: name"
	case sortReposStars:
		return "sort: stars"
	case sortReposPushed:
		return "sort: pushed"
	case sortReposLanguage:
		return "sort: language"
	case sortReposStarredAt:
		return "sort: starred"
	default:
		return ""
	}
}
