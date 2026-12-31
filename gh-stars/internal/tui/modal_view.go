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
		f.Help(t, tuikit.HelpHints(keys.helpGroups()), "?/esc  close")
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
	if strings.HasPrefix(mo.title, "Remove") {
		if mo.bulkRetry != nil {
			lines = append(lines, "They stay starred and in your other lists.")
		} else {
			lines = append(lines, "It stays starred and in your other lists.")
		}
	}
	c := ui.Confirm{Title: mo.title, Lines: lines, Action: label, OnYes: mo.confirmFocus}
	switch {
	case mo.submitting:
		c.Working = "submitting..."
	case mo.submitErr != "":
		what := "Could not remove from list"
		if label == "Delete" {
			what = "Could not delete list"
		}
		c.Failed = what + ": " + mo.submitErr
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
	m.drawFactDialog(f, "Repository details", lines, facts, "enter open  esc/p close")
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
	m.drawFactDialog(f, "List details", lines, facts, "esc/p close")
}

// drawFactDialog is a read-only dialog with free lines and aligned facts.
func (m model) drawFactDialog(f *ui.Frame, title string, lines []string, facts []ui.Fact, hint string) {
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
	in := f.Panel(t, title, min(w, f.PanelWidth()), total+3)
	for i, s := range lines {
		f.Put(in.Min.X, in.Min.Y+i, ui.Truncate(s, in.Dx()))
	}
	f.Facts(t, in.Min.X, in.Min.Y+len(lines), in.Dx(), in.Min.Y+total, facts...)
	f.Zone("dialog:close", in.Min.X, in.Max.Y-1, t.Strong(ui.None).Render(hint))
}

func (m model) drawBulkFailure(f *ui.Frame, mo *modal) {
	lines := m.bulkFailureLines(mo)
	w := 50
	for _, s := range lines {
		w = max(w, ui.Width(s))
	}
	in := f.Panel(m.theme, "Remove failed", min(w, f.PanelWidth()), len(lines)+3)
	for i, s := range lines {
		f.Put(in.Min.X, in.Min.Y+i, ui.Truncate(s, in.Dx()))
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
