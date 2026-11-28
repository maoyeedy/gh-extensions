package tui

import (
	"strings"

	lipgloss "charm.land/lipgloss/v2"
)

// Box geometry: RoundedBorder (1 col/side) + Padding(1,2) (2 cols/side) make
// 6 columns of overhead, and the box keeps at least modalHMargin/2 columns
// of margin on each side of the terminal.
const (
	modalBorderOverhead = 6
	modalHMargin        = 8
)

// renderModalBox renders the modal box fixed to its content: never wider
// than the widest content line (so wide terminals do not pad a small dialog
// into a mostly-empty frame), never wider than the terminal minus margin.
func (m model) renderModalBox() string {
	mo := m.modal
	mo.height = m.height

	// Pass 1: measure the widest content line with no width constraint (0).
	mo.width = 0
	contentW := maxLineWidth(mo.view(m.now()))

	inner := contentW
	if avail := m.width - modalHMargin - modalBorderOverhead; inner > avail {
		inner = avail
	}
	if inner < 1 {
		inner = 1
	}

	// Pass 2: render at the final width. Style.Width is the total block size
	// in lipgloss v2, so the box adds the border/padding overhead on top of
	// the inner width the views render into.
	mo.width = inner
	return styleModalBorder.Width(inner + modalBorderOverhead).Render(mo.view(m.now()))
}

// maxLineWidth returns the display width of the widest line in s.
func maxLineWidth(s string) int {
	maxW := 0
	for line := range strings.SplitSeq(s, "\n") {
		if w := lipgloss.Width(line); w > maxW {
			maxW = w
		}
	}
	return maxW
}
