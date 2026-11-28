package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

func TestRenderBreakpointsAndStates(t *testing.T) {
	t.Parallel()

	t.Run("80x24 two-pane split stacks every file of a multi-file gist", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleGistService(), 80, 24)
		view := stripANSI(m.renderContent())
		if !strings.Contains(view, "Gists (3)") {
			t.Fatalf("expected gist count in left pane:\n%s", view)
		}
		if !strings.Contains(view, "alpha.go "+paneRuleGlyph) ||
			!strings.Contains(view, "beta.md "+paneRuleGlyph) {
			t.Fatalf("expected a section rule per file:\n%s", view)
		}
		if strings.Contains(view, "tab switch") || strings.Contains(view, "[alpha.go]") {
			t.Fatalf("preview must not render tabs or a tab hint:\n%s", view)
		}
		if !strings.Contains(view, `println("hi")`) {
			t.Fatalf("expected code content in preview:\n%s", view)
		}
		if !strings.Contains(view, paneSeparatorGlyph) {
			t.Fatalf("expected vertical separator in 80x24 two-pane layout")
		}
	})

	t.Run("single-file gist renders bare and truncated gist shows banner", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleGistService(), 80, 24)
		m = updateWithMsg(t, m, keyMsg("down"))
		view := stripANSI(m.renderContent())
		if strings.Contains(view, "huge.txt "+paneRuleGlyph) {
			t.Fatalf("single-file gist must not render a section rule:\n%s", view)
		}
		if !strings.Contains(view, "Truncated (> 1 MB)") ||
			!strings.Contains(view, "press o to open in browser") {
			t.Fatalf("expected truncated banner with browser hint:\n%s", view)
		}
	})

	t.Run("60x24 single-pane fallback", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleGistService(), 60, 24)
		listView := stripANSI(m.renderContent())
		if strings.Contains(listView, paneSeparatorGlyph) {
			t.Fatalf("60x24 should use single-pane layout without separator")
		}
		if !strings.Contains(listView, "Gists (3)") {
			t.Fatalf("60x24 list pane missing title:\n%s", listView)
		}

		m = updateWithMsg(t, m, keyMsg("right"))
		previewView := stripANSI(m.renderContent())
		if !strings.Contains(previewView, "beta.md "+paneRuleGlyph) {
			t.Fatalf("60x24 right pane missing preview:\n%s", previewView)
		}
	})

	t.Run("40x20 minimum floor vs 39x19 too small", func(t *testing.T) {
		t.Parallel()

		okModel := newLoadedModel(t, sampleGistService(), 40, 20)
		okView := stripANSI(okModel.renderContent())
		if strings.Contains(okView, "terminal too small") {
			t.Fatalf("40x20 should fit without too-small notice:\n%s", okView)
		}

		smallModel := newLoadedModel(t, sampleGistService(), 39, 19)
		smallView := strings.TrimSpace(stripANSI(smallModel.renderContent()))
		if want := "terminal too small (needs 40x20)"; smallView != want {
			t.Fatalf("39x19 notice = %q, want %q", smallView, want)
		}
	})

	t.Run("help overlay renders Global and Gist", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleGistService(), 80, 24)
		m = updateWithMsg(t, m, keyMsg("?"))
		helpView := stripANSI(m.renderContent())
		if !strings.Contains(helpView, "Global") || !strings.Contains(helpView, "Gist") {
			t.Fatalf("expected help groups in overlay:\n%s", helpView)
		}
		if !strings.Contains(helpView, "ctrl+r") {
			t.Fatalf("expected ctrl+r documented in help overlay:\n%s", helpView)
		}
	})
}

func TestListRowAlignmentAndVisibilityHiding(t *testing.T) {
	t.Parallel()

	now := fixedTestNow()
	svc := &fakeTUIService{
		gists: []domain.GistRow{
			{
				ID:              "g1",
				PrimaryFilename: "alpha.go",
				Public:          true,
				FileCount:       1,
				UpdatedAt:       now.Add(-2 * time.Hour),
			},
			{
				ID:              "g2",
				PrimaryFilename: "beta.sh",
				Public:          false,
				FileCount:       1,
				UpdatedAt:       now.Add(-7 * 30 * 24 * time.Hour),
			},
			{
				ID:              "g3",
				PrimaryFilename: "gamma.md",
				Public:          true,
				FileCount:       1,
				UpdatedAt:       now.Add(-400 * 24 * time.Hour),
			},
		},
	}

	tests := []struct {
		name        string
		paneWidth   int
		wantVis     bool
		wantRightOf []string
	}{
		{
			name:        "width 34 shows aligned rightmost visibility without ages",
			paneWidth:   34,
			wantVis:     true,
			wantRightOf: []string{" public", " secret", " public"},
		},
		{
			name:        "width 28 hides visibility label and shows titles only",
			paneWidth:   28,
			wantVis:     false,
			wantRightOf: []string{"alpha.go", "beta.sh", "gamma.md"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			m := newLoadedModel(t, svc, 100, 24)
			rendered := stripANSI(m.renderListPane(tc.paneWidth, 10))
			lines := strings.Split(rendered, "\n")
			rowLines := lines[2:5]

			for i, row := range rowLines {
				if strings.Contains(row, "2h ago") || strings.Contains(row, "7mo ago") ||
					strings.Contains(row, "1y ago") {
					t.Fatalf("row %d should omit relative age: %q", i, row)
				}
				hasPublic := strings.Contains(row, "public")
				hasSecret := strings.Contains(row, "secret")
				if tc.wantVis != (hasPublic || hasSecret) {
					t.Fatalf(
						"row %d visibility presence = %v, want %v: %q",
						i,
						hasPublic || hasSecret,
						tc.wantVis,
						row,
					)
				}
				if tc.wantVis && len(row) != tc.paneWidth {
					t.Fatalf("row %d width = %d, want %d: %q", i, len(row), tc.paneWidth, row)
				}
				if tc.wantVis && !strings.HasSuffix(row, tc.wantRightOf[i]) {
					t.Fatalf("row %d = %q, want suffix %q", i, row, tc.wantRightOf[i])
				}
				if !tc.wantVis && !strings.Contains(row, tc.wantRightOf[i]) {
					t.Fatalf("row %d = %q, want title %q", i, row, tc.wantRightOf[i])
				}
			}
		})
	}
}

