package tui

import (
	"image"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

const sideMin = 72 // from here the narrow list sits beside the repos

type layout struct {
	ui.Layout
	single bool
	rightX int
	rightW int
}

func (m model) layout() layout {
	l := layout{Layout: ui.LayoutSpec{W: m.width, H: m.height, HeaderY: 2, NoDetails: true}.Layout()}
	if m.width < sideMin {
		l.single = true
		l.rightW = l.ListW
		return l
	}
	leftW := 28
	if m.width >= ui.SideWidth {
		leftW = 30
	}
	leftW = min(leftW, m.width-24)
	l.single = false
	l.Side = true
	l.ListW = leftW
	// The kit's LayoutSpec shares the list by percent; stars keeps a fixed
	// narrow list and uses the kit's side pane geometry beside it.
	l.Detail = image.Rect(leftW+3, 2, m.width-2, m.height-1)
	l.rightX, l.rightW = l.Detail.Min.X, l.Detail.Dx()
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
	f.Hover = m.hover
	lay := m.layout()
	if lay.TooSmall {
		f.TooSmall(m.theme)
		return f
	}
	m.drawField(f, lay)
	if lay.single {
		if m.activePane == paneList {
			m.drawListRows(f, 0, lay.ListW, lay)
		} else {
			m.drawRepoRows(f, 0, lay.ListW, lay)
		}
	} else {
		f.Divide(m.theme, lay.Layout)
		m.drawListRows(f, 0, lay.ListW, lay)
		m.drawRepoRows(f, lay.rightX, lay.rightW, lay)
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
	w := lay.ListW
	if !lay.single {
		w--
	}
	focused := (m.listSearchActive || m.repoSearchActive) && m.modal == nil
	note := ui.Count(len(m.displayedRepos), len(m.currentRepos()))
	if m.activePane == paneList {
		visible := m.filterHiddenLists(m.lists, m.now())
		note = ui.Count(len(m.displayedLists), len(withVirtualLists(visible, m.unlistedRepoCount())))
	}
	in := m.input
	in.Placeholder = m.placeholderForActivePane()
	if !focused {
		query := m.queryForActivePane()
		in.SetValue(query)
		if len(query) == 0 && len(in.Value()) > 0 {
			in.SetValue("")
		}
	}
	f.Search(t, ui.FieldX, 0, w, "cmd:search", "/", note, in, focused)
}

func listSortID(k sortListsKey) int { return 100 + int(k) }
func repoSortID(k sortReposKey) int { return 200 + int(k) }

func (m model) drawListRows(f *ui.Frame, x, w int, lay layout) {
	t := m.theme
	if lay.single && m.activePane != paneList {
		return
	}
	cols := ui.NewColumns(w)
	count := cols.Take(12)
	name := cols.Rest()
	rightTitle, rightID := "Repositories", listSortID(sortListsRepos)
	rightIsAdded := m.sortLists == sortListsAdded
	if rightIsAdded {
		rightTitle, rightID = "Added", listSortID(sortListsAdded)
	}
	ui.Table{
		X: x, Y: lay.HeaderY, W: w, Rows: lay.Rows,
		Cols: []ui.Column{
			{Span: name, Title: "List", Sort: listSortID(sortListsName)},
			{Span: count, Title: rightTitle, Right: true, Sort: rightID},
		},
		Sort: listSortID(m.sortLists),
		Desc: m.sortLists == sortListsRepos || m.sortLists == sortListsAdded,
		Off:  m.listOffset, N: len(m.displayedLists),
	}.Draw(f, t, func(i, y int) {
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
		label := ui.Truncate(l.Name, name.W)
		marks := ui.Marks(label, strings.Fields(m.listSearchQuery)...)
		segs := []ui.Seg{
			{X: name.X, Text: label, Style: base, Marks: marks},
			{X: count.X, Text: ui.PadLeft(ui.Truncate(right, count.W), count.W), Style: cell},
		}
		f.Zone("list:"+strconv.Itoa(i), x, y, ui.Line(w, base, segs...))
	})
	if len(m.displayedLists) > 0 {
		return
	}
	msg, reason := "No star lists yet", "Press ctrl+r to refresh"
	switch {
	case m.err != nil:
		msg, reason = "Could not load lists", m.err.Error()
	case m.listSearchQuery != "":
		msg, reason = "No list matches \""+m.listSearchQuery+"\"", "Press esc to clear the search"
	case m.listsLoading && m.focusedList == nil:
		msg, reason = "Loading lists...", ""
	}
	if reason == "" {
		f.Empty(t, x, lay.RowsY, w, msg)
		return
	}
	f.Empty(t, x, lay.RowsY, w, msg, reason)
}

func (m model) drawRepoRows(f *ui.Frame, x, w int, lay layout) {
	t := m.theme
	terms := repoSearchTerms(m.repoSearchQuery)
	hasSel := len(m.selected) > 0
	timeMode := ""
	rightTitle, rightID := "Stars", repoSortID(sortReposStars)
	switch m.sortRepos {
	case sortReposPushed:
		timeMode, rightTitle, rightID = "pushed", "Pushed", repoSortID(sortReposPushed)
	case sortReposStarredAt:
		timeMode, rightTitle, rightID = "starred", "Starred", repoSortID(sortReposStarredAt)
	}
	cols := ui.NewColumns(w)
	stars := cols.Take(8)
	var lang ui.Span
	if w >= 58 {
		lang = cols.Take(14)
	}
	name := cols.Rest()
	tableCols := []ui.Column{
		{Span: name, Title: "Repository", Sort: repoSortID(sortReposName)},
	}
	if lang.W > 0 {
		tableCols = append(
			tableCols,
			ui.Column{Span: lang, Title: "Language", Sort: repoSortID(sortReposLanguage)},
		)
	}
	tableCols = append(
		tableCols,
		ui.Column{Span: stars, Title: rightTitle, Right: true, Sort: rightID},
	)
	ui.Table{
		X: x, Y: lay.HeaderY, W: w, Rows: lay.Rows,
		Cols: tableCols,
		Sort: repoSortID(m.sortRepos),
		Desc: m.sortRepos == sortReposStars || m.sortRepos == sortReposPushed ||
			m.sortRepos == sortReposStarredAt,
		Off: m.repoOffset, N: len(m.displayedRepos),
	}.Draw(f, t, func(i, y int) {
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
			segs = append(segs, ui.Seg{X: ui.MarkX, Text: mark, Style: base})
		}
		cut := ui.Truncate(r.NameWithOwner, name.W)
		if o, rest, ok := strings.Cut(cut, "/"); ok {
			rest = "/" + rest
			segs = append(
				segs,
				ui.Seg{X: name.X, Text: o, Style: muted, Marks: ui.Marks(o, terms...)},
				ui.Seg{X: name.X + ui.Width(o), Text: rest, Style: base, Marks: ui.Marks(rest, terms...)},
			)
		} else {
			segs = append(segs, ui.Seg{X: name.X, Text: cut, Style: base, Marks: ui.Marks(cut, terms...)})
		}
		if lang.W > 0 {
			label := ui.Truncate(r.Language, lang.W)
			segs = append(segs, ui.Seg{X: lang.X, Text: label, Style: cell, Marks: ui.Marks(label, terms...)})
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
			ui.Seg{X: stars.X, Text: ui.PadLeft(ui.Truncate(right, stars.W), stars.W), Style: cell},
		)
		f.Zone("repo:"+strconv.Itoa(i), x, y, ui.Line(w, base, segs...))
	})
	if len(m.displayedRepos) > 0 {
		return
	}
	msg, reason := "No repositories in this list", "Press ctrl+r to refresh"
	switch {
	case m.focusedList == nil:
		msg, reason = "No list selected", "Press left to pick a list"
	case m.repoSearchQuery != "":
		msg, reason = "No repository matches \""+m.repoSearchQuery+"\"", "Press esc to clear the search"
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
	if reason == "" {
		f.Empty(t, x, lay.RowsY, w, msg)
		return
	}
	f.Empty(t, x, lay.RowsY, w, msg, reason)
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
		hints = []tuikit.Binding{keys.Enter, keys.Search, keys.Delete, keys.Preview}
	default:
		if len(m.selected) > 0 {
			hints = []tuikit.Binding{keys.Delete.WithWord("remove"), keys.Select, keys.Back}
		} else {
			hints = []tuikit.Binding{keys.Enter, keys.Search, keys.Select, keys.Delete.WithWord("remove")}
		}
	}
	hs := make([]ui.Hint, 0, len(hints)+1)
	for _, b := range hints {
		hs = append(hs, b.Hint())
	}
	hs = append(hs, keys.Help.Hint())
	f.Footer(m.theme, hs, msg, fail)
}

// repoSearchTerms returns the words to mark. An owner and a name are drawn
// apart, so "owner/name" counts as two words.
func repoSearchTerms(query string) []string {
	return strings.FieldsFunc(query, func(r rune) bool { return r == ' ' || r == '/' })
}
