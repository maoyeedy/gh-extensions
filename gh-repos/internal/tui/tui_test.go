package tui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/app"
)

func TestKeyDispatchAndUnboundKeys(t *testing.T) {
	t.Parallel()

	t.Run("unbound vim and tmux keys are no-ops", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 100, 24)
		before := m.listCursor
		for _, k := range []string{"q", "g", "G", "h", "l", "ctrl+b", "ctrl+f"} {
			next, cmd := m.Update(keyMsg(k))
			if cmd != nil {
				t.Fatalf("unbound key %q returned unexpected cmd", k)
			}
			nm := next.(model)
			if nm.listCursor != before || nm.activePane != paneList || nm.modal != nil {
				t.Fatalf("unbound key %q mutated state", k)
			}
		}
	})

	t.Run("navigation, tab switch, sort, filter, copy, open, refresh", func(t *testing.T) {
		t.Parallel()

		var opened []string
		var copied []string
		svc := sampleRepoService()
		m := newLoadedModel(t, svc, 100, 24, func(o *Options) {
			o.OpenBrowser = func(u string) error {
				opened = append(opened, u)
				return nil
			}
			o.CopyClipboard = func(u string) error {
				copied = append(copied, u)
				return nil
			}
		})

		// tab/shift+tab switches preview tabs even while focused on paneList.
		if m.previewTab != tabFiles {
			t.Fatalf("default previewTab = %v, want tabFiles", m.previewTab)
		}
		m = updateWithMsg(t, m, keyMsg("tab"))
		if m.previewTab != tabReadme {
			t.Fatalf("after tab from list, previewTab = %v, want tabReadme", m.previewTab)
		}
		m = updateWithMsg(t, m, keyMsg("shift+tab"))
		if m.previewTab != tabFiles {
			t.Fatalf("after shift+tab from list, previewTab = %v, want tabFiles", m.previewTab)
		}

		m = updateWithMsg(t, m, keyMsg("right"))
		if m.activePane != paneDetail {
			t.Fatalf("activePane = %v, want paneDetail", m.activePane)
		}
		m = updateWithMsg(t, m, keyMsg("tab"))
		if m.previewTab != tabReadme {
			t.Fatalf("after tab, previewTab = %v, want tabReadme", m.previewTab)
		}
		m = updateWithMsg(t, m, keyMsg("shift+tab"))
		if m.previewTab != tabFiles {
			t.Fatalf("after shift+tab, previewTab = %v, want tabFiles", m.previewTab)
		}

		// enter opens fullscreen directly into README; esc restores previous tab (Files).
		m = updateWithMsg(t, m, keyMsg("enter"))
		if !m.fullscreen || m.previewTab != tabReadme {
			t.Fatalf(
				"enter: fullscreen=%v previewTab=%v, want true/tabReadme",
				m.fullscreen,
				m.previewTab,
			)
		}
		m = updateWithMsg(t, m, keyMsg("esc"))
		if m.fullscreen || m.previewTab != tabFiles {
			t.Fatalf(
				"esc from fullscreen: fullscreen=%v previewTab=%v, want false/tabFiles",
				m.fullscreen,
				m.previewTab,
			)
		}

		m = updateWithMsg(t, m, keyMsg("left"))
		m = updateWithMsg(t, m, keyMsg("s"))
		if m.sortKey != sortUpdated {
			t.Fatalf("sortKey = %v, want sortUpdated", m.sortKey)
		}
		m = updateWithMsg(t, m, keyMsg("f"))
		if m.filterMode != app.FilterPublic {
			t.Fatalf("filterMode = %v, want FilterPublic", m.filterMode)
		}
		if len(m.filtered) != 2 {
			t.Fatalf("FilterPublic len(filtered) = %d, want 2", len(m.filtered))
		}

		m = updateWithMsg(t, m, keyMsg("ctrl+y"))
		m = updateWithMsg(t, m, keyMsg("o"))
		if len(copied) != 1 || len(opened) != 1 {
			t.Fatalf("copied=%v opened=%v, want 1 each", copied, opened)
		}

		prevListCalls := svc.listCalls
		m = updateWithMsg(t, m, keyMsg("ctrl+r"))
		if svc.listCalls != prevListCalls+1 || svc.invalidated != 1 {
			t.Fatalf("refresh calls=%d invalidated=%d", svc.listCalls, svc.invalidated)
		}
	})
}

