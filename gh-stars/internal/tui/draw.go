package tui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

const (
	minWidth  = 40
	minHeight = 20
	sideMin   = 72
	wideMin   = 100
)

type layout struct {
	tooSmall bool
	single   bool
	leftW    int
	rightW   int
	headerY  int
	rowsY    int
	rows     int
}

func (m model) layout() layout {
	l := layout{tooSmall: m.width < minWidth || m.height < minHeight, headerY: 2}
	l.rowsY = l.headerY + 2
	l.rows = max(0, m.height-1-l.rowsY)
	if m.width < sideMin {
		l.single = true
		l.leftW = m.width
		l.rightW = m.width
		l.rows = max(0, m.height-1-l.rowsY)
		return l
	}
	l.leftW = 28
	if m.width >= wideMin {
		l.leftW = 30
	}
	l.leftW = min(l.leftW, m.width-24)
	l.rightW = m.width - l.leftW
	l.rightW = max(0, l.rightW-1) // divider column
	return l
}

// renderContent returns the plain screen for tests and callers that need text.
func (m model) renderContent() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	return m.View().Content
}

func (m model) View() tea.View {
	v := tea.View{AltScreen: true, WindowTitle: "gh stars", MouseMode: tea.MouseModeAllMotion}
	if m.width <= 0 || m.height <= 0 || !m.cfg.colors.Ready() {
		return v
	}
	f := m.frame()
	v.SetContent(f.String())
	v.Cursor = f.Cursor
	return v
}

func (m model) frame() *ui.Frame {
	f := ui.NewFrame(m.width, m.height)
	lay := m.layout()
	if lay.tooSmall {
		msg := fmt.Sprintf("Window too small (%dx%d needed)", minWidth, minHeight)
		f.Put(max(0, (m.width-ui.Width(msg))/2), m.height/2, m.theme.Text(ui.None).Render(msg))
		return f
	}
	m.drawField(f, lay)
	if lay.single {
		if m.activePane == paneList {
			m.drawListRows(f, 0, lay.leftW, lay)
		} else {
			m.drawRepoRows(f, 0, lay.rightW, lay)
		}
	} else {
		m.drawListRows(f, 0, lay.leftW, lay)
		m.drawRepoRows(f, lay.leftW+1, lay.rightW, lay)
		for y := 0; y < m.height-1; y++ {
			f.Put(lay.leftW, y, m.theme.Tone(m.theme.Line, ui.None).Render("\u2502"))
		}
	}
	m.drawStarsFooter(f)
	if m.modal != nil {
		f.Recede(m.theme)
		m.drawModal(f)
	}
	return f
}

func (m model) drawField(f *ui.Frame, lay layout) {
	t := m.theme
	w := lay.leftW - 1
	if lay.single {
		w = m.width - 1
	}
	focused := (m.listSearchActive || m.repoSearchActive) && m.modal == nil
	note := ui.Count(len(m.displayedRepos), len(m.currentRepos()))
	if m.activePane == paneList {
		visible := m.filterHiddenLists(m.lists, m.now())
		note = ui.Count(len(m.displayedLists), len(withVirtualLists(visible, m.unlistedRepoCount())))
	}
	f.Zone("cmd:search", 1, 0, t.Field(w, "/", note, focused))
	in := m.input
	if !focused {
		in.SetValue(m.queryForActivePane())
		if len(m.queryForActivePane()) == 0 && len(in.Value()) > 0 {
			in.SetValue("")
		}
	}
	drawInput(
		f,
		in,
		1+ui.FieldText,
		0,
		w-ui.FieldText-ui.Width(note)-3,
		focused && m.modal == nil,
		m.placeholderForActivePane(),
	)
}

func drawInput(f *ui.Frame, in textinput.Model, x, y, w int, focused bool, placeholder string) {
	in.Placeholder = placeholder
	in.SetWidth(max(1, w-1))
	in.SetCursor(in.Position())
	view := in.View()
	if in.Value() == "" {
		view = in.Styles().Blurred.Placeholder.Render(tuikit.Truncate(placeholder, w))
	}
	f.Put(x, y, view)
	if c := in.Cursor(); focused && c != nil {
		c.X, c.Y = c.X+x, y
		f.Cursor = c
	}
}

func listSortID(k sortListsKey) int { return 100 + int(k) }
func repoSortID(k sortReposKey) int { return 200 + int(k) }

