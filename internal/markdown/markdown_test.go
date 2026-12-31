package markdown

import (
	"image/color"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/maoyeedy/gh-extensions/internal/highlight"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

const sample = `<p align="center"><img src="logo.png" alt="Logo"></p>

# Harbor

[![CI](https://img.example/ci.svg)](https://ci.example) ![shot](docs/shot.png)

Read the [guide](docs/guide.md) and run ` + "`harbor up`" + `.

- one
  - [x] nested

| Key | Does |
| --- | --- |
| a | adds |

> A note.

` + "```go\n// Start it.\nfunc main() {}\n```\n"

func theme() ui.Theme {
	return ui.NewTheme(
		color.RGBA{0x4c, 0x4f, 0x69, 0xff},
		color.RGBA{0xef, 0xf1, 0xf5, 0xff},
		colorprofile.TrueColor,
		false,
	)
}

func TestLines(t *testing.T) {
	t.Parallel()
	th := theme()
	for _, width := range []int{20, 36, 80} {
		lines, cut := Lines(
			sample,
			th,
			Options{Width: width, BaseURL: "https://github.com/o/r/blob/HEAD/", Code: CodeStyle(th, false)},
		)
		if cut {
			t.Error("a short file is not cut")
		}
		raw := strings.Join(lines, "\n")
		text := ansi.Strip(raw)
		for _, want := range []string{"Harbor", "guide", "harbor up", "\u2022 one", "[x] nested", "adds", "A note.", "func main() {}"} {
			if !strings.Contains(text, want) {
				t.Errorf("width %d: no %q in\n%s", width, want, text)
			}
		}
		for _, not := range []string{"# Harbor", "img.example", "logo", "shot", "docs/guide.md", "\n\n\n"} {
			if strings.Contains(text, not) {
				t.Errorf("width %d: %q in\n%s", width, not, text)
			}
		}
		if !strings.Contains(raw, "https://github.com/o/r/blob/HEAD/docs/guide.md") {
			t.Errorf("width %d: the link does not lead to the repository", width)
		}
		if strings.Contains(raw, "\x1b[2m") || strings.Contains(raw, "38;5;") {
			t.Errorf("width %d: faint or fixed colours in %q", width, raw)
		}
		for i, line := range lines {
			if w := ansi.StringWidth(line); w > width {
				t.Errorf("width %d: line %d has %d cells: %q", width, i, w, ansi.Strip(line))
			}
		}
	}
}

func TestLinesWithoutColours(t *testing.T) {
	t.Parallel()
	th := ui.NewTheme(nil, nil, colorprofile.ASCII, true)
	lines, _ := Lines(sample, th, Options{Width: 60, Code: highlight.Style{NoColor: true}})
	if raw := strings.Join(
		lines,
		"\n",
	); strings.Contains(raw, "[3") && !strings.Contains(raw, "[3m") ||
		strings.Contains(raw, "[48") {
		t.Errorf("colours in %q", raw)
	}
}

func TestHostileText(t *testing.T) {
	t.Parallel()
	lines, _ := Lines("a \x1b]52;c;ZXZpbA==\x07 b\x1b[2J &#27;[31m\n", theme(), Options{Width: 60})
	if raw := strings.Join(
		lines,
		"\n",
	); strings.Contains(raw, "]52") || strings.Contains(raw, "[2J") ||
		strings.Contains(raw, "\x1b[31m") {
		t.Errorf("terminal commands got through: %q", raw)
	}
}

func TestHTMLAndTabs(t *testing.T) {
	t.Parallel()
	source := "<div>\n\t\t<p>Made with care by\n\t\t\tseveral people who like long lines.</p>\n\t\t&nbsp;\n\n</div>\n\n1.\tFirst\n\n\t```go\n\tfunc a() {\n\t\treturn\n\t}\n\t```\n\nA\ttab.\n"
	lines, _ := Lines(source, theme(), Options{Width: 24, Code: CodeStyle(theme(), false)})
	text := ansi.Strip(strings.Join(lines, "\n"))
	for _, want := range []string{"Made with care by\nseveral people", "    return\n", "A tab."} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in\n%s", want, text)
		}
	}
	if strings.Contains(text, "\t") || strings.Contains(text, "\n\n\n") {
		t.Errorf("tabs or wide gaps in %q", text)
	}
	for _, line := range lines {
		if ansi.StringWidth(line) > 24 {
			t.Errorf("too wide: %q", line)
		}
	}
}

func TestLongFileIsCut(t *testing.T) {
	t.Parallel()
	lines, cut := Lines(strings.Repeat("some words in a line\n\n", 20000), theme(), Options{Width: 60})
	if !cut || len(lines) == 0 {
		t.Errorf("cut %v, %d lines", cut, len(lines))
	}
}

func BenchmarkLongest(b *testing.B) {
	source := strings.Repeat(sample, maxBytes/len(sample))
	th := theme()
	for b.Loop() {
		Lines(source, th, Options{Width: 60, Code: CodeStyle(th, false)})
	}
}
