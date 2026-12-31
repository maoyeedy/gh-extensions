package highlight

import (
	"regexp"
	"strings"
	"testing"
)

func TestCodeContract(t *testing.T) {
	t.Parallel()

	src := "# Heading\n\n```go\nfunc main() {\n\treturn\n}\n```\n"

	t.Run("noColor disables escapes and expands tabs", func(t *testing.T) {
		t.Parallel()
		lines := Code(src, "README.md", "markdown", Style{NoColor: true})
		if len(lines) != 7 {
			t.Fatalf("len(lines) = %d, want 7", len(lines))
		}
		if strings.Contains(strings.Join(lines, "\n"), "\x1b[") {
			t.Fatal("noColor must not emit ANSI escapes")
		}
		if lines[4] != "    return" {
			t.Fatalf("tab expansion = %q, want %q", lines[4], "    return")
		}
	})

	t.Run("Go and Markdown use the terminal's colours, never faint, and reset per line", func(t *testing.T) {
		t.Parallel()

		sgrRe := regexp.MustCompile(`\x1b\[[0-9;]*m`)
		allowedRe := regexp.MustCompile(`^\x1b\[(0|1|3|1;34|3[1-6]|38;2;119;119;119)m$`)

		goSrc := "/* line1\nline2 */\npackage main\nvar s = \"hi\"\n"
		goLines := Code(goSrc, "main.go", "Go", Style{Comment: "#777777"})
		if len(goLines) != 4 {
			t.Fatalf("got %d lines, want 4: %#v", len(goLines), goLines)
		}
		for i, line := range goLines {
			matches := sgrRe.FindAllString(line, -1)
			open := false
			for _, m := range matches {
				if !allowedRe.MatchString(m) {
					t.Fatalf("line %d emitted disallowed SGR %q", i, m)
				}
				if m == "\x1b[0m" {
					open = false
				} else {
					open = true
				}
			}
			if open {
				t.Fatalf("line %d has unclosed SGR sequence: %q", i, line)
			}
		}

		plainLines := Code("plain text\n", "notes.txt", "Text", Style{Comment: "#777777"})
		if len(plainLines) != 1 || plainLines[0] != "plain text" {
			t.Fatalf("plain text should stay uncolored, got %#v", plainLines)
		}

		mdLines := Code("# Heading\n\nplain body\n", "README.md", "Markdown", Style{Comment: "#777777"})
		if len(mdLines) != 3 {
			t.Fatalf("got %d markdown lines, want 3", len(mdLines))
		}
		if !strings.Contains(mdLines[0], "\x1b[1;34m") {
			t.Fatalf("expected bold blue heading SGR in markdown, got %q", mdLines[0])
		}
		if strings.Contains(mdLines[2], "\x1b[") {
			t.Fatalf("expected plain markdown paragraph uncolored, got %q", mdLines[2])
		}
	})
}
