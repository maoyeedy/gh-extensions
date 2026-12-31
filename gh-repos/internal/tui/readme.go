package tui

import (
	"path"
	"strings"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/highlight"
	"github.com/maoyeedy/gh-extensions/internal/markdown"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

type readmeKey struct {
	repo  string
	width int
}

const readmeCacheCap = 32

// readmeLines is what the details show below the files: a gap, the file's name
// and its text. It is empty for a repository without a README.
func (m model) readmeLines(r domain.RepoRow, d domain.RepoDetail, width int) []string {
	if strings.TrimSpace(d.ReadmeContent) == "" {
		return nil
	}
	k := readmeKey{r.FullName, width}
	if lines, ok := m.readmeCache[k]; ok {
		return lines
	}
	name := path.Base(d.ReadmeName)
	lines := []string{markdown.SectionRule(m.theme, name, width)}
	if len(d.RootEntries) > 0 {
		lines = append([]string{""}, lines...)
	}
	style, cut := markdown.CodeStyle(m.theme, m.cfg.colors.NoColor), false
	if markdown.Is(name, "") {
		var text []string
		text, cut = markdown.Lines(d.ReadmeContent, m.theme, markdown.Options{
			Width: width, BaseURL: r.HTMLURL + "/blob/HEAD/", Code: style,
		})
		lines = append(append(lines, ""), text...)
	} else {
		lines = append(lines, highlight.Code(d.ReadmeContent, name, "", style)...)
	}
	if cut || d.ReadmeTruncated {
		lines = append(lines, "", m.theme.Muted(ui.None).Render(ui.Truncate(markdown.CutNote, width)))
	}
	if len(m.readmeCache) >= readmeCacheCap {
		clear(m.readmeCache)
	}
	m.readmeCache[k] = lines
	return lines
}

// previewRows is how many rows the details can scroll through.
func (m model) previewRows() int {
	r, ok := m.focusedRepo()
	if !ok {
		return 0
	}
	d, ok := m.detailCache[r.FullName]
	if !ok {
		return 0
	}
	return len(d.RootEntries) + len(m.readmeLines(r, d, m.layout().Detail.Dx()))
}
