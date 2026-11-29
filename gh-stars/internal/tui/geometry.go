package tui

import "github.com/maoyeedy/gh-extensions/internal/tuikit"

// paneGeometry holds the computed column widths and separator positions for
// the current terminal width.
type paneGeometry struct {
	leftWidth    int  // list pane width (columns)
	detailWidth  int  // repo pane width (columns)
	sep1Col      int  // column index of separator between list and repo panes
	detailStartX int  // column index where the repo pane begins
	singlePane   bool // true when only the active pane should be rendered
}

// listPaneWidth is the product spec for the fixed list pane width, in columns.
const listPaneWidth = 24

// calcPaneGeometry returns the two-column pane geometry for the given terminal width.
func calcPaneGeometry(totalWidth int) paneGeometry {
	leftW := listPaneWidth
	rightW := max(totalWidth-listPaneWidth-tuikit.SepWidth, 10)
	return paneGeometry{
		leftWidth:    leftW,
		detailWidth:  rightW,
		sep1Col:      leftW + 1,
		detailStartX: leftW + tuikit.SepWidth,
		singlePane:   totalWidth < tuikit.SinglePaneThreshold,
	}
}
