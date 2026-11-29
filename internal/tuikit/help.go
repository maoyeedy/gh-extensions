package tuikit

import (
	"fmt"
	"strings"

	lipgloss "charm.land/lipgloss/v2"
)

// RenderHelpLines renders groups as a two-column table when it fits width, or
// a single column with truncated descriptions otherwise.
func RenderHelpLines(groups []HelpGroup, width int) []string {
	twoCol := BuildHelpTwoCol(groups)
	if width <= 0 || MaxLineWidth(strings.Join(twoCol, "\n")) <= width {
		return twoCol
	}
	return BuildHelpNarrow(groups, width)
}

// BuildHelpTwoCol lays the first two help groups side-by-side without a rule line.
func BuildHelpTwoCol(groups []HelpGroup) []string {
	if len(groups) < 2 {
		return BuildHelpNarrow(groups, 60)
	}

	leftGroup, rightGroup := groups[0], groups[1]

	var left, right []string
	for _, b := range leftGroup.Bindings {
		if !b.Enabled() {
			continue
		}
		h := b.Help()
		left = append(left, fmt.Sprintf("%-8s %s", h.Key, h.Desc))
	}
	for _, b := range rightGroup.Bindings {
		if !b.Enabled() {
			continue
		}
		h := b.Help()
		right = append(right, fmt.Sprintf("%-8s %s", h.Key, h.Desc))
	}

	leftColW := lipgloss.Width(leftGroup.Title)
	for _, row := range left {
		if w := lipgloss.Width(row); w > leftColW {
			leftColW = w
		}
	}

	for len(left) < len(right) {
		left = append(left, "")
	}
	for len(right) < len(left) {
		right = append(right, "")
	}

	lines := make([]string, 0, len(left)+1)
	lines = append(
		lines,
		fmt.Sprintf("  %s   %s", PadRight(leftGroup.Title, leftColW), rightGroup.Title),
	)
	for i := range left {
		lines = append(lines, fmt.Sprintf("  %s   %s", PadRight(left[i], leftColW), right[i]))
	}
	return lines
}

// BuildHelpNarrow lays every enabled binding out in one column, truncating
// descriptions rather than wrapping.
func BuildHelpNarrow(groups []HelpGroup, width int) []string {
	var lines []string
	for _, g := range groups {
		if !AnyEnabled(g.Bindings) {
			continue
		}
		for _, b := range g.Bindings {
			if !b.Enabled() {
				continue
			}
			h := b.Help()
			lines = append(lines, fmt.Sprintf("  %-8s %s",
				h.Key, TruncateToWidth(h.Desc, max(1, width-11))))
		}
	}
	return lines
}