func TestHighlightCodeANSI16Color(t *testing.T) {
	t.Parallel()

	t.Run("noColor disables escapes", func(t *testing.T) {
		t.Parallel()

		lines := highlightCode("package main\nfunc main() {}\n", "main.go", "Go", true)
		for _, line := range lines {
			if strings.Contains(line, "\x1b[") {
				t.Fatalf("noColor=true emitted ANSI: %q", line)
			}
		}
	})

	t.Run("Go and Markdown use only 16-color SGR and reset per line", func(t *testing.T) {
		t.Parallel()

		goSrc := "/* line1\nline2 */\npackage main\nvar s = \"hi\"\n"
		goLines := highlightCode(goSrc, "main.go", "Go", false)
		if len(goLines) != 4 {
			t.Fatalf("got %d lines, want 4: %#v", len(goLines), goLines)
		}
		for i, line := range goLines {
			if strings.Contains(line, "38;5;") || strings.Contains(line, "38;2;") {
				t.Fatalf("line %d used non-16-color SGR: %q", i, line)
			}
			opens := strings.Count(line, "\x1b[") - strings.Count(line, "\x1b[0m")
			closes := strings.Count(line, "\x1b[0m")
			if opens != closes {
				t.Fatalf(
					"line %d has unbalanced ANSI escapes (opens=%d closes=%d): %q",
					i,
					opens,
					closes,
					line,
				)
			}
		}

		plainLines := highlightCode("plain text\n", "notes.txt", "Text", false)
		if len(plainLines) != 1 || plainLines[0] != "plain text" {
			t.Fatalf("plain text should stay uncolored, got %#v", plainLines)
		}

		mdLines := highlightCode("# Heading\n\nplain body\n", "README.md", "Markdown", false)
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

func TestPreviewSingleFileSubtitleDeduplication(t *testing.T) {
	t.Parallel()

	svc := &fakeTUIService{
		gists: []domain.GistRow{
			{
				ID:              "g1",
				PrimaryFilename: "notes.md",
				Public:          true,
				FileCount:       1,
				Files: []domain.GistFile{
					{Filename: "notes.md", Language: "Markdown", Size: 512, Content: "# Title\n"},
				},
			},
			{
				ID:          "g2",
				Description: "My helper notes",
				Public:      false,
				FileCount:   1,
				Files: []domain.GistFile{
					{Filename: "helper.md", Language: "Markdown", Size: 256, Content: "hello\n"},
				},
			},
		},
	}

	m := newLoadedModel(t, svc, 100, 24)
	linesNoDesc := strings.Split(stripANSI(m.renderPreviewPane(60, 10)), "\n")
	if !strings.HasPrefix(linesNoDesc[0], "notes.md (public)") {
		t.Fatalf("unfocused preview title = %q, want flush-left", linesNoDesc[0])
	}
	if !strings.HasPrefix(linesNoDesc[1], paneRuleGlyph) {
		t.Fatalf("line 1 = %q, want horizontal rule", linesNoDesc[1])
	}
	if strings.Contains(linesNoDesc[2], "notes.md") {
		t.Fatalf(
			"subtitle should not repeat filename when DisplayTitle == Filename: %q",
			linesNoDesc[2],
		)
	}
	if linesNoDesc[2] != "Markdown  512 B" {
		t.Fatalf("subtitle = %q, want %q", linesNoDesc[2], "Markdown  512 B")
	}

	// Verify multi-file / updated gist renders updated age in right-pane metadata.
	mMulti := newLoadedModel(t, sampleGistService(), 100, 24)
	multiLines := strings.Split(stripANSI(mMulti.renderPreviewPane(60, 10)), "\n")
	if !strings.HasPrefix(multiLines[1], paneRuleGlyph) {
		t.Fatalf("multi-file line 1 = %q, want horizontal rule", multiLines[1])
	}
	if !strings.Contains(multiLines[2], "2 files") ||
		!strings.Contains(multiLines[2], "updated 2h ago") {
		t.Fatalf("multi-file metadata = %q, want file count and updated age", multiLines[2])
	}
	if !strings.HasPrefix(multiLines[3], "alpha.go "+paneRuleGlyph) {
		t.Fatalf("multi-file line 3 = %q, want first file section rule", multiLines[3])
	}

	// Verify visibility filter renders filter chip in header and filters rows.
	mMulti = updateWithMsg(t, mMulti, keyMsg("f"))
	filteredView := stripANSI(mMulti.renderContent())
	if !strings.Contains(filteredView, "filter: public") ||
		!strings.Contains(filteredView, "Gists (2)") {
		t.Fatalf("expected public filter header and count:\n%s", filteredView)
	}

	m = updateWithMsg(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	linesWithDesc := strings.Split(stripANSI(m.renderPreviewPane(60, 10)), "\n")
	if linesWithDesc[2] != "helper.md  Markdown  256 B" {
		t.Fatalf(
			"subtitle with description = %q, want %q",
			linesWithDesc[2],
			"helper.md  Markdown  256 B",
		)
	}
}
