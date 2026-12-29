package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/wheel"
)

// wheelService has 40 repos, each with a root tree far taller than the pane.
func wheelService() *fakeTUIService {
	svc := &fakeTUIService{details: map[string]domain.RepoDetail{}}
	entries := make([]domain.RootEntry, 100)
	for j := range entries {
		entries[j] = domain.RootEntry{Name: fmt.Sprintf("file-%03d.txt", j), Type: "file", Size: int64(j + 1)}
	}
	for i := range 40 {
		name := fmt.Sprintf("repo-%02d", i)
		full := "alice/" + name
		svc.repos = append(svc.repos, domain.RepoRow{
			ID: int64(i + 1), Owner: "alice", Name: name, FullName: full, Visibility: "public",
		})
		svc.details[full] = domain.RepoDetail{
			FullName: full, RootEntries: entries,
		}
	}
	return svc
}

func wheelMsg(button tea.MouseButton, x int) tea.MouseWheelMsg {
	return tea.MouseWheelMsg{X: x, Y: 10, Button: button}
}

// At 100x24 the list pane spans columns 0-33 and the preview starts at 37;
// the list shows 20 rows and the preview body 18.
func TestWheelScrollsPaneUnderPointerByOSStep(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		lines      int
		events     []tea.MouseWheelMsg
		openHelp   bool
		wantCursor int
		wantListOf int
		wantPrevOf int
	}{
		{
			"preview under pointer scrolls by OS lines, focus stays on list", 6,
			[]tea.MouseWheelMsg{wheelMsg(tea.MouseWheelDown, 60)},
			false, 0, 0, 6,
		},
		{
			"wheel up scrolls the preview back",
			6,
			[]tea.MouseWheelMsg{
				wheelMsg(tea.MouseWheelDown, 60),
				wheelMsg(tea.MouseWheelDown, 60),
				wheelMsg(tea.MouseWheelUp, 60),
			},
			false,
			0,
			0,
			6,
		},
		{
			"list under pointer scrolls the viewport and drags the cursor into view", 6,
			[]tea.MouseWheelMsg{wheelMsg(tea.MouseWheelDown, 5)},
			false, 6, 6, 0,
		},
		{
			"page setting scrolls one screen minus a line", wheel.Page,
			[]tea.MouseWheelMsg{wheelMsg(tea.MouseWheelDown, 60)},
			false, 0, 0, 17,
		},
		{
			"open modal swallows the wheel", 6,
			[]tea.MouseWheelMsg{wheelMsg(tea.MouseWheelDown, 60), wheelMsg(tea.MouseWheelDown, 5)},
			true, 0, 0, 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := newLoadedModel(
				t,
				wheelService(),
				100,
				24,
				func(o *Options) { o.WheelLines = tc.lines },
			)
			if tc.openHelp {
				m = updateWithMsg(t, m, keyMsg("?"))
			}
			for _, ev := range tc.events {
				m = updateWithMsg(t, m, ev)
			}
			if m.activePane != paneList {
				t.Fatalf("activePane = %v, want paneList", m.activePane)
			}
			if m.listCursor != tc.wantCursor || m.listOffset != tc.wantListOf ||
				m.previewOffset != tc.wantPrevOf {
				t.Fatalf(
					"cursor/listOffset/previewOffset = %d/%d/%d, want %d/%d/%d",
					m.listCursor,
					m.listOffset,
					m.previewOffset,
					tc.wantCursor,
					tc.wantListOf,
					tc.wantPrevOf,
				)
			}
		})
	}
}

func longText(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	return b.String()
}

func TestClickFocusesPaneAndSelectsListRow(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		click      tea.MouseClickMsg
		startRight bool
		openHelp   bool
		wantPane   pane
		wantCursor int
	}{
		{
			"click on the 20th row selects it",
			tea.MouseClickMsg{X: 5, Y: 22, Button: tea.MouseLeft},
			false,
			false,
			paneList,
			19,
		},
		{
			"click on the preview focuses it",
			tea.MouseClickMsg{X: 60, Y: 10, Button: tea.MouseLeft},
			false,
			false,
			paneDetail,
			0,
		},
		{
			"click on the list title refocuses the list without moving",
			tea.MouseClickMsg{X: 5, Y: 1, Button: tea.MouseLeft},
			true,
			false,
			paneList,
			0,
		},
		{
			"right click is ignored",
			tea.MouseClickMsg{X: 5, Y: 22, Button: tea.MouseRight},
			false,
			false,
			paneList,
			0,
		},
		{
			"open modal swallows the click",
			tea.MouseClickMsg{X: 5, Y: 22, Button: tea.MouseLeft},
			false,
			true,
			paneList,
			0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := newLoadedModel(t, wheelService(), 100, 24, func(o *Options) { o.WheelLines = 6 })
			if tc.startRight {
				m = updateWithMsg(t, m, keyMsg("right"))
			}
			if tc.openHelp {
				m = updateWithMsg(t, m, keyMsg("?"))
			}
			m = updateWithMsg(t, m, tc.click)
			if m.activePane != tc.wantPane || m.listCursor != tc.wantCursor {
				t.Fatalf(
					"pane/cursor = %v/%d, want %v/%d",
					m.activePane,
					m.listCursor,
					tc.wantPane,
					tc.wantCursor,
				)
			}
		})
	}
}
