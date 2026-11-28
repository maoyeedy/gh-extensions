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
