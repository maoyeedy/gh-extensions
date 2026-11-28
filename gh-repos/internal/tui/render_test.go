package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

func TestRenderBreakpointsAndTabs(t *testing.T) {
	t.Parallel()

	t.Run("100x24 widens left pane and shows visibility and preview tabs", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 100, 24)
		view := stripANSI(m.renderContent())
		if !strings.Contains(view, "Repos (3)") {
			t.Fatalf("expected repo count in left pane:\n%s", view)
		}
		if !strings.Contains(view, "public") || !strings.Contains(view, "private") {
			t.Fatalf("expected visibility tags at width 100:\n%s", view)
		}
		if !strings.Contains(view, "[Files (3)] [README.md]  tab switch") {
			t.Fatalf("expected Files-first preview tabs with tab switch hint:\n%s", view)
		}
		if !strings.Contains(view, "cmd/") || !strings.Contains(view, "go.mod") {
			t.Fatalf("expected Files tab content by default:\n%s", view)
		}
		if !strings.Contains(view, paneSeparatorGlyph) {
			t.Fatalf("expected vertical separator in 100x24 layout")
		}

		// Right-pane header rows stay fixed: title, rule, meta, description, tabs.
		pLines := strings.Split(stripANSI(m.renderPreviewPane(60, 12)), "\n")
		if !strings.HasPrefix(pLines[1], paneRuleGlyph) {
			t.Fatalf("right pane line 1 = %q, want horizontal rule", pLines[1])
		}
		if !strings.Contains(pLines[2], "pushed 2h ago") {
			t.Fatalf("right pane line 2 = %q, want metadata", pLines[2])
		}
		if pLines[3] != "Fast CLI tool" {
			t.Fatalf("right pane line 3 = %q, want description", pLines[3])
		}
		if !strings.Contains(pLines[4], "[Files (3)] [README.md]") {
			t.Fatalf("right pane line 4 = %q, want tabs", pLines[4])
		}

		// Switching to README via tab shows README content.
		m = updateWithMsg(t, m, keyMsg("tab"))
		readmeView := stripANSI(m.renderContent())
		if !strings.Contains(readmeView, "Usage instructions.") {
			t.Fatalf("expected README content after tab:\n%s", readmeView)
		}
	})

	t.Run("80x24 two-pane split and missing README auto-selects Files tab", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 80, 24)
		m = updateWithMsg(t, m, keyMsg("down"))
		view := stripANSI(m.renderContent())
		if !strings.Contains(view, "[Files (2)]") {
			t.Fatalf("expected Files tab for repo without README:\n%s", view)
		}
		if strings.Contains(view, "tab switch") {
			t.Fatalf("single-tab repo must omit tab switch hint:\n%s", view)
		}
		if strings.Contains(view, "[README") {
			t.Fatalf("repo without README must omit README tab:\n%s", view)
		}
		if !strings.Contains(view, "notes/") || !strings.Contains(view, "vault.toml") {
			t.Fatalf("expected root tree entries in preview:\n%s", view)
		}
	})

	t.Run("truncated README shows banner", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 80, 24)
		m = updateWithMsg(t, m, keyMsg("down"))
		m = updateWithMsg(t, m, keyMsg("down"))
		m = updateWithMsg(t, m, keyMsg("tab"))
		view := stripANSI(m.renderContent())
		if !strings.Contains(view, "Truncated (> 1 MB)") ||
			!strings.Contains(view, "press o to open in browser") {
			t.Fatalf("expected truncated banner with browser hint:\n%s", view)
		}
	})

	t.Run("60x24 single-pane fallback", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 60, 24)
		listView := stripANSI(m.renderContent())
		if strings.Contains(listView, paneSeparatorGlyph) {
			t.Fatalf("60x24 should use single-pane layout without separator")
		}
		if !strings.Contains(listView, "Repos (3)") {
			t.Fatalf("60x24 list pane missing title:\n%s", listView)
		}

		m = updateWithMsg(t, m, keyMsg("right"))
		previewView := stripANSI(m.renderContent())
		if !strings.Contains(previewView, "[Files (3)] [README.md]") {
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

	t.Run("help overlay renders Global and Repos & Preview", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 80, 24)
		m = updateWithMsg(t, m, keyMsg("?"))
		helpView := stripANSI(m.renderContent())
		if !strings.Contains(helpView, "Global") || !strings.Contains(helpView, "Repos & Preview") {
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
	t.Run("default footer orders shared keys first and omits enter and ctrl+r", func(t *testing.T) {
		t.Parallel()

		got := stripANSI(
			renderFooter(paneList, false, false, nil, "", false, time.Time{}, now, 100),
		)
		if !strings.Contains(got, "/ search  ctrl+y copy  ctrl+d delete") {
			t.Fatalf("footer missing shared prefix: %q", got)
		}
		if !strings.Contains(got, "? help  ctrl+q quit") {
			t.Fatalf("footer missing pinned right hints: %q", got)
		}
		if strings.Contains(got, "enter") || strings.Contains(got, "ctrl+r") ||
			strings.Contains(got, "esc back") {
			t.Fatalf("footer must not hint enter, ctrl+r, or esc back: %q", got)
		}
		detailFooter := stripANSI(
			renderFooter(paneDetail, true, false, nil, "", false, time.Time{}, now, 100),
		)
		if strings.Contains(detailFooter, "esc back") {
			t.Fatalf("detail/fullscreen footer must not hint esc back: %q", detailFooter)
		}
	})

	t.Run("search footer and status toast prefixes", func(t *testing.T) {
		t.Parallel()

		searchLine := stripANSI(
			renderFooter(paneList, false, true, nil, "", false, time.Time{}, now, 80),
		)
		if searchLine != "esc clear  enter done  up/down navigate" {
			t.Fatalf("search footer = %q", searchLine)
		}

		okToast := stripANSI(
			renderFooter(
				paneList,
				false,
				false,
				nil,
				"Copied repo URL.",
				false,
				now.Add(time.Second),
				now,
				80,
			),
		)
		if !strings.HasPrefix(okToast, checkGlyph+" ") {
			t.Fatalf("success toast = %q, want prefix %q", okToast, checkGlyph+" ")
		}

		errToast := stripANSI(
			renderFooter(paneList, false, false, nil, "boom", true, now.Add(time.Second), now, 80),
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
	// a fixed description row so tabs stay at line 4 even without description.
	previewLines := strings.Split(stripANSI(m.renderPreviewPane(60, 10)), "\n")
	if !strings.HasPrefix(previewLines[0], "alice/alpha (public)") {
		t.Fatalf("unfocused preview title = %q, want flush-left prefix", previewLines[0])
	}
	if !strings.HasPrefix(previewLines[1], paneRuleGlyph) {
		t.Fatalf("preview line 1 = %q, want horizontal rule", previewLines[1])
	}
	if previewLines[3] != "(no description)" {
		t.Fatalf("preview line 3 = %q, want (no description)", previewLines[3])
	}

	// Filter in header must never hide sort chip; selection moves sort chip to header.
	m = updateWithMsg(t, m, keyMsg("f"))
	m = updateWithMsg(t, m, keyMsg("s"))
	view := stripANSI(m.renderContent())
	if !strings.Contains(view, "filter: public") || !strings.Contains(view, "sort: updated") {
		t.Fatalf("expected both filter and sort visible together:\n%s", view)
	}
	m = updateWithMsg(t, m, keyMsg("space"))
	viewWithSel := stripANSI(m.renderContent())
	if !strings.Contains(viewWithSel, "[1 selected]") ||
		!strings.Contains(viewWithSel, "sort: updated") {
		t.Fatalf("expected sort preserved in header during selection:\n%s", viewWithSel)
	}

	// Ensure WindowSizeMsg preserves selection visibility without panic at 40x20.
	m = updateWithMsg(t, m, tea.WindowSizeMsg{Width: 40, Height: 20})
	if m.renderContent() == "" {
		t.Fatal("expected non-empty view at 40x20")
	}
}
