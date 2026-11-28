package tui

const (
	minTermWidth        = 40
	minTermHeight       = 20
	singlePaneThreshold = 72
)

type paneGeometry struct {
	leftWidth    int
	detailWidth  int
	sepCol       int
	detailStartX int
	singlePane   bool
}

func calcPaneGeometry(totalWidth int, fullscreen bool) paneGeometry {
	if fullscreen || totalWidth < singlePaneThreshold {
		return paneGeometry{
			leftWidth:    totalWidth,
			detailWidth:  totalWidth,
			sepCol:       -1,
			detailStartX: 0,
			singlePane:   true,
		}
	}
	const sepW = 3
	leftW := 28
	if totalWidth >= 100 {
		leftW = 34
	}
	previewW := max(10, totalWidth-leftW-sepW)
	return paneGeometry{
		leftWidth:    leftW,
		detailWidth:  previewW,
		sepCol:       leftW + 1,
		detailStartX: leftW + sepW,
		singlePane:   false,
	}
}
