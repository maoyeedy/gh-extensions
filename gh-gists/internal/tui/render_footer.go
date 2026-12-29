package tui

import (
	"time"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

// footerLeftHints returns the left-zone hints: shared global actions first in
// fixed positions, followed by pane- or selection-specific hints. Never hints
// enter, o or ctrl+r; enter/o open is the default action, discoverable in help.
func footerLeftHints(active pane, selected int) []string {
	hints := []string{
		tuikit.RenderHintFromBinding(keys.Search),
		tuikit.RenderHintFromBinding(keys.CopyURL),
		tuikit.RenderHintFromBinding(keys.Delete),
	}
	if active == paneList && selected > 0 {
		hints = append(hints, tuikit.RenderHint("esc", "clear"))
		return hints
	}
	hints = append(hints,
		tuikit.RenderHintFromBinding(keys.Filter),
		tuikit.RenderHintFromBinding(keys.Edit),
	)
	return hints
}

func footerRightHints() []string {
	return []string{
		tuikit.RenderHintFromBinding(keys.Help),
		tuikit.RenderHintFromBinding(keys.Quit),
	}
}

func (m model) renderFooterView() string {
	return renderFooter(
		m.activePane,
		m.searchActive,
		m.selected,
		m.statusMsg,
		m.statusIsErr,
		m.statusExpiry,
		m.now(),
		m.width,
	)
}

func renderFooter(
	active pane,
	searchActive bool,
	selected map[string]struct{},
	statusMsg string,
	statusIsErr bool,
	statusExpiry time.Time,
	now time.Time,
	width int,
) string {
	if statusMsg != "" && now.Before(statusExpiry) {
		return tuikit.RenderToastFooter(statusMsg, statusIsErr, footerRightHints(), width)
	}
	if searchActive {
		return tuikit.RenderSearchFooter(width)
	}
	return tuikit.FitSplitFooter(
		footerLeftHints(active, len(selected)),
		footerRightHints(),
		width,
	)
}
