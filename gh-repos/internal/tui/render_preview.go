package tui

import (
	"fmt"
	"strings"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/humanize"
)

const starGlyph = "\u2605"

func (m model) renderPreviewPane(width, height int) string {
	var lines []string

	r, ok := m.focusedRepo()
	if !ok {
		title := stylePaneTitle.Render("Preview")
		lines = append(lines, truncateToWidth(title, width))
		if m.loading {
			lines = append(lines, styleEmptyState.Render("Loading..."))
		} else {
			lines = append(lines, styleEmptyState.Render("No repo selected."))
		}
		for len(lines) < height {
			lines = append(lines, "")
		}
		return strings.Join(lines[:height], "\n")
	}

	previewFocused := m.activePane == paneDetail
	visSuffix := " (" + r.EffectiveVisibility() + ")"
	spinSuffix := ""
	if m.detailLoading[r.FullName] {
		spinSuffix = " " + spinnerFrames[m.spinnerFrame]
	}
	prefixW := 0
	if previewFocused {
		prefixW = 2
	}
	titleBudget := max(1, width-prefixW-lipgloss.Width(visSuffix)-lipgloss.Width(spinSuffix))
	titleText := truncateToWidth(r.FullName, titleBudget)
	var header string
	if previewFocused {
		header = stylePaneTitleFocused.Render(focusGlyph + " " + titleText)
	} else {
		header = stylePaneTitle.Render(titleText)
	}
	header += stylePaneSubtitle.Render(visSuffix + spinSuffix)
	if lipgloss.Width(stripANSI(header)) > width && width > 0 {
		header = lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(header)
	}
	lines = append(lines, header)
	lines = append(lines, styleSeparator.Render(strings.Repeat(paneRuleGlyph, max(1, width))))

	lines = append(lines, m.renderRepoMetaLine(r, width))

	if desc := cleanSingleLine(r.Description); desc != "" {
		lines = append(lines, styleRowName.Render(truncateToWidth(desc, width)))
	} else {
		lines = append(lines, styleEmptyState.Render(truncateToWidth("(no description)", width)))
	}

	_, hasDetail := m.detailCache[r.FullName]
	metaIdx := len(lines) - 2
	if detailErr, hasErr := m.detailErr[r.FullName]; hasErr {
		lines = append(lines, strings.Split(renderPaneError(detailErr.Error(), width), "\n")...)
	} else if m.detailLoading[r.FullName] && !hasDetail {
		lines = append(lines, styleEmptyState.Render("Loading repository preview..."))
	} else {
		bodyLines := m.previewBodyLines(width)
		if len(bodyLines) == 0 {
			lines = append(lines, styleEmptyState.Render("(empty repository)"))
		} else {
			bodyH := max(1, height-len(lines))
			off := min(m.previewOffset, max(0, len(bodyLines)-bodyH))
			end := min(len(bodyLines), off+bodyH)
			if len(bodyLines) > bodyH {
				lines[metaIdx] = m.renderRepoMetaLineWithPos(r, width,
					fmt.Sprintf("%d-%d/%d", off+1, end, len(bodyLines)))
			}
			for i := off; i < end; i++ {
				lines = append(lines, truncateCodeLine(bodyLines[i], width))
			}
		}
	}

	for len(lines) < height {
		lines = append(lines, "")
	}
	return strings.Join(lines[:height], "\n")
}

// renderRepoMetaLineWithPos renders the metadata line with the scroll
// position flush-right, dropping the position when it does not fit.
func (m model) renderRepoMetaLineWithPos(r domain.RepoRow, width int, pos string) string {
	posW := lipgloss.Width(pos)
	meta := m.renderRepoMetaLine(r, max(1, width-posW-2))
	gap := width - lipgloss.Width(stripANSI(meta)) - posW
	if gap < 2 {
		return m.renderRepoMetaLine(r, width)
	}
	return meta + strings.Repeat(" ", gap) + stylePaneSubtitle.Render(pos)
}

