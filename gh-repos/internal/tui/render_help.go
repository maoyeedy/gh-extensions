package tui

import (
	"fmt"
	"strings"

	lipgloss "charm.land/lipgloss/v2"
)

func anyEnabled(bindings []binding) bool {
	for _, b := range bindings {
		if b.Enabled() {
			return true
		}
	}
	return false
}

func renderHelpLines(width int) []string {
	twoCol := buildHelpTwoCol()
	if width <= 0 || maxLineWidth(strings.Join(twoCol, "\n")) <= width {
		return twoCol
	}
	return buildHelpNarrow(width)
}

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
		left = append(left, fmt.Sprintf("%-9s %s", h.Key, h.Desc))
	}
	for _, b := range rightGroup.bindings {
		if !b.Enabled() {
			continue
		}
		h := b.Help()
		right = append(right, fmt.Sprintf("%-9s %s", h.Key, h.Desc))
	}

	leftColW := lipgloss.Width(leftGroup.title)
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
		fmt.Sprintf("  %s   %s", padRight(leftGroup.title, leftColW), rightGroup.title),
	)
	for i := range left {
		lines = append(lines, fmt.Sprintf("  %s   %s", padRight(left[i], leftColW), right[i]))
	}
	return lines
}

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
			lines = append(lines, fmt.Sprintf("  %-9s %s",
				h.Key, truncateToWidth(h.Desc, max(1, width-12))))
		}
	}
	return lines
}
