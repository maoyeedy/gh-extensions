package tui

import (
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

// drawRootTree paints the root entries with directories Strong and file sizes
// muted on the right.
func (m model) drawRootTree(f *ui.Frame, x, y, width, bodyH, off int, entries []domain.RootEntry) {
	t := m.theme
	for i := off; i < min(len(entries), off+bodyH); i++ {
		e := entries[i]
		sizeStr := humanize.FileSize(e.Size)
		switch e.Type {
		case "dir":
			f.Put(x, y+i-off, t.Strong(ui.None).Render(ui.Truncate(e.Name+"/", width)))
			continue
		case "symlink":
			sizeStr = "symlink"
		case "submodule":
			sizeStr = "submodule"
		}
		sizeW := ui.Width(sizeStr)
		nameBudget := width - sizeW - 2
		if nameBudget < 8 {
			f.Put(x, y+i-off, t.Text(ui.None).Render(ui.Truncate(e.Name, width)))
			continue
		}
		f.Put(x, y+i-off, ui.Line(width, t.Text(ui.None),
			ui.Seg{X: 0, Text: ui.Truncate(e.Name, nameBudget), Style: t.Text(ui.None)},
			ui.Seg{X: width - sizeW, Text: sizeStr, Style: t.Muted(ui.None)},
		))
	}
}
