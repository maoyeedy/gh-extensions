package tui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

const (
	MinWidth  = 40
	MinHeight = 20
	sideWidth = 100

	// filterMax is the longest filter label ("Archived"); buttons reserve it
	// plus one cell of padding on each side.
	filterMax = 8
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
		l.rows = max(0, bottom-l.rowsY)
	} else {
		l.detailW = m.w
		l.detailY = bottom - 9
		l.rows = max(0, l.detailY-2-l.rowsY)
	}
	return l
}

func (m model) listBodyHeight() int { return m.layout().rows }

func (m model) View() tea.View {
	v := tea.View{AltScreen: true, WindowTitle: "gh repos", MouseMode: tea.MouseModeAllMotion}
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
	note := ui.Count(len(m.filtered), len(m.repos))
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
	repoCols struct{ name, vis, stars, pushed colSpan }
)

func columnsFor(w int) repoCols {
	var c repoCols
	right := w - 1
	take := func(width int) colSpan {
		s := colSpan{right - width, width}
		right = s.x - 2
		return s
	}
	switch {
	case w >= 58:
		c.pushed = take(10)
		c.stars = take(6)
		c.vis = take(10)
	case w >= 54:
		c.pushed = take(9)
		c.stars = take(5)
		c.vis = take(10)
	case w >= 50:
		c.pushed = take(9)
		c.stars = take(6)
	case w >= 44:
		c.pushed = take(9)
	}
	return c
}

func (m model) drawList(f *ui.Frame, lay layout) {
	t := m.theme
	cols := columnsFor(lay.listW)
	cols.name.x = 2
	right := lay.listW - 1
	switch {
	case cols.vis.w > 0:
		right = cols.vis.x - 2
	case cols.stars.w > 0:
		right = cols.stars.x - 2
	case cols.pushed.w > 0:
		right = cols.pushed.x - 2
	}
	cols.name.w = max(8, right-cols.name.x+1)

	var cs []tuikit.Column
	cs = append(cs, tuikit.Column{ID: int(sortName), Title: "Repository", X: cols.name.x, W: cols.name.w})
	if cols.vis.w > 0 {
		cs = append(cs, tuikit.Column{ID: -1, Title: "Visibility", X: cols.vis.x, W: cols.vis.w})
	}
	if cols.stars.w > 0 {
		cs = append(
			cs,
			tuikit.Column{ID: int(sortStars), Title: "Stars", X: cols.stars.x, W: cols.stars.w, Right: true},
		)
	}
	if cols.pushed.w > 0 {
		title, id := "Pushed", int(sortPushed)
		switch m.sortKey {
		case sortLanguage:
			title, id = "Language", int(sortLanguage)
		case sortUpdated:
			title, id = "Updated", int(sortUpdated)
		}
		cs = append(cs, tuikit.Column{ID: id, Title: title, X: cols.pushed.x, W: cols.pushed.w, Right: true})
	}
	tuikit.DrawHeader(f, t, 0, lay.headerY, lay.listW, cs, int(m.sortKey), m.sortDesc)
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
		r := m.filtered[i]
		stamp := humanize.ShortAge(r.PushedAt, m.now())
		switch m.sortKey {
		case sortUpdated:
			stamp = humanize.ShortAge(r.UpdatedAt, m.now())
		case sortLanguage:
			stamp = r.Language
		}
		segs := []ui.Seg{
			{X: cols.name.x, Text: tuikit.Truncate(r.DisplayTitle(), cols.name.w), Style: base},
		}
		if cols.vis.w > 0 {
			segs = append(
				segs,
				ui.Seg{X: cols.vis.x, Text: tuikit.PadRight(exceptionVisibility(r), cols.vis.w), Style: cell},
			)
		}
		if cols.stars.w > 0 {
			segs = append(
				segs,
				ui.Seg{
					X:     cols.stars.x,
					Text:  tuikit.PadLeft(strconv.Itoa(r.StargazerCount), cols.stars.w),
					Style: cell,
				},
			)
		}
		if cols.pushed.w > 0 {
			segs = append(
				segs,
				ui.Seg{
					X:     cols.pushed.x,
					Text:  tuikit.PadLeft(tuikit.Truncate(stamp, cols.pushed.w), cols.pushed.w),
					Style: cell,
				},
			)
		}
		f.Zone("repo:"+strconv.Itoa(i), 0, y, ui.Line(lay.listW, base, segs...))
	}
	if len(m.filtered) > lay.rows && lay.rows > 0 {
		m.scrollMark(f, lay.listW, lay.rowsY, lay.rows, off, len(m.filtered))
	}
	if len(m.filtered) > 0 {
		return
	}
	switch {
	case m.loading && len(m.repos) == 0:
		m.drawEmpty(f, lay, "Loading repositories...")
	case m.err != nil:
		m.drawEmpty(f, lay, "Could not load repositories", m.err.Error(), "Press ctrl+r to try again")
	case m.input.Value() != "":
		m.drawEmpty(
			f,
			lay,
			"No repository matches \""+tuikit.Truncate(m.input.Value(), lay.listW-8)+"\"",
			"Press esc to clear the search",
		)
	case m.filterMode != app.FilterAll:
		m.drawEmpty(f, lay, "No "+displayFilter(m.filterMode)+" repositories", "Press f to change the filter")
	default:
		m.drawEmpty(f, lay, "No repositories found", "Press ctrl+r to try again")
	}
}

