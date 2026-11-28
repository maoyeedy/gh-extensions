package tui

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

// Hard minimum terminal floor. Below it every layout is clipped mid-word, so
// the TUI renders an honest notice instead of a broken frame.
const (
	minTermWidth  = 40
	minTermHeight = 20
)

// calcPaneGeometry returns the two-column pane geometry for the given terminal width.
func calcPaneGeometry(totalWidth int) paneGeometry {
	const (
		sepW                = 3
		singlePaneThreshold = 72
	)

	leftW := listPaneWidth
	rightW := totalWidth - listPaneWidth - sepW
	if rightW < 10 {
		rightW = 10
	}
	return paneGeometry{
		leftWidth:    leftW,
		detailWidth:  rightW,
		sep1Col:      leftW + 1,
		detailStartX: leftW + sepW,
		singlePane:   totalWidth < singlePaneThreshold,
	}
}
