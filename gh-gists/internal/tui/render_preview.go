package tui

import (
	"slices"
	"strconv"
	"strings"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/internal/highlight"
	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

func (m model) renderPreviewPane(width, height int) string {
	var lines []string

	g, ok := m.focusedGist()
	if !ok {
		title := stylePaneTitle.Render("Preview")
		lines = append(lines, tuikit.TruncateToWidth(title, width))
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
		spinSuffix = " " + tuikit.SpinnerFrames[m.spinnerFrame]
	}
	prefixW := 0
	if previewFocused {
		prefixW = 2
	}
	titleBudget := max(1, width-prefixW-lipgloss.Width(visSuffix)-lipgloss.Width(spinSuffix))
	titleText := tuikit.TruncateToWidth(g.DisplayTitle(), titleBudget)
	var header string
	if previewFocused {
		header = stylePaneTitleFocused.Render(tuikit.FocusGlyph + " " + titleText)
	} else {
		header = stylePaneTitle.Render(titleText)
	}
	header += stylePaneSubtitle.Render(visSuffix + spinSuffix)
	if lipgloss.Width(header) > width && width > 0 {
		header = lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(header)
	}
	lines = append(lines, header)
	lines = append(
		lines,
		styleSeparator.Render(strings.Repeat(tuikit.PaneRuleGlyph, max(1, width))),
	)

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
		parts = append(parts, strconv.Itoa(len(g.Files))+" files", humanize.FileSize(total))
	}
	if !g.UpdatedAt.IsZero() {
		parts = append(parts, "updated "+humanize.ShortAge(g.UpdatedAt, m.now()))
	}

	subLineIdx := -1
	subPlain := ""
	if len(parts) > 0 {
		subPlain = tuikit.TruncateToWidth(strings.Join(parts, "  "), width)
		subLineIdx = len(lines)
		lines = append(lines, stylePaneSubtitle.Render(subPlain))
	}

	if detailErr, hasErr := m.detailErr[g.ID]; hasErr {
		lines = append(
			lines,
			strings.Split(tuikit.RenderPaneError(detailErr.Error(), width), "\n")...)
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
				pos := strconv.Itoa(off+1) + "-" + strconv.Itoa(end) + "/" + strconv.Itoa(len(codeLines))
				if gap := width - lipgloss.Width(subPlain) - lipgloss.Width(pos); gap >= 2 {
					lines[subLineIdx] = stylePaneSubtitle.Render(subPlain) +
						strings.Repeat(" ", gap) +
						stylePaneSubtitle.Render(pos)
				}
			}
			for i := off; i < end; i++ {
				lines = append(lines, tuikit.TruncateCodeLine(codeLines[i], width))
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

// previewCodeLines returns the focused gist's stacked display lines, cached
// per (gist, width). The assembly ran on every frame from both Update
// (maxPreviewOffset) and View although only bodyH rows are visible; the
// cache makes steady-state frames and scroll keys pay one map lookup.
// Callers must not mutate the returned slice. The cache is invalidated
// wherever the detail cache mutates so a cached body never outlives the
// content it was built from.
func (m model) previewCodeLines(width int) []string {
	g, ok := m.focusedGist()
	if !ok {
		return nil
	}
	k := previewCacheKey{id: g.ID, width: width}
	if lines, ok := m.previewCache[k]; ok {
		return lines
	}
	lines := m.buildPreviewCodeLines(width)
	if len(m.previewCache) >= previewCacheCap {
		clear(m.previewCache)
	}
	m.previewCache[k] = lines
	return lines
}

// invalidatePreviewLines drops cached assemblies for the given gist ids; no
// ids means all. Called wherever the detail cache mutates (detail arrival,
// edit, delete, refresh, list reload).
func (m model) invalidatePreviewLines(ids ...string) {
	if len(ids) == 0 {
		clear(m.previewCache)
		return
	}
	for k := range m.previewCache {
		if slices.Contains(ids, k.id) {
			delete(m.previewCache, k)
		}
	}
}

// buildPreviewCodeLines stacks every file of the focused gist in one
// scrollable body: a single file renders bare, several files each get a
// section rule.
func (m model) buildPreviewCodeLines(width int) []string {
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
			lines = append(lines, tuikit.RenderSectionRule(f.Filename, width))
		}
		if f.Truncated {
			lines = append(
				lines,
				styleWarning.Render(tuikit.TruncateToWidth(truncatedBanner, width)),
			)
		}
		lines = append(lines, highlight.Code(f.Content, f.Filename, f.Language, m.noColor)...)
	}
	return lines
}
