package tuikit

import (
	"strings"
	"unicode"

	lipgloss "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// TruncateToWidth truncates a raw (unstyled) string so its display width is at
// most maxW cells, appending "..." when shortened. The cut lands on a grapheme
// cluster boundary, so CJK, combining marks, and emoji are never severed.
func TruncateToWidth(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxW {
		return s
	}
	const ellipsis = "..."
	ellipsisW := 3
	if maxW < ellipsisW {
		return strings.Repeat(".", maxW)
	}
	// Single left-to-right pass, measuring clusters exactly the way
	// lipgloss.Width (ansi.StringWidth) does, instead of re-measuring the
	// whole prefix per removed rune.
	budget := maxW - ellipsisW
	w, i := 0, 0
	for i < len(s) {
		cluster, cw := ansi.FirstGraphemeCluster(s[i:], ansi.GraphemeWidth)
		if w+cw > budget {
			break
		}
		w += cw
		i += len(cluster)
	}
	return s[:i] + ellipsis
}

// TruncateToWidthTail truncates a raw (unstyled) string from the start so its
// display width is at most maxW cells, prepending "..." when shortened. The
// kept tail lands on a grapheme cluster boundary, so CJK, combining marks,
// and emoji are never severed. Live-typed text such as search queries uses
// this so the end being edited stays visible (docs/tui/layout.md).
func TruncateToWidthTail(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxW {
		return s
	}
	const ellipsis = "..."
	ellipsisW := 3
	if maxW < ellipsisW {
		return strings.Repeat(".", maxW)
	}
	// Single left-to-right pass keeping a rolling window of the trailing
	// clusters that fit the budget: each cluster is measured once on entry
	// and at most once on eviction, so the walk stays linear and
	// allocation-free. The final window is the longest suffix that fits.
	budget := maxW - ellipsisW
	w, i, start := 0, 0, 0
	for i < len(s) {
		cluster, cw := ansi.FirstGraphemeCluster(s[i:], ansi.GraphemeWidth)
		w += cw
		i += len(cluster)
		for w > budget && start < i {
			front, fw := ansi.FirstGraphemeCluster(s[start:], ansi.GraphemeWidth)
			w -= fw
			start += len(front)
		}
	}
	return ellipsis + s[start:]
}

// StripANSI removes CSI SGR escape sequences from a rendered string.
// Strings without an escape byte are returned unchanged, without allocating.
func StripANSI(s string) string {
	if !strings.Contains(s, "\x1b") {
		return s
	}
	out := make([]byte, 0, len(s))
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && s[j] != 'm' {
				j++
			}
			if j < len(s) {
				i = j + 1
			} else {
				i = j
			}
			continue
		}
		out = append(out, s[i])
		i++
	}
	return string(out)
}

// PadRight pads s with spaces on the right (or truncates inline) to width cells.
func PadRight(s string, width int) string {
	vis := lipgloss.Width(s)
	if vis > width {
		s = lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(s)
		vis = lipgloss.Width(s)
	}
	if vis == width {
		return s
	}
	return s + strings.Repeat(" ", width-vis)
}

// PadLeft pads s with spaces on the left up to width cells.
func PadLeft(s string, width int) string {
	vis := lipgloss.Width(s)
	if vis >= width {
		return s
	}
	return strings.Repeat(" ", width-vis) + s
}

// MaxLineWidth returns the display width of the widest line in s.
func MaxLineWidth(s string) int {
	maxW := 0
	for line := range strings.SplitSeq(s, "\n") {
		if w := lipgloss.Width(line); w > maxW {
			maxW = w
		}
	}
	return maxW
}

// RenderPaneError renders an in-pane failure with the "ctrl+r retry" hint.
func RenderPaneError(msg string, w int) string {
	const lead = len("error: ")
	hint := StylePaneSubtitle.Render("ctrl+r retry")
	shared := w - lead - 2 - lipgloss.Width(hint)
	if shared >= 8 {
		return StyleError.Render("error: "+TruncateToWidth(msg, shared)) + "  " + hint
	}
	errLine := StyleError.Render("error: " + TruncateToWidth(msg, max(1, w-lead)))
	return errLine + "\n" + hint
}

// RenderSectionRule renders a bold section name followed by a faint rule that
// fills width cells.
func RenderSectionRule(name string, width int) string {
	label := TruncateToWidth(name, max(1, width))
	fill := width - lipgloss.Width(label) - 1
	if fill < 1 {
		return StyleSection.Render(label)
	}
	return StyleSection.Render(
		label,
	) + " " + StyleSeparator.Render(
		strings.Repeat(PaneRuleGlyph, fill),
	)
}

// TruncateCodeLine clips an ANSI-colored line to width cells without wrapping.
func TruncateCodeLine(line string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(line) <= width {
		return line
	}
	return lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(line)
}

// PasteLine reduces pasted text to what a single-line search takes: its first
// non-empty line, without escape sequences or control characters.
func PasteLine(s string) string {
	s = strings.TrimLeft(StripANSI(s), "\r\n")
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, s)
}
