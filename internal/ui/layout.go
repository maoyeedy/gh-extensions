package ui

import (
	"fmt"
	"image"
)

// Window sizes every app shares.
const (
	MinWidth  = 40
	MinHeight = 20
	SideWidth = 100 // from here the details sit beside the list, not below it
)

// How much of a wide window the list gets, in percent.
const (
	ListFirst    = 60 // the row says most of it
	PreviewFirst = 45 // people read the preview
)

// Columns where things start. The search text, the column titles and the names
// of the rows line up.
const (
	FieldX   = 1 // a field on the list side
	MarkX    = 0 // "[x]" on a marked row
	StarX    = 2 // a one-cell mark on a row
	TextX    = 4 // names and their column title
	listMaxW = 96
	detailY  = 2
)

// LayoutSpec is what an app decides about its main screen.
type LayoutSpec struct {
	W, H      int
	HeaderY   int  // row of the column titles
	ListShare int  // ListFirst or PreviewFirst
	BelowRows int  // rows for the details in a narrow window, with their rule
	NoDetails bool // the user has hidden them
}

// Layout is where the parts of a list with details go.
type Layout struct {
	TooSmall bool
	Side     bool // details beside the list
	Below    bool // details below the list
	ListW    int  // list columns; the divider or scroll mark is at x = ListW
	HeaderY  int
	RowsY    int
	Rows     int
	Detail   image.Rectangle
}

// Layout places the parts in a window.
func (s LayoutSpec) Layout() Layout {
	l := Layout{
		TooSmall: s.W < MinWidth || s.H < MinHeight,
		ListW:    s.W - 1,
		HeaderY:  s.HeaderY,
		RowsY:    s.HeaderY + 2,
	}
	bottom := s.H - 1 // the footer's row
	switch {
	case s.NoDetails:
	case s.W >= SideWidth:
		l.Side = true
		l.ListW = min(s.W*s.ListShare/100, listMaxW)
		l.Detail = image.Rect(l.ListW+3, detailY, s.W-2, bottom)
	default:
		l.Below = true
		bottom -= s.BelowRows
		l.Detail = image.Rect(2, bottom+1, s.W-2, s.H-1)
	}
	l.Rows = max(0, bottom-l.RowsY)
	return l
}

// Divide draws the line between the list and its details.
func (f *Frame) Divide(t Theme, l Layout) {
	switch {
	case l.Side:
		f.Divider(t, l.ListW, detailY, l.Detail.Max.Y)
	case l.Below:
		f.Rule(t, 0, l.Detail.Min.Y-1, f.W, None)
	}
}

// Divider draws a vertical line at x from row y0 to y1.
func (f *Frame) Divider(t Theme, x, y0, y1 int) {
	for y := y0; y < y1; y++ {
		f.Put(x, y, t.Tone(t.Line, None).Render("\u2502"))
	}
}

// TooSmall says how large the window must be.
func (f *Frame) TooSmall(t Theme) {
	msg := fmt.Sprintf("Window too small (%dx%d needed)", MinWidth, MinHeight)
	f.Put(max(0, (f.W-Width(msg))/2), f.H/2, t.Text(None).Render(Truncate(msg, f.W)))
}
