package tui

import (
	"fmt"
	"strings"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-gists/internal/humanize"
)

func (m model) renderPreviewPane(width, height int) string {
	var lines []string

	g, ok := m.focusedGist()
	if !ok {
		title := stylePaneTitle.Render("Preview")
		lines = append(lines, truncateToWidth(title, width))
		if m.loading {
			lines = append(lines, styleEmptyState.Render("Loading..."))
		} else {
			lines = append(lines, styleEmptyState.Render("No gist selected."))
		}
		for len(lines) < height {
			lines = append(lines, "")
		}
		return strings.Join(lines[:height], "\n")
	}

	previewFocused := m.activePane == paneDetail || m.fullscreen
	visSuffix := " (" + g.Visibility() + ")"
	spinSuffix := ""
	if m.detailLoading[g.ID] {
		spinSuffix = " " + spinnerFrames[m.spinnerFrame]
	}
	prefixW := 0
	if previewFocused {
		prefixW = 2
	}
	titleBudget := max(1, width-prefixW-lipgloss.Width(visSuffix)-lipgloss.Width(spinSuffix))
	titleText := truncateToWidth(g.DisplayTitle(), titleBudget)
	var header string
	if previewFocused {
		header = stylePaneTitleFocused.Render(focusGlyph + " " + titleText)
	} else {
		header = stylePaneTitle.Render(titleText)
	}
	header += stylePaneSubtitle.Render(visSuffix + spinSuffix)
	if lipgloss.Width(header) > width && width > 0 {
		header = lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(header)
	}
	lines = append(lines, header)
	lines = append(lines, styleSeparator.Render(strings.Repeat(paneRuleGlyph, max(1, width))))

	var parts []string
	if len(g.Files) > 1 {
		parts = append(parts, fmt.Sprintf("%d files", len(g.Files)))
	}
	if f, hasFile := m.activeFile(); hasFile {
		if len(g.Files) == 1 && f.Filename != "" && f.Filename != g.DisplayTitle() {
			parts = append(parts, f.Filename)
		}
		if f.Language != "" {
			parts = append(parts, f.Language)
		}
		parts = append(parts, humanize.FileSize(f.Size))
	}
	if !g.UpdatedAt.IsZero() {
		parts = append(parts, "updated "+humanize.ShortAge(g.UpdatedAt, m.now()))
	}

	subLineIdx := -1
	subPlain := ""
	if len(parts) > 0 {
		subPlain = truncateToWidth(strings.Join(parts, "  "), width)
		subLineIdx = len(lines)
		lines = append(lines, stylePaneSubtitle.Render(subPlain))
	}

	if len(g.Files) > 1 {
		tabLine := renderFileTabs(g.Files, m.activeFileIdx, width)
		lines = append(lines, tabLine)
	}

	if f, hasFile := m.activeFile(); hasFile && f.Truncated {
		banner := styleWarning.Render(
			truncateToWidth(
				"! Truncated (> 1 MB); press o to open in browser",
				width,
			),
		)
		lines = append(lines, banner)
	}

	if detailErr, hasErr := m.detailErr[g.ID]; hasErr {
		lines = append(lines, strings.Split(renderPaneError(detailErr.Error(), width), "\n")...)
	} else if m.detailLoading[g.ID] && !m.hasCachedDetail(g.ID) {
		lines = append(lines, styleEmptyState.Render("Loading file content..."))
	} else {
		codeLines := m.previewCodeLines()
		if len(codeLines) == 0 {
			lines = append(lines, styleEmptyState.Render("(empty file)"))
		} else {
			bodyH := max(1, height-len(lines))
			off := min(m.previewOffset, max(0, len(codeLines)-bodyH))
			end := min(len(codeLines), off+bodyH)
			if subLineIdx >= 0 && len(codeLines) > bodyH {
				pos := fmt.Sprintf("%d-%d/%d", off+1, end, len(codeLines))
				if gap := width - lipgloss.Width(subPlain) - lipgloss.Width(pos); gap >= 2 {
					lines[subLineIdx] = stylePaneSubtitle.Render(subPlain) +
						strings.Repeat(" ", gap) +
						stylePaneSubtitle.Render(pos)
				}
			}
			for i := off; i < end; i++ {
				lines = append(lines, truncateCodeLine(codeLines[i], width))
			}
		}
	}

	for len(lines) < height {
		lines = append(lines, "")
	}
	return strings.Join(lines[:height], "\n")
}

func (m model) hasCachedDetail(id string) bool {
	_, ok := m.detailCache[id]
	return ok
}

func (m model) previewCodeLines() []string {
	f, ok := m.activeFile()
	if !ok {
		return nil
	}
	return highlightCode(f.Content, f.Filename, f.Language, m.noColor)
}

func renderFileTabs(files []domain.GistFile, activeIdx, width int) string {
	if len(files) <= 1 {
		return ""
	}
	if activeIdx < 0 || activeIdx >= len(files) {
		activeIdx = 0
	}

	var parts []string
	col := 0
	for i, f := range files {
		label := fmt.Sprintf("[%s]", f.Filename)
		if i == activeIdx {
			label = styleTabActive.Render(label)
		} else {
			label = styleTabInactive.Render(label)
		}
		visW := lipgloss.Width(stripANSI(label))
		if col > 0 {
			col++
		}
		if col+visW > width && len(parts) > 0 {
			break
		}
		parts = append(parts, label)
		col += visW
	}
	line := strings.Join(parts, " ")
	const tabHint = "tab switch"
	if col+2+lipgloss.Width(tabHint) <= width {
		line += "  " + renderHint("tab", "switch")
	}
	return truncateToWidth(line, width)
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
