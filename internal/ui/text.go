package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Width is the number of cells s takes, without escape sequences.
func Width(s string) int { return ansi.StringWidth(s) }

// Truncate cuts s to w cells and shows that it did.
func Truncate(s string, w int) string {
	if w <= 3 {
		return ansi.Truncate(s, max(0, w), "")
	}
	return ansi.Truncate(s, w, "...")
}

// TruncateStart keeps the end of s, for paths.
func TruncateStart(s string, w int) string {
	n := Width(s)
	if n <= w {
		return s
	}
	if w <= 3 {
		return ansi.Truncate(s, max(0, w), "")
	}
	return ansi.TruncateLeft(s, n-w+3, "...")
}

// PadRight fills s to w cells, or cuts it.
func PadRight(s string, w int) string {
	return Truncate(s, w) + strings.Repeat(" ", max(0, w-Width(s)))
}

// PadLeft moves s to the right end of w cells, or cuts it.
func PadLeft(s string, w int) string {
	return strings.Repeat(" ", max(0, w-Width(s))) + Truncate(s, w)
}
