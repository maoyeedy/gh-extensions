// Package wheel reports how many lines one mouse-wheel notch should scroll.
package wheel

import "sync"

// DefaultLines is the step used when the OS gives no usable setting.
const DefaultLines = 3

// Page is returned when the OS asks for one screen per notch.
const Page = -1

var lines = sync.OnceValue(func() int { return normalize(systemLines()) })

// Lines returns the OS wheel step in lines, or Page for one screen per notch.
// The value is read once per process.
func Lines() int { return lines() }

// Step resolves the effective scroll step in lines for a pane of bodyHeight.
// When wheelLines is Page it scrolls one screen less one line of context.
func Step(wheelLines, bodyHeight int) int {
	if wheelLines == Page {
		return max(1, bodyHeight-1)
	}
	return max(1, wheelLines)
}

// normalize maps a raw OS value onto a usable step: negative means a page, and
// zero or an unreadable setting falls back to DefaultLines so the wheel never
// silently stops working.
func normalize(raw int) int {
	switch {
	case raw < 0:
		return Page
	case raw == 0:
		return DefaultLines
	default:
		return raw
	}
}
