package tui

import (
	"strconv"
	"strings"
	"time"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

// Modal hint lines follow the footer's grammar: "key action" pairs joined by
// two spaces, alternates folded with "/" -- no colons, one grammar app-wide.
// Pairs are listed least-important first with the escape pair last, so a
// too-narrow box drops leading pairs and the way out always survives.
func (mo *modal) view(now time.Time) string {
	title := styleModalTitle.Render(mo.title)
	var body string
	var hintPairs []string

	if mo.bulkFailure != nil && !mo.submitting {
		body = mo.viewBulkFailure()
		hintPairs = []string{"enter/r retry", "esc close"}
		if len(mo.bulkFailure.failedNWOs) > mo.bulkFailureVisible() {
			hintPairs = []string{"j/k scroll", "enter/r retry", "esc close"}
		}
	} else {
		switch mo.kind {
		case modalConfirmDelete:
			body = mo.viewConfirmYesNo()
			hintPairs = []string{"y confirm", "n/esc cancel"}
		case modalHelp:
			body = mo.viewHelp()
			hintPairs = []string{"j/k scroll", "? close", "esc close"}
		case modalRepoDetail:
			body = mo.viewRepoDetail(now)
			hintPairs = []string{"enter open", "esc/p close"}
		case modalListDetail:
			body = mo.viewListDetail(now)
			hintPairs = []string{"esc/p close"}
		default:
			body = mo.body
			hintPairs = []string{"esc cancel"}
		}
	}

	result := title + "\n\n" + body
	// Show previous submission error (only when not currently submitting).
	if mo.submitErr != "" && !mo.submitting {
		result += "\n" + styleError.Render(mo.submitErr)
	}
	if mo.submitting {
		result += "\n\n" + stylePaneSubtitle.Render("submitting...")
	} else {
		result += "\n\n" + stylePaneSubtitle.Render(fitModalHints(hintPairs, mo.width))
	}
	return result
}

// fitModalHints joins hint pairs, dropping leading pairs until the line fits
// width. Width 0 means unconstrained; the final pair always survives.
func fitModalHints(pairs []string, width int) string {
	if width <= 0 || len(pairs) <= 1 {
		return strings.Join(pairs, "  ")
	}
	// Measure each pair once and drop leading pairs against the running
	// total, instead of re-joining and re-measuring per dropped pair.
	widths := make([]int, len(pairs))
	total := 2 * (len(pairs) - 1) // two-space separators
	for i, p := range pairs {
		widths[i] = lipgloss.Width(p)
		total += widths[i]
	}
	start := 0
	for len(pairs)-start > 1 && total > width {
		total -= widths[start] + 2
		start++
	}
	return strings.Join(pairs[start:], "  ")
}

func (mo *modal) viewHelp() string {
	helpW := mo.width
	if helpW <= 0 {
		helpW = 60
	}
	lines := tuikit.RenderHelpLines(keys.helpGroups(), helpW)
	if mo.scrollOffset >= len(lines) {
		mo.scrollOffset = max(0, len(lines)-1)
	}
	maxVisible := 20
	if mo.height > 0 {
		// Box overhead: title, two blanks, hint, padding, border.
		maxVisible = clampInt(mo.height-8, 3, 20)
	}
	start := mo.scrollOffset
	end := min(start+maxVisible, len(lines))
	return strings.Join(lines[start:end], "\n")
}

// viewConfirmYesNo renders the constructor-supplied question, which names the
// subject of the destructive action; the hint line below carries the keys.
func (mo *modal) viewConfirmYesNo() string {
	return stylePaneSubtitle.Render(mo.body)
}

func (mo *modal) viewRepoDetail(now time.Time) string {
	r := mo.repo
	var lines []string

	nwo := r.NameWithOwner
	url := r.URL
	desc := r.Description
	if mo.width > 0 {
		nwo = tuikit.TruncateToWidth(nwo, mo.width)
		url = tuikit.TruncateToWidth(url, mo.width)
		if desc != "" {
			desc = tuikit.TruncateToWidth(desc, mo.width)
		}
	}

	lines = append(lines, stylePaneTitle.Render(nwo))
	lines = append(lines, styleRepoURL.Render(url))
	lines = append(lines, "")

	starsStr := styleRepoStars.Render(
		humanize.FormatStars(r.StargazerCount) + " " + starGlyph,
	)
	langStr := ""
	if r.Language != "" {
		langStr = "  " + styleRepoLanguage.Render(r.Language)
	} else {
		langStr = "  " + styleEmptyState.Render("-")
	}
	var badge string
	switch {
	case r.IsArchived:
		badge = "  " + styleRepoBadge.Render("archived")
	case r.IsFork:
		badge = "  " + styleRepoBadge.Render("fork")
	}
	lines = append(lines, starsStr+langStr+badge)
	lines = append(lines, "")

	// The description is a sentence, not a labeled field.
	if desc != "" {
		lines = append(lines, styleRepoName.Render(desc))
	} else {
		lines = append(lines, styleEmptyState.Render("(no description)"))
	}
	lines = append(lines, "")

	licenseVal := r.License
	if licenseVal == "" {
		licenseVal = styleEmptyState.Render("-")
	}
	lines = append(lines, stylePaneSubtitle.Render("License:")+" "+licenseVal)

	lines = append(
		lines,
		stylePaneSubtitle.Render("Pushed:")+" "+humanize.ShortAgeRFC3339(r.PushedAt, now),
	)

	starredVal := r.StarredAt
	if starredVal == "" {
		starredVal = styleEmptyState.Render("-")
	} else {
		starredVal = humanize.ShortAgeRFC3339(r.StarredAt, now)
	}
	lines = append(lines, stylePaneSubtitle.Render("Starred:")+" "+starredVal)

	return strings.Join(lines, "\n")
}

func (mo *modal) viewListDetail(now time.Time) string {
	l := mo.list
	var lines []string

	name := l.Name
	url := l.URL
	desc := l.Description
	if mo.width > 0 {
		name = tuikit.TruncateToWidth(name, mo.width)
		url = tuikit.TruncateToWidth(url, mo.width)
		if desc != "" {
			desc = tuikit.TruncateToWidth(desc, mo.width)
		}
	}

	badge := "public"
	if l.IsPrivate {
		badge = "private"
	}
	lines = append(lines, stylePaneTitle.Render(name)+"  "+styleRepoBadge.Render(badge))
	lines = append(lines, styleRepoURL.Render(url))
	lines = append(lines, "")

	countStr := "-"
	if l.RepoCount >= 0 {
		countStr = strconv.Itoa(l.RepoCount)
	}
	lines = append(lines, stylePaneSubtitle.Render("Repos:")+" "+countStr)
	lines = append(lines, "")

	// The description is a sentence, not a labeled field.
	if desc != "" {
		lines = append(lines, styleRepoName.Render(desc))
	} else {
		lines = append(lines, styleEmptyState.Render("(no description)"))
	}
	lines = append(lines, "")

	lastAddedVal := l.LastAddedAt
	if lastAddedVal == "" {
		lastAddedVal = styleEmptyState.Render("-")
	} else {
		lastAddedVal = humanize.ShortAgeRFC3339(l.LastAddedAt, now)
	}
	lines = append(lines, stylePaneSubtitle.Render("Last added:")+" "+lastAddedVal)

	return strings.Join(lines, "\n")
}
