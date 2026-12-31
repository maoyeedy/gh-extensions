package tui

import (
	"strings"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/humanize"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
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
			f.Put(x, y+i-off, t.Strong(ui.None).Render(tuikit.Truncate(e.Name+"/", width)))
			continue
		case "symlink":
			sizeStr = "symlink"
		case "submodule":
			sizeStr = "submodule"
		}
		sizeW := ui.Width(sizeStr)
		nameBudget := width - sizeW - 2
		if nameBudget < 8 {
			f.Put(x, y+i-off, t.Text(ui.None).Render(tuikit.Truncate(e.Name, width)))
			continue
		}
		name := t.Text(ui.None).Render(tuikit.Truncate(e.Name, nameBudget))
		gap := max(2, width-ui.Width(name)-sizeW)
		f.Put(x, y+i-off, name+t.Text(ui.None).Render(strings.Repeat(" ", gap))+t.Muted(ui.None).Render(sizeStr))
	}
}
