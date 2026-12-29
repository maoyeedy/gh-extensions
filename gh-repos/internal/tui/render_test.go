package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

func TestRenderBreakpointsAndStackedPreview(t *testing.T) {
	t.Parallel()

	t.Run("100x24 shows visibility and file tree without inlined README", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 100, 24)
		view := stripANSI(m.renderContent())
		if !strings.Contains(view, "Repos (3)") {
			t.Fatalf("expected repo count in left pane:\n%s", view)
		}
		if !strings.Contains(view, "public") || !strings.Contains(view, "private") {
			t.Fatalf("expected visibility tags at width 100:\n%s", view)
		}
		if !strings.Contains(view, "cmd/") || !strings.Contains(view, "go.mod") {
			t.Fatalf("expected root file tree in preview:\n%s", view)
		}
		if strings.Contains(view, "README.md "+tuikit.PaneRuleGlyph) ||
			strings.Contains(view, "Usage instructions.") {
			t.Fatalf("README content must not be inlined below the tree:\n%s", view)
		}
		if strings.Contains(view, "[Files") || strings.Contains(view, "tab switch") {
			t.Fatalf("preview must not render tabs or a tab hint:\n%s", view)
		}
		if !strings.Contains(view, tuikit.PaneSeparatorGlyph) {
			t.Fatalf("expected vertical separator in 100x24 layout")
		}

		// Right-pane header rows stay fixed: title, rule, meta, description, body.
		pLines := strings.Split(stripANSI(m.renderPreviewPane(60, 12)), "\n")
		if !strings.HasPrefix(pLines[1], tuikit.PaneRuleGlyph) {
			t.Fatalf("right pane line 1 = %q, want horizontal rule", pLines[1])
		}
		if !strings.Contains(pLines[2], "pushed 2h ago") {
			t.Fatalf("right pane line 2 = %q, want metadata", pLines[2])
		}
		if pLines[3] != "Fast CLI tool" {
			t.Fatalf("right pane line 3 = %q, want description", pLines[3])
		}
		if !strings.HasPrefix(pLines[4], "cmd/") {
			t.Fatalf("right pane line 4 = %q, want first tree entry", pLines[4])
		}
	})

	t.Run("80x24 repo without README shows only the file tree", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 80, 24)
		m = updateWithMsg(t, m, keyMsg("down"))
		view := stripANSI(m.renderContent())
		if strings.Contains(view, "README") {
			t.Fatalf("repo without README must omit README section:\n%s", view)
		}
		if !strings.Contains(view, "notes/") || !strings.Contains(view, "vault.toml") {
			t.Fatalf("expected root tree entries in preview:\n%s", view)
		}
	})

	t.Run("README is never inlined even when fetched", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 80, 24)
		m = updateWithMsg(t, m, keyMsg("down"))
		m = updateWithMsg(t, m, keyMsg("down"))
		view := stripANSI(m.renderContent())
		if strings.Contains(view, "Truncated (> 1 MB)") ||
			strings.Contains(view, "Truncated readme head") {
			t.Fatalf("README content must not render inline:\n%s", view)
		}
		if !strings.Contains(view, "README.rst") {
			t.Fatalf("tree entry README.rst should remain visible:\n%s", view)
		}
	})

	t.Run("60x24 single-pane fallback", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 60, 24)
		listView := stripANSI(m.renderContent())
		if strings.Contains(listView, tuikit.PaneSeparatorGlyph) {
			t.Fatalf("60x24 should use single-pane layout without separator")
		}
		if !strings.Contains(listView, "Repos (3)") {
			t.Fatalf("60x24 list pane missing title:\n%s", listView)
		}

		m = updateWithMsg(t, m, keyMsg("right"))
		previewView := stripANSI(m.renderContent())
		if !strings.Contains(previewView, "cmd/") {
			t.Fatalf("60x24 right pane missing preview:\n%s", previewView)
		}
	})

	t.Run("40x20 minimum floor vs 39x19 too small", func(t *testing.T) {
		t.Parallel()

		okModel := newLoadedModel(t, sampleRepoService(), 40, 20)
		okView := stripANSI(okModel.renderContent())
		if strings.Contains(okView, "terminal too small") {
			t.Fatalf("40x20 should fit without too-small notice:\n%s", okView)
		}

		smallModel := newLoadedModel(t, sampleRepoService(), 39, 19)
		smallView := strings.TrimSpace(stripANSI(smallModel.renderContent()))
		if want := "terminal too small (needs 40x20)"; smallView != want {
			t.Fatalf("39x19 notice = %q, want %q", smallView, want)
		}
	})

	t.Run("help overlay renders Global and Repo", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 80, 24)
		m = updateWithMsg(t, m, keyMsg("?"))
		helpView := stripANSI(m.renderContent())
		if !strings.Contains(helpView, "Global") ||
			!strings.Contains(helpView, "Repo\n") && !strings.Contains(helpView, "Repo ") {
			t.Fatalf("expected help groups in overlay:\n%s", helpView)
		}
		if !strings.Contains(helpView, "ctrl+r") {
			t.Fatalf("expected ctrl+r documented in help overlay:\n%s", helpView)
		}
	})
}

