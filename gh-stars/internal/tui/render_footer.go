package tui

import (
	"time"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

// footerLeftHints returns the left-zone hints: the shared three first in
// fixed order (search, copy, delete), then repo-local actions in the repo's
// own order. Never hints enter or secondary keys like ctrl+r.
func footerLeftHints(activePane pane, selected int) []string {
	hints := []string{
		tuikit.RenderHintFromBinding(keys.Search),
		tuikit.RenderHintFromBinding(keys.CopyURL),
		tuikit.RenderHintFromBinding(keys.Delete),
		tuikit.RenderHintFromBinding(keys.Sort),
		tuikit.RenderHintFromBinding(keys.Preview),
	}
	if activePane == paneDetail {
		if selected > 0 {
			hints = append(hints, tuikit.RenderHint("esc", "clear"))
		} else {
			hints = append(hints, tuikit.RenderHintFromBinding(keys.Select))
		}
	}
	return hints
}

// footerRightHints returns the pinned flush-right tail (help and quit).
func footerRightHints() []string {
	return []string{
		tuikit.RenderHintFromBinding(keys.Help),
		tuikit.RenderHintFromBinding(keys.Quit),
	}
}

func renderFooter(
	activePane pane,
	listSearchActive, repoSearchActive bool,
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
	if listSearchActive || repoSearchActive {
		return tuikit.RenderSearchFooter(width)
	}
	return tuikit.FitSplitFooter(
		footerLeftHints(activePane, len(selected)),
		footerRightHints(),
		width,
	)
}
