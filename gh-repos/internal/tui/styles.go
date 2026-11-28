package tui

import lipgloss "charm.land/lipgloss/v2"

var (
	styleAppTitle         = lipgloss.NewStyle().Faint(true)
	stylePaneTitle        = lipgloss.NewStyle().Bold(true)
	stylePaneTitleFocused = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	stylePaneTitleDim     = lipgloss.NewStyle().Faint(true)
	stylePaneSubtitle     = lipgloss.NewStyle().Faint(true)
	styleSeparator        = lipgloss.NewStyle().Faint(true)

	styleRowName            = lipgloss.NewStyle()
	styleRowNameFocused     = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	styleRowNameSelectedDim = lipgloss.NewStyle().Bold(true)
	styleRowMeta            = lipgloss.NewStyle().Faint(true)
	styleRowPublic          = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	styleRowPrivate         = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))

	styleRepoStars     = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	styleRepoStarsHigh = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("3"))
	styleRepoDir       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))

	styleTabActive    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	styleTabAvailable = lipgloss.NewStyle().Bold(true)
	styleTabInactive  = lipgloss.NewStyle().Faint(true)

	styleSearchPrompt = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	styleEmptyState   = lipgloss.NewStyle().Faint(true)

	styleFooterKey  = lipgloss.NewStyle().Bold(true)
	styleFooterText = lipgloss.NewStyle().Faint(true)

	styleModalBorder = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)
	styleModalTitle  = lipgloss.NewStyle().Bold(true)

	styleError   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	styleSuccess = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	styleWarning = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	styleChecked = lipgloss.NewStyle().Bold(true)

	styleCursorActive   = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	styleCursorInactive = lipgloss.NewStyle().Faint(true)
)
