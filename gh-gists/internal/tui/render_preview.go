package tui

import (
	"fmt"
	"strings"

	lipgloss "charm.land/lipgloss/v2"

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

	previewFocused := m.activePane == paneDetail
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
	switch len(g.Files) {
	case 0:
	case 1:
		f := g.Files[0]
		if f.Filename != "" && f.Filename != g.DisplayTitle() {
			parts = append(parts, f.Filename)
		}
		if f.Language != "" {
			parts = append(parts, f.Language)
		}
		parts = append(parts, humanize.FileSize(f.Size))
	default:
		var total int64
		for _, f := range g.Files {
			total += f.Size
		}
		parts = append(parts, fmt.Sprintf("%d files", len(g.Files)), humanize.FileSize(total))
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

	if detailErr, hasErr := m.detailErr[g.ID]; hasErr {
		lines = append(lines, strings.Split(renderPaneError(detailErr.Error(), width), "\n")...)
	} else if m.detailLoading[g.ID] && !m.hasCachedDetail(g.ID) {
		lines = append(lines, styleEmptyState.Render("Loading file content..."))
	} else {
		codeLines := m.previewCodeLines(width)
		if len(codeLines) == 0 {
			lines = append(lines, styleEmptyState.Render("(empty gist)"))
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

const truncatedBanner = "! Truncated (> 1 MB); press o to open in browser"

// previewCodeLines stacks every file of the focused gist in one scrollable
// body: a single file renders bare, several files each get a section rule.
func (m model) previewCodeLines(width int) []string {
	g, ok := m.focusedGist()
	if !ok {
		return nil
	}
	var lines []string
	for i, f := range g.Files {
		if len(g.Files) > 1 {
			if i > 0 {
				lines = append(lines, "")
			}
			lines = append(lines, renderSectionRule(f.Filename, width))
		}
		if f.Truncated {
			lines = append(lines, styleWarning.Render(truncateToWidth(truncatedBanner, width)))
		}
		lines = append(lines, highlightCode(f.Content, f.Filename, f.Language, m.noColor)...)
	}
	return lines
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

func truncateCodeLine(line string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(stripANSI(line)) <= width {
		return line
	}
	return lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(line)
}
