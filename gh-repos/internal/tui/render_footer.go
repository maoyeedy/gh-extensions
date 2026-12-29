package tui

import (
	"time"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

// footerLeftHints returns the left-zone hints: shared global actions first in
// fixed positions, followed by extension-local keys. Never hints enter, o or
// ctrl+r; enter/o open is the default action, discoverable in help.
func footerLeftHints() []string {
	return []string{
		tuikit.RenderHintFromBinding(keys.Search),
		tuikit.RenderHintFromBinding(keys.CopyURL),
		tuikit.RenderHintFromBinding(keys.Sort),
		tuikit.RenderHintFromBinding(keys.Filter),
		tuikit.RenderHintFromBinding(keys.Preview),
	}
}

func footerRightHints() []string {
	return []string{
		tuikit.RenderHintFromBinding(keys.Help),
		tuikit.RenderHintFromBinding(keys.Quit),
	}
}

func (m model) renderFooterView() string {
	return renderFooter(
		m.searchActive,
		m.statusMsg,
		m.statusIsErr,
		m.statusExpiry,
		m.now(),
		m.width,
	)
}

func renderFooter(
	searchActive bool,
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
		footerLeftHints(),
		footerRightHints(),
		width,
	)
}
