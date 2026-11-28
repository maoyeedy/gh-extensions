package tui

import (
	"fmt"
	"strconv"
	"strings"

	lipgloss "charm.land/lipgloss/v2"
)

func truncateToWidth(s string, maxW int) string {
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

// renderPaneError renders an in-pane failure: the error in red with its
// label, then the recovery keys as a quiet hint pair. Wide panes share one
// row; when the hint cannot fit beside even a short message it moves to its
// own line, so the recovery key stays visible at every width.
func renderPaneError(msg string, w int) string {
	const lead = len("error: ")
	hint := stylePaneSubtitle.Render("ctrl+r retry")
	shared := w - lead - 2 - lipgloss.Width(stripANSI(hint))
	if shared >= 8 {
		return styleError.Render("error: "+truncateToWidth(msg, shared)) + "  " + hint
	}
	errLine := styleError.Render("error: " + truncateToWidth(msg, max(1, w-lead)))
	return errLine + "\n" + hint
}

func formatStars(n int) string {
	switch {
	case n >= 1_000_000:
		m := n / 1_000_000
		if m >= 10 {
			return fmt.Sprintf("%dm", m)
		}
		d := (n % 1_000_000) / 100_000
		return fmt.Sprintf("%d.%dm", m, d)
	case n >= 1_000:
		k := n / 1_000
		if k >= 10 {
			return fmt.Sprintf("%dk", k)
		}
		d := (n % 1_000) / 100
		return fmt.Sprintf("%d.%dk", k, d)
	default:
		return strconv.Itoa(n)
	}
}

// stripANSI removes SGR escape sequences from a rendered string, for
// measuring printable width and asserting on content.
func stripANSI(s string) string {
	var out []byte
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			// Skip until 'm'.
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
