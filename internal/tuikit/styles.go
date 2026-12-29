package tuikit

import lipgloss "charm.land/lipgloss/v2"

const (
	PaneSeparatorGlyph = "\u2502"
	PaneRuleGlyph      = "\u2500"
	FocusGlyph         = "\u25b8"
	CheckGlyph         = "\u2713"
)

// AccentColor is the shared blue accent for interactive focus, borders and
// separators (ANSI bright blue, matching the sibling res picker).
var AccentColor = lipgloss.Color("12")

// Semantic 16-color styles shared by every extension TUI.
var (
	StyleAppTitle         = lipgloss.NewStyle().Faint(true)
	StylePaneTitle        = lipgloss.NewStyle().Bold(true)
	StylePaneTitleFocused = lipgloss.NewStyle().Bold(true).Foreground(AccentColor)
	StylePaneTitleDim     = lipgloss.NewStyle().Faint(true)
	StylePaneSubtitle     = lipgloss.NewStyle().Faint(true)
	StyleSeparator        = lipgloss.NewStyle().Foreground(AccentColor)
	StyleSection          = lipgloss.NewStyle().Bold(true)

	StyleSearchPrompt = lipgloss.NewStyle().Foreground(AccentColor)
	StyleEmptyState   = lipgloss.NewStyle().Faint(true)

	StyleFooterKey  = lipgloss.NewStyle().Bold(true)
	StyleFooterText = lipgloss.NewStyle().Faint(true)

	StyleModalBorder = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(AccentColor).
				Padding(1, 2)
	StyleModalTitle = lipgloss.NewStyle().Bold(true)

	StyleError   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	StyleSuccess = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	StyleWarning = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	StyleChecked = lipgloss.NewStyle().Bold(true)

	StyleCursorActive   = lipgloss.NewStyle().Foreground(AccentColor)
	StyleCursorInactive = lipgloss.NewStyle().Faint(true)
)
