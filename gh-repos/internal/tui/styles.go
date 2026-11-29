package tui

import (
	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

var (
	styleAppTitle         = tuikit.StyleAppTitle
	stylePaneTitle        = tuikit.StylePaneTitle
	stylePaneTitleFocused = tuikit.StylePaneTitleFocused
	stylePaneTitleDim     = tuikit.StylePaneTitleDim
	stylePaneSubtitle     = tuikit.StylePaneSubtitle
	styleSeparator        = tuikit.StyleSeparator

	styleRowName            = lipgloss.NewStyle()
	styleRowNameFocused     = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	styleRowNameSelectedDim = lipgloss.NewStyle().Bold(true)
	styleRowMeta            = lipgloss.NewStyle().Faint(true)
	styleRowPublic          = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	styleRowPrivate         = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))

	styleRepoStars     = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	styleRepoStarsHigh = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("3"))
	styleRepoDir       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))

	styleSearchPrompt = tuikit.StyleSearchPrompt
	styleEmptyState   = tuikit.StyleEmptyState

	styleModalTitle = tuikit.StyleModalTitle

	styleWarning = tuikit.StyleWarning

	styleCursorActive   = tuikit.StyleCursorActive
	styleCursorInactive = tuikit.StyleCursorInactive
)
