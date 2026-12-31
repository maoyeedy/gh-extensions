package tuikit

import (
	"image"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/internal/ui"
)

// Panel is one outlined dialog. Cancel is the default unless Confirm is set;
// y and n also answer.
type Panel struct {
	Title   string
	Lines   []string
	Primary string // action button
	Second  string // other button, usually Cancel
	Confirm bool   // danger button when true
	Focus   bool   // true means Primary is the default
}

const panelPadX, panelPadY = 3, 1

// Open draws a dialog outline and returns the content rectangle inside it.
func Open(f *ui.Frame, t ui.Theme, id, title string, w, h int) image.Rectangle {
	r := f.Center(w+2*panelPadX, h+2*panelPadY+2)
	f.Outline(t, id, r)
	in := image.Rect(r.Min.X+panelPadX, r.Min.Y+panelPadY, r.Max.X-panelPadX, r.Max.Y-panelPadY)
	f.Put(in.Min.X, in.Min.Y, t.Strong(ui.None).Render(Truncate(title, in.Dx())))
	in.Min.Y += 2
	return in
}

// Draw paints a confirmation panel with two buttons.
func (p Panel) Draw(f *ui.Frame, t ui.Theme) {
	w := ui.Width(p.Title)
	for _, s := range p.Lines {
		w = max(w, ui.Width(s))
	}
	if p.Primary != "" {
		w = max(w, ui.Width(p.Primary)+ui.Width(p.Second)+5)
	}
	w = min(max(w, 32), f.W-2*panelPadX)
	// title, one blank, the body lines, one blank, the buttons
	h := 2 + len(p.Lines)
	in := Open(f, t, "dialog", p.Title, w, h)
	for i, s := range p.Lines {
		f.Put(in.Min.X, in.Min.Y+i, t.Text(ui.None).Render(Truncate(s, in.Dx())))
	}
	if p.Primary == "" {
		return
	}
	action, cancel := ui.Secondary, ui.Primary
	switch {
	case p.Focus && p.Confirm:
		action, cancel = ui.Danger, ui.Secondary
	case p.Focus:
		action, cancel = ui.Primary, ui.Secondary
	case p.Confirm:
		action, cancel = ui.Danger, ui.Primary
	}
	x := in.Min.X
	f.Zone(
		"dialog:confirm",
		x,
		in.Max.Y-1,
		t.Button(p.Primary, action, f.Hit(x, in.Max.Y-1) == "dialog:confirm", ui.None),
	)
	x += ui.Width(p.Primary) + 3
	f.Zone("dialog:cancel", x, in.Max.Y-1, t.Button(p.Second, cancel, f.Hit(x, in.Max.Y-1) == "dialog:cancel", ui.None))
}

// ConfirmKey answers y/n/enter/esc/tab for a Panel.
func (p *Panel) ConfirmKey(msg tea.KeyPressMsg) string {
	switch msg.String() {
	case "y":
		return "confirm"
	case "n", "esc", "q":
		return "cancel"
	case "enter":
		if p.Focus {
			return "confirm"
		}
		return "cancel"
	case "left", "right", "tab", "shift+tab", "h", "l":
		p.Focus = !p.Focus
	}
	return ""
}
