package tui

import (
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

func TestGoldenFrames(t *testing.T) {
	for _, tc := range []struct {
		name string
		w, h int
		keys string
	}{
		{"gists-wide", 120, 30, ""},
		{"gists-80", 80, 24, ""},
		{"gists-40", 40, 20, ""},
		{"too-small", 39, 19, ""},
		{"search", 120, 30, "/ b e t a"},
		{"filter-secret", 120, 30, "f f"},
		{"selection", 120, 30, "space"},
		{"help", 120, 30, "?"},
		{"delete", 120, 30, "ctrl+d"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, sampleGistService(), tc.w, tc.h, lightColors)
			f.resize(tc.w, tc.h)
			f.keys(tc.keys)
			f.process(f.m.ensureFocusedDetailCmd())
			checkGolden(t, tc.name, f.view(), tc.w, tc.h)
		})
	}
}

func TestSelectionSpansRowAndAccentOnlyOnEnter(t *testing.T) {
	f := newFixture(t, sampleGistService(), 120, 30, lightColors)
	accent := f.m.theme.Accent
	filled := func() (rows int) {
		c := cells(f.view())
		for y := range 30 {
			for x := range 120 {
				if sameColor(c.CellAt(x, y).Style, accent) {
					rows++
					break
				}
			}
		}
		return rows
	}
	if n := filled(); n != 1 {
		t.Errorf("%d accent rows, want the selected row (with Open on its row)", n)
	}
	r := f.zone("gist:0")
	c := cells(f.view())
	for x := r.Min.X; x < r.Max.X; x++ {
		if !sameColor(c.CellAt(x, r.Min.Y).Style, accent) {
			t.Fatalf("gap in selection at column %d", x)
		}
	}
	f.keys("ctrl+d")
	if n := filled(); n != 1 {
		t.Errorf("dialog: %d accent rows, want the default Cancel button", n)
	}
	cancel := f.zone("dialog:cancel")
	c = cells(f.view())
	if !sameColor(c.CellAt(cancel.Min.X, cancel.Min.Y).Style, accent) {
		t.Error("Cancel should be the default filled button")
	}
}

func TestSecondaryTextAndRoundedOrNoColor(t *testing.T) {
	for _, noColor := range []bool{false, true} {
		f := newFixture(t, sampleGistService(), 120, 30, lightColors)
		if noColor {
			f = newFixture(t, sampleGistService(), 120, 30, ui.Colors{NoColor: true})
		}
		f.resize(120, 30)
		for _, keys := range []string{"", "?", "esc ctrl+d", "esc f"} {
			f.keys(keys)
			v := f.view()
			if strings.Contains(v, "\x1b[2m") || strings.Contains(v, "\x1b[2;") {
				t.Errorf("%q uses faint", keys)
			}
			if strings.ContainsAny(v, "\u256d\u256e\u2570\u256f") {
				t.Errorf("%q has rounded corners", keys)
			}
		}
	}
}

func TestFirstFrameWaitsForColours(t *testing.T) {
	m := newModel(t.Context(), sampleGistService(), Options{Now: fixedTestNow, Tick: noTick})
	m.w, m.h = 120, 30
	if m.View().Content != "" {
		t.Fatal("painted before colours known")
	}
	next, _ := m.Update(ui.ColorsTimeoutMsg{})
	m = next.(model)
	if m.View().Content == "" {
		t.Fatal("still blank after wait")
	}
}

