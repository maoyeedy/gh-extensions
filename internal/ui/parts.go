package ui

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Seg is a piece of text at a column of a Line.
type Seg struct {
	X     int
	Text  string
	Style lipgloss.Style
}

// Line lays segments over a w-cell row filled with base. Segments are in
// column order; a segment is cut where the next one or the row ends.
func Line(w int, base lipgloss.Style, segs ...Seg) string {
	var b strings.Builder
	at := 0
	for i, s := range segs {
		end := w
		if i+1 < len(segs) {
			end = min(w, segs[i+1].X)
		}
		if s.X < at || s.X >= end || s.Text == "" {
			continue
		}
		if s.X > at {
			b.WriteString(base.Render(strings.Repeat(" ", s.X-at)))
		}
		cut := truncate(s.Text, end-s.X)
		b.WriteString(s.Style.Render(cut))
		at = s.X + Width(cut)
	}
	if at < w {
		b.WriteString(base.Render(strings.Repeat(" ", w-at)))
	}
	return b.String()
}

// ButtonKind says how a button looks. The filled button is always the one that
// Enter presses, so a screen has exactly one.
type ButtonKind int

// Button kinds.
const (
	Secondary ButtonKind = iota
	Primary
	Danger
	Disabled
)

// Button draws a one-row button on a surface, two cells wider than its label.
func (t Theme) Button(label string, kind ButtonKind, hover bool, on color.Color) string {
	padded := " " + label + " "
	switch kind {
	case Primary:
		return t.fill(t.Accent).Render(padded)
	case Danger:
		return t.fill(t.Danger).Render(padded)
	case Disabled:
		return paint(t.ghost, on).Render(padded)
	}
	if !t.tinted {
		return "[" + label + "]"
	}
	if hover {
		return t.Text(t.Hover).Render(padded)
	}
	return t.Text(t.Control).Render(padded)
}

// Tag draws a short label that says what kind of thing a row is.
func (t Theme) Tag() lipgloss.Style { return t.Tone(t.Success, t.Surface) }

// Tab draws a tab on the top bar. The open tab takes the page's background, so
// it reads as part of the page below.
func (t Theme) Tab(label, count string, open, hover bool) string {
	padded := " " + label + " " + count + " "
	switch {
	case open && !t.tinted:
		return lipgloss.NewStyle().Bold(true).Reverse(true).Render(padded)
	case open:
		return t.Strong(None).Render(" "+label+" ") + t.Muted(None).Render(count+" ")
	case hover:
		return t.Text(t.Surface).Render(padded)
	}
	return t.Muted(t.Surface).Render(padded)
}

// Field draws the box of a text field: its background, a leading mark and an
// optional note on the right. The input itself goes at column FieldText.
func (t Theme) Field(w int, mark, note string, focused bool) string {
	markStyle := t.Muted(t.Control)
	if focused {
		markStyle = t.Tone(t.Accent, t.Control)
	}
	left, right := " ", " "
	if !t.tinted {
		left, right = "[", "]"
	}
	noteX := max(2, w-2-Width(note))
	return Line(w, t.Text(t.Control),
		Seg{0, left, t.Text(t.Control)},
		Seg{1, mark, markStyle},
		Seg{noteX, note, t.Muted(t.Control)},
		Seg{w - 1, right, t.Text(t.Control)},
	)
}

// Count is a field's note: how many rows there are, and how many of them show
// when some are hidden. It is empty without rows.
func Count(shown, total int) string {
	switch {
	case total == 0:
		return ""
	case shown == total:
		return strconv.Itoa(total)
	}
	return fmt.Sprintf("%d of %d", shown, total)
}

// FieldText is the column where a field's input starts.
const FieldText = 3

// Width is the number of cells s takes, without escape sequences.
func Width(s string) int { return ansi.StringWidth(s) }

func truncate(s string, w int) string {
	if w <= 3 {
		return ansi.Truncate(s, max(0, w), "")
	}
	return ansi.Truncate(s, w, "...")
}
