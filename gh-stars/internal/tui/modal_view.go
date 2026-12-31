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
		f.Help(
			t,
			tuikit.HelpHints(keys.helpGroups()),
			"Double-click opens a list or a repository.",
			"Click a column title to sort.",
		)
	case modalConfirmDelete:
		c := mo.confirmDialog()
		c.Draw(f, t)
	case modalRepoDetail:
		m.drawRepoDetail(f, mo)
	case modalListDetail:
		m.drawListDetail(f, mo)
	}
}

func (mo *modal) confirmLabel() string {
	if strings.HasPrefix(mo.title, "Delete") {
		return "Delete"
	}
	return "Remove"
}

// confirmDialog builds the kit confirmation from the modal's bound target and
// state.
func (mo *modal) confirmDialog() ui.Confirm {
	label := mo.confirmLabel()
	lines := strings.Split(mo.body, "\n")
	c := ui.Confirm{Title: mo.title, Lines: lines, Action: label, OnYes: mo.confirmFocus}
	switch {
	case mo.submitting:
		c.Working = "Removing..."
		if label == "Delete" {
			c.Working = "Deleting..."
		}
	case mo.submitErr != "":
		c.Failed = "Could not " + strings.ToLower(label) + ": " + mo.submitErr
	}
	return c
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
	var facts []ui.Fact
	for _, fd := range []struct{ label, value string }{
		{"License", r.License},
		{"Pushed", humanize.ShortAgeRFC3339(r.PushedAt, m.now())},
		{"Starred", humanize.ShortAgeRFC3339(r.StarredAt, m.now())},
	} {
		if fd.value != "" && fd.value != "-" {
			facts = append(facts, ui.Fact{Label: fd.label, Value: fd.value})
		}
	}
	m.drawFactDialog(f, "Repository details", lines, facts, true)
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
	if l.Description != "" {
		lines = append(lines, l.Description)
	}
	var facts []ui.Fact
	if l.RepoCount >= 0 {
		facts = append(facts, ui.Fact{Label: "Repos", Value: strconv.Itoa(l.RepoCount)})
	}
	if l.LastAddedAt != "" {
		facts = append(facts, ui.Fact{
			Label: "Last added",
			Value: humanize.ShortAgeRFC3339(l.LastAddedAt, m.now()),
		})
	}
	m.drawFactDialog(f, "List details", lines, facts, false)
}

// drawFactDialog is a read-only dialog with free lines and aligned facts.
// Enter opens what it is about, when that can be opened, or closes it.
func (m model) drawFactDialog(f *ui.Frame, title string, lines []string, facts []ui.Fact, opens bool) {
	t := m.theme
	labelW := 0
	for _, fact := range facts {
		labelW = max(labelW, ui.Width(fact.Label)+2)
	}
	w := 50
	for _, s := range lines {
		w = max(w, ui.Width(s))
	}
	for _, fact := range facts {
		w = max(w, labelW+ui.Width(fact.Value))
	}
	total := len(lines) + len(facts)
	in := f.Panel(t, title, min(w, f.PanelWidth()), total+2)
	for i, s := range lines {
		f.Put(in.Min.X, in.Min.Y+i, ui.Truncate(s, in.Dx()))
	}
	f.Facts(t, in.Min.X, in.Min.Y+len(lines), in.Dx(), in.Min.Y+total, facts...)
	x, y := in.Min.X, in.Max.Y-1
	if !opens {
		f.Button(t, x, y, "dialog:close", "Close", ui.Primary)
		return
	}
	x = f.Button(t, x, y, "dialog:open", "Open", ui.Primary)
	f.Button(t, x+1, y, "dialog:close", "Close", ui.Secondary)
}

func (m model) drawBulkFailure(f *ui.Frame, mo *modal) {
	lines := m.bulkFailureLines(mo)
	w := 50
	for _, s := range lines {
		w = max(w, ui.Width(s))
	}
	in := f.Panel(
		m.theme,
		"Could not remove "+repoCountLabel(len(mo.bulkFailure.failedNWOs)),
		min(w, f.PanelWidth()),
		len(lines)+2,
	)
	for i, s := range lines {
		f.Put(in.Min.X, in.Min.Y+i, ui.Truncate(s, in.Dx()))
	}
	x := f.Button(m.theme, in.Min.X, in.Max.Y-1, "dialog:retry", "Try again", ui.Primary)
	f.Button(m.theme, x+1, in.Max.Y-1, "dialog:close", "Close", ui.Secondary)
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
	var lines []string
	if failure.succeeded > 0 {
		lines = append(lines, "Removed "+repoCountLabel(failure.succeeded)+". These are still in the list:", "")
	}
	start := failure.offset
	end := min(start+visible, len(failure.failedNWOs))
	if start > 0 {
		lines = append(lines, m.theme.Muted(ui.None).Render(fmt.Sprintf("... %d more above", start)))
	}
	lines = append(lines, failure.failedNWOs[start:end]...)
	if remaining := len(failure.failedNWOs) - end; remaining > 0 {
		lines = append(lines, m.theme.Muted(ui.None).Render(fmt.Sprintf("... %d more below", remaining)))
	}
	return lines
}