func TestNavigationSearchAndEscUnwind(t *testing.T) {
	m := newLoadedModel(t, sampleGistService(), 100, 24)
	if m.focus != paneList || m.listCursor != 0 {
		t.Fatalf("initial: focus=%v cursor=%d", m.focus, m.listCursor)
	}
	m = updateWithMsg(t, m, keyMsg("j"))
	if m.listCursor != 1 {
		t.Fatalf("cursor after j = %d", m.listCursor)
	}
	m = updateWithMsg(t, m, keyMsg("right"))
	if m.focus != paneDetail {
		t.Fatalf("focus after right = %v", m.focus)
	}
	m = updateWithMsg(t, m, keyMsg("esc"))
	if m.focus != paneList {
		t.Fatalf("after esc: focus=%v", m.focus)
	}
	m = updateWithMsg(t, m, keyMsg("/"))
	for _, k := range []string{"r", "u", "n"} {
		m = updateWithMsg(t, m, keyMsg(k))
	}
	if len(m.filtered) != 1 || m.filtered[0].ID != "g3" {
		t.Fatalf("filtered=%+v", m.filtered)
	}
	m = updateWithMsg(t, m, keyMsg("enter"))
	if m.searchActive() {
		t.Fatal("enter should commit search")
	}
	m = updateWithMsg(t, m, keyMsg("esc"))
	if len(m.filtered) != 3 {
		t.Fatalf("esc should clear committed query, len=%d", len(m.filtered))
	}
	m = updateWithMsg(t, m, keyMsg("space"))
	m = updateWithMsg(t, m, keyMsg("/"))
	for _, k := range []string{"r", "u", "n", "enter"} {
		m = updateWithMsg(t, m, keyMsg(k))
	}
	m = updateWithMsg(t, m, keyMsg("right"))
	for i, want := range []struct{ filtered, selected int }{{1, 1}, {3, 1}, {3, 0}} {
		m = updateWithMsg(t, m, keyMsg("esc"))
		if len(m.filtered) != want.filtered || len(m.selected) != want.selected {
			t.Fatalf("esc %d: filtered=%d selected=%d, want %+v", i+1, len(m.filtered), len(m.selected), want)
		}
	}
}

func TestSearchAcceptsJKAndPasteDoesNotActAsKey(t *testing.T) {
	m := newLoadedModel(t, sampleGistService(), 100, 24)
	m = updateWithMsg(t, m, keyMsg("/"))
	m = updateWithMsg(t, m, keyMsg("down"))
	if m.listCursor != 1 {
		t.Fatalf("cursor after down in search = %d", m.listCursor)
	}
	m = updateWithMsg(t, m, keyMsg("j"))
	m = updateWithMsg(t, m, keyMsg("k"))
	if m.input.Value() != "jk" || m.listCursor != 0 {
		t.Fatalf("query=%q cursor=%d", m.input.Value(), m.listCursor)
	}
	m = updateWithMsg(t, m, tea.PasteMsg{Content: "x\r\ny"})
	if m.input.Value() != "jkx" {
		t.Fatalf("paste = %q", m.input.Value())
	}
}

func TestDeleteConfirmAndBulkHidden(t *testing.T) {
	svc := sampleGistService()
	m := newLoadedModel(t, svc, 100, 24)
	m = updateWithMsg(t, m, keyMsg("ctrl+d"))
	if m.modal == nil || m.modal.kind != modalConfirmDelete {
		t.Fatal("ctrl+d should open confirm")
	}
	if !strings.Contains(m.modal.panel.Lines[0], `Delete gist "alpha.go" (g1)?`) {
		t.Fatalf("prompt = %q", m.modal.panel.Lines)
	}
	if !strings.Contains(strings.Join(m.modal.panel.Lines, "\n"), "This cannot be undone.") {
		t.Fatal("missing irreversibility warning")
	}
	m = updateWithMsg(t, m, keyMsg("n"))
	if m.modal != nil || len(svc.deleted) != 0 {
		t.Fatal("n should cancel")
	}
	m = updateWithMsg(t, m, keyMsg("ctrl+d"))
	m = updateWithMsg(t, m, keyMsg("y"))
	if !slices.Equal(svc.deleted, []string{"g1"}) {
		t.Fatalf("deleted = %v", svc.deleted)
	}

	// bulk with hidden selection
	m = newLoadedModel(t, sampleGistService(), 100, 24)
	m = updateWithMsg(t, m, keyMsg("space"))
	m = updateWithMsg(t, m, keyMsg("/"))
	for _, k := range []string{"r", "u", "n", "enter"} {
		m = updateWithMsg(t, m, keyMsg(k))
	}
	m = updateWithMsg(t, m, keyMsg("space"))
	view := stripFrame(m.View().Content)
	if !strings.Contains(view, "[x]") {
		t.Fatalf("marked row should show [x]:\n%s", view)
	}
	m = updateWithMsg(t, m, keyMsg("ctrl+d"))
	if m.modal == nil || !strings.Contains(m.modal.panel.Lines[0], "Delete 2 selected gists?") {
		t.Fatalf("bulk prompt = %+v", m.modal)
	}
	if !strings.Contains(strings.Join(m.modal.panel.Lines, "\n"), "1 hidden from view.") {
		t.Fatalf("hidden line missing: %q", m.modal.panel.Lines)
	}
}

