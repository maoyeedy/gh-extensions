package tui

import (
	"regexp"
	"strings"
	"testing"
)

func TestHighlightCodeContract(t *testing.T) {
	t.Parallel()

	src := "# Heading\n\n```go\nfunc main() {\n\treturn\n}\n```\n"

	t.Run("noColor returns plain lines with tabs expanded", func(t *testing.T) {
		t.Parallel()
		lines := highlightCode(src, "README.md", "markdown", true)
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

	t.Run("color mode uses 16-color SGR only and balances per-line reset", func(t *testing.T) {
		t.Parallel()
		lines := highlightCode(src, "README.md", "markdown", false)
		sgrRe := regexp.MustCompile(`\x1b\[[0-9;]*m`)
		allowedRe := regexp.MustCompile(`^\x1b\[(0|1|2|3|1;34|3[1-6])m$`)

		sawColor := false
		for i, line := range lines {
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
					sawColor = true
				}
			}
			if open {
				t.Fatalf("line %d has unclosed SGR sequence: %q", i, line)
			}
		}
		if !sawColor {
			t.Fatal("expected at least one 16-color SGR token")
		}
	})
}
