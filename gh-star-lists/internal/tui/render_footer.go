package tui

import (
	"strings"
	"time"

	lipgloss "charm.land/lipgloss/v2"
)

// checkGlyph is the Unicode check mark (U+2713) prefixing success toasts so
// their kind survives NO_COLOR, mirroring starGlyph in render_repo.go.
const checkGlyph = "\u2713"

// renderHint renders a styled key+description pair.
func renderHint(k, desc string) string {
	return styleFooterKey.Render(k) + " " + styleFooterText.Render(desc)
}

// renderHintFromBinding renders a key binding's footer hint (short action).
func renderHintFromBinding(b binding) string {
	h := b.Help()
	return styleFooterKey.Render(h.Key) + " " + styleFooterText.Render(h.Short)
}

// joinHints joins rendered hint pairs with two spaces between them.
func joinHints(hints []string) string {
	return strings.Join(hints, "  ")
}

// hintLineWidth returns the printable width of a joined hint line.
func hintLineWidth(hints []string) int {
	return lipgloss.Width(stripANSI(joinHints(hints)))
}

// footerLeftHints returns the left-zone hints: the shared three first in
// fixed order (search, copy, delete), then repo-local actions in the repo's
// own order. Never hints enter or secondary keys like ctrl+r.
func footerLeftHints(activePane pane, selected int) []string {
	hints := []string{
		renderHintFromBinding(keys.Search),
		renderHintFromBinding(keys.CopyURL),
		renderHintFromBinding(keys.Delete),
		renderHintFromBinding(keys.Sort),
		renderHintFromBinding(keys.Preview),
	}
	if activePane == paneDetail {
		if selected > 0 {
			hints = append(hints, renderHint("esc", "clear"))
		} else {
			hints = append(hints, renderHintFromBinding(keys.Select))
		}
	}
	return hints
}

// footerRightHints returns the pinned flush-right tail (help and quit).
func footerRightHints() []string {
	return []string{
		renderHintFromBinding(keys.Help),
		renderHintFromBinding(keys.Quit),
	}
}

// fitSplitFooter renders the two-zone footer: left-zone hints flush-left
// (dropping from the rightmost end when space is tight) and right-zone hints
// pinned flush-right at terminal width.
func fitSplitFooter(left, right []string, width int) string {
	rightStr := joinHints(right)
	rightW := hintLineWidth(right)
	for len(left) > 0 && hintLineWidth(left)+2+rightW > width {
		left = left[:len(left)-1]
	}
	if len(left) == 0 {
		return rightStr
	}
	leftStr := joinHints(left)
	leftW := hintLineWidth(left)
	gap := max(2, width-leftW-rightW)
	return leftStr + strings.Repeat(" ", gap) + rightStr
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
		if statusIsErr {
			return styleError.Render("error: " + truncateToWidth(statusMsg, max(1, width-7)))
		}
		return styleSuccess.Render(checkGlyph + " " + truncateToWidth(statusMsg, max(1, width-2)))
	}
	if listSearchActive || repoSearchActive {
		// esc and enter stay available at any width; navigate drops first.
		base := []string{renderHint("esc", "clear"), renderHint("enter", "done")}
		line := joinHints(base)
		if hintLineWidth(
			base,
		)+2+lipgloss.Width(
			stripANSI(renderHint("up/down", "navigate")),
		) <= width {
			line += "  " + renderHint("up/down", "navigate")
		}
		return line
	}
	return fitSplitFooter(footerLeftHints(activePane, len(selected)), footerRightHints(), width)
}