func TestActionsCopyOpenEditAndWheel(t *testing.T) {
	var copied string
	m := newLoadedModel(t, sampleGistService(), 100, 24, func(o *Options) {
		o.CopyClipboard = func(s string) error { copied = s; return nil }
	})
	m = updateWithMsg(t, m, keyMsg("ctrl+y"))
	if copied != "https://gist.github.com/g1" || m.statusMsg != "Copied gist URL." {
		t.Fatalf("copied=%q status=%q", copied, m.statusMsg)
	}

	var opened string
	m = newLoadedModel(t, sampleGistService(), 100, 24, func(o *Options) {
		o.OpenBrowser = func(u string) error { opened = u; return errors.New("no browser") }
	})
	m = updateWithMsg(t, m, keyMsg("o"))
	if opened == "" || !m.statusIsErr {
		t.Fatalf("open: opened=%q status=%q", opened, m.statusMsg)
	}

	var gotID, gotFile string
	m = newLoadedModel(t, sampleGistService(), 100, 24, func(o *Options) {
		o.EditCommand = func(id, filename string) *exec.Cmd { gotID, gotFile = id, filename; return exec.Command("true") }
	})
	m = updateWithMsg(t, m, keyMsg("right"))
	next, cmd := m.Update(keyMsg("e"))
	m = next.(model)
	if cmd == nil || gotID != "g1" || gotFile != "" {
		t.Fatalf("edit: cmd=%v id=%q file=%q", cmd, gotID, gotFile)
	}

	// wheel over preview scrolls, over list moves cursor
	big := sampleGistService()
	g := big.details["g1"]
	g.Files[0].Content = strings.Repeat("line\n", 200)
	big.details["g1"] = g
	m = newLoadedModel(t, big, 100, 24)
	m = updateWithMsg(t, m, tea.MouseWheelMsg{X: 60, Y: 10, Button: tea.MouseWheelDown})
	if m.previewOffset == 0 || m.listCursor != 0 {
		t.Fatalf("preview wheel: offset=%d cursor=%d", m.previewOffset, m.listCursor)
	}
}

func TestStatusAndRefresh(t *testing.T) {
	svc := sampleGistService()
	m := newLoadedModel(t, svc, 80, 24)
	updateWithMsg(t, m, keyMsg("ctrl+r"))
	if svc.listCalls != 2 || svc.invalidated != 1 {
		t.Fatalf("refresh calls=%d invalidated=%d", svc.listCalls, svc.invalidated)
	}
	var delay time.Duration
	m = newModel(
		t.Context(),
		sampleGistService(),
		Options{
			Now:  fixedTestNow,
			Tick: func(d time.Duration, _ func(time.Time) tea.Msg) tea.Cmd { delay = d; return nil },
		},
	)
	m.setStatus("message", true)
	if delay != 8*time.Second {
		t.Fatalf("error toast = %v, want 8s", delay)
	}
	_ = domain.GistRow{}
}
