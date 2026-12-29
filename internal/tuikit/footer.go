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

// HintLineWidth returns the printable width of a joined hint line. Hint
// strings are lipgloss-rendered, so lipgloss.Width already ignores their ANSI
// sequences; summing per-hint widths plus the two-space separators avoids
// joining and re-parsing the whole line on every call.
func HintLineWidth(hints []string) int {
	w := 0
	for i, h := range hints {
		if i > 0 {
			w += 2
		}
		w += lipgloss.Width(h)
	}
	return w
}

// FitSplitFooter renders the two-zone footer: left-zone hints flush-left
// (dropping from the rightmost end when space is tight) and right-zone hints
// pinned flush-right at terminal width.
func FitSplitFooter(left, right []string, width int) string {
	rightStr := JoinHints(right)
	rightW := HintLineWidth(right)
	// prefix[k] is the joined width of left[:k]; computing it once keeps the
	// drop loop from re-measuring the whole line per removed hint.
	prefix := make([]int, len(left)+1)
	for i, h := range left {
		prefix[i+1] = prefix[i] + lipgloss.Width(h)
		if i > 0 {
			prefix[i+1] += 2
		}
	}
	keep := len(left)
	for keep > 0 && prefix[keep]+2+rightW > width {
		keep--
	}
	left = left[:keep]
	if len(left) == 0 {
		return TruncateToWidth(rightStr, width)
	}
	leftStr := JoinHints(left)
	leftW := prefix[keep]
	gap := max(2, width-leftW-rightW)
	return leftStr + strings.Repeat(" ", gap) + rightStr
}

// RenderSearchFooter renders the active search footer hints within width.
func RenderSearchFooter(width int) string {
	base := []string{RenderHint("esc", "clear"), RenderHint("enter", "done")}
	line := JoinHints(base)
	nav := RenderHint("up/down", "navigate")
	if HintLineWidth(base)+2+lipgloss.Width(nav) <= width {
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

// RenderToastFooter puts a status toast in the left zone while keeping the
// pinned right-zone hints alive at the terminal edge. When the terminal is too
// narrow for both, it falls back to the full-width toast so the message wins.
func RenderToastFooter(msg string, isErr bool, right []string, width int) string {
	rightStr := JoinHints(right)
	rightW := HintLineWidth(right)
	avail := width - rightW - 2
	if avail < 12 {
		return RenderToast(msg, isErr, width)
	}
	left := RenderToast(msg, isErr, avail)
	leftW := lipgloss.Width(left)
	gap := max(2, width-leftW-rightW)
	return left + strings.Repeat(" ", gap) + rightStr
}

// ToastDuration returns the status-toast lifetime by kind: errors linger
// longer (4s) than confirmations (2s).
func ToastDuration(isErr bool) time.Duration {
	if isErr {
		return 4 * time.Second
	}
	return 2 * time.Second
}
