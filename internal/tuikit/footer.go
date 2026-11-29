package tuikit

import (
	"strings"
	"time"

	lipgloss "charm.land/lipgloss/v2"
)

// RenderHint renders a styled key+description pair for the footer.
func RenderHint(k, desc string) string {
	return StyleFooterKey.Render(k) + " " + StyleFooterText.Render(desc)
}

// RenderHintFromBinding renders a Binding's footer hint (short action).
func RenderHintFromBinding(b Binding) string {
	h := b.Help()
	return StyleFooterKey.Render(h.Key) + " " + StyleFooterText.Render(h.Short)
}

// JoinHints joins rendered hint pairs with two spaces between them.
func JoinHints(hints []string) string {
	return strings.Join(hints, "  ")
}

// HintLineWidth returns the printable width of a joined hint line.
func HintLineWidth(hints []string) int {
	return lipgloss.Width(StripANSI(JoinHints(hints)))
}

// FitSplitFooter renders the two-zone footer: left-zone hints flush-left
// (dropping from the rightmost end when space is tight) and right-zone hints
// pinned flush-right at terminal width.
func FitSplitFooter(left, right []string, width int) string {
	rightStr := JoinHints(right)
	rightW := HintLineWidth(right)
	for len(left) > 0 && HintLineWidth(left)+2+rightW > width {
		left = left[:len(left)-1]
	}
	if len(left) == 0 {
		return TruncateToWidth(rightStr, width)
	}
	leftStr := JoinHints(left)
	leftW := HintLineWidth(left)
	gap := max(2, width-leftW-rightW)
	return leftStr + strings.Repeat(" ", gap) + rightStr
}

// RenderSearchFooter renders the active search footer hints within width.
func RenderSearchFooter(width int) string {
	base := []string{RenderHint("esc", "clear"), RenderHint("enter", "done")}
	line := JoinHints(base)
	nav := RenderHint("up/down", "navigate")
	if HintLineWidth(base)+2+lipgloss.Width(StripANSI(nav)) <= width {
		line += "  " + nav
	}
	return line
}

// RenderToast formats an error or success status toast truncated to width.
func RenderToast(msg string, isErr bool, width int) string {
	if isErr {
		return StyleError.Render("error: " + TruncateToWidth(msg, max(1, width-7)))
	}
	return StyleSuccess.Render(CheckGlyph + " " + TruncateToWidth(msg, max(1, width-2)))
}

// ToastDuration returns the status-toast lifetime by kind: errors linger
// longer (4s) than confirmations (2s).
func ToastDuration(isErr bool) time.Duration {
	if isErr {
		return 4 * time.Second
	}
	return 2 * time.Second
}
