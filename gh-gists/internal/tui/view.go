package tui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

const (
	MinWidth  = 40
	MinHeight = 20
	sideWidth = 100

	// filterMax is the longest filter label ("Public"/"Secret"); buttons
	// reserve it plus one cell of padding on each side.
	filterMax = 6
)

type layout struct {
	tooSmall bool
	side     bool
	listW    int
	headerY  int
	rowsY    int
	rows     int
	detailX  int
	detailW  int
	detailY  int
	detailH  int
}

func (m model) layout() layout {
	l := layout{
		tooSmall: m.w < MinWidth || m.h < MinHeight,
		listW:    m.w,
		headerY:  2,
	}
	l.rowsY = l.headerY + 2
	bottom := m.h - 2
	if m.w >= sideWidth {
		l.side = true
		l.listW = max(40, m.w*45/100)
		l.detailX = l.listW + 3
		l.detailW = m.w - l.detailX - 2
		l.detailY = 0
		l.detailH = m.h - 1
		l.rows = max(0, bottom-l.rowsY)
	} else {
		l.detailW = m.w
		l.detailY = bottom - 9
		l.detailH = m.h - l.detailY
		l.rows = max(0, l.detailY-2-l.rowsY)
	}
	return l
}

func (m model) listBodyHeight() int { return m.layout().rows }
func (m model) detailWidth() int    { return m.layout().detailW }

func (m model) View() tea.View {
	v := tea.View{AltScreen: true, WindowTitle: "gh gists", MouseMode: tea.MouseModeAllMotion}
	if m.w <= 0 || m.h <= 0 || !m.cfg.colors.Ready() {
		return v
	}
	f := m.frame()
	v.SetContent(f.String())
	v.Cursor = f.Cursor
	return v
}

func (m model) frame() *ui.Frame {
	f := ui.NewFrame(m.w, m.h)
	lay := m.layout()
	if lay.tooSmall {
		msg := fmt.Sprintf("Window too small (%dx%d needed)", MinWidth, MinHeight)
		f.Put(max(0, (m.w-ui.Width(msg))/2), m.h/2, m.theme.Text(ui.None).Render(msg))
		return f
	}
	m.drawField(f, lay)
	m.drawList(f, lay)
	m.drawDetails(f, lay)
	m.drawFooter(f)
	if m.modal != nil {
		f.Recede(m.theme)
		m.modal.draw(f, m)
	}
	return f
}

func (m model) drawField(f *ui.Frame, lay layout) {
	t := m.theme
	focused := m.searchActive() && m.modal == nil
	note := ui.Count(len(m.filtered), len(m.gists))
	btnW := filterMax + 2
	w := lay.listW - 1 - btnW - 1
	f.Zone("cmd:"+cmdSearch, 1, 0, t.Field(w, "/", note, focused))
	drawInput(f, m.input, 1+ui.FieldText, 0, w-ui.FieldText-ui.Width(note)-3, focused && m.modal == nil)
	label := tuikit.PadRight(displayFilter(m.filterMode), filterMax)
	x := lay.listW - btnW
	if m.filterMode == app.FilterAll {
		f.Zone("cmd:filter", x, 0, t.Button(label, ui.Secondary, m.hover == "cmd:filter", ui.None))
		return
	}
	f.Zone("cmd:filter", x, 0, t.Badge(ui.None).Render(" "+label+" "))
}

func displayFilter(m app.FilterMode) string { return capitalize(m.Label()) }

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func drawInput(f *ui.Frame, in textinput.Model, x, y, w int, focused bool) {
	in.SetWidth(max(1, w-1))
	in.SetCursor(in.Position())
	view := in.View()
	if in.Value() == "" {
		view = in.Styles().Blurred.Placeholder.Render(tuikit.Truncate(in.Placeholder, w))
	}
	f.Put(x, y, view)
	if c := in.Cursor(); focused && c != nil {
		c.X, c.Y = c.X+x, y
		f.Cursor = c
	}
}

type (
	colSpan  struct{ x, w int }
	gistCols struct{ name, vis, updated colSpan }
)

func columnsFor(w int) gistCols {
	var c gistCols
	right := w - 1
	take := func(width int) colSpan {
		s := colSpan{right - width, width}
		right = s.x - 2
		return s
	}
	switch {
	case w >= 46:
		c.updated = take(10)
		c.vis = take(10)
	case w >= 34:
		c.updated = take(10)
	}
	return c
}