func (m model) drawListRows(f *ui.Frame, x, w int, lay layout) {
	t := m.theme
	countW := 12
	nameX := 2
	nameW := max(6, w-1-countW-2-nameX)
	rightTitle, rightID := "Repositories", listSortID(sortListsRepos)
	rightIsAdded := m.sortLists == sortListsAdded
	if rightIsAdded {
		rightTitle, rightID = "Added", listSortID(sortListsAdded)
	}
	cols := []tuikit.Column{
		{ID: listSortID(sortListsName), Title: "List", X: nameX, W: nameW},
		{ID: rightID, Title: rightTitle, X: w - 1 - countW, W: countW, Right: true},
	}
	if lay.single && m.activePane != paneList {
		return
	}
	tuikit.DrawHeader(
		f,
		t,
		x,
		lay.headerY,
		w,
		cols,
		listSortID(m.sortLists),
		m.sortLists == sortListsRepos || m.sortLists == sortListsAdded,
	)
	off := m.listOffset
	for i := off; i < min(len(m.displayedLists), off+lay.rows); i++ {
		y := lay.rowsY + i - off
		base := t.Text(ui.None)
		cell := t.Muted(ui.None)
		if i == m.listCursor {
			base = t.Selected(m.activePane == paneList && m.modal == nil)
			cell = base
		}
		l := m.displayedLists[i]
		right := ""
		if rightIsAdded {
			right = humanize.ShortAgeRFC3339(l.LastAddedAt, m.now())
		} else if l.RepoCount >= 0 {
			right = strconv.Itoa(l.RepoCount)
		}
		segs := []ui.Seg{
			{X: nameX, Text: tuikit.Truncate(l.Name, nameW), Style: base},
			{X: w - 1 - countW, Text: tuikit.PadLeft(tuikit.Truncate(right, countW), countW), Style: cell},
		}
		f.Zone("list:"+strconv.Itoa(i), x, y, ui.Line(w, base, segs...))
	}
	if len(m.displayedLists) > lay.rows && lay.rows > 0 {
		size := max(1, lay.rows*lay.rows/len(m.displayedLists))
		top := off * (lay.rows - size) / max(1, len(m.displayedLists)-lay.rows)
		for i := range size {
			f.Put(w-1, lay.rowsY+top+i, t.Muted(ui.None).Render("\u2503"))
		}
	}
	if len(m.displayedLists) > 0 {
		return
	}
	msg, reason := "No star lists yet", "Press ctrl+r to refresh"
	switch {
	case m.err != nil:
		msg, reason = "Could not load lists", m.err.Error()
	case m.listSearchQuery != "":
		msg, reason = "No list matches \""+tuikit.Truncate(
			m.listSearchQuery,
			max(4, w-8),
		)+"\"", "Press esc to clear the search"
	case m.listsLoading && m.focusedList == nil:
		msg, reason = "Loading lists...", ""
	}
	m.drawEmptyRows(f, x+2, lay.rowsY+1, w-3, msg, reason)
}

func (m model) drawEmptyRows(f *ui.Frame, x, y, w int, msg, reason string) {
	t := m.theme
	f.Put(x, y, t.Text(ui.None).Render(tuikit.Truncate(msg, max(1, w))))
	if reason != "" {
		f.Put(x, y+1, t.Muted(ui.None).Render(tuikit.Truncate(reason, max(1, w))))
	}
}

