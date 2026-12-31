package tui

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

// filterW is the longest filter label ("Public"/"Secret") plus its padding,
// so the top row stays put as the filter changes.
var filterW = ui.FilterWidth("All", "Public", "Secret")

// belowRows is the room the details take below the list: rule, description,
// facts, gap, buttons, gap, rule and four preview rows.
const belowRows = 11

func (m model) layout() ui.Layout {
	return ui.LayoutSpec{
		W: m.w, H: m.h, HeaderY: 2, ListShare: ui.PreviewFirst, BelowRows: belowRows,
	}.Layout()
}

func (m model) listBodyHeight() int { return m.layout().Rows }
func (m model) detailWidth() int    { return m.layout().Detail.Dx() }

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
	f.Hover = m.hover
	lay := m.layout()
	if lay.TooSmall {
		f.TooSmall(m.theme)
		return f
	}
	m.drawField(f, lay)
	f.Divide(m.theme, lay)
	m.drawList(f, lay)
	m.drawDetails(f, lay)
	m.drawFooter(f)
	switch {
	case m.modal == nil:
	case m.modal.kind == modalCopyFile:
		m.modal.menu.Draw(f, m.theme)
	default:
		f.Recede(m.theme)
		m.modal.draw(f, m)
	}
	return f
}

func (m model) drawField(f *ui.Frame, lay ui.Layout) {
	t := m.theme
	focused := m.searchActive() && m.modal == nil
	note := ui.Count(len(m.filtered), len(m.gists))
	x := lay.ListW - filterW
	f.Search(t, ui.FieldX, 0, x-1-ui.FieldX, "cmd:"+cmdSearch, "/", note, m.input, focused)
	f.Filter(t, x, 0, filterW, "cmd:filter", displayFilter(m.filterMode), m.filterMode != app.FilterAll, ui.None)
}

func displayFilter(m app.FilterMode) string { return capitalize(m.Label()) }

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

type gistCols struct{ name, vis, updated ui.Span }

func columnsFor(w int) gistCols {
	var c gistCols
	cols := ui.NewColumns(w)
	switch {
	case w >= 46:
		c.updated = cols.Take(10)
		c.vis = cols.Take(10)
	case w >= 34:
		c.updated = cols.Take(10)
	}
	c.name = cols.Rest()
	return c
}

func (m model) drawList(f *ui.Frame, lay ui.Layout) {
	t := m.theme
	hasSel := len(m.selected) > 0
	cols := columnsFor(lay.ListW)

	// The list is ordered by GitHub newest-updated first.
	const sortUpdatedID = 1
	ui.Table{
		Y: lay.HeaderY, W: lay.ListW, Rows: lay.Rows,
		Cols: []ui.Column{
			{Span: cols.name, Title: "Gist"},
			{Span: cols.vis, Title: "Visibility"},
			{Span: cols.updated, Title: "Updated", Right: true, Sort: sortUpdatedID},
		},
		Sort: sortUpdatedID, Desc: true,
		Off: m.listOffset, N: len(m.filtered),
	}.Draw(f, t, func(i, y int) {
		base := t.Text(ui.None)
		cell := t.Muted(ui.None)
		if i == m.listCursor {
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
			segs = append(segs, ui.Seg{X: ui.MarkX, Text: mark, Style: base})
		}
		name := ui.Truncate(g.DisplayTitle(), cols.name.W)
		marks := ui.Marks(name, strings.TrimSpace(m.input.Value()))
		segs = append(segs, ui.Seg{X: cols.name.X, Text: name, Style: base, Marks: marks})
		if cols.vis.W > 0 {
			segs = append(
				segs,
				ui.Seg{X: cols.vis.X, Text: ui.PadRight(gistVisibility(g), cols.vis.W), Style: cell},
			)
		}
		if cols.updated.W > 0 {
			stamp := humanize.ShortAge(g.UpdatedAt, m.now())
			segs = append(
				segs,
				ui.Seg{
					X:     cols.updated.X,
					Text:  ui.PadLeft(ui.Truncate(stamp, cols.updated.W), cols.updated.W),
					Style: cell,
				},
			)
		}
		f.Zone("gist:"+strconv.Itoa(i), 0, y, ui.Line(lay.ListW, base, segs...))
	})
	if len(m.filtered) > 0 {
		return
	}
	switch {
	case m.loading && len(m.gists) == 0:
		f.Empty(t, 0, lay.RowsY, lay.ListW, "Loading gists...")
	case m.err != nil:
		f.Empty(t, 0, lay.RowsY, lay.ListW, "Could not load gists", m.err.Error(), "Press ctrl+r to try again")
	case m.input.Value() != "":
		f.Empty(
			t, 0, lay.RowsY, lay.ListW,
			"No gist matches \""+m.input.Value()+"\"",
			"Press esc to clear the search",
		)
	case m.filterMode != app.FilterAll:
		f.Empty(
			t, 0, lay.RowsY, lay.ListW,
			"No "+displayFilter(m.filterMode)+" gists",
			"Press f to change the filter",
		)
	default:
		f.Empty(t, 0, lay.RowsY, lay.ListW, "No gists yet", "Press ctrl+r to refresh")
	}
}

