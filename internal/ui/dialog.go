package ui

import (
	"image"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const (
	panelPadX = 3
	panelPadY = 1
)

// Panel draws a dialog's box and title and returns the area for a content of
// w by h cells. The box answers to "dialog". Call Recede first.
func (f *Frame) Panel(t Theme, title string, w, h int) image.Rectangle {
	r := f.Center(w+2*panelPadX, h+2*panelPadY+2)
	f.Outline(t, "dialog", r)
	in := image.Rect(r.Min.X+panelPadX, r.Min.Y+panelPadY, r.Max.X-panelPadX, r.Max.Y-panelPadY)
	f.Put(in.Min.X, in.Min.Y, t.Strong(None).Render(Truncate(title, in.Dx())))
	in.Min.Y += 2
	return in
}

// PanelWidth is the widest content a dialog can have in this window.
func (f *Frame) PanelWidth() int { return max(1, f.W-2*panelPadX-2) }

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

// Draw draws the dialog. Long lines wrap, so a name is never cut unseen. In a
// low window Lines give way first, then the end of the title.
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
	// Around the lines: the box, a gap and the buttons. The first title line is
	// part of the box.
	room := f.H - 2*panelPadY - 4
	title := strings.Split(ansi.Wrap(c.Title, w, ""), "\n")
	if most := max(1, room-len(news)); len(title) > most {
		title = title[:most]
		title[most-1] = Truncate(title[most-1]+"...", w)
	}
	var lines []line
	for _, s := range c.Lines {
		lines = append(lines, wrap(s, false)...)
	}
	if most := max(0, room-len(news)-len(title)+1); len(lines) > most {
		lines = lines[:most]
		if most > 0 {
			lines[most-1].text = Truncate(lines[most-1].text+"...", w)
		}
	}
	lines = append(lines, news...)
	in := f.Panel(t, title[0], w, len(title)-1+len(lines)+2)
	y := in.Min.Y
	if len(title) > 1 {
		y--
		for _, s := range title[1:] {
			f.Put(in.Min.X, y, t.Strong(None).Render(s))
			y++
		}
		y++
	}
	for _, l := range lines {
		st := t.Text(None)
		if l.bad {
			st = t.Tone(t.Danger, None)
		}
		if y < in.Max.Y-1 {
			f.Put(in.Min.X, y, st.Render(l.text))
			y++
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
	room := f.H - 2*panelPadY - 4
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
	if len(notes) > 0 && tall+1+len(notes) <= room {
		h += 1 + len(notes)
		for _, s := range notes {
			w = max(w, Width(s))
		}
	} else {
		notes = nil
	}
	w = min(w, f.PanelWidth())
	in := f.Panel(t, "Shortcuts", w, h)
	for i, col := range cols {
		x, y := in.Min.X+i*(colW+4), in.Min.Y
		for _, g := range col {
			for _, hint := range g {
				if y < in.Max.Y {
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
