package markdown

import "github.com/maoyeedy/gh-extensions/internal/ui"

// CutNote follows a text whose end is missing.
const CutNote = "The rest is left out. Press o to read it in the browser."

// SectionRule is the title of a file inside the details: its name and a line to
// the right edge.
func SectionRule(t ui.Theme, name string, width int) string {
	label := ui.Truncate(name, max(1, width))
	fill := width - ui.Width(label) - 1
	if fill < 1 {
		return t.Strong(ui.None).Render(label)
	}
	rule := ui.NewFrame(fill, 1)
	rule.Rule(t, 0, 0, fill, ui.None)
	return t.Strong(ui.None).Render(label) + " " + rule.String()
}
