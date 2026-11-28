package tui

import (
	"fmt"
	"strings"

	lipgloss "charm.land/lipgloss/v2"
)

// anyEnabled returns true if at least one binding in the slice is enabled.
func anyEnabled(bindings []binding) bool {
	for _, b := range bindings {
		if b.Enabled() {
			return true
		}
	}
	return false
}

// renderHelpLines returns the help content as a slice of lines,
// derived from the key bindings defined in keys.go.
// layout picks itself: the two-column table when it fits width, otherwise a
// single column with descriptions truncated to fit.
func renderHelpLines(width int) []string {
	twoCol := buildHelpTwoCol()
	if width <= 0 || maxLineWidth(strings.Join(twoCol, "\n")) <= width {
		return twoCol
	}
	return buildHelpNarrow(width)
}

// buildHelpTwoCol lays the first two help groups side-by-side without a rule line.
func buildHelpTwoCol() []string {
	groups := keys.helpGroups()
	if len(groups) < 2 {
		return buildHelpNarrow(60)
	}

	leftGroup, rightGroup := groups[0], groups[1]

	var left, right []string
	for _, b := range leftGroup.bindings {
		if !b.Enabled() {
			continue
		}
		h := b.Help()
		left = append(left, fmt.Sprintf("%-8s %s", h.Key, h.Desc))
	}
	for _, b := range rightGroup.bindings {
		if !b.Enabled() {
			continue
		}
		h := b.Help()
		right = append(right, fmt.Sprintf("%-8s %s", h.Key, h.Desc))
	}

	leftColW := lipgloss.Width(leftGroup.title)
	for _, row := range left {
		if w := lipgloss.Width(row); w > leftColW {
			leftColW = w
		}
	}

	// Pad the shorter column with empty strings.
	for len(left) < len(right) {
		left = append(left, "")
	}
	for len(right) < len(left) {
		right = append(right, "")
	}

	lines := make([]string, 0, len(left)+1)
	lines = append(
		lines,
		fmt.Sprintf("  %s   %s", padRight(leftGroup.title, leftColW), rightGroup.title),
	)
	for i := range left {
		lines = append(lines, fmt.Sprintf("  %s   %s", padRight(left[i], leftColW), right[i]))
	}
	return lines
}

// buildHelpNarrow lays every enabled binding out in one column; descriptions
// truncate (with an ellipsis) rather than wrap.
func buildHelpNarrow(width int) []string {
	groups := keys.helpGroups()
	var lines []string
	for _, g := range groups {
		if !anyEnabled(g.bindings) {
			continue
		}
		for _, b := range g.bindings {
			if !b.Enabled() {
				continue
			}
			h := b.Help()
			// Two columns of indent, a six-column key column (the widest
			// key, "ctrl+r"/"ctrl+q"), one gap, the description.
			lines = append(lines, fmt.Sprintf("  %-6s %s",
				h.Key, truncateToWidth(h.Desc, width-9)))
		}
	}
	return lines
}
