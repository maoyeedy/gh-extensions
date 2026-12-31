package ui

import (
	"strconv"
	"strings"
)

// Span is a run of cells in a row.
type Span struct{ X, W int }

// Columns hands out the columns of a list from the right, so a column that has
// no room is left out and the name keeps what remains.
type Columns struct{ right int }

// NewColumns starts with a list of w cells.
func NewColumns(w int) *Columns { return &Columns{w - 1} }

// Take returns the next column to the left.
func (c *Columns) Take(w int) Span {
	s := Span{c.right - w, w}
	c.right = s.X - 2
	return s
}

// Rest is the name's column: everything left of the others.
func (c *Columns) Rest() Span { return Span{TextX, max(0, c.right-TextX)} }

// Column is a column title. A column without width is not drawn.
type Column struct {
	Span
	Title string
	Right bool // sizes, counts and ages end on the right
	Sort  int  // the id of its sort order; 0 for a column that does not sort
}

// Table is a list with column titles. X, Y is the row of the titles.
type Table struct {
	X, Y, W int
	Rows    int // rows on screen
	Cols    []Column
	Sort    int // the Sort of the column that orders the list
	Desc    bool
	Off, N  int // first row on screen, and all rows
}

// Draw draws the titles, their rule and the scroll mark, and calls row for each
// row on screen. A title that sorts answers to "sort:<id>".
func (tb Table) Draw(f *Frame, t Theme, row func(i, y int)) {
	f.Put(tb.X, tb.Y, t.Text(None).Render(strings.Repeat(" ", max(0, tb.W))))
	for _, c := range tb.Cols {
		if c.W <= 0 {
			continue
		}
		label, st, zone := c.Title, t.Muted(None).Bold(true), ""
		if c.Sort != 0 {
			zone = "sort:" + strconv.Itoa(c.Sort)
			if c.Sort == tb.Sort {
				label, st = label+" \u25b4", t.Strong(None)
				if tb.Desc {
					label = c.Title + " \u25be"
				}
			}
		}
		pad := PadRight
		if c.Right {
			pad = PadLeft
		}
		f.Zone(zone, tb.X+c.X, tb.Y, st.Render(pad(label, c.W)))
	}
	f.Rule(t, tb.X, tb.Y+1, tb.W, None)
	for i := max(0, tb.Off); i < min(tb.N, tb.Off+tb.Rows); i++ {
		row(i, tb.Y+2+i-tb.Off)
	}
	f.ScrollMark(t, tb.X+tb.W, tb.Y+2, tb.Rows, tb.Off, tb.N)
}

// ScrollMark shows which part of n rows is on screen, when not all are.
func (f *Frame) ScrollMark(t Theme, x, y, rows, off, n int) {
	if rows <= 0 || n <= rows {
		return
	}
	size := max(1, rows*rows/n)
	top := min(off, n-rows) * (rows - size) / (n - rows)
	for i := range size {
		f.Put(x, y+top+i, t.Muted(None).Render("\u2503"))
	}
}

// Empty says in the place of the rows why there are none, then what to do.
func (f *Frame) Empty(t Theme, x, y, w int, why string, next ...string) {
	f.Put(x+TextX, y+1, t.Text(None).Render(Truncate(why, w-TextX-1)))
	for i, s := range next {
		f.Put(x+TextX, y+2+i, t.Muted(None).Render(Truncate(s, w-TextX-1)))
	}
}

// Fact is a labelled value in the details.
type Fact struct{ Label, Value string }

// Facts draws facts on shared columns, leaves out those without a value, and
// returns the next free row. Nothing is drawn from row end on.
func (f *Frame) Facts(t Theme, x, y, w, end int, facts ...Fact) int {
	labelW := 0
	for _, fact := range facts {
		labelW = max(labelW, Width(fact.Label)+2)
	}
	for _, fact := range facts {
		if fact.Value == "" || y >= end {
			continue
		}
		f.Put(x, y, Line(w, t.Text(None),
			Seg{Text: fact.Label, Style: t.Muted(None)},
			Seg{X: labelW, Text: Truncate(fact.Value, w-labelW), Style: t.Text(None)},
		))
		y++
	}
	return y
}
