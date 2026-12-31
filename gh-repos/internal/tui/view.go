package tui

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

// filterW is the longest filter label ("Archived") plus its padding, so the
// top row stays put as the filter changes.
var filterW = ui.FilterWidth("All", "Public", "Private", "Fork", "Archived")

// belowRows is the room the details take below the list: rule, description,
// facts, gap, buttons, gap, rule and four tree rows.
const belowRows = 11

// sortColumnID maps a sort key to its column's id; 0 means the column does not
// sort in ui.Table.
func sortColumnID(k sortKey) int { return int(k) + 1 }

func (m model) layout() ui.Layout {
	return ui.LayoutSpec{
		W: m.w, H: m.h, HeaderY: 2, ListShare: ui.ListFirst, BelowRows: belowRows,
	}.Layout()
}

func (m model) listBodyHeight() int { return m.layout().Rows }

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
	if m.modal != nil {
		f.Recede(m.theme)
		m.modal.draw(f, m)
	}
	return f
}

func (m model) drawField(f *ui.Frame, lay ui.Layout) {
	t := m.theme
	focused := m.searchActive() && m.modal == nil
	note := ui.Count(len(m.filtered), len(m.repos))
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

type repoCols struct{ name, vis, stars, pushed ui.Span }

func columnsFor(w int) repoCols {
	var c repoCols
	cols := ui.NewColumns(w)
	switch {
	case w >= 58:
		c.pushed = cols.Take(10)
		c.stars = cols.Take(6)
		c.vis = cols.Take(10)
	case w >= 54:
		c.pushed = cols.Take(9)
		c.stars = cols.Take(5)
		c.vis = cols.Take(10)
	case w >= 50:
		c.pushed = cols.Take(9)
		c.stars = cols.Take(6)
	case w >= 44:
		c.pushed = cols.Take(9)
	}
	c.name = cols.Rest()
	return c
}

func (m model) drawList(f *ui.Frame, lay ui.Layout) {
	t := m.theme
	cols := columnsFor(lay.ListW)
	terms := app.SearchTerms(m.input.Value())
	title, pushedID := "Pushed", sortColumnID(sortPushed)
	switch m.sortKey {
	case sortLanguage:
		title, pushedID = "Language", sortColumnID(sortLanguage)
	case sortUpdated:
		title, pushedID = "Updated", sortColumnID(sortUpdated)
	}
	ui.Table{
		Y: lay.HeaderY, W: lay.ListW, Rows: lay.Rows,
		Cols: []ui.Column{
			{Span: cols.name, Title: "Repository", Sort: sortColumnID(sortName)},
			{Span: cols.vis, Title: "Visibility"},
			{Span: cols.stars, Title: "Stars", Right: true, Sort: sortColumnID(sortStars)},
			{Span: cols.pushed, Title: title, Right: true, Sort: pushedID},
		},
		Sort: sortColumnID(m.sortKey), Desc: m.sortDesc,
		Off: m.listOffset, N: len(m.filtered),
	}.Draw(f, t, func(i, y int) {
		base := t.Text(ui.None)
		cell := t.Muted(ui.None)
		if i == m.listCursor {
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
		name := ui.Truncate(r.DisplayTitle(), cols.name.W)
		segs := []ui.Seg{{X: cols.name.X, Text: name, Style: base, Marks: ui.Marks(name, terms...)}}
		if cols.vis.W > 0 {
			segs = append(
				segs,
				ui.Seg{X: cols.vis.X, Text: ui.PadRight(exceptionVisibility(r), cols.vis.W), Style: cell},
			)
		}
		if cols.stars.W > 0 {
			segs = append(
				segs,
				ui.Seg{
					X:     cols.stars.X,
					Text:  ui.PadLeft(strconv.Itoa(r.StargazerCount), cols.stars.W),
					Style: cell,
				},
			)
		}
		if cols.pushed.W > 0 {
			segs = append(
				segs,
				ui.Seg{
					X:     cols.pushed.X,
					Text:  ui.PadLeft(ui.Truncate(stamp, cols.pushed.W), cols.pushed.W),
					Style: cell,
				},
			)
		}
		f.Zone("repo:"+strconv.Itoa(i), 0, y, ui.Line(lay.ListW, base, segs...))
	})
	if len(m.filtered) > 0 {
		return
	}
	switch {
	case m.loading && len(m.repos) == 0:
		f.Empty(t, 0, lay.RowsY, lay.ListW, "Loading repositories...")
	case m.err != nil:
		f.Empty(
			t, 0, lay.RowsY, lay.ListW,
			"Could not load repositories", m.err.Error(), "Press ctrl+r to try again",
		)
	case m.input.Value() != "":
		f.Empty(
			t, 0, lay.RowsY, lay.ListW,
			"No repository matches \""+m.input.Value()+"\"",
			"Press esc to clear the search",
		)
	case m.filterMode != app.FilterAll:
		f.Empty(
			t, 0, lay.RowsY, lay.ListW,
			"No "+displayFilter(m.filterMode)+" repositories",
			"Press f to change the filter",
		)
	default:
		f.Empty(t, 0, lay.RowsY, lay.ListW, "No repositories found", "Press ctrl+r to try again")
	}
}

func exceptionVisibility(r domain.RepoRow) string {
	switch r.EffectiveVisibility() {
	case "private", "internal", "secret":
		return capitalize(r.EffectiveVisibility())
	}
	return ""
}

func (m model) drawDetails(f *ui.Frame, lay ui.Layout) {
	t, d := m.theme, lay.Detail
	r, ok := m.focusedRepo()
	if !ok {
		if m.loading {
			f.Put(d.Min.X, d.Min.Y, t.Muted(ui.None).Render("Loading repository..."))
		}
		return
	}
	var y, factsY int
	facts := repoFacts(r)
	if lay.Side {
		y = d.Min.Y
		f.Put(d.Min.X, y, t.Strong(ui.None).Render(ui.Truncate(r.FullName, d.Dx())))
		y++
		f.Put(
			d.Min.X,
			y,
			t.Muted(ui.None).Render(ui.Truncate(cleanSingleLine(r.Description), d.Dx())),
		)
		y++
		factsY = y
		f.Put(d.Min.X, y, t.Muted(ui.None).Render(ui.Truncate(facts, d.Dx())))
		y++
		// one blank above the buttons, one below
		y = m.drawDetailButtons(f, lay, y+1)
		f.Rule(t, d.Min.X, y, d.Dx(), ui.None)
		y++
	} else {
		f.Put(
			d.Min.X,
			d.Min.Y,
			t.Muted(ui.None).Render(ui.Truncate(cleanSingleLine(r.Description), d.Dx())),
		)
		f.Put(d.Min.X, d.Min.Y+1, t.Muted(ui.None).Render(ui.Truncate(facts, d.Dx())))
		y = m.drawDetailButtons(f, lay, d.Min.Y+3)
		f.Rule(t, d.Min.X, y, d.Dx(), ui.None)
		y++
	}
	if m.detailErr[r.FullName] != nil {
		f.Put(
			d.Min.X,
			y,
			t.Tone(t.Danger, ui.None).
				Render(ui.Truncate("Could not load files: "+m.detailErr[r.FullName].Error(), d.Dx())),
		)
		return
	}
	detail, hasDetail := m.detailCache[r.FullName]
	if !hasDetail {
		if m.detailLoading[r.FullName] {
			f.Put(d.Min.X, y, t.Muted(ui.None).Render(m.spin.View()+" Loading files..."))
		}
		return
	}
	bodyH := max(1, d.Max.Y-y)
	readme := m.readmeLines(r, detail, d.Dx())
	files := len(detail.RootEntries)
	n := files + len(readme)
	off := min(m.previewOffset, max(0, n-bodyH))
	if n > bodyH && lay.Side {
		pos := strconv.Itoa(off+1) + "-" + strconv.Itoa(min(n, off+bodyH)) + "/" + strconv.Itoa(n)
		f.Put(d.Min.X+d.Dx()-ui.Width(pos), factsY, t.Muted(ui.None).Render(pos))
	}
	m.drawRootTree(f, d.Min.X, y, d.Dx(), bodyH, off, detail.RootEntries)
	for i := max(off, files); i < min(n, off+bodyH); i++ {
		f.Put(d.Min.X, y+i-off, tuikit.TruncateCodeLine(readme[i-files], d.Dx()))
	}
	if n > bodyH && !lay.Side {
		f.ScrollMark(t, d.Max.X, y, bodyH, off, n)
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

func (m model) drawDetailButtons(f *ui.Frame, lay ui.Layout, y int) int {
	primary := ui.Primary
	if m.modal != nil {
		primary = ui.Secondary
	}
	x := lay.Detail.Min.X
	x = f.Button(m.theme, x, y, "cmd:"+cmdOpen, lookup(cmdOpen).label, primary) + 1
	f.Button(m.theme, x, y, "cmd:"+cmdCopyURL, lookup(cmdCopyURL).label, ui.Secondary)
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
