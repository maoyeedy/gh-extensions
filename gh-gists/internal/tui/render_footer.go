package tui

import (
	"strings"
	"time"

	lipgloss "charm.land/lipgloss/v2"
)

const checkGlyph = "\u2713"

func renderHint(k, desc string) string {
	return styleFooterKey.Render(k) + " " + styleFooterText.Render(desc)
}

func renderHintFromBinding(b binding) string {
	h := b.Help()
	return styleFooterKey.Render(h.Key) + " " + styleFooterText.Render(h.Short)
}

func joinHints(hints []string) string {
	return strings.Join(hints, "  ")
}

func hintLineWidth(hints []string) int {
	return lipgloss.Width(stripANSI(joinHints(hints)))
}

// footerLeftHints returns the left-zone hints: shared global actions first in
// fixed positions, followed by pane- or selection-specific hints. Never hints
// enter or ctrl+r.
func footerLeftHints(active pane, fullscreen bool, selected int) []string {
	hints := []string{
		renderHintFromBinding(keys.Search),
		renderHintFromBinding(keys.CopyURL),
		renderHintFromBinding(keys.Delete),
	}
	if active == paneList && !fullscreen && selected > 0 {
		hints = append(hints, renderHint("esc", "clear"))
		return hints
	}
	hints = append(hints,
		renderHintFromBinding(keys.Edit),
		renderHintFromBinding(keys.Open),
	)
	if active == paneDetail || fullscreen {
		hints = append(hints, renderHintFromBinding(keys.Back))
	}
	return hints
}

func footerRightHints() []string {
	return []string{
		renderHintFromBinding(keys.Help),
		renderHintFromBinding(keys.Quit),
	}
}

func fitSplitFooter(left, right []string, width int) string {
	rightStr := joinHints(right)
	rightW := hintLineWidth(right)
	for len(left) > 0 && hintLineWidth(left)+2+rightW > width {
		left = left[:len(left)-1]
	}
	if len(left) == 0 {
		return truncateToWidth(rightStr, width)
	}
	leftStr := joinHints(left)
	leftW := hintLineWidth(left)
	gap := max(2, width-leftW-rightW)
	return leftStr + strings.Repeat(" ", gap) + rightStr
}

func (m model) renderFooterView() string {
	return renderFooter(
		m.activePane,
		m.fullscreen,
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
	fullscreen bool,
	searchActive bool,
	selected map[string]struct{},
	statusMsg string,
	statusIsErr bool,
	statusExpiry time.Time,
	now time.Time,
	width int,
) string {
	if statusMsg != "" && now.Before(statusExpiry) {
		if statusIsErr {
			return styleError.Render("error: " + truncateToWidth(statusMsg, max(1, width-7)))
		}
		return styleSuccess.Render(checkGlyph + " " + truncateToWidth(statusMsg, max(1, width-2)))
	}
	if searchActive {
		base := []string{renderHint("esc", "clear"), renderHint("enter", "done")}
		line := joinHints(base)
		nav := renderHint("up/down", "navigate")
		if hintLineWidth(base)+2+lipgloss.Width(stripANSI(nav)) <= width {
			line += "  " + nav
		}
		return line
	}
	return fitSplitFooter(
		footerLeftHints(active, fullscreen, len(selected)),
		footerRightHints(),
		width,
	)
}
