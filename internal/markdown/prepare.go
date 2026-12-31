package markdown

import (
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// prepare removes what glamour lays out badly: it keeps the indentation of
// HTML, which a browser ignores, and takes a tab for zero cells.
func prepare(source string) string {
	src := []byte(source)
	doc := goldmark.DefaultParser().Parse(text.NewReader(src))
	var b strings.Builder
	at := 0
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		var fix func(string) string
		switch n := n.(type) {
		case *ast.HTMLBlock:
			if n.HTMLBlockType != ast.HTMLBlockType1 { // <pre>
				fix = func(s string) string { return strings.TrimLeft(s, " \t") }
			}
		case *ast.CodeBlock, *ast.FencedCodeBlock:
			fix = func(s string) string { return strings.ReplaceAll(s, "\t", "    ") }
		}
		if !entering || fix == nil {
			return ast.WalkContinue, nil
		}
		lines := n.Lines()
		for i := range lines.Len() {
			seg := lines.At(i)
			if seg.Start < at {
				continue
			}
			b.WriteString(source[at:seg.Start])
			b.WriteString(fix(source[seg.Start:seg.Stop]))
			at = seg.Stop
		}
		return ast.WalkContinue, nil
	})
	b.WriteString(source[at:])
	return b.String()
}
