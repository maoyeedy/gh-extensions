package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

func TestGoldenFrames(t *testing.T) {
	for _, tc := range []struct {
		name string
		w, h int
		keys string
	}{
		{"repos-wide", 120, 30, ""},
		{"repos-80", 80, 24, ""},
		{"repos-40", 40, 20, ""},
		{"too-small", 39, 19, ""},
		{"search", 120, 30, "/ a l p"},
		{"filter-private", 120, 30, "f f"},
		{"help", 120, 30, "?"},
		{"details", 120, 30, "p"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, sampleRepoService(), tc.w, tc.h, lightColors)
			f.resize(tc.w, tc.h)
			f.keys(tc.keys)
			f.process(f.m.ensureFocusedDetailCmd())
			checkGolden(t, tc.name, f.view(), tc.w, tc.h)
		})
	}
}

func TestSelectionSpansRowAndAccentOnlyOnEnter(t *testing.T) {
	f := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	accent := f.m.theme.Accent
	count := func() (rows int) {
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
	if n := count(); n != 1 {
		t.Errorf("accent rows = %d, want the selected row (with Open on its row)", n)
	}
	r := f.zone("repo:0")
	c := cells(f.view())
	for x := r.Min.X; x < r.Max.X; x++ {
		if !sameColor(c.CellAt(x, r.Min.Y).Style, accent) {
			t.Fatalf("gap in selection at %d", x)
		}
	}
	btnRow, btnX := -1, -1
	for i, l := range strings.Split(strings.TrimSuffix(stripFrame(f.view()), "\n"), "\n") {
		if k := strings.Index(l, "Open"); k >= 0 && strings.Contains(l, "Copy URL") {
			btnRow, btnX = i, k-1
			break
		}
	}
	if btnRow < 0 || !sameColor(c.CellAt(btnX, btnRow).Style, accent) {
		t.Error("Open should be the accent-filled button")
	}
	f.keys("p")
	if n := count(); n != 0 {
		t.Errorf("dialog: %d accent rows, want none", n)
	}
}

func TestNoDimRoundedAndNoColor(t *testing.T) {
	f := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	for _, keys := range []string{"", "?", "esc p", "esc f"} {
		f.keys(keys)
		v := f.view()
		if strings.Contains(v, "\x1b[2m") || strings.Contains(v, "\x1b[2;") {
			t.Errorf("%q uses faint", keys)
		}
		if strings.ContainsAny(v, "\u256d\u256e\u2570\u256f") {
			t.Errorf("%q rounded", keys)
		}
	}
	nc := newFixture(t, sampleRepoService(), 120, 30, ui.Colors{NoColor: true})
	c := cells(nc.view())
	for y := range 30 {
		for x := range 120 {
			if s := c.CellAt(x, y).Style; s.Fg != nil || s.Bg != nil {
				t.Fatalf("colour at %d,%d under NO_COLOR", x, y)
			}
		}
	}
}

func TestFirstFrameWaitsForColours(t *testing.T) {
	m := newModel(t.Context(), sampleRepoService(), Options{Now: fixedTestNow, Tick: noTick, Colors: lightColors})
	m.w, m.h = 120, 30
	m.Update(ui.ColorsTimeoutMsg{})
	// colors were already known in lightColors; use zero colors to test the wait
	m = newModel(t.Context(), sampleRepoService(), Options{Now: fixedTestNow, Tick: noTick})
	m.w, m.h = 120, 30
	if m.View().Content != "" {
		t.Fatal("painted before colours")
	}
	next, _ := m.Update(ui.ColorsTimeoutMsg{})
	if next.(model).View().Content == "" {
		t.Fatal("blank after wait")
	}
}

func TestSortClickAndFilterClick(t *testing.T) {
	f := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	r := f.zone("cmd:filter")
	f.send(tea.MouseClickMsg{X: r.Min.X + 1, Y: r.Min.Y, Button: tea.MouseLeft})
	if f.m.filterMode == 0 {
		t.Fatal("filter click should cycle")
	}
	sr := f.zone("sort:2") // sortStars
	f.send(tea.MouseClickMsg{X: sr.Min.X, Y: sr.Min.Y, Button: tea.MouseLeft})
	if f.m.sortKey != sortStars {
		t.Fatalf("sort click = %v", f.m.sortKey)
	}
	// double click row opens
	row := f.zone("repo:0")
	f.send(tea.MouseClickMsg{X: row.Min.X + 2, Y: row.Min.Y, Button: tea.MouseLeft})
	f.send(tea.MouseClickMsg{X: row.Min.X + 2, Y: row.Min.Y, Button: tea.MouseLeft})
}

func TestWheelScrollsPaneUnderPointer(t *testing.T) {
	svc := sampleRepoService()
	now := fixedTestNow()
	for i := range 40 {
		svc.repos = append(
			svc.repos,
			domain.RepoRow{
				ID:         int64(100 + i),
				Owner:      "alice",
				Name:       "repo",
				FullName:   "alice/repo",
				Visibility: "public",
				PushedAt:   now,
			},
		)
	}
	svc.details["alice/repo"] = domain.RepoDetail{
		FullName:    "alice/repo",
		RootEntries: []domain.RootEntry{{Name: "a.txt", Type: "file", Size: 1}},
	}
	f := newFixture(t, svc, 120, 30, lightColors)
	f.send(tea.MouseWheelMsg{X: 5, Y: 10, Button: tea.MouseWheelDown})
	if f.m.listOffset == 0 || f.m.listCursor == 0 {
		t.Fatalf("list wheel: off=%d cursor=%d", f.m.listOffset, f.m.listCursor)
	}
}