func (m model) drawList(f *ui.Frame, lay layout) {
	t := m.theme
	hasSel := len(m.selected) > 0
	cols := columnsFor(lay.listW)
	cols.name.x = 2
	if hasSel {
		cols.name.x = 6
	}
	right := lay.listW - 1
	switch {
	case cols.vis.w > 0:
		right = cols.vis.x - 2
	case cols.updated.w > 0:
		right = cols.updated.x - 2
	}
	cols.name.w = max(8, right-cols.name.x+1)

	// The list is ordered by GitHub newest-updated first.
	const sortUpdatedID = 0
	var cs []tuikit.Column
	cs = append(cs, tuikit.Column{ID: -1, Title: "Gist", X: cols.name.x, W: cols.name.w})
	if cols.vis.w > 0 {
		cs = append(cs, tuikit.Column{ID: -1, Title: "Visibility", X: cols.vis.x, W: cols.vis.w})
	}
	if cols.updated.w > 0 {
		cs = append(
			cs,
			tuikit.Column{ID: sortUpdatedID, Title: "Updated", X: cols.updated.x, W: cols.updated.w, Right: true},
		)
	}
	tuikit.DrawHeader(f, t, 0, lay.headerY, lay.listW, cs, sortUpdatedID, true)
	if lay.side {
		for y := 0; y < m.h-1; y++ {
			f.Put(lay.listW, y, t.Tone(t.Line, ui.None).Render("\u2502"))
		}
	}
	c, off := m.listCursor, m.listOffset
	for i := off; i < min(len(m.filtered), off+lay.rows); i++ {
		y := lay.rowsY + i - off
		base := t.Text(ui.None)
		cell := t.Muted(ui.None)
		if i == c {
			base = t.Selected(m.focus == paneList && m.modal == nil)
			cell = base
		}
		g := m.filtered[i]
		segs := []ui.Seg{}
		if hasSel {
			mark := "   "
			if _, ok := m.selected[g.ID]; ok {
				mark = "[x]"
			}
			segs = append(segs, ui.Seg{X: 2, Text: mark, Style: base})
		}
		segs = append(segs, ui.Seg{X: cols.name.x, Text: tuikit.Truncate(g.DisplayTitle(), cols.name.w), Style: base})
		if cols.vis.w > 0 {
			segs = append(
				segs,
				ui.Seg{X: cols.vis.x, Text: tuikit.PadRight(gistVisibility(g), cols.vis.w), Style: cell},
			)
		}
		if cols.updated.w > 0 {
			stamp := humanize.ShortAge(g.UpdatedAt, m.now())
			segs = append(
				segs,
				ui.Seg{
					X:     cols.updated.x,
					Text:  tuikit.PadLeft(tuikit.Truncate(stamp, cols.updated.w), cols.updated.w),
					Style: cell,
				},
			)
		}
		f.Zone("gist:"+strconv.Itoa(i), 0, y, ui.Line(lay.listW, base, segs...))
	}
	if len(m.filtered) > lay.rows && lay.rows > 0 {
		m.scrollMark(f, lay.listW, lay.rowsY, lay.rows, off, len(m.filtered))
	}
	if len(m.filtered) > 0 {
		return
	}
	switch {
	case m.loading && len(m.gists) == 0:
		m.drawEmpty(f, lay, "Loading gists...")
	case m.err != nil:
		m.drawEmpty(f, lay, "Could not load gists", m.err.Error(), "Press ctrl+r to try again")
	case m.input.Value() != "":
		m.drawEmpty(
			f,
			lay,
			"No gist matches \""+tuikit.Truncate(m.input.Value(), lay.listW-8)+"\"",
			"Press esc to clear the search",
		)
	case m.filterMode != app.FilterAll:
		m.drawEmpty(f, lay, "No "+displayFilter(m.filterMode)+" gists", "Press f to change the filter")
	default:
		m.drawEmpty(f, lay, "No gists yet", "Press ctrl+r to refresh")
	}
}

func (m model) scrollMark(f *ui.Frame, x, y, rows, off, n int) {
	if rows <= 0 || n <= rows {
		return
	}
	size := max(1, rows*rows/n)
	top := off * (rows - size) / max(1, n-rows)
	for i := range size {
		f.Put(x, y+top+i, m.theme.Muted(ui.None).Render("\u2503"))
	}
}

func gistVisibility(g domain.GistRow) string {
	if !g.Public {
		return "Secret"
	}
	return ""
}

func (m model) drawEmpty(f *ui.Frame, lay layout, lines ...string) {
	for i, s := range lines {
		st := m.theme.Text(ui.None)
		if i > 0 {
			st = m.theme.Muted(ui.None)
		}
		f.Put(4, lay.rowsY+1+i, st.Render(tuikit.Truncate(s, lay.listW-5)))
	}
}

