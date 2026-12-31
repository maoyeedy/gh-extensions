package tui

import (
	"strconv"
	"strings"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

type modalKind int

const (
	modalHelp modalKind = iota
	modalRepoDetail
)

type modal struct {
	kind modalKind
	repo domain.RepoRow
}

func newHelpModal() *modal { return &modal{kind: modalHelp} }

func (mo *modal) draw(f *ui.Frame, m model) {
	t := m.theme
	if mo.kind == modalHelp {
		f.Help(
			t,
			tuikit.HelpHints(keys.helpGroups()),
			"Double-click opens a repository.",
			"Click a column title to sort.",
		)
		return
	}
	r := mo.repo
	desc := cleanSingleLine(r.Description)
	if desc == "" {
		desc = "(no description)"
	}
	var marks []string
	for _, badge := range []struct {
		on    bool
		label string
	}{
		{r.Template, "template"},
		{r.Fork, "fork"},
		{r.Archived, "archived"},
	} {
		if badge.on {
			marks = append(marks, t.Tone(t.Warning, ui.None).Render(badge.label))
		}
	}
	var facts []ui.Fact
	for _, fd := range []struct{ label, value string }{
		{"Visibility", capitalize(r.EffectiveVisibility())},
		{"Stars", strconv.Itoa(r.StargazerCount)},
		{"Forks", strconv.Itoa(r.ForkCount)},
		{"Issues", strconv.Itoa(r.OpenIssuesCount)},
		{"Branch", r.DefaultBranch},
		{"Language", r.Language},
		{"License", r.License},
		{"URL", r.HTMLURL},
		{"Homepage", r.Homepage},
		{"Topics", strings.Join(r.Topics, ", ")},
		{"Created", humanize.ShortAge(r.CreatedAt, m.now())},
		{"Updated", humanize.ShortAge(r.UpdatedAt, m.now())},
	} {
		if fd.value != "" && fd.value != "-" {
			facts = append(facts, ui.Fact{Label: fd.label, Value: fd.value})
		}
	}
	labelW := 0
	for _, fact := range facts {
		labelW = max(labelW, ui.Width(fact.Label)+2)
	}
	w := max(52, ui.Width(r.FullName), ui.Width(desc))
	markLine := strings.Join(marks, "  ")
	fixedRows := 2
	if markLine != "" {
		w = max(w, ui.Width(markLine))
		fixedRows += 2
	}
	for _, fact := range facts {
		w = max(w, labelW+ui.Width(fact.Value))
	}
	contentRows := min(fixedRows+len(facts), max(1, f.H-10))
	in := f.Panel(t, "Repository details", min(w, f.PanelWidth()), contentRows+2)
	y := in.Min.Y
	f.Put(in.Min.X, y, t.Strong(ui.None).Render(ui.Truncate(r.FullName, in.Dx())))
	y++
	f.Put(in.Min.X, y, t.Text(ui.None).Render(ui.Truncate(desc, in.Dx())))
	y += 2
	if markLine != "" {
		f.Put(in.Min.X, y, t.Text(ui.None).Render(ui.Truncate(markLine, in.Dx())))
		y += 2
	}
	f.Facts(t, in.Min.X, y, in.Dx(), in.Min.Y+contentRows, facts...)
	x := f.Button(t, in.Min.X, in.Max.Y-1, "dialog:open", "Open", ui.Primary)
	f.Button(t, x+1, in.Max.Y-1, "dialog:close", "Close", ui.Secondary)
}
