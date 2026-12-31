package ui

import (
	"slices"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Marks finds every place where one of the words is in text, ignoring case, as
// cells of text. Give it the text as drawn, after cutting.
func Marks(text string, words ...string) []Span {
	t := fold(text)
	on := make([]bool, len(t))
	for _, word := range words {
		w := fold(word)
		for i := 0; len(w) > 0 && i+len(w) <= len(t); i++ {
			if slices.Equal(t[i:i+len(w)], w) {
				for j := range w {
					on[i+j] = true
				}
			}
		}
	}
	return spans(text, on)
}

// MarksLoose is Marks for a search that also finds the letters of query with
// others in between.
func MarksLoose(text, query string) []Span {
	if whole := Marks(text, query); len(whole) > 0 {
		return whole
	}
	t, q := fold(text), fold(query)
	on := make([]bool, len(t))
	at := 0
	for i := 0; i < len(t) && at < len(q); i++ {
		if t[i] == q[at] {
			on[i] = true
			at++
		}
	}
	if at < len(q) {
		return nil
	}
	return spans(text, on)
}

func fold(s string) []rune {
	r := []rune(s)
	for i := range r {
		r[i] = unicode.ToLower(r[i])
	}
	return r
}

// spans turns marked runes into runs of cells.
func spans(text string, on []bool) []Span {
	var out []Span
	runes := []rune(text)
	for i := 0; i < len(on); i++ {
		if !on[i] {
			continue
		}
		start := i
		for i < len(on) && on[i] {
			i++
		}
		if w := Width(string(runes[start:i])); w > 0 {
			out = append(out, Span{Width(string(runes[:start])), w})
		}
	}
	return out
}

// marked draws text with the marks underlined. An underline shows on every
// fill and without colours, and leaves the colours their meaning.
func marked(text string, st lipgloss.Style, marks []Span) string {
	out, at, w := "", 0, Width(text)
	for _, m := range marks {
		from, to := min(m.X, w), min(m.X+m.W, w)
		if from < at || to <= from {
			continue
		}
		if from > at {
			out += st.Render(ansi.Cut(text, at, from))
		}
		out += st.Underline(true).Render(ansi.Cut(text, from, to))
		at = to
	}
	if at < w {
		out += st.Render(ansi.Cut(text, at, w))
	}
	return out
}