func TestFooterAndStatusContract(t *testing.T) {
	t.Parallel()

	now := fixedTestNow()
	t.Run(
		"default footer lists read-only actions and omits open, refresh and delete",
		func(t *testing.T) {
			t.Parallel()

			got := stripANSI(
				renderFooter(
					false, "", false, time.Time{}, now, 100),
			)
			if !strings.HasPrefix(got, "/ search  ctrl+y copy  s sort  f filter  ") {
				t.Fatalf("footer left hints = %q", got)
			}
			if !strings.Contains(got, "? help  ctrl+q quit") {
				t.Fatalf("footer missing pinned right hints: %q", got)
			}
			for _, banned := range []string{"enter", "o open", "ctrl+r", "esc back", "delete"} {
				if strings.Contains(got, banned) {
					t.Fatalf("footer must not hint %q: %q", banned, got)
				}
			}
		},
	)

	t.Run("search footer and status toast prefixes", func(t *testing.T) {
		t.Parallel()

		searchLine := stripANSI(
			renderFooter(
				true, "", false, time.Time{}, now, 80),
		)
		if searchLine != "esc clear  enter done  up/down navigate" {
			t.Fatalf("search footer = %q", searchLine)
		}

		okToast := stripANSI(
			renderFooter(
				false,
				"Copied repo URL.",
				false,
				now.Add(time.Second),
				now,
				80,
			),
		)
		if !strings.HasPrefix(okToast, tuikit.CheckGlyph+" ") {
			t.Fatalf("success toast = %q, want prefix %q", okToast, tuikit.CheckGlyph+" ")
		}

		errToast := stripANSI(
			renderFooter(
				false, "boom", true, now.Add(time.Second), now, 80),
		)
		if !strings.HasPrefix(errToast, "error: ") {
			t.Fatalf("error toast = %q, want prefix %q", errToast, "error: ")
		}
	})
}

func TestListRowAlignmentAndVisibilityHiding(t *testing.T) {
	t.Parallel()

	now := fixedTestNow()
	svc := &fakeTUIService{
		repos: []domain.RepoRow{
			{
				Owner:      "alice",
				Name:       "alpha",
				FullName:   "alice/alpha",
				Visibility: "public",
				PushedAt:   now.Add(-2 * time.Hour),
			},
			{
				Owner:      "alice",
				Name:       "beta",
				FullName:   "alice/beta",
				Private:    true,
				Visibility: "private",
				PushedAt:   now.Add(-7 * 30 * 24 * time.Hour),
			},
		},
	}

	m := newLoadedModel(t, svc, 100, 24)
	widePane := stripANSI(m.renderListPane(34, 10))
	if !strings.Contains(widePane, "public") || !strings.Contains(widePane, "private") {
		t.Fatalf("expected visibility at width 34:\n%s", widePane)
	}
	if strings.Contains(widePane, "2h ago") || strings.Contains(widePane, "7mo ago") {
		t.Fatalf("left pane should omit relative ages:\n%s", widePane)
	}

	narrowPane := stripANSI(m.renderListPane(28, 10))
	if strings.Contains(narrowPane, "public") || strings.Contains(narrowPane, "private") {
		t.Fatalf("expected visibility hidden below 34 cols:\n%s", narrowPane)
	}
	if !strings.Contains(narrowPane, "alpha") {
		t.Fatalf("expected repo name preserved at width 28:\n%s", narrowPane)
	}

	// Unfocused preview title starts flush-left (no leading indent) and reserves
	// a fixed description row so the body stays at line 4 even without description.
	previewLines := strings.Split(stripANSI(m.renderPreviewPane(60, 10)), "\n")
	if !strings.HasPrefix(previewLines[0], "alice/alpha (public)") {
		t.Fatalf("unfocused preview title = %q, want flush-left prefix", previewLines[0])
	}
	if !strings.HasPrefix(previewLines[1], tuikit.PaneRuleGlyph) {
		t.Fatalf("preview line 1 = %q, want horizontal rule", previewLines[1])
	}
	if previewLines[3] != "(no description)" {
		t.Fatalf("preview line 3 = %q, want (no description)", previewLines[3])
	}

	// Filter in header must never hide the sort chip.
	m = updateWithMsg(t, m, keyMsg("f"))
	m = updateWithMsg(t, m, keyMsg("s"))
	view := stripANSI(m.renderContent())
	if !strings.Contains(view, "filter: public") || !strings.Contains(view, "sort: updated") {
		t.Fatalf("expected both filter and sort visible together:\n%s", view)
	}

	// Ensure WindowSizeMsg preserves selection visibility without panic at 40x20.
	m = updateWithMsg(t, m, tea.WindowSizeMsg{Width: 40, Height: 20})
	if m.renderContent() == "" {
		t.Fatal("expected non-empty view at 40x20")
	}
}

// TestSearchBarKeepsTypedTail pins that an over-budget live query keeps its
// tail and the "_" cursor behind a leading "...", clipping the head instead
// (docs/tui/layout.md truncation direction).
func TestSearchBarKeepsTypedTail(t *testing.T) {
	t.Parallel()
	svc := &fakeTUIService{
		repos: []domain.RepoRow{{Name: "alpha", Visibility: "public"}},
	}
	m := newLoadedModel(t, svc, 100, 24)
	m.searchActive = true
	m.searchQuery = "abcdefghijklmnopqrstuvwxyz0123456789"

	// At 20 cols the "/ " prompt takes 2 cells, leaving an 18-cell budget
	// for query + cursor; the kept tail is the last 15 cells of query+"_".
	m.width = 20
	bar := stripANSI(m.renderHeader())
	if !strings.Contains(bar, "...wxyz0123456789_") {
		t.Fatalf("search bar should keep the query tail and cursor; got %q", bar)
	}
	if strings.Contains(bar, "abc") {
		t.Fatalf("search bar should clip the query head; got %q", bar)
	}
}
