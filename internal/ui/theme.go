// Package ui is the design kit for the terminal screens. It is copied as it is
// into the other farm apps (just ui-kit in the farm), so never edit a copy and
// import nothing of an app here: colour roles, the
// few parts every screen is built from, and a frame that remembers what was
// drawn where so a click always lands on what the user sees.
package ui

import (
	"image/color"
	"math"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

// None leaves a foreground or background at the terminal's own default.
var None color.Color = lipgloss.NoColor{}

// Theme holds the colour roles. Hues come from the terminal's ANSI palette.
// Greys are mixed from the terminal's real background and foreground, so they
// sit correctly on any light or dark theme.
//
// SGR faint is never used: Windows Terminal halves the RGB value, which turns
// secondary text darker than primary text on a light background.
type Theme struct {
	tinted bool
	fg, bg color.Color

	Accent  color.Color // what Enter acts on: the selection and the default button
	Danger  color.Color
	Success color.Color
	Warning color.Color

	Surface color.Color // bars and tags
	Control color.Color // fields, buttons, a selection without focus
	Hover   color.Color // a button under the pointer
	Line    color.Color // rules and dividers
	Edge    color.Color // the outline of a menu or dialog
	ghost   color.Color // the screen behind a dialog
}

// NewTheme builds the roles. Without a known background, below 256 colours or
// under NO_COLOR there are no greys, and parts fall back to reverse video,
// brackets and borders.
func NewTheme(fg, bg color.Color, profile colorprofile.Profile, noColor bool) Theme {
	t := Theme{
		Accent: None, Danger: None, Success: None, Warning: None,
		Surface: None, Control: None, Hover: None, Line: None, Edge: None, ghost: None,
	}
	if noColor {
		return t
	}
	light := bg != nil && luminance(bg) > 0.4
	t.Accent = lipgloss.Color("12")
	if light {
		t.Accent = lipgloss.Color("4")
	}
	t.Danger = lipgloss.Color("1")
	t.Success = lipgloss.Color("2")
	t.Warning = lipgloss.Color("3")
	if bg == nil || profile < colorprofile.ANSI256 {
		return t
	}
	if fg == nil {
		fg = color.RGBA{0xd8, 0xd8, 0xd8, 0xff}
		if light {
			fg = color.RGBA{0x30, 0x30, 0x30, 0xff}
		}
	}
	t.tinted, t.fg, t.bg = true, fg, bg
	t.Surface = mix(bg, fg, 0.07)
	t.Control = mix(bg, fg, 0.18)
	t.Hover = mix(bg, fg, 0.28)
	t.Line = mix(bg, fg, 0.28)
	t.Edge = mix(bg, fg, 0.55)
	t.ghost = mix(bg, fg, 0.38)
	return t
}

// Tinted reports whether grey surfaces are available.
func (t Theme) Tinted() bool { return t.tinted }

func paint(fg, bg color.Color) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(fg).Background(bg)
}

// Text is body text on the given surface.
func (t Theme) Text(on color.Color) lipgloss.Style { return paint(None, on) }

// Strong is a title or a key name. It names the text colour: with its default
// settings Windows Terminal draws bold in a heavier font only for RGB colours.
func (t Theme) Strong(on color.Color) lipgloss.Style {
	fg := None
	if t.tinted {
		fg = t.fg
	}
	return paint(fg, on).Bold(true)
}

// Tone is text in one of the state colours.
func (t Theme) Tone(c, on color.Color) lipgloss.Style { return paint(c, on) }

// Muted is secondary text. It is as light as 4.5:1 contrast on the surface
// allows, so it stays readable on every terminal theme.
func (t Theme) Muted(on color.Color) lipgloss.Style {
	if !t.tinted {
		return t.Text(on)
	}
	surface := on
	if on == None {
		surface = t.bg
	}
	c := t.fg
	for step := 0.05; step <= 0.4; step += 0.05 {
		next := mix(t.fg, surface, step)
		if contrast(next, surface) < 4.5 {
			break
		}
		c = next
	}
	return paint(c, on)
}

// Selected is the selected row. It fills with the accent while the list takes
// keys and with grey while something else does.
func (t Theme) Selected(active bool) lipgloss.Style {
	switch {
	case active:
		return t.fill(t.Accent)
	case t.tinted:
		return t.Text(t.Control)
	default:
		return lipgloss.NewStyle().Underline(true)
	}
}

func (t Theme) fill(c color.Color) lipgloss.Style {
	if t.tinted {
		return paint(t.bg, c).Bold(true)
	}
	return paint(c, None).Bold(true).Reverse(true)
}

// Badge is a filled label in a colour that belongs to the app, such as the
// filter that is on. None fills with the text colour.
func (t Theme) Badge(c color.Color) lipgloss.Style {
	if c == None && t.tinted {
		c = t.fg
	}
	return t.fill(c)
}

func rgb(c color.Color) (r, g, b float64) {
	r16, g16, b16, _ := c.RGBA()
	return float64(r16) / 0xffff, float64(g16) / 0xffff, float64(b16) / 0xffff
}

// mix moves from a towards b by amount (0 to 1).
func mix(a, b color.Color, amount float64) color.Color {
	ar, ag, ab := rgb(a)
	br, bg, bb := rgb(b)
	at := func(x, y float64) uint8 { return uint8(math.Round((x + (y-x)*amount) * 255)) }
	return color.RGBA{at(ar, br), at(ag, bg), at(ab, bb), 0xff}
}

func luminance(c color.Color) float64 {
	r, g, b := rgb(c)
	lin := func(v float64) float64 {
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

func contrast(a, b color.Color) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}