func (m model) drawRepoRows(f *ui.Frame, x, w int, lay layout) {
	t := m.theme
	hasSel := len(m.selected) > 0
	nameX := 2
	if hasSel {
		nameX = 6
	}
	timeMode := ""
	rightTitle, rightID := "Stars", repoSortID(sortReposStars)
	switch m.sortRepos {
	case sortReposPushed:
		timeMode, rightTitle, rightID = "pushed", "Pushed", repoSortID(sortReposPushed)
	case sortReposStarredAt:
		timeMode, rightTitle, rightID = "starred", "Starred", repoSortID(sortReposStarredAt)
	}
	starsW := 8
	langW := 0
	if w >= 58 {
		langW = 14
	}
	nameRight := w - 1 - starsW - 2
	if langW > 0 {
		nameRight -= langW + 2
	}
	nameW := max(8, nameRight-nameX+1)
	cols := []tuikit.Column{
		{ID: repoSortID(sortReposName), Title: "Repository", X: nameX, W: nameW},
	}
	if langW > 0 {
		cols = append(
			cols,
			tuikit.Column{
				ID:    repoSortID(sortReposLanguage),
				Title: "Language",
				X:     w - 1 - starsW - 2 - langW,
				W:     langW,
			},
		)
	}
	cols = append(cols, tuikit.Column{ID: rightID, Title: rightTitle, X: w - 1 - starsW, W: starsW, Right: true})
	tuikit.DrawHeader(
		f,
		t,
		x,
		lay.headerY,
		w,
		cols,
		repoSortID(m.sortRepos),
		m.sortRepos == sortReposStars || m.sortRepos == sortReposPushed || m.sortRepos == sortReposStarredAt,
	)
	off := m.repoOffset
	for i := off; i < min(len(m.displayedRepos), off+lay.rows); i++ {
		y := lay.rowsY + i - off
		base := t.Text(ui.None)
		cell := t.Muted(ui.None)
		muted := t.Muted(ui.None)
		if i == m.repoCursor {
			base = t.Selected(m.activePane == paneDetail && m.modal == nil)
			cell, muted = base, base
		}
		r := m.displayedRepos[i]
		segs := []ui.Seg{}
		if hasSel {
			mark := "   "
			if _, ok := m.selected[r.NameWithOwner]; ok {
				mark = "[x]"
			}
			segs = append(segs, ui.Seg{X: 2, Text: mark, Style: base})
		}
		owner, name, hasSep := strings.Cut(r.NameWithOwner, "/")
		if hasSep {
			cut := tuikit.Truncate(r.NameWithOwner, nameW)
			o, rest, ok := strings.Cut(cut, "/")
			if ok {
				segs = append(segs, ui.Seg{X: nameX, Text: o, Style: muted})
				segs = append(segs, ui.Seg{X: nameX + ui.Width(o), Text: "/" + rest, Style: base})
			} else {
				segs = append(segs, ui.Seg{X: nameX, Text: cut, Style: base})
			}
			_ = owner
			_ = name
		} else {
			segs = append(segs, ui.Seg{X: nameX, Text: tuikit.Truncate(r.NameWithOwner, nameW), Style: base})
		}
		if langW > 0 {
			lang := r.Language
			segs = append(
				segs,
				ui.Seg{
					X:     w - 1 - starsW - 2 - langW,
					Text:  tuikit.PadRight(tuikit.Truncate(lang, langW), langW),
					Style: cell,
				},
			)
		}
		right := ""
		switch timeMode {
		case "pushed":
			right = humanize.ShortAgeRFC3339(r.PushedAt, m.now())
		case "starred":
			right = humanize.ShortAgeRFC3339(r.StarredAt, m.now())
		default:
			right = humanize.FormatStars(r.StargazerCount)
		}
		segs = append(
			segs,
			ui.Seg{X: w - 1 - starsW, Text: tuikit.PadLeft(tuikit.Truncate(right, starsW), starsW), Style: cell},
		)
		f.Zone("repo:"+strconv.Itoa(i), x, y, ui.Line(w, base, segs...))
	}
	if len(m.displayedRepos) > lay.rows && lay.rows > 0 {
		size := max(1, lay.rows*lay.rows/len(m.displayedRepos))
		top := off * (lay.rows - size) / max(1, len(m.displayedRepos)-lay.rows)
		for i := range size {
			f.Put(x+w-1, lay.rowsY+top+i, t.Muted(ui.None).Render("\u2503"))
		}
	}
	if len(m.displayedRepos) > 0 {
		return
	}
	msg, reason := "No repositories in this list", "Press ctrl+r to refresh"
	switch {
	case m.focusedList == nil:
		msg, reason = "No list selected", "Press left to pick a list"
	case m.repoSearchQuery != "":
		msg, reason = "No repository matches \""+tuikit.Truncate(
			m.repoSearchQuery,
			max(4, w-8),
		)+"\"", "Press esc to clear the search"
	default:
		if e := m.repoPaneCacheEntry(); e != nil {
			switch e.state {
			case repoCacheLoading:
				msg, reason = "Loading repositories...", ""
			case repoCacheError:
				msg, reason = "Could not load repositories", e.err.Error()
			}
		}
	}
	m.drawEmptyRows(f, x+2, lay.rowsY+1, w-3, msg, reason)
}

func (m model) drawStarsFooter(f *ui.Frame) {
	msg, fail := "", false
	if m.statusMsg != "" && m.now().Before(m.statusExpiry) {
		msg, fail = m.statusMsg, m.statusIsErr
	} else if m.focusedLoading() && m.modal == nil {
		msg = m.spin.View() + " Loading..."
	}
	var hints []tuikit.Binding
	switch {
	case m.listSearchActive || m.repoSearchActive:
		hints = []tuikit.Binding{
			tuikit.NewBinding([]string{"esc"}, "esc", "clear", "clear search"),
			tuikit.NewBinding([]string{"enter"}, "enter", "done", "commit search"),
		}
	case m.activePane == paneList:
		hints = []tuikit.Binding{keys.Search, keys.Sort, keys.Delete, keys.Preview}
	default:
		if len(m.selected) > 0 {
			hints = []tuikit.Binding{keys.Delete, keys.Select, keys.Back, keys.CopyURL}
		} else {
			hints = []tuikit.Binding{keys.Search, keys.Sort, keys.Select, keys.Delete}
		}
	}
	tuikit.DrawFooter(f, m.theme, hints, msg, fail, keys.Help)
}
