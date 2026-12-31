package ui

import (
	"image/color"
	"strings"

	"charm.land/bubbles/v2/textinput"
)

// Button draws a button that answers to id and returns the column after it.
func (f *Frame) Button(t Theme, x, y int, id, label string, kind ButtonKind) int {
	zone := id
	if kind == Disabled {
		zone = ""
	}
	f.Zone(zone, x, y, t.Button(label, kind, id != "" && f.Hover == id, None))
	return x + Width(label) + 2
}

// FilterWidth is the number of cells of a filter with these labels. It is the
// longest one's, so nothing moves when the filter changes.
func FilterWidth(labels ...string) int {
	w := 0
	for _, s := range labels {
		w = max(w, Width(s))
	}
	return w + 2
}

// Filter draws a filter button of w cells that says what is shown now. One that
// is on is filled: with hue, or with the text colour when hue is None.
func (f *Frame) Filter(t Theme, x, y, w int, id, label string, on bool, hue color.Color) {
	label = PadRight(label, w-2)
	if !on {
		f.Button(t, x, y, id, label, Secondary)
		return
	}
	f.Zone(id, x, y, t.Badge(hue).Render(" "+label+" "))
}

// Search draws a text field of w cells with its mark, note and input.
func (f *Frame) Search(t Theme, x, y, w int, id, mark, note string, in textinput.Model, focused bool) {
	f.Zone(id, x, y, t.Field(w, mark, note, focused))
	f.Input(in, x+FieldText, y, w-FieldText-Width(note)-3, focused)
}

// Input draws a text input on a field and, when focused, puts the terminal's
// cursor in it.
func (f *Frame) Input(in textinput.Model, x, y, w int, focused bool) {
	in.SetWidth(max(1, w-1))
	in.SetCursor(in.Position())
	view := in.View()
	if in.Value() == "" {
		// The widget draws its placeholder one cell at a time; draw it whole.
		view = in.Styles().Blurred.Placeholder.Render(Truncate(in.Placeholder, w))
	}
	f.Put(x, y, view)
	if c := in.Cursor(); focused && c != nil {
		c.X, c.Y = c.X+x, y
		f.Cursor = c
	}
}

// Hint is a key and what it does, in one or two words. ID is the zone a click
// on it answers to.
type Hint struct{ ID, Key, Word string }

const maxHints = 5

// Footer draws the last row: the keys that matter now from the left, help last,
// and a message at the right end. A hint without room is left out whole; the
// message always shows.
func (f *Frame) Footer(t Theme, hints []Hint, msg string, failed bool) {
	y := f.H - 1
	f.Put(0, y, t.Text(t.Surface).Render(strings.Repeat(" ", f.W)))
	right := f.W - 2
	if msg != "" {
		st := t.Text(t.Surface)
		if failed {
			st = t.Tone(t.Danger, t.Surface)
		}
		msg = Truncate(msg, f.W-4)
		right -= Width(msg)
		f.Put(right, y, st.Render(msg))
		right -= 3
	}
	// The last hint is help, or the way out, so it has its place first.
	shown := hints[:0:0]
	for _, h := range hints {
		if h.Key != "" && h.Word != "" {
			shown = append(shown, h)
		}
	}
	width := func(h Hint) int { return Width(h.Key) + 1 + Width(h.Word) }
	x := 2
	for i, h := range shown {
		last := i == len(shown)-1
		if !last && (i >= maxHints-1 || x+width(h)+3+width(shown[len(shown)-1]) > right) {
			continue
		}
		if x+width(h) > right {
			break
		}
		f.Zone(h.ID, x, y, t.Strong(t.Surface).Render(h.Key)+t.Muted(t.Surface).Render(" "+h.Word))
		x += width(h) + 3
	}
}
