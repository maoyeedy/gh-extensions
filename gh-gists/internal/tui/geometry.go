package tui

import "github.com/maoyeedy/gh-extensions/internal/tuikit"

type paneGeometry struct {
	leftWidth    int
	detailWidth  int
	sepCol       int
	detailStartX int
	singlePane   bool
}

func calcPaneGeometry(totalWidth int) paneGeometry {
	if totalWidth < tuikit.SinglePaneThreshold {
		return paneGeometry{
			leftWidth:    totalWidth,
			detailWidth:  totalWidth,
			sepCol:       -1,
			detailStartX: 0,
			singlePane:   true,
		}
	}
	leftW := 28
	if totalWidth >= 100 {
		leftW = 34
	}
	previewW := max(10, totalWidth-leftW-tuikit.SepWidth)
	return paneGeometry{
		leftWidth:    leftW,
		detailWidth:  previewW,
		sepCol:       leftW + 1,
		detailStartX: leftW + tuikit.SepWidth,
		singlePane:   false,
	}
}
