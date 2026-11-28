package tui

import (
	"testing"
)

// TestPaneGeometryTwoColumn verifies the structural rules of the two-column
// layout for every width at or above the single-pane threshold: both panes are
// rendered, the separator occupies exactly one column, and it aligns with the
// end of the list pane.
func TestPaneGeometryTwoColumn(t *testing.T) {
	t.Parallel()
	widths := []int{72, 80, 100, 120, 160}
	for _, w := range widths {
		g := calcPaneGeometry(w)
		if g.singlePane {
			t.Errorf("width=%d: singlePane = true, want false", w)
		}
		if g.leftWidth <= 0 {
			t.Errorf("width=%d: leftWidth = %d, want > 0", w, g.leftWidth)
		}
		if g.detailWidth < 10 {
			t.Errorf("width=%d: detailWidth = %d, want >= 10", w, g.detailWidth)
		}
		// Separator occupies 3 columns (" | "): leftWidth + sep(3) + detailWidth == totalWidth.
		if got := g.leftWidth + 3 + g.detailWidth; got != w {
			t.Errorf(
				"width=%d: leftWidth(%d)+3+detailWidth(%d)=%d, want %d",
				w,
				g.leftWidth,
				g.detailWidth,
				got,
				w,
			)
		}
		// Separator rule sits at the center of the 3-cell gutter; repo starts after it.
		if g.sep1Col != g.leftWidth+1 {
			t.Errorf("width=%d: sep1Col=%d, want %d", w, g.sep1Col, g.leftWidth+1)
		}
		if g.detailStartX != g.leftWidth+3 {
			t.Errorf("width=%d: detailStartX=%d, want %d", w, g.detailStartX, g.leftWidth+3)
		}
	}
}

func TestPaneGeometrySinglePaneBelowThreshold(t *testing.T) {
	t.Parallel()
	for _, w := range []int{1, 60, 71} {
		g := calcPaneGeometry(w)
		if !g.singlePane {
			t.Errorf("width=%d: singlePane = false, want true", w)
		}
	}
}