func gistVisibility(g domain.GistRow) string {
	if !g.Public {
		return "Secret"
	}
	return ""
}

func (m model) drawDetails(f *ui.Frame, lay ui.Layout) {
	t, d := m.theme, lay.Detail
	g, ok := m.focusedGist()
	if !ok {
		if m.loading {
			f.Put(d.Min.X, d.Min.Y, t.Muted(ui.None).Render("Loading gist..."))
		}
		return
	}
	var y, factsY int
	if lay.Side {
		y = d.Min.Y
		f.Put(d.Min.X, y, t.Strong(ui.None).Render(ui.Truncate(g.DisplayTitle(), d.Dx())))
		y++
		f.Put(
			d.Min.X,
			y,
			t.Muted(ui.None).Render(ui.Truncate(cleanSingleLine(g.Description), d.Dx())),
		)
		y++
		factsY = y
		f.Put(d.Min.X, y, t.Muted(ui.None).Render(ui.Truncate(m.gistFacts(g), d.Dx())))
		y++
		// one blank above the buttons, one below
		y = m.drawDetailButtons(f, lay, y+1)
		f.Rule(t, d.Min.X, y, d.Dx(), ui.None)
		y++
	} else {
		f.Put(
			d.Min.X,
			d.Min.Y,
			t.Muted(ui.None).Render(ui.Truncate(cleanSingleLine(g.Description), d.Dx())),
		)
		factsY = d.Min.Y + 1
		f.Put(d.Min.X, factsY, t.Muted(ui.None).Render(ui.Truncate(m.gistFacts(g), d.Dx())))
		y = m.drawDetailButtons(f, lay, d.Min.Y+3)
		f.Rule(t, d.Min.X, y, d.Dx(), ui.None)
		y++
	}

	if m.detailErr[g.ID] != nil {
		f.Put(
			d.Min.X,
			y,
			t.Tone(t.Danger, ui.None).
				Render(ui.Truncate("Could not load gist: "+m.detailErr[g.ID].Error(), d.Dx())),
		)
		return
	}
	if m.detailLoading[g.ID] && !m.hasCachedDetail(g.ID) {
		f.Put(d.Min.X, y, t.Muted(ui.None).Render(m.spin.View()+" Loading file content..."))
		return
	}
	lines, off, end := m.visibleGistLines()
	if len(lines) == 0 {
		f.Put(d.Min.X, y, t.Muted(ui.None).Render("(empty gist)"))
		return
	}
	bodyH := m.previewBodyHeight()
	if len(lines) > bodyH && lay.Side {
		pos := strconv.Itoa(off+1) + "-" + strconv.Itoa(end) + "/" + strconv.Itoa(len(lines))
		f.Put(d.Min.X+d.Dx()-ui.Width(pos), factsY, t.Muted(ui.None).Render(pos))
	}
	for i := off; i < end; i++ {
		f.Put(d.Min.X, y+i-off, tuikit.TruncateCodeLine(lines[i], d.Dx()))
	}
	if len(lines) > bodyH && !lay.Side {
		f.ScrollMark(t, d.Max.X, y, bodyH, off, len(lines))
	}
}

func (m model) drawDetailButtons(f *ui.Frame, lay ui.Layout, y int) int {
	primary := ui.Primary
	if m.modal != nil {
		primary = ui.Secondary
	}
	x := lay.Detail.Min.X
	x = f.Button(m.theme, x, y, "cmd:"+cmdOpen, lookup(cmdOpen).label, primary) + 1
	x = f.Button(m.theme, x, y, "cmd:"+cmdCopyContent, lookup(cmdCopyContent).label, ui.Secondary) + 1
	x = f.Button(m.theme, x, y, "cmd:"+cmdCopyURL, lookup(cmdCopyURL).label, ui.Secondary) + 1
	f.Button(m.theme, x, y, "cmd:"+cmdEdit, lookup(cmdEdit).label, ui.Secondary)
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
	hs := make([]ui.Hint, 0, len(hints)+1)
	for _, b := range hints {
		hs = append(hs, b.Hint())
	}
	hs = append(hs, keys.Help.WithID(cmdHelp).Hint())
	f.Footer(m.theme, hs, msg, fail)
}
