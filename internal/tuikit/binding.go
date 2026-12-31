// Package tuikit holds the few things the gh extensions share beyond the
// design kit in internal/ui: one binding table, the footer, help, a table
// header/row helper and the outlined dialogs. It owns no styles or colours.
package tuikit

import (
	"image"
	"slices"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/maoyeedy/gh-extensions/internal/ui"
)

// Binding associates keystrokes with a key name, a short footer word and a
// full description for help. Keys, buttons, footer and help all read this.
type Binding struct {
	keys    []string
	helpKey string
	footKey string
	id      string
	short   string
	help    string
}

// NewBinding builds a Binding.
func NewBinding(keys []string, helpKey, short, help string) Binding {
	return Binding{keys: keys, helpKey: helpKey, short: short, help: help}
}

// WithFootKey shows a shorter key in the footer while help keeps the full one.
func (b Binding) WithFootKey(k string) Binding {
	b.footKey = k
	return b
}

// WithID sets the click zone id a footer hint answers to. Without one the
// zone keeps the key name it shows.
func (b Binding) WithID(id string) Binding {
	b.id = id
	return b
}

// ZoneID is the id a footer hint for b answers to.
func (b Binding) ZoneID() string {
	if b.id != "" {
		return b.id
	}
	return b.footerKey()
}

func (b Binding) footerKey() string {
	if b.footKey != "" {
		return b.footKey
	}
	return b.helpKey
}

// BindingHelp is the rendered help pair of a Binding.
type BindingHelp struct {
	Key   string
	Short string
	Desc  string
}

// HelpGroup is a titled group of bindings rendered in the help dialog.
type HelpGroup struct {
	Title    string
	Bindings []Binding
}

// Help returns the binding's help pair.
func (b Binding) Help() BindingHelp {
	return BindingHelp{Key: b.helpKey, Short: b.short, Desc: b.help}
}

// Enabled reports whether the binding matches any keystrokes.
func (b Binding) Enabled() bool { return b.keys != nil }

// Matches reports whether msg activates b.
func Matches(msg tea.KeyPressMsg, b Binding) bool {
	if !b.Enabled() {
		return false
	}
	return slices.Contains(b.keys, msg.String())
}

// Hint renders one footer key/word pair on the footer surface.
func Hint(t ui.Theme, b Binding) string {
	if b.short == "" {
		return ""
	}
	return t.Strong(t.Surface).Render(b.footerKey()+" ") + t.Muted(t.Surface).Render(b.short)
}

// DrawFooter paints the surface bar, hints from the left and messages at the
// right end. Help is the last hint. Hints are dropped whole when there is no
// room; a message is never dropped and never covers a hint. Failure messages
// are red; success uses the default text colour.
func DrawFooter(f *ui.Frame, t ui.Theme, hints []Binding, msg string, fail bool, help Binding) {
	y, w := f.H-1, f.W
	f.Put(0, y, t.Text(t.Surface).Render(repeat(" ", w)))

	right := max(2, w-2)
	if msg != "" {
		st := t.Text(t.Surface)
		if fail {
			st = t.Tone(t.Danger, t.Surface)
		}
		s := Truncate(msg, max(1, w-4))
		right -= ui.Width(s)
		f.Put(max(2, right), y, st.Render(s))
		right -= 3
	}

	all := make([]Binding, 0, len(hints)+1)
	all = append(all, hints...)
	all = append(all, help)
	x := 2
	n := 0
	for _, b := range all {
		if n >= 5 || b.short == "" || !b.Enabled() {
			continue
		}
		s := Hint(t, b)
		if x+ui.Width(s) > right {
			break
		}
		zone := ""
		if z := b.ZoneID(); z != "" {
			zone = "cmd:" + z
		}
		f.Zone(zone, x, y, s)
		x += ui.Width(s) + 3
		n++
	}
}

func repeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	out := make([]byte, 0, len(s)*n)
	for range n {
		out = append(out, s...)
	}
	return string(out)
}

// Truncate cuts raw text to w cells with "..." when shortened.
func Truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if ui.Width(s) <= w {
		return s
	}
	if w <= 3 {
		return ansi.Truncate(s, w, "")
	}
	return ansi.Truncate(s, w, "...")
}

