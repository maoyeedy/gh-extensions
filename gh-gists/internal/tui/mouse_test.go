package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/wheel"
)

func mouseLongText(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	return b.String()
}

// wheelService has 40 gists, each with a long file.
func gWheelService() *fakeTUIService {
	svc := &fakeTUIService{details: map[string]domain.GistRow{}}
	for i := range 40 {
		id := fmt.Sprintf("g%02d", i)
		g := domain.GistRow{
			ID: id, Description: "gist", Public: true, FileCount: 1,
			PrimaryFilename: "notes.txt",
			Files:           []domain.GistFile{{Filename: "notes.txt", Language: "Text", Content: mouseLongText(100)}},
			HTMLURL:         "https://gist.github.com/" + id,
		}
		svc.gists = append(svc.gists, g)
		svc.details[id] = g
	}
	return svc
}

func TestWheelScrollsPaneUnderPointerByOSStep(t *testing.T) {
	t.Parallel()
	load := func(lines int) model {
		return newLoadedModel(t, gWheelService(), 100, 24, func(o *Options) { o.WheelLines = lines })
	}
	m := load(6)
	lay := m.layout()
	previewX := lay.Detail.Min.X + 2
	m = updateWithMsg(t, m, tea.MouseWheelMsg{X: previewX, Y: 10, Button: tea.MouseWheelDown})
	if m.previewOffset != 6 || m.listCursor != 0 || m.focus != paneList {
		t.Fatalf("preview wheel: offset=%d cursor=%d focus=%v", m.previewOffset, m.listCursor, m.focus)
	}
	m = updateWithMsg(t, m, tea.MouseWheelMsg{X: previewX, Y: 10, Button: tea.MouseWheelUp})
	if m.previewOffset != 0 {
		t.Fatalf("wheel up = %d", m.previewOffset)
	}
	m = updateWithMsg(t, m, tea.MouseWheelMsg{X: 5, Y: 10, Button: tea.MouseWheelDown})
	if m.listCursor != 6 || m.listOffset != 6 || m.previewOffset != 0 {
		t.Fatalf("list wheel: cursor=%d offset=%d preview=%d", m.listCursor, m.listOffset, m.previewOffset)
	}
	m = load(wheel.Page)
	m = updateWithMsg(t, m, tea.MouseWheelMsg{X: previewX, Y: 10, Button: tea.MouseWheelDown})
	if want := wheel.Step(wheel.Page, m.previewBodyHeight()); m.previewOffset != want || want < 2 {
		t.Fatalf("page wheel: offset=%d want %d", m.previewOffset, want)
	}
	m = load(6)
	m = updateWithMsg(t, m, keyMsg("?"))
	m = updateWithMsg(t, m, tea.MouseWheelMsg{X: previewX, Y: 10, Button: tea.MouseWheelDown})
	m = updateWithMsg(t, m, tea.MouseWheelMsg{X: 5, Y: 10, Button: tea.MouseWheelDown})
	if m.previewOffset != 0 || m.listCursor != 0 || m.listOffset != 0 {
		t.Fatalf("modal did not swallow wheel: %d/%d/%d", m.previewOffset, m.listCursor, m.listOffset)
	}
}

func TestWheelPreviewClampsAtEnd(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, gWheelService(), 100, 24, func(o *Options) { o.WheelLines = wheel.Page })
	lay := m.layout()
	for range 10 {
		m = updateWithMsg(t, m, tea.MouseWheelMsg{X: lay.Detail.Min.X + 2, Y: 10, Button: tea.MouseWheelDown})
	}
	maxOff := max(0, len(m.previewCodeLines(m.detailWidth()))-m.previewBodyHeight())
	if m.previewOffset != maxOff {
		t.Fatalf("preview offset = %d, want clamped %d", m.previewOffset, maxOff)
	}
}

func TestClickFocusesPaneAndSelectsListRow(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		click      func(model) tea.MouseClickMsg
		startRight bool
		openHelp   bool
		wantFocus  pane
		wantCursor int
	}{
		{"click on a row selects it", func(m model) tea.MouseClickMsg {
			return tea.MouseClickMsg{X: 5, Y: m.layout().RowsY + 1, Button: tea.MouseLeft}
		}, false, false, paneList, 1},
		{"click on the details focuses it", func(m model) tea.MouseClickMsg {
			return tea.MouseClickMsg{X: m.layout().Detail.Min.X + 2, Y: 10, Button: tea.MouseLeft}
		}, false, false, paneDetail, 0},
		{"click on the list title refocuses the list without moving", func(m model) tea.MouseClickMsg {
			return tea.MouseClickMsg{X: 5, Y: 1, Button: tea.MouseLeft}
		}, true, false, paneList, 0},
		{"right click is ignored", func(m model) tea.MouseClickMsg {
			return tea.MouseClickMsg{X: 5, Y: m.layout().RowsY + 2, Button: tea.MouseRight}
		}, false, false, paneList, 0},
		{"open modal swallows the click", func(m model) tea.MouseClickMsg {
			return tea.MouseClickMsg{X: 5, Y: m.layout().RowsY + 1, Button: tea.MouseLeft}
		}, false, true, paneList, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := newLoadedModel(t, gWheelService(), 100, 24, func(o *Options) { o.WheelLines = 6 })
			if tc.startRight {
				m = updateWithMsg(t, m, keyMsg("right"))
			}
			if tc.openHelp {
				m = updateWithMsg(t, m, keyMsg("?"))
			}
			m = updateWithMsg(t, m, tc.click(m))
			if m.focus != tc.wantFocus || m.listCursor != tc.wantCursor {
				t.Fatalf("focus/cursor = %v/%d, want %v/%d", m.focus, m.listCursor, tc.wantFocus, tc.wantCursor)
			}
		})
	}
}

func TestDoubleClickOpensAndHoverShows(t *testing.T) {
	t.Parallel()
	opened := 0
	svc := gWheelService()
	m := newLoadedModel(t, svc, 100, 24, func(o *Options) {
		o.OpenBrowser = func(string) error { opened++; return nil }
	})
	y := m.layout().RowsY + 1
	m = updateWithMsg(t, m, tea.MouseClickMsg{X: 5, Y: y, Button: tea.MouseLeft})
	updateWithMsg(t, m, tea.MouseClickMsg{X: 5, Y: y, Button: tea.MouseLeft})
	if opened != 1 {
		t.Fatalf("double click opened %d, want 1", opened)
	}

	f := newFixture(t, sampleGistService(), 120, 30, lightColors)
	lines := strings.Split(strings.TrimSuffix(stripFrame(f.view()), "\n"), "\n")
	btnRow, btnX := -1, -1
	for i, l := range lines {
		if k := strings.Index(l, "Copy URL"); k >= 0 {
			btnRow, btnX = i, k-1
			break
		}
	}
	if btnRow < 0 {
		t.Fatal("Copy URL button not found")
	}
	f.send(tea.MouseMotionMsg{X: btnX, Y: btnRow})
	if f.m.hover != "cmd:copy" {
		t.Fatalf("hover = %q, want cmd:copy", f.m.hover)
	}
	st := cells(f.view()).CellAt(btnX, btnRow).Style
	if !sameColor(st, f.m.theme.Hover) {
		t.Errorf("hovered button bg = %v, want Hover %v", st.Bg, f.m.theme.Hover)
	}
}
