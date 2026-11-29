package tuikit

import (
	"strings"

	lipgloss "charm.land/lipgloss/v2"
)

// TruncateToWidth truncates a raw (unstyled) string so its display width is at
// most maxW cells, appending "..." when shortened.
func TruncateToWidth(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxW {
		return s
	}
	const ellipsis = "..."
	ellipsisW := lipgloss.Width(ellipsis)
	if maxW < ellipsisW {
		return strings.Repeat(".", maxW)
	}
	runes := []rune(s)
	for len(runes) > 0 && lipgloss.Width(string(runes))+ellipsisW > maxW {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + ellipsis
}

// StripANSI removes CSI SGR escape sequences from a rendered string.
func StripANSI(s string) string {
	var out []byte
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
	shared := w - lead - 2 - lipgloss.Width(StripANSI(hint))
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
	if lipgloss.Width(StripANSI(line)) <= width {
		return line
	}
	return lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(line)
}
