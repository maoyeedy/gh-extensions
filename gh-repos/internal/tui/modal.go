package tui

import (
	"strconv"
	"strings"
	"time"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

type modalKind int

const (
	modalHelp modalKind = iota
	modalRepoDetail
)

type modal struct {
	kind   modalKind
	repo   domain.RepoRow
	width  int
	height int
}

func newHelpModal() *modal {
	return &modal{kind: modalHelp}
}

func newRepoDetailModal(repo domain.RepoRow) *modal {
	return &modal{kind: modalRepoDetail, repo: repo}
}

func (mo *modal) view(now time.Time) string {
	switch mo.kind {
	case modalHelp:
		title := styleModalTitle.Render("Keybindings")
		lines := tuikit.RenderHelpLines(keys.helpGroups(), mo.width)
		footer := tuikit.RenderHint("?", "close") + "  " + tuikit.RenderHint("esc", "close")
		return title + "\n\n" + strings.Join(lines, "\n") + "\n\n" + footer
	case modalRepoDetail:
		return mo.viewRepoDetail(now)
	default:
		return ""
	}
}

// viewRepoDetail mirrors gh-stars' `p` details dialog: title, subject, then
// the metadata the panes do not carry, then the hint line.
func (mo *modal) viewRepoDetail(now time.Time) string {
	title := styleModalTitle.Render("Repo Details")
	lines := mo.repoDetailLines(now)
	maxVisible := 20
	if mo.height > 0 {
		// Box overhead: title, two blanks, hint, padding, border.
		maxVisible = max(3, min(20, mo.height-8))
	}
	if len(lines) > maxVisible {
		lines = lines[:maxVisible]
	}
	footer := tuikit.RenderHint("esc/p", "close")
	return title + "\n\n" + strings.Join(lines, "\n") + "\n\n" + footer
}

func (mo *modal) repoDetailLines(now time.Time) []string {
	r := mo.repo
	var lines []string

	badgeStyle := styleRowPrivate
	if !r.Private {
		badgeStyle = styleRowPublic
	}
	lines = append(lines,
		stylePaneTitle.Render(mo.trunc(r.FullName))+"  "+badgeStyle.Render(r.EffectiveVisibility()))
	lines = append(lines, stylePaneSubtitle.Render(mo.trunc(r.HTMLURL)))
	lines = append(lines, "")

	summary := repoStarStyle(r.StargazerCount).Render(
		humanize.FormatStars(r.StargazerCount) + " " + starGlyph)
	if r.Language != "" {
		summary += "  " + stylePaneSubtitle.Render(r.Language)
	}
	var summarySb86 strings.Builder
	for _, badge := range []struct {
		on    bool
		label string
	}{
		{r.Template, "template"},
		{r.Fork, "fork"},
		{r.Archived, "archived"},
	} {
		if badge.on {
			summarySb86.WriteString("  " + styleWarning.Render(badge.label))
		}
	}
	summary += summarySb86.String()
	if mo.width > 0 && lipgloss.Width(tuikit.StripANSI(summary)) > mo.width {
		summary = lipgloss.NewStyle().Inline(true).MaxWidth(mo.width).Render(summary)
	}
	lines = append(lines, summary)
	lines = append(lines, "")

	if desc := cleanSingleLine(r.Description); desc != "" {
		lines = append(lines, styleRowName.Render(mo.trunc(desc)))
	} else {
		lines = append(lines, styleEmptyState.Render("(no description)"))
	}
	lines = append(lines, "")

	lines = append(lines, mo.field("Forks:", strconv.Itoa(r.ForkCount)))
	lines = append(lines, mo.field("Issues:", strconv.Itoa(r.OpenIssuesCount)))
	lines = append(lines, mo.field("Branch:", r.DefaultBranch))
	lines = append(lines, mo.field("Topics:", strings.Join(r.Topics, ", ")))
	lines = append(lines, mo.field("Homepage:", r.Homepage))
	lines = append(lines, mo.field("Created:", humanize.ShortAge(r.CreatedAt, now)))
	lines = append(lines, mo.field("Updated:", humanize.ShortAge(r.UpdatedAt, now)))
	return lines
}

// field renders one "Label: value" line; an empty value reads as "-".
func (mo *modal) field(label, value string) string {
	if value == "" {
		value = styleEmptyState.Render("-")
	} else {
		value = mo.trunc(value)
	}
	return stylePaneSubtitle.Render(label) + " " + value
}

// trunc clips raw text to the modal's inner width; width 0 is unconstrained.
func (mo *modal) trunc(s string) string {
	if mo.width > 0 {
		return tuikit.TruncateToWidth(s, mo.width)
	}
	return s
}