func (m model) drawDetails(f *ui.Frame, lay layout) {
	t := m.theme
	g, ok := m.focusedGist()
	if !ok {
		if m.loading {
			f.Put(lay.detailX, lay.detailY, t.Muted(ui.None).Render("Loading gist..."))
		}
		return
	}
	var y, factsY int
	if lay.side {
		y = lay.detailY
		f.Put(lay.detailX, y, t.Strong(ui.None).Render(tuikit.Truncate(g.DisplayTitle(), lay.detailW)))
		y++
		f.Put(lay.detailX, y, t.Muted(ui.None).Render(tuikit.Truncate(cleanSingleLine(g.Description), lay.detailW)))
		y++
		factsY = y
		f.Put(lay.detailX, y, t.Muted(ui.None).Render(tuikit.Truncate(m.gistFacts(g), lay.detailW)))
		y++
		// one blank above the buttons, one below
		y = m.drawDetailButtons(f, lay, y+1)
		f.Rule(t, lay.detailX, y, lay.detailW, ui.None)
		y++
	} else {
		f.Rule(t, 0, lay.detailY-1, m.w, ui.None)
		f.Put(0, lay.detailY, t.Muted(ui.None).Render(tuikit.Truncate(cleanSingleLine(g.Description), m.w)))
		factsY = lay.detailY + 1
		f.Put(0, factsY, t.Muted(ui.None).Render(tuikit.Truncate(m.gistFacts(g), m.w)))
		y = m.drawDetailButtons(f, lay, lay.detailY+3)
		f.Rule(t, 0, y, m.w, ui.None)
		y++
	}

	if m.detailErr[g.ID] != nil {
		f.Put(
			lay.detailX,
			y,
			t.Tone(t.Danger, ui.None).
				Render(tuikit.Truncate("Could not load gist: "+m.detailErr[g.ID].Error(), lay.detailW)),
		)
		return
	}
	if m.detailLoading[g.ID] && !m.hasCachedDetail(g.ID) {
		f.Put(lay.detailX, y, t.Muted(ui.None).Render(m.spin.View()+" Loading file content..."))
		return
	}
	lines, off, end := m.visibleGistLines()
	if len(lines) == 0 {
		f.Put(lay.detailX, y, t.Muted(ui.None).Render("(empty gist)"))
		return
	}
	bodyH := m.previewBodyHeight()
	if len(lines) > bodyH && lay.side {
		pos := strconv.Itoa(off+1) + "-" + strconv.Itoa(end) + "/" + strconv.Itoa(len(lines))
		f.Put(lay.detailX+lay.detailW-ui.Width(pos), factsY, t.Muted(ui.None).Render(pos))
	}
	for i := off; i < end; i++ {
		f.Put(lay.detailX, y+i-off, tuikit.TruncateCodeLine(lines[i], lay.detailW))
	}
	if len(lines) > bodyH && !lay.side {
		m.scrollMark(f, lay.detailX+lay.detailW-1, y, bodyH, off, len(lines))
	}
}

func (m model) drawDetailButtons(f *ui.Frame, lay layout, y int) int {
	primary := ui.Primary
	if m.modal != nil {
		primary = ui.Secondary
	}
	x := lay.detailX
	x = m.button(f, x, y, cmdOpen, lookup(cmdOpen).label, primary) + 1
	x = m.button(f, x, y, cmdCopyURL, lookup(cmdCopyURL).label, ui.Secondary) + 1
	m.button(f, x, y, cmdEdit, lookup(cmdEdit).label, ui.Secondary)
	return y + 2
}

func (m model) drawFooter(f *ui.Frame) {
	msg := ""
	fail := false
	if m.statusMsg != "" && m.now().Before(m.statusExpiry) {
		msg, fail = m.statusMsg, m.statusIsErr
	} else if m.anySpinnerActive() && m.modal == nil {
		msg = m.spin.View() + " Loading..."
	}
	var hints []tuikit.Binding
	if m.searchActive() {
		hints = []tuikit.Binding{
			tuikit.NewBinding([]string{"esc"}, "esc", "clear", "clear search").WithID(cmdClear),
			tuikit.NewBinding([]string{"enter"}, "enter", "done", "done").WithID(cmdDone),
		}
	} else {
		hints = m.hints()
	}
	tuikit.DrawFooter(f, m.theme, hints, msg, fail, keys.Help.WithID(cmdHelp))
}

func (m model) button(f *ui.Frame, x, y int, id, label string, kind ui.ButtonKind) int {
	zone := "cmd:" + id
	f.Zone(zone, x, y, m.theme.Button(label, kind, m.hover == zone, ui.None))
	return x + ui.Width(label) + 2
}