// TruncateStart cuts from the left so the tail of a path survives.
func TruncateStart(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if ui.Width(s) <= w {
		return s
	}
	if w <= 3 {
		return ansi.Truncate(s, w, "")
	}
	var clusters []string
	var widths []int
	for i := 0; i < len(s); {
		c, cw := ansi.FirstGraphemeCluster(s[i:], ansi.GraphemeWidth)
		clusters = append(clusters, c)
		widths = append(widths, cw)
		i += len(c)
	}
	budget := w - 3
	at, k := 0, len(clusters)
	for k > 0 && at+widths[k-1] <= budget {
		at += widths[k-1]
		k--
	}
	return "..." + strings.Join(clusters[k:], "")
}

// PadRight pads s to w cells, cutting with "..." when needed.
func PadRight(s string, w int) string {
	if ui.Width(s) > w {
		return Truncate(s, w)
	}
	return s + repeat(" ", w-ui.Width(s))
}

// PadLeft pads s on the left to w cells.
func PadLeft(s string, w int) string {
	if ui.Width(s) > w {
		return Truncate(s, w)
	}
	return repeat(" ", w-ui.Width(s)) + s
}

// DrawHelp paints the outlined help dialog built from groups.
func DrawHelp(f *ui.Frame, t ui.Theme, groups []HelpGroup, closeKey string) {
	var rows []string
	for _, g := range groups {
		if len(g.Bindings) == 0 {
			continue
		}
		if len(rows) > 0 {
			rows = append(rows, "")
		}
		rows = append(rows, t.Strong(ui.None).Render(g.Title))
		for _, b := range g.Bindings {
			if !b.Enabled() || b.help == "" {
				continue
			}
			h := b.Help()
			rows = append(rows, t.Strong(ui.None).Render(h.Key)+"  "+t.Muted(ui.None).Render(h.Desc))
		}
	}
	w := 40
	for _, s := range rows {
		w = max(w, ui.Width(s))
	}
	r := f.Center(w+4, len(rows)+5)
	f.Outline(t, "dialog", r)
	in := r.Min.Add(image.Pt(2, 1))
	f.Put(in.X, in.Y, t.Strong(ui.None).Render("Shortcuts"))
	for i, s := range rows {
		f.Put(in.X, in.Y+2+i, s)
	}
	f.Zone("dialog:close", in.X, r.Max.Y-2, t.Strong(ui.None).Render(closeKey)+"  "+t.Muted(ui.None).Render("close"))
}

// Column describes one table column by its x and width within a row.
type Column struct {
	ID    int
	Title string
	X, W  int
	Right bool
}

// DrawHeader paints a table's header row, rule and sort arrows.
func DrawHeader(f *ui.Frame, t ui.Theme, x, y, w int, cols []Column, sortID int, desc bool) {
	segs := make([]ui.Seg, 0, len(cols)*2)
	for _, c := range cols {
		label, st := c.Title, t.Muted(ui.None).Bold(true)
		if c.ID == sortID && c.ID >= 0 {
			mark := " \u25b4"
			if desc {
				mark = " \u25be"
			}
			label, st = label+mark, t.Strong(ui.None)
		}
		pad := PadRight
		if c.Right {
			pad = PadLeft
		}
		segs = append(segs, ui.Seg{X: c.X, Text: pad(label, c.W), Style: st})
		if c.ID >= 0 {
			zone := "sort:" + Itoa(c.ID)
			f.Zone(zone, x+c.X, y, ui.Line(c.W, t.Text(ui.None), ui.Seg{X: 0, Text: pad(label, c.W), Style: st}))
		}
	}
	f.Put(x, y, ui.Line(w, t.Text(ui.None), segs...))
	f.Rule(t, x, y+1, w, ui.None)
}

// Itoa converts a non-negative integer to decimal.
func Itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// TruncateCodeLine clips an ANSI-coloured line to width cells without wrapping.
func TruncateCodeLine(line string, width int) string {
	if width <= 0 {
		return ""
	}
	if ui.Width(line) <= width {
		return line
	}
	return ansi.Truncate(line, width, "")
}

// ToastDuration returns how long a status message stays: errors 8 s, success
// 3 s.
func ToastDuration(isErr bool) time.Duration {
	if isErr {
		return 8 * time.Second
	}
	return 3 * time.Second
}

// PasteLine reduces pasted text to a single sanitized line.
func PasteLine(s string) string {
	s = strings.TrimLeft(ansi.Strip(s), "\r\n")
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, s)
}

// StripANSI removes SGR escape sequences.
func StripANSI(s string) string {
	if !strings.ContainsRune(s, '\x1b') {
		return s
	}
	return ansi.Strip(s)
}
