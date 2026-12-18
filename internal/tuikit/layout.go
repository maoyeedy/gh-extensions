package tuikit

import (
	"fmt"
	"iter"
	"strings"

	lipgloss "charm.land/lipgloss/v2"
)

const (
	MinTermWidth        = 40
	MinTermHeight       = 20
	SinglePaneThreshold = 72
	SepWidth            = 3

	modalBorderOverhead = 6
	modalHMargin        = 8
)

// TooSmallView returns a centered minimum-size notice when (w, h) is below
// MinTermWidth x MinTermHeight. Zero dimensions (before WindowSizeMsg) return false.
func TooSmallView(w, h int) (string, bool) {
	if w > 0 && h > 0 && (w < MinTermWidth || h < MinTermHeight) {
		notice := StyleEmptyState.Render(
			fmt.Sprintf("terminal too small (needs %dx%d)", MinTermWidth, MinTermHeight),
		)
		return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, notice), true
	}
	return "", false
}

// RenderModalBox renders a modal content-capped in two passes: first measuring
// at innerW=0, then clamping to termW minus margins/border and rendering again.
func RenderModalBox(termW int, render func(innerW int) string) string {
	contentW := MaxLineWidth(render(0))
	inner := contentW
	if avail := termW - modalHMargin - modalBorderOverhead; inner > avail {
		inner = avail
	}
	if inner < 1 {
		inner = 1
	}
	return StyleModalBorder.Width(inner + modalBorderOverhead).Render(render(inner))
}

// JoinPanes stitches left and right panes side by side over height rows with
// the shared 3-cell vertical separator gutter. Lines are pulled in lockstep
// from split sequences so no per-frame line slices are allocated.
func JoinPanes(left, right string, leftW, height int) string {
	separator := " " + StyleSeparator.Render(PaneSeparatorGlyph) + " "
	rows := make([]string, height)
	lNext, lStop := iter.Pull(strings.SplitSeq(left, "\n"))
	defer lStop()
	rNext, rStop := iter.Pull(strings.SplitSeq(right, "\n"))
	defer rStop()
	for i := range height {
		var l, r string
		if v, ok := lNext(); ok {
			l = v
		}
		if v, ok := rNext(); ok {
			r = v
		}
		rows[i] = PadRight(l, leftW) + separator + r
	}
	return strings.Join(rows, "\n")
}
