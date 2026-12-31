package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

func (m model) drawModal(f *ui.Frame) {
	mo := m.modal
	t := m.theme
	mo.height = f.H
	if mo.bulkFailure != nil && !mo.submitting {
		m.drawBulkFailure(f, mo)
		return
	}
	switch mo.kind {
	case modalHelp:
		tuikit.DrawHelp(f, t, keys.helpGroups(), "?/esc")
	case modalConfirmDelete:
		label := "Remove"
		if strings.HasPrefix(mo.title, "Delete") {
			label = "Delete"
		}
		lines := strings.Split(mo.body, "\n")
		if strings.HasPrefix(mo.title, "Remove") {
			if mo.bulkRetry != nil {
				lines = append(lines, "They stay starred and in your other lists.")
			} else {
				lines = append(lines, "It stays starred and in your other lists.")
			}
		}
		if mo.submitting {
			lines = append(lines, t.Muted(ui.None).Render("submitting..."))
		} else if mo.submitErr != "" {
			what := "Could not remove from list"
			if label == "Delete" {
				what = "Could not delete list"
			}
			lines = append(lines, t.Tone(t.Danger, ui.None).Render(what+": "+mo.submitErr))
		}
		p := tuikit.Panel{
			Title:   mo.title,
			Lines:   lines,
			Primary: label,
			Second:  "Cancel",
			Confirm: true,
			Focus:   mo.confirmFocus,
		}
		if mo.submitting {
			p.Primary, p.Second = "", ""
		}
		p.Draw(f, t)
	case modalRepoDetail:
		m.drawRepoDetail(f, mo)
	case modalListDetail:
		m.drawListDetail(f, mo)
	}
}

func (m model) drawRepoDetail(f *ui.Frame, mo *modal) {
	t := m.theme
	r := mo.repo
	lines := []string{
		t.Strong(ui.None).Render(r.NameWithOwner),
		t.Muted(ui.None).Render(r.URL),
		"",
		humanize.FormatStars(r.StargazerCount) + " stars  " + r.Language,
	}
	if r.Description != "" {
		lines = append(lines, r.Description)
	}
	for _, fd := range []struct{ label, value string }{
		{"License", r.License},
		{"Pushed", humanize.ShortAgeRFC3339(r.PushedAt, m.now())},
		{"Starred", humanize.ShortAgeRFC3339(r.StarredAt, m.now())},
	} {
		if fd.value != "" && fd.value != "-" {
			lines = append(lines, t.Muted(ui.None).Render(fd.label)+"  "+fd.value)
		}
	}
	m.drawPlainDialog(f, "Repository details", lines, "enter open  esc/p close")
}

func (m model) drawListDetail(f *ui.Frame, mo *modal) {
	t := m.theme
	l := mo.list
	badge := "Public"
	if l.IsPrivate {
		badge = "Private"
	}
	lines := []string{
		t.Strong(ui.None).Render(l.Name + "  " + badge),
		t.Muted(ui.None).Render(l.URL),
		"",
	}
	if l.RepoCount >= 0 {
		lines = append(lines, t.Muted(ui.None).Render("Repos")+"  "+strconv.Itoa(l.RepoCount))
	}
	if l.Description != "" {
		lines = append(lines, l.Description)
	}
	if l.LastAddedAt != "" {
		lines = append(
			lines,
			t.Muted(ui.None).Render("Last added")+"  "+humanize.ShortAgeRFC3339(l.LastAddedAt, m.now()),
		)
	}
	m.drawPlainDialog(f, "List details", lines, "esc/p close")
}

func (m model) drawPlainDialog(f *ui.Frame, title string, lines []string, hint string) {
	w := 50
	for _, s := range lines {
		w = max(w, ui.Width(s))
	}
	w = min(w, f.W-8)
	in := tuikit.Open(f, m.theme, "dialog", title, w, len(lines)+3)
	for i, s := range lines {
		f.Put(in.Min.X, in.Min.Y+i, tuikit.Truncate(s, in.Dx()))
	}
	f.Zone("dialog:close", in.Min.X, in.Max.Y-1, m.theme.Strong(ui.None).Render(hint))
}

func (m model) drawBulkFailure(f *ui.Frame, mo *modal) {
	lines := m.bulkFailureLines(mo)
	w := 50
	for _, s := range lines {
		w = max(w, ui.Width(s))
	}
	w = min(w, f.W-8)
	in := tuikit.Open(f, m.theme, "dialog", "Remove failed", w, len(lines)+3)
	for i, s := range lines {
		f.Put(in.Min.X, in.Min.Y+i, tuikit.Truncate(s, in.Dx()))
	}
	f.Zone("dialog:close", in.Min.X, in.Max.Y-1, m.bulkFailureHint(mo, in.Dx()))
}

func (m model) bulkFailureHint(mo *modal, width int) string {
	type hintPair struct{ key, word string }
	pairs := make([]hintPair, 0, 3)
	if mo.bulkFailure != nil && len(mo.bulkFailure.failedNWOs) > mo.bulkFailureVisible() {
		pairs = append(pairs, hintPair{"j/k", "scroll"})
	}
	pairs = append(pairs, hintPair{"enter/r", "retry"}, hintPair{"esc", "close"})
	plainWidth := func(ps []hintPair) int {
		total := 0
		for i, p := range ps {
			if i > 0 {
				total += 2
			}
			total += ui.Width(p.key) + 2 + ui.Width(p.word)
		}
		return total
	}
	for len(pairs) > 1 && plainWidth(pairs) > width {
		pairs = pairs[1:]
	}
	var b strings.Builder
	for i, p := range pairs {
		if i > 0 {
			b.WriteString("  ")
		}
		b.WriteString(m.theme.Strong(ui.None).Render(p.key))
		b.WriteString("  ")
		b.WriteString(m.theme.Muted(ui.None).Render(p.word))
	}
	return b.String()
}

func (m model) bulkFailureLines(mo *modal) []string {
	failure := mo.bulkFailure
	if failure == nil {
		return nil
	}
	if failure.offset < 0 {
		failure.offset = 0
	}
	visible := mo.bulkFailureVisible()
	maxOffset := max(len(failure.failedNWOs)-visible, 0)
	if failure.offset > maxOffset {
		failure.offset = maxOffset
	}
	header := fmt.Sprintf("%d %s, %d failed.", failure.succeeded, failure.verb, len(failure.failedNWOs))
	if failure.succeeded == 0 {
		header = fmt.Sprintf("%d failed.", len(failure.failedNWOs))
	}
	lines := []string{m.theme.Tone(m.theme.Danger, ui.None).Render(header)}
	start := failure.offset
	end := min(start+visible, len(failure.failedNWOs))
	if start > 0 {
		lines = append(lines, m.theme.Muted(ui.None).Render(fmt.Sprintf("  ... %d more above", start)))
	}
	for _, nwo := range failure.failedNWOs[start:end] {
		lines = append(lines, "  "+nwo)
	}
	if remaining := len(failure.failedNWOs) - end; remaining > 0 {
		lines = append(lines, m.theme.Muted(ui.None).Render(fmt.Sprintf("  ... %d more below", remaining)))
	}
	return lines
}
