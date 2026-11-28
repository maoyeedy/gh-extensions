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
// fixed positions, followed by extension-local keys. Never hints enter, o or
// ctrl+r; enter/o open is the default action, discoverable in help.
func footerLeftHints() []string {
	return []string{
		renderHintFromBinding(keys.Search),
		renderHintFromBinding(keys.CopyURL),
		renderHintFromBinding(keys.Sort),
		renderHintFromBinding(keys.Filter),
	}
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
		footerLeftHints(),
		footerRightHints(),
		width,
	)
}
