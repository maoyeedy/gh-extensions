package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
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
		if !strings.Contains(view, "alpha.go "+tuikit.PaneRuleGlyph) ||
			!strings.Contains(view, "beta.md "+tuikit.PaneRuleGlyph) {
			t.Fatalf("expected a section rule per file:\n%s", view)
		}
		if strings.Contains(view, "tab switch") || strings.Contains(view, "[alpha.go]") {
			t.Fatalf("preview must not render tabs or a tab hint:\n%s", view)
		}
		if !strings.Contains(view, `println("hi")`) {
			t.Fatalf("expected code content in preview:\n%s", view)
		}
		if !strings.Contains(view, tuikit.PaneSeparatorGlyph) {
			t.Fatalf("expected vertical separator in 80x24 two-pane layout")
		}
	})

	t.Run("single-file gist renders bare and truncated gist shows banner", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleGistService(), 80, 24)
		m = updateWithMsg(t, m, keyMsg("down"))
		view := stripANSI(m.renderContent())
		if strings.Contains(view, "huge.txt "+tuikit.PaneRuleGlyph) {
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
		if strings.Contains(listView, tuikit.PaneSeparatorGlyph) {
			t.Fatalf("60x24 should use single-pane layout without separator")
		}
		if !strings.Contains(listView, "Gists (3)") {
			t.Fatalf("60x24 list pane missing title:\n%s", listView)
		}

		m = updateWithMsg(t, m, keyMsg("right"))
		previewView := stripANSI(m.renderContent())
		if !strings.Contains(previewView, "beta.md "+tuikit.PaneRuleGlyph) {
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
	if !strings.HasPrefix(linesNoDesc[1], tuikit.PaneRuleGlyph) {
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
	if !strings.HasPrefix(multiLines[1], tuikit.PaneRuleGlyph) {
		t.Fatalf("multi-file line 1 = %q, want horizontal rule", multiLines[1])
	}
	if !strings.Contains(multiLines[2], "2 files") ||
		!strings.Contains(multiLines[2], "updated 2h ago") {
		t.Fatalf("multi-file metadata = %q, want file count and updated age", multiLines[2])
	}
	if !strings.HasPrefix(multiLines[3], "alpha.go "+tuikit.PaneRuleGlyph) {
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

// TestPreviewCacheInvalidation pins that a cached preview body never outlives
// the content it was built from: detail arrival and refresh must both
// invalidate, or the pane keeps rendering stale lines.
func TestPreviewCacheInvalidation(t *testing.T) {
	t.Parallel()

	summary := domain.GistRow{
		ID:              "g1",
		PrimaryFilename: "a.md",
		Public:          true,
		FileCount:       1,
		Files: []domain.GistFile{
			{Filename: "a.md", Language: "Markdown", Size: 13, Content: "summary line\n"},
		},
	}
	detailV1 := summary
	detailV1.Files = []domain.GistFile{
		{Filename: "a.md", Language: "Markdown", Size: 11, Content: "detail one\n"},
	}
	svc := &fakeTUIService{
		gists:   []domain.GistRow{summary},
		details: map[string]domain.GistRow{"g1": detailV1},
	}
	m := newLoadedModel(t, svc, 100, 24)

	// The load drain already delivered the detail, so the first frame builds
	// and caches the detail body.
	view := stripANSI(m.renderPreviewPane(60, 10))
	if !strings.Contains(view, "detail one") || strings.Contains(view, "summary line") {
		t.Fatalf("expected detail content in preview:\n%s", view)
	}

	// A detail arrival with new content must replace the cached body.
	detailV2 := summary
	detailV2.Files = []domain.GistFile{
		{Filename: "a.md", Language: "Markdown", Size: 11, Content: "detail two\n"},
	}
	m = updateWithMsg(t, m, gistDetailLoadedMsg{id: "g1", gist: detailV2})
	view = stripANSI(m.renderPreviewPane(60, 10))
	if !strings.Contains(view, "detail two") || strings.Contains(view, "detail one") {
		t.Fatalf("expected refreshed detail content, got stale cache:\n%s", view)
	}

	// Refresh renders the summary in the window before the detail re-arrival;
	// the cached detail body must not survive it. Delivered undrained, like
	// the real event loop renders between messages.
	next, _ := m.Update(keyMsg("ctrl+r"))
	m = next.(model)
	view = stripANSI(m.renderPreviewPane(60, 10))
	if !strings.Contains(view, "summary line") || strings.Contains(view, "detail two") {
		t.Fatalf("expected summary content after refresh, got stale cache:\n%s", view)
	}
}

// TestSearchBarKeepsTypedTail pins that an over-budget live query keeps its
// tail and the "_" cursor behind a leading "...", clipping the head instead
// (docs/tui/layout.md truncation direction).
func TestSearchBarKeepsTypedTail(t *testing.T) {
	t.Parallel()
	svc := &fakeTUIService{
		gists: []domain.GistRow{
			{ID: "g1", PrimaryFilename: "a.md", Public: true, FileCount: 1},
		},
	}
	m := newLoadedModel(t, svc, 100, 24)
	m.searchActive = true
	m.searchQuery = "abcdefghijklmnopqrstuvwxyz0123456789"

	// At 20 cols the "/ " prompt takes 2 cells, leaving an 18-cell budget
	// for query + cursor; the kept tail is the last 15 cells of query+"_".
	var bar string
	for line := range strings.SplitSeq(stripANSI(m.renderListPane(20, 10)), "\n") {
		if strings.HasPrefix(line, "/ ") {
			bar = line
			break
		}
	}
	if !strings.Contains(bar, "...wxyz0123456789_") {
		t.Fatalf("search bar should keep the query tail and cursor; got %q", bar)
	}
	if strings.Contains(bar, "abc") {
		t.Fatalf("search bar should clip the query head; got %q", bar)
	}
}
