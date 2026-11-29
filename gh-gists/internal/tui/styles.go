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
	styleRowPublic          = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	styleRowSecret          = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))

	styleSearchPrompt = tuikit.StyleSearchPrompt
	styleEmptyState   = tuikit.StyleEmptyState

	styleModalTitle = tuikit.StyleModalTitle

	styleWarning = tuikit.StyleWarning
	styleChecked = tuikit.StyleChecked

	styleCursorActive   = tuikit.StyleCursorActive
	styleCursorInactive = tuikit.StyleCursorInactive
)
