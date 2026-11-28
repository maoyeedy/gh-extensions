package tui

import (
	lipgloss "charm.land/lipgloss/v2"
)

// Semantic color roles: cyan is reserved for interactive focus (the cursor
// row, the search prompt); weight and dimness carry hierarchy (bold = live
// context, faint = chrome and metadata); color only ever means something
// (yellow stars, green success, red error).
var (
	// Header / pane chrome
	styleAppTitle         = lipgloss.NewStyle().Faint(true)
	stylePaneTitle        = lipgloss.NewStyle().Bold(true)
	stylePaneTitleFocused = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	stylePaneTitleDim     = lipgloss.NewStyle().Faint(true)
	stylePaneSubtitle     = lipgloss.NewStyle().Faint(true)
	styleSeparator        = lipgloss.NewStyle().Faint(true)

	// Repo rows. The cursor row spends exactly two signals (the ">" marker
	// plus the cyan focus accent); weight stays reserved for titles and
	// live context.
	styleRepoName        = lipgloss.NewStyle()
	styleRepoNameFocused = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	styleRepoOwner       = lipgloss.NewStyle().Faint(true)
	styleRepoStars       = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	styleRepoStarsHigh   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("3"))
	styleRepoLanguage    = lipgloss.NewStyle().Faint(true)
	styleRepoURL         = lipgloss.NewStyle().Faint(true)
	styleRepoBadge       = lipgloss.NewStyle().Faint(true)

	// Search
	styleSearchPrompt = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))

	// Empty / loading states
	styleEmptyState = lipgloss.NewStyle().Faint(true)

	// Footer
	styleFooterKey  = lipgloss.NewStyle().Bold(true)
	styleFooterText = lipgloss.NewStyle().Faint(true)

	// Modals
	styleModalBorder = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)
	styleModalTitle  = lipgloss.NewStyle().Bold(true)

	// Status
	styleError   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	styleSuccess = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	// The checked marker carries selection state alone: bold, no color, so
	// yellow keeps meaning star counts.
	styleChecked = lipgloss.NewStyle().Bold(true)

	// Cursor rows: the ">" marker plus the cyan accent -- no bold, which is
	// reserved for titles and the breadcrumb's live context.
	styleCursorActive   = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	styleCursorInactive = lipgloss.NewStyle().Faint(true)
)
