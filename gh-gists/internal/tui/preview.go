package tui

import (
	"strconv"
	"strings"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/highlight"
	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/markdown"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

func (m model) hasCachedDetail(id string) bool {
	_, ok := m.detailCache[id]
	return ok
}

const truncatedBanner = "! Truncated (> 1 MB); press o to open in browser"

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

func (m model) invalidatePreviewLines(ids ...string) {
	if len(ids) == 0 {
		clear(m.previewCache)
		return
	}
	for k := range m.previewCache {
		for _, id := range ids {
			if k.id == id {
				delete(m.previewCache, k)
			}
		}
	}
}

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
			lines = append(lines, markdown.SectionRule(m.theme, f.Filename, width))
		}
		if f.Truncated {
			lines = append(
				lines,
				m.theme.Tone(m.theme.Warning, ui.None).Render(ui.Truncate(truncatedBanner, width)),
			)
		}
		style := markdown.CodeStyle(m.theme, m.noColor)
		if !markdown.Is(f.Filename, f.Language) {
			lines = append(lines, highlight.Code(f.Content, f.Filename, f.Language, style)...)
			continue
		}
		text, cut := markdown.Lines(f.Content, m.theme, markdown.Options{Width: width, Code: style})
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, text...)
		if cut {
			lines = append(lines, "", m.theme.Muted(ui.None).Render(ui.Truncate(markdown.CutNote, width)))
		}
	}
	return lines
}

func (m model) previewBodyHeight() int {
	lay := m.layout()
	if lay.Side {
		return max(1, lay.Detail.Dy()-7)
	}
	return max(1, lay.Detail.Dy()-6)
}

func (m model) visibleGistLines() (lines []string, off, end int) {
	lines = m.previewCodeLines(m.detailWidth())
	bodyH := m.previewBodyHeight()
	off = min(m.previewOffset, max(0, len(lines)-bodyH))
	return lines, off, min(len(lines), off+bodyH)
}

func (m model) gistFacts(g domain.GistRow) string {
	parts := []string{capitalize(g.Visibility())}
	var total int64
	for _, f := range g.Files {
		total += f.Size
	}
	switch {
	case len(g.Files) == 1:
		f := g.Files[0]
		if f.Language != "" {
			parts = append(parts, f.Language)
		}
		parts = append(parts, humanize.FileSize(f.Size))
	case len(g.Files) > 1:
		parts = append(parts, strconv.Itoa(len(g.Files))+" files", humanize.FileSize(total))
	case g.FileCount > 0:
		parts = append(parts, strconv.Itoa(g.FileCount)+" files")
	}
	return strings.Join(parts, "  ")
}
