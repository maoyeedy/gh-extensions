// Package markdown lays Markdown out as display lines in the colours of the
// design kit.
package markdown

import (
	"fmt"
	"image/color"
	"path/filepath"
	"strings"
	"unicode"

	"charm.land/glamour/v2"
	"charm.land/glamour/v2/ansi"
	"charm.land/lipgloss/v2"
	xansi "github.com/charmbracelet/x/ansi"

	"github.com/maoyeedy/gh-extensions/internal/highlight"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

// maxBytes keeps one render within a few frames. The rest is left out.
const maxBytes = 64 << 10

// Is reports whether a file is Markdown, from its name or GitHub's language.
func Is(filename, language string) bool {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".md", ".markdown", ".mdown", ".mkd":
		return true
	}
	return language == "Markdown"
}

// Options are the parts of a render that differ from file to file.
type Options struct {
	Width   int
	BaseURL string // what relative links are relative to
	Code    highlight.Style
}

// CodeStyle is how code looks in theme t, inside Markdown and on its own.
func CodeStyle(t ui.Theme, noColor bool) highlight.Style {
	s := highlight.Style{NoColor: noColor}
	if c := hex(t.Muted(ui.None).GetForeground()); c != nil && !noColor {
		s.Comment = *c
	}
	return s
}

// Lines lays source out in lines of at most o.Width cells. cut reports that
// source was too long and its end is missing. Callers keep the result, because
// a render takes milliseconds.
func Lines(source string, t ui.Theme, o Options) (lines []string, cut bool) {
	if len(source) > maxBytes {
		source, cut = source[:maxBytes], true
		source = source[:strings.LastIndexByte(source, '\n')+1]
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithStyles(style(t, o.Code)),
		glamour.WithWordWrap(max(1, o.Width)),
		glamour.WithBaseURL(o.BaseURL),
		glamour.WithChromaFormatter(highlight.Formatter),
		glamour.WithHyperlinkMode(ansi.HyperlinkModeInline),
		glamour.WithInlineTableLinks(true),
		glamour.WithEmoji(),
	)
	if err != nil {
		return highlight.Code(source, "", "", highlight.Style{NoColor: true}), cut
	}
	out, err := r.Render(prepare(source))
	if err != nil {
		return highlight.Code(source, "", "", highlight.Style{NoColor: true}), cut
	}
	return tidy(out, o.Width), cut
}

// tidy removes the padding of lines and the gaps that left out pictures leave.
func tidy(out string, width int) []string {
	var lines []string
	gap := false
	for line := range strings.SplitSeq(strings.ReplaceAll(out, "\t", " "), "\n") {
		w := ui.Width(strings.TrimRightFunc(xansi.Strip(line), unicode.IsSpace))
		if w == 0 {
			gap = len(lines) > 0
			continue
		}
		if gap {
			lines = append(lines, "")
			gap = false
		}
		lines = append(lines, xansi.Truncate(line, min(w, width), ""))
	}
	return lines
}

// hide is a format that writes nothing. Pictures are left out: a terminal
// shows only their address.
const hide = "{{\"\"}}"

func style(t ui.Theme, code highlight.Style) ansi.StyleConfig {
	yes := true
	strong, muted := hex(t.Strong(ui.None).GetForeground()), hex(t.Muted(ui.None).GetForeground())
	title := ansi.StyleBlock{BlockSuffix: "\n", Color: strong, Bold: &yes}
	part := ansi.StyleBlock{Color: muted, Bold: &yes}
	quiet := ansi.StylePrimitive{Color: muted}
	var chroma *ansi.Chroma
	if !code.NoColor {
		chroma = &ansi.Chroma{Comment: quiet}
	}
	return ansi.StyleConfig{
		BlockQuote:    ansi.StyleBlock{StylePrimitive: quiet, Indent: new(uint(2))},
		List:          ansi.StyleList{LevelIndent: 2},
		Heading:       title,
		H3:            part,
		H4:            part,
		H5:            part,
		H6:            part,
		Strikethrough: ansi.StylePrimitive{CrossedOut: &yes},
		Emph:          ansi.StylePrimitive{Italic: &yes},
		Strong:        ansi.StylePrimitive{Color: strong, Bold: &yes},
		HorizontalRule: ansi.StylePrimitive{
			Color: hex(t.Line), Format: "\n--------\n",
		},
		Item:        ansi.StylePrimitive{BlockPrefix: "\u2022 "},
		Enumeration: ansi.StylePrimitive{BlockPrefix: ". "},
		Task:        ansi.StyleTask{Ticked: "[x] ", Unticked: "[ ] "},
		Image:       ansi.StylePrimitive{Format: hide},
		ImageText:   ansi.StylePrimitive{Format: hide},
		Code:        ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{BackgroundColor: hex(t.Surface)}},
		CodeBlock: ansi.StyleCodeBlock{
			StyleBlock: ansi.StyleBlock{Margin: new(uint(2))},
			Chroma:     chroma,
		},
	}
}

// hex returns nil for the terminal's own colour, which glamour leaves alone.
//
//go:fix inline
func hex(c color.Color) *string {
	if c == nil || c == ui.None || c == (lipgloss.NoColor{}) {
		return nil
	}
	r, g, b, _ := c.RGBA()
	s := fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
	return &s
}