// scrollMark paints the same proportional mark the list uses at the right edge
// of a scrolling region.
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

func exceptionVisibility(r domain.RepoRow) string {
	switch r.EffectiveVisibility() {
	case "private", "internal", "secret":
		return capitalize(r.EffectiveVisibility())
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
	r, ok := m.focusedRepo()
	if !ok {
		if m.loading {
			f.Put(lay.detailX, lay.detailY, t.Muted(ui.None).Render("Loading repository..."))
		}
		return
	}
	var y, factsY int
	facts := repoFacts(r)
	if lay.side {
		y = lay.detailY
		f.Put(lay.detailX, y, t.Strong(ui.None).Render(tuikit.Truncate(r.FullName, lay.detailW)))
		y++
		f.Put(lay.detailX, y, t.Muted(ui.None).Render(tuikit.Truncate(cleanSingleLine(r.Description), lay.detailW)))
		y++
		factsY = y
		f.Put(lay.detailX, y, t.Muted(ui.None).Render(tuikit.Truncate(facts, lay.detailW)))
		y++
		// one blank above the buttons, one below
		y = m.drawDetailButtons(f, lay, y+1)
		f.Rule(t, lay.detailX, y, lay.detailW, ui.None)
		y++
	} else {
		f.Rule(t, 0, lay.detailY-1, m.w, ui.None)
		f.Put(0, lay.detailY, t.Muted(ui.None).Render(tuikit.Truncate(cleanSingleLine(r.Description), m.w)))
		f.Put(0, lay.detailY+1, t.Muted(ui.None).Render(tuikit.Truncate(facts, m.w)))
		y = m.drawDetailButtons(f, lay, lay.detailY+3)
		f.Rule(t, 0, y, m.w, ui.None)
		y++
	}
	if m.detailErr[r.FullName] != nil {
		f.Put(
			lay.detailX,
			y,
			t.Tone(t.Danger, ui.None).
				Render(tuikit.Truncate("Could not load files: "+m.detailErr[r.FullName].Error(), lay.detailW)),
		)
		return
	}
	detail, hasDetail := m.detailCache[r.FullName]
	if !hasDetail {
		if m.detailLoading[r.FullName] {
			f.Put(lay.detailX, y, t.Muted(ui.None).Render(m.spin.View()+" Loading files..."))
		}
		return
	}
	bodyH := max(1, m.h-1-y)
	n := len(detail.RootEntries)
	off := min(m.previewOffset, max(0, n-bodyH))
	if n > bodyH && lay.side {
		pos := strconv.Itoa(off+1) + "-" + strconv.Itoa(min(n, off+bodyH)) + "/" + strconv.Itoa(n)
		f.Put(lay.detailX+lay.detailW-ui.Width(pos), factsY, t.Muted(ui.None).Render(pos))
	}
	m.drawRootTree(f, lay.detailX, y, lay.detailW, bodyH, off, detail.RootEntries)
	if n > bodyH && !lay.side {
		m.scrollMark(f, lay.detailX+lay.detailW-1, y, bodyH, off, n)
	}
}

func repoFacts(r domain.RepoRow) string {
	parts := []string{capitalize(r.EffectiveVisibility())}
	if r.Language != "" {
		parts = append(parts, r.Language)
	}
	if r.License != "" {
		parts = append(parts, r.License)
	}
	if r.SizeKB > 0 {
		parts = append(parts, humanize.FileSize(r.SizeKB*1024))
	}
	if r.Fork {
		parts = append(parts, "fork")
	}
	if r.Archived {
		parts = append(parts, "archived")
	}
	return strings.Join(parts, "  ")
}

func (m model) drawDetailButtons(f *ui.Frame, lay layout, y int) int {
	primary := ui.Primary
	if m.modal != nil {
		primary = ui.Secondary
	}
	x := lay.detailX
	x = m.button(f, x, y, cmdOpen, lookup(cmdOpen).label, primary) + 1
	m.button(f, x, y, cmdCopyURL, lookup(cmdCopyURL).label, ui.Secondary)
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
