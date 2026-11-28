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

	previewFocused := m.activePane == paneDetail || m.fullscreen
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

	detail, hasDetail := m.detailCache[r.FullName]
	tabLineIdx := len(lines)
	tabPlain, tabStyled := renderPreviewTabs(detail, hasDetail, m.previewTab, width)
	lines = append(lines, tabStyled)

	if hasDetail && m.previewTab == tabReadme && detail.ReadmeTruncated {
		banner := styleWarning.Render(
			truncateToWidth(
				"! Truncated (> 1 MB); press o to open in browser",
				width,
			),
		)
		lines = append(lines, banner)
	}

	if detailErr, hasErr := m.detailErr[r.FullName]; hasErr {
		lines = append(lines, strings.Split(renderPaneError(detailErr.Error(), width), "\n")...)
	} else if m.detailLoading[r.FullName] && !hasDetail {
		lines = append(lines, styleEmptyState.Render("Loading repository preview..."))
	} else {
		bodyLines := m.previewBodyLines(width)
		if len(bodyLines) == 0 {
			emptyMsg := "(empty repository)"
			if m.previewTab == tabReadme {
				emptyMsg = "(no README)"
			}
			lines = append(lines, styleEmptyState.Render(emptyMsg))
		} else {
			bodyH := max(1, height-len(lines))
			off := min(m.previewOffset, max(0, len(bodyLines)-bodyH))
			end := min(len(bodyLines), off+bodyH)
			if len(bodyLines) > bodyH {
				pos := fmt.Sprintf("%d-%d/%d", off+1, end, len(bodyLines))
				if gap := width - lipgloss.Width(tabPlain) - lipgloss.Width(pos); gap >= 2 {
					lines[tabLineIdx] = tabStyled +
						strings.Repeat(" ", gap) +
						stylePaneSubtitle.Render(pos)
				}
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

func renderPreviewTabs(
	detail domain.RepoDetail,
	hasDetail bool,
	active previewTab,
	width int,
) (string, string) {
	readmeName := detail.ReadmeName
	if readmeName == "" {
		readmeName = "README"
	}
	filesLabel := fmt.Sprintf("[Files (%d)]", len(detail.RootEntries))
	if !hasDetail {
		filesLabel = "[Files]"
	}

	type tabItem struct {
		tab   previewTab
		label string
	}
	var items []tabItem
	items = append(items, tabItem{tab: tabFiles, label: filesLabel})
	if !hasDetail || detail.ReadmeContent != "" {
		items = append(items, tabItem{tab: tabReadme, label: "[" + readmeName + "]"})
	}

	var plainParts []string
	var styledParts []string
	col := 0
	for _, item := range items {
		pw := lipgloss.Width(item.label)
		if col > 0 {
			col++
		}
		if col+pw > width && len(styledParts) > 0 {
			break
		}
		plainParts = append(plainParts, item.label)
		switch {
		case item.tab == active || len(items) == 1:
			styledParts = append(styledParts, styleTabActive.Render(item.label))
		case item.tab == tabReadme:
			styledParts = append(styledParts, styleTabAvailable.Render(item.label))
		default:
			styledParts = append(styledParts, styleTabInactive.Render(item.label))
		}
		col += pw
	}

	plain := truncateToWidth(strings.Join(plainParts, " "), width)
	styled := strings.Join(styledParts, " ")
	const tabHint = "tab switch"
	if len(items) > 1 && col+2+lipgloss.Width(tabHint) <= width {
		plain += "  " + tabHint
		styled += "  " + renderHint("tab", "switch")
	}
	if lipgloss.Width(stripANSI(styled)) > width && width > 0 {
		styled = lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(styled)
	}
	return plain, styled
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

func (m model) previewBodyLines(width int) []string {
	detail, ok := m.focusedDetail()
	if !ok {
		return nil
	}
	if m.previewTab == tabReadme && detail.ReadmeContent != "" {
		return highlightCode(detail.ReadmeContent, detail.ReadmeName, "markdown", m.noColor)
	}
	return renderRootTreeLines(detail.RootEntries, width)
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
