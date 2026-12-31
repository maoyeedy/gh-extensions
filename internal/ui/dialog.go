package ui

import (
	"image"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Space inside a dialog comes from groups, not from the border: one empty
// cell beside the text, one blank row between title, body and buttons. The
// border never counts as padding. A low window drops the blank rows first.
const (
	panelPadX = 1
	panelGap  = 1
)

// Panel draws a dialog's box and its title, wrapped to w cells, with one empty
// cell on each side. It returns the content area of w by h cells below one
// blank row under the title. Put one blank row after the body's lines and the
// buttons on the last row of the area (h = body rows + 2). The box answers to
// "dialog". Call Recede first.
func (f *Frame) Panel(t Theme, title string, w, h int) image.Rectangle {
	titles := strings.Split(ansi.Wrap(title, w, ""), "\n")
	gap := panelGap
	if len(titles)+h+gap+2 > f.H {
		gap = 0
	}
	h = min(h, max(0, f.H-len(titles)-gap-2))
	r := f.Center(w+2*panelPadX+2, len(titles)+gap+h+2)
	f.Outline(t, "dialog", r)
	x := r.Min.X + 1 + panelPadX
	for i, line := range titles {
		f.Put(x, r.Min.Y+1+i, t.Strong(None).Render(Truncate(line, w)))
	}
	top := r.Min.Y + 1 + len(titles) + gap
	return image.Rect(x, top, x+w, top+h)
}

// PanelWidth is the widest content a dialog can have in this window.
func (f *Frame) PanelWidth() int { return max(1, f.W-2*panelPadX-4) }

// Answer is what the user decided in a dialog.
type Answer int

// Answers.
const (
	Undecided Answer = iota
	Yes
	No
)

// Confirm asks before something that cannot be taken back. Enter presses
// Cancel until the user moves to the action. The key that opened the dialog
// does nothing in it, because a key held down repeats.
type Confirm struct {
	Title   string   // names the thing: Delete "notes.md"?
	Lines   []string // what is lost and what stays
	Action  string   // the button: Delete
	OnYes   bool     // Enter presses the action
	Failed  string   // why the last try did not work
	Working string   // what is going on; the buttons are off meanwhile
}

// Draw draws the dialog: title, a blank row, the lines, a blank row and the
// buttons. Long lines wrap, so a name is never cut unseen. In a low window
// Lines give way first, then the end of the title.
func (c Confirm) Draw(f *Frame, t Theme) {
	w := max(Width(c.Title), Width(c.Action)+Width("Cancel")+5)
	for _, s := range append([]string{c.Failed, c.Working}, c.Lines...) {
		w = max(w, Width(s))
	}
	w = min(w, f.PanelWidth(), 72)
	type line struct {
		text string
		bad  bool
	}
	wrap := func(s string, bad bool) (lines []line) {
		if s != "" {
			for _, part := range strings.Split(ansi.Wrap(s, w, ""), "\n") {
				lines = append(lines, line{part, bad})
			}
		}
		return lines
	}
	news := append(wrap(c.Failed, true), wrap(c.Working, false)...)
	var lines []line
	for _, s := range c.Lines {
		lines = append(lines, wrap(s, false)...)
	}
	title := strings.Split(ansi.Wrap(c.Title, w, ""), "\n")
	room := f.H - len(title) - 5 // 2 borders, a gap under the title and one above the buttons, 1 button row
	if room < 2 {
		room = max(2, f.H-len(title)-3)
	}
	if most := max(1, room-len(news)); len(title) > most {
		title = title[:most]
		title[most-1] = Truncate(title[most-1]+"...", w)
	}
	room = f.H - len(title) - 5
	if most := max(0, room-len(news)); len(lines) > most {
		lines = lines[:most]
		if most > 0 {
			lines[most-1].text = Truncate(lines[most-1].text+"...", w)
		}
	}
	lines = append(lines, news...)
	in := f.Panel(t, strings.Join(title, "\n"), w, len(lines)+2)
	for i, l := range lines {
		st := t.Text(None)
		if l.bad {
			st = t.Tone(t.Danger, None)
		}
		if y := in.Min.Y + i; y < in.Max.Y-2 {
			f.Put(in.Min.X, y, st.Render(l.text))
		}
	}
	yes, no := Secondary, Primary
	switch {
	case c.Working != "":
		yes, no = Disabled, Disabled
	case c.OnYes:
		yes, no = Danger, Secondary
	}
	x := f.Button(t, in.Min.X, in.Max.Y-1, "dialog:yes", c.Action, yes)
	f.Button(t, x+1, in.Max.Y-1, "dialog:no", "Cancel", no)
}

// Key handles a key press by its name.
func (c *Confirm) Key(k string) Answer {
	if c.Working != "" {
		return Undecided
	}
	switch k {
	case "esc", "n", "q":
		return No
	case "y":
		return Yes
	case "left", "right", "tab", "shift+tab", "h", "l":
		c.OnYes = !c.OnYes
	case "enter":
		if c.OnYes {
			return Yes
		}
		return No
	}
	return Undecided
}

// Click handles a click on a zone. Only the buttons answer.
func (c *Confirm) Click(zone string) Answer {
	switch {
	case c.Working != "":
	case zone == "dialog:yes":
		return Yes
	case zone == "dialog:no":
		return No
	}
	return Undecided
}

// Help draws the shortcuts in groups, then notes about the mouse. Groups go in
// two columns when one is too tall for the window.
func (f *Frame) Help(t Theme, groups [][]Hint, notes ...string) {
	keyW, wordW, total := 0, 0, 0
	for i, g := range groups {
		if i > 0 {
			total++
		}
		total += len(g)
		for _, h := range g {
			keyW, wordW = max(keyW, Width(h.Key)), max(wordW, Width(h.Word))
		}
	}
	keyW += 3
	colW := keyW + wordW
	room := f.H - 6 // borders, two gaps and a last row
	cols := [][][]Hint{groups}
	if total > room && len(groups) > 1 && 2*colW+4 <= f.PanelWidth() {
		n, at := 0, 0
		for at < len(groups)-1 && n < total/2 {
			n += len(groups[at]) + 1
			at++
		}
		cols = [][][]Hint{groups[:at], groups[at:]}
	}
	tall := 0
	for _, col := range cols {
		n := len(col) - 1
		for _, g := range col {
			n += len(g)
		}
		tall = max(tall, n)
	}
	w, h := len(cols)*(colW+4)-4, tall
	if len(notes) > 0 && tall+1+len(notes)+2 <= f.H-4 {
		h += 1 + len(notes)
		for _, s := range notes {
			w = max(w, Width(s))
		}
	} else {
		notes = nil
	}
	w = min(w, f.PanelWidth())
	in := f.Panel(t, "Shortcuts", w, h+2)
	for i, col := range cols {
		x, y := in.Min.X+i*(colW+4), in.Min.Y
		for _, g := range col {
			for _, hint := range g {
				if y < in.Max.Y-1 {
					f.Put(x, y, Line(min(colW, in.Max.X-x), t.Text(None), Seg{Text: hint.Key, Style: t.Strong(None)}, Seg{X: keyW, Text: hint.Word, Style: t.Text(None)}))
				}
				y++
			}
			y++
		}
	}
	for i, s := range notes {
		f.Put(in.Min.X, in.Min.Y+tall+1+i, t.Muted(None).Render(Truncate(s, w)))
	}
}
