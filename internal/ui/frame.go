package ui

import (
	"image"
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Frame is one screen. Parts are drawn in order; a part drawn with Zone can be
// found again by position, so drawing and clicking share one source of truth.
type Frame struct {
	W, H   int
	Cursor *tea.Cursor
	Hover  string // the zone under the pointer
	layers []*lipgloss.Layer
}

// NewFrame returns an empty screen of w by h cells.
func NewFrame(w, h int) *Frame { return &Frame{W: w, H: h} }

// Put draws s with its top-left cell at x, y.
func (f *Frame) Put(x, y int, s string) { f.Zone("", x, y, s) }

// Zone draws s and makes its cells answer to id.
func (f *Frame) Zone(id string, x, y int, s string) {
	f.layers = append(f.layers, lipgloss.NewLayer(s).ID(id).X(x).Y(y))
}

// Hit returns the id of the topmost zone at x, y, or "".
func (f *Frame) Hit(x, y int) string {
	return lipgloss.NewCompositor(f.layers...).Hit(x, y).ID()
}

// Find returns the cells covered by the zone id.
func (f *Frame) Find(id string) (image.Rectangle, bool) {
	for i := len(f.layers) - 1; i >= 0; i-- {
		if l := f.layers[i]; id != "" && l.GetID() == id {
			return image.Rect(l.GetX(), l.GetY(), l.GetX()+l.Width(), l.GetY()+l.Height()), true
		}
	}
	return image.Rectangle{}, false
}

// String renders the screen.
func (f *Frame) String() string {
	return lipgloss.NewCanvas(f.W, f.H).Compose(lipgloss.NewCompositor(f.layers...)).Render()
}

// Recede turns everything drawn so far into plain grey text that no longer
// answers to clicks, ready for a dialog on top.
func (f *Frame) Recede(t Theme) {
	lines := strings.Split(ansi.Strip(f.String()), "\n")
	f.layers, f.Cursor = nil, nil
	for y, line := range lines {
		f.Put(0, y, t.Tone(t.ghost, None).Render(line))
	}
}

// Outline draws the box of a menu or dialog: a square line on the page's own
// background. A cell has one background, so on a surface colour half a cell of
// it would show outside the line.
func (f *Frame) Outline(t Theme, id string, r image.Rectangle) {
	w, h := r.Dx(), r.Dy()
	if w < 2 || h < 2 {
		return
	}
	line := t.Tone(t.Edge, None)
	edge := strings.Repeat("\u2500", w-2)
	side := line.Render("\u2502") + strings.Repeat(" ", w-2) + line.Render("\u2502") + "\n"
	f.Zone(id, r.Min.X, r.Min.Y, line.Render("\u250c"+edge+"\u2510")+"\n"+strings.Repeat(side, h-2)+line.Render("\u2514"+edge+"\u2518"))
}

// Rule draws a horizontal line.
func (f *Frame) Rule(t Theme, x, y, w int, on color.Color) {
	f.Put(x, y, t.Tone(t.Line, on).Render(strings.Repeat("\u2500", max(0, w))))
}

// Center returns a w by h rectangle in the middle of the screen.
func (f *Frame) Center(w, h int) image.Rectangle {
	w, h = min(w, f.W), min(h, f.H)
	x, y := (f.W-w)/2, (f.H-h)/2
	return image.Rect(x, y, x+w, y+h)
}
