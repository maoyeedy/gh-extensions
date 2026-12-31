package ui

import (
	"image"
)

// MenuItem is one row of a menu. An empty ID is a separator.
type MenuItem struct {
	ID, Label, Key   string
	Danger, Disabled bool
}

func (i MenuItem) selectable() bool { return i.ID != "" && !i.Disabled }

// Menu is a list of actions opened next to a row. It has one level: a second
// level only hides actions.
type Menu struct {
	Items []MenuItem
	Sel   int
	rect  image.Rectangle
}

const menuPad = 2

// NewMenu places a menu under row y at column x, or above the row when there
// is no room below.
func NewMenu(items []MenuItem, x, y, screenW, screenH int) *Menu {
	label, hint := 0, 0
	for _, it := range items {
		label = max(label, Width(it.Label))
		hint = max(hint, Width(it.Key))
	}
	w := min(menuPad+label+4+hint+menuPad, screenW)
	h := min(len(items)+2, screenH)
	top := y + 1
	if top+h > screenH {
		top = y - h
	}
	left := max(0, min(x, screenW-w))
	top = max(0, min(top, screenH-h))
	m := &Menu{Items: items, Sel: -1, rect: image.Rect(left, top, left+w, top+h)}
	m.Move(1)
	return m
}

// Move selects the next usable item in direction d, stopping at the ends.
func (m *Menu) Move(d int) {
	for i := m.Sel + d; i >= 0 && i < len(m.Items); i += d {
		if m.Items[i].selectable() {
			m.Sel = i
			return
		}
	}
}

// Select selects the item with the given id and reports whether it is usable.
func (m *Menu) Select(id string) bool {
	for i, it := range m.Items {
		if it.ID == id && it.selectable() {
			m.Sel = i
			return true
		}
	}
	return false
}

// Selected returns the selected item's id, or "".
func (m *Menu) Selected() string {
	if m.Sel < 0 || m.Sel >= len(m.Items) {
		return ""
	}
	return m.Items[m.Sel].ID
}

// Draw paints the menu. Rows answer to "menu:<id>", the surface to "menu".
func (m *Menu) Draw(f *Frame, t Theme) {
	f.Outline(t, "menu", m.rect)
	x, w := m.rect.Min.X+1, m.rect.Dx()-2
	pad := m.rect.Min.X + menuPad - x
	// A menu taller than the screen scrolls to keep the selection in view.
	off := max(0, m.Sel-(m.rect.Dy()-2)+1)
	for i, it := range m.Items {
		y := m.rect.Min.Y + 1 + i - off
		if i < off {
			continue
		}
		if y >= m.rect.Max.Y-1 {
			break
		}
		if it.ID == "" {
			f.Rule(t, x+pad, y, w-2*pad, None)
			continue
		}
		base, label, hint := t.Text(None), t.Text(None), t.Muted(None)
		switch {
		case it.Disabled:
			label = t.Tone(t.ghost, None)
			hint = label
		case i == m.Sel && it.Danger:
			base = t.fill(t.Danger)
			label, hint = base, base
		case i == m.Sel:
			base = t.fill(t.Accent)
			label, hint = base, base
		case it.Danger:
			label = t.Tone(t.Danger, None)
		}
		f.Zone("menu:"+it.ID, x, y, Line(w, base,
			Seg{X: pad, Text: it.Label, Style: label},
			Seg{X: w - pad - Width(it.Key), Text: it.Key, Style: hint},
		))
	}
}
