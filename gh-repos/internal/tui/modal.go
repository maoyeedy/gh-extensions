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
		tuikit.DrawHelp(f, t, keys.helpGroups(), "?/esc")
		return
	}
	r := mo.repo
	var lines []string
	lines = append(lines, t.Strong(ui.None).Render(tuikit.Truncate(r.FullName, 60)))
	desc := cleanSingleLine(r.Description)
	if desc == "" {
		desc = "(no description)"
	}
	lines = append(lines, tuikit.Truncate(desc, 60), "")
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
	if len(marks) > 0 {
		lines = append(lines, strings.Join(marks, "  "), "")
	}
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
		if fd.value != "" {
			lines = append(lines, fd.label+"  "+fd.value)
		}
	}
	w := 52
	for _, s := range lines {
		w = max(w, ui.Width(s))
	}
	if maxLines := max(1, f.H-7); len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	in := tuikit.Open(f, t, "dialog", "Repository details", min(w, f.W-8), len(lines)+3)
	for i, s := range lines {
		f.Put(in.Min.X, in.Min.Y+i, t.Text(ui.None).Render(tuikit.Truncate(s, in.Dx())))
	}
	f.Zone(
		"dialog:close",
		in.Min.X,
		in.Max.Y-1,
		t.Strong(ui.None).Render("p/esc")+"  "+t.Muted(ui.None).Render("close"),
	)
}