func (m model) renderRepoMetaLine(r domain.RepoRow, width int) string {
	now := m.now()
	var parts []string
	parts = append(
		parts,
		repoStarStyle(
			r.StargazerCount,
		).Render(humanize.FormatStars(r.StargazerCount)+" "+starGlyph),
	)
	if r.Language != "" {
		parts = append(parts, stylePaneSubtitle.Render(r.Language))
	}
	if r.License != "" {
		parts = append(parts, stylePaneSubtitle.Render(r.License))
	}
	parts = append(parts, stylePaneSubtitle.Render("pushed "+humanize.ShortAge(r.PushedAt, now)))
	if r.SizeKB > 0 {
		parts = append(parts, stylePaneSubtitle.Render(humanize.FileSize(r.SizeKB*1024)))
	}
	if r.Fork {
		parts = append(parts, styleWarning.Render("fork"))
	}
	if r.Archived {
		parts = append(parts, styleWarning.Render("archived"))
	}

	var out strings.Builder
	curW := 0
	for i, part := range parts {
		pw := lipgloss.Width(stripANSI(part))
		sep := ""
		sepW := 0
		if i > 0 {
			sep = "  "
			sepW = 2
		}
		if curW+sepW+pw > width && i > 0 {
			break
		}
		out.WriteString(sep)
		out.WriteString(part)
		curW += sepW + pw
	}
	res := out.String()
	if lipgloss.Width(stripANSI(res)) > width && width > 0 {
		res = lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(res)
	}
	return res
}

func repoStarStyle(count int) lipgloss.Style {
	switch {
	case count >= 10:
		return styleRepoStarsHigh
	case count >= 1:
		return styleRepoStars
	default:
		return stylePaneSubtitle
	}
}

// previewBodyLines stacks the root file tree and, when present, the README
// under a section rule, so one scroll reads both without switching views.
func (m model) previewBodyLines(width int) []string {
	detail, ok := m.focusedDetail()
	if !ok {
		return nil
	}
	lines := renderRootTreeLines(detail.RootEntries, width)
	if detail.ReadmeContent == "" {
		return lines
	}
	name := detail.ReadmeName
	if name == "" {
		name = "README"
	}
	if len(lines) > 0 {
		lines = append(lines, "")
	}
	lines = append(lines, renderSectionRule(name, width))
	if detail.ReadmeTruncated {
		lines = append(lines, styleWarning.Render(
			truncateToWidth("! Truncated (> 1 MB); press o to open in browser", width)))
	}
	return append(lines, highlightCode(detail.ReadmeContent, name, "markdown", m.noColor)...)
}

// renderSectionRule renders a bold section name followed by a faint rule that
// fills the pane width.
func renderSectionRule(name string, width int) string {
	label := truncateToWidth(name, max(1, width))
	fill := width - lipgloss.Width(label) - 1
	if fill < 1 {
		return styleSection.Render(label)
	}
	return styleSection.Render(
		label,
	) + " " + styleSeparator.Render(
		strings.Repeat(paneRuleGlyph, fill),
	)
}

func renderRootTreeLines(entries []domain.RootEntry, width int) []string {
	if len(entries) == 0 {
		return nil
	}
	lines := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.Type == "dir" {
			label := truncateToWidth(entry.Name+"/", max(1, width))
			lines = append(lines, styleRepoDir.Render(label))
			continue
		}
		sizeStr := humanize.FileSize(entry.Size)
		switch entry.Type {
		case "symlink":
			sizeStr = "symlink"
		case "submodule":
			sizeStr = "submodule"
		}
		sizeW := lipgloss.Width(sizeStr)
		nameBudget := width - sizeW - 2
		if nameBudget < 8 {
			lines = append(lines, styleRowName.Render(truncateToWidth(entry.Name, max(1, width))))
			continue
		}
		name := truncateToWidth(entry.Name, nameBudget)
		gap := max(2, width-lipgloss.Width(name)-sizeW)
		lines = append(
			lines,
			styleRowName.Render(name)+strings.Repeat(" ", gap)+styleRowMeta.Render(sizeStr),
		)
	}
	return lines
}

func truncateCodeLine(line string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(stripANSI(line)) <= width {
		return line
	}
	return lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(line)
}