func TestEscUnwindAndSelectionSurvival(t *testing.T) {
	t.Parallel()

	m := newLoadedModel(t, sampleRepoService(), 100, 24)

	// Select alpha-cli, search for beta-vault, select beta-vault, confirm both survive.
	m = updateWithMsg(t, m, keyMsg("space"))
	m = updateWithMsg(t, m, keyMsg("/"))
	for _, ch := range []string{"b", "e", "t", "a"} {
		m = updateWithMsg(t, m, keyMsg(ch))
	}
	m = updateWithMsg(t, m, keyMsg("enter"))
	m = updateWithMsg(t, m, keyMsg("space"))
	if len(m.selected) != 2 {
		t.Fatalf("len(selected) = %d, want 2 across search", len(m.selected))
	}

	// Open fullscreen on preview pane, then unwind step-by-step via esc.
	m = updateWithMsg(t, m, keyMsg("f"))
	m = updateWithMsg(
		t,
		m,
		keyMsg("esc"),
	) // clears searchQuery first? Wait: searchQuery is non-empty, filter is private? Let's focus preview + fullscreen first.
	m = updateWithMsg(t, m, keyMsg("enter"))
	if !m.fullscreen || m.activePane != paneDetail {
		t.Fatalf(
			"expected fullscreen detail, got fullscreen=%v pane=%v",
			m.fullscreen,
			m.activePane,
		)
	}

	m = updateWithMsg(t, m, keyMsg("esc"))
	if m.fullscreen {
		t.Fatal("first esc should exit fullscreen")
	}
	m = updateWithMsg(t, m, keyMsg("esc"))
	if m.activePane != paneList {
		t.Fatal("second esc should return focus to paneList")
	}
	if len(m.selected) != 2 {
		t.Fatalf("selection should survive focus unwind, got %d", len(m.selected))
	}
	m = updateWithMsg(t, m, keyMsg("esc"))
	if m.filterMode != app.FilterAll {
		t.Fatal("next esc should clear filterMode")
	}
	m = updateWithMsg(t, m, keyMsg("esc"))
	if len(m.selected) != 0 {
		t.Fatalf("final esc should clear selection, got %d", len(m.selected))
	}
}

func TestDeleteModalConfirmRules(t *testing.T) {
	t.Parallel()

	t.Run("enter and n cancel, y confirms single delete", func(t *testing.T) {
		t.Parallel()

		svc := sampleRepoService()
		m := newLoadedModel(t, svc, 100, 24)

		m = updateWithMsg(t, m, keyMsg("ctrl+d"))
		if m.modal == nil || m.modal.kind != modalConfirmDelete {
			t.Fatal("expected delete confirmation modal")
		}
		if !strings.Contains(m.modal.view(), "alice/alpha-cli") {
			t.Fatalf("modal should name target repo:\n%s", m.modal.view())
		}

		// enter must never confirm destructive action.
		m = updateWithMsg(t, m, keyMsg("enter"))
		if m.modal == nil || len(svc.deleted) != 0 {
			t.Fatal("enter must not confirm or dismiss delete modal")
		}

		// n cancels without deleting.
		m = updateWithMsg(t, m, keyMsg("n"))
		if m.modal != nil || len(svc.deleted) != 0 {
			t.Fatal("n must cancel delete modal without deleting")
		}

		// y confirms and deletes.
		m = updateWithMsg(t, m, keyMsg("ctrl+d"))
		m = updateWithMsg(t, m, keyMsg("y"))
		if m.modal != nil {
			t.Fatal("modal should close after y")
		}
		if !slices.Equal(svc.deleted, []string{"alice/alpha-cli"}) {
			t.Fatalf("deleted = %v, want [alice/alpha-cli]", svc.deleted)
		}
	})

	t.Run("bulk delete deletes all selected repos", func(t *testing.T) {
		t.Parallel()

		svc := sampleRepoService()
		m := newLoadedModel(t, svc, 100, 24)
		m = updateWithMsg(t, m, keyMsg("space"))
		m = updateWithMsg(t, m, keyMsg("down"))
		m = updateWithMsg(t, m, keyMsg("space"))

		m = updateWithMsg(t, m, keyMsg("ctrl+d"))
		if m.modal == nil || !m.modal.bulk {
			t.Fatal("expected bulk delete modal")
		}
		m = updateWithMsg(t, m, keyMsg("y"))
		slices.Sort(svc.deleted)
		want := []string{"alice/alpha-cli", "alice/beta-vault"}
		if !slices.Equal(svc.deleted, want) {
			t.Fatalf("bulk deleted = %v, want %v", svc.deleted, want)
		}
		if len(m.selected) != 0 {
			t.Fatalf("selected should clear deleted repos, got %v", m.selected)
		}
	})

	t.Run("ctrl+q quits", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 80, 24)
		_, cmd := m.Update(keyMsg("ctrl+q"))
		if cmd == nil {
			t.Fatal("ctrl+q should return quit cmd")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("ctrl+q cmd returned %T, want tea.QuitMsg", cmd())
		}
	})
}
