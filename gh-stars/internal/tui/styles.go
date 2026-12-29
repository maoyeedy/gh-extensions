package tui

import (
	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

// Semantic color roles: blue accent is reserved for interactive focus (the
// cursor row, the search prompt); weight and dimness carry hierarchy (bold = live
// context, faint = chrome and metadata); color only ever means something
// (yellow stars, green success, red error).
var (
	styleAppTitle         = tuikit.StyleAppTitle
	stylePaneTitle        = tuikit.StylePaneTitle
	stylePaneTitleFocused = tuikit.StylePaneTitleFocused
	stylePaneTitleDim     = tuikit.StylePaneTitleDim
	stylePaneSubtitle     = tuikit.StylePaneSubtitle
	styleSeparator        = tuikit.StyleSeparator

	// Repo rows. The cursor row spends exactly two signals (the ">" marker
	// plus the cyan focus accent); weight stays reserved for titles and
	// live context.
	styleRepoName        = lipgloss.NewStyle()
	styleRepoNameFocused = lipgloss.NewStyle().Foreground(tuikit.AccentColor)
	styleRepoOwner       = lipgloss.NewStyle().Faint(true)
	styleRepoStars       = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	styleRepoStarsHigh   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("3"))
	styleRepoLanguage    = lipgloss.NewStyle().Faint(true)
	styleRepoURL         = lipgloss.NewStyle().Faint(true)
	styleRepoBadge       = lipgloss.NewStyle().Faint(true)

	styleSearchPrompt = tuikit.StyleSearchPrompt
	styleEmptyState   = tuikit.StyleEmptyState

	styleModalTitle = tuikit.StyleModalTitle

	styleError   = tuikit.StyleError
	styleChecked = tuikit.StyleChecked

	styleCursorActive   = tuikit.StyleCursorActive
	styleCursorInactive = tuikit.StyleCursorInactive
)
