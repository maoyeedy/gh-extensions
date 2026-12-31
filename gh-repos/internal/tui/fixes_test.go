package tui

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

func sameColorValue(a, b color.Color) bool {
	if a == nil || b == nil {
		return false
	}
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	return ar == br && ag == bg && ab == bb
}

func rFooterLine(f *fixture) string {
	lines := strings.Split(strings.TrimSuffix(stripFrame(f.view()), "\n"), "\n")
	return lines[len(lines)-1]
}

func rExpectedFiltered(m model) int {
	return len(app.FilterRepos(m.repos, m.filterMode, m.input.Value()))
}

func TestFooterRowHasSurfaceBackground(t *testing.T) {
	f := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	c := cells(f.view())
	for x := range 120 {
		st := c.CellAt(x, 29).Style
		if st.Bg == nil || !sameColor(st, f.m.theme.Surface) {
			t.Fatalf("footer cell %d missing Surface background: %v", x, st.Bg)
		}
	}
}

func TestFooterMessagesRightAndDurations(t *testing.T) {
	f := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	f.m.setStatus("Copied repo URL.", false)
	line := rFooterLine(f)
	if !strings.HasSuffix(strings.TrimRight(line, " "), "Copied repo URL.") ||
		!strings.Contains(line, "/ search") || !strings.Contains(line, "? help") {
		t.Fatalf("footer = %q", line)
	}
	if strings.Index(line, "? help") > strings.Index(line, "Copied repo URL.") {
		t.Errorf("message should sit after hints: %q", line)
	}
	f.m.setStatus("Could not load repositories: offline", true)
	line = rFooterLine(f)
	if !strings.HasSuffix(strings.TrimRight(line, " "), "Could not load repositories: offline") {
		t.Fatalf("failure footer = %q", line)
	}
	var delay time.Duration
	m := newModel(t.Context(), sampleRepoService(), Options{
		Now: fixedTestNow, Colors: lightColors,
		Tick: func(d time.Duration, _ func(time.Time) tea.Msg) tea.Cmd { delay = d; return nil },
	})
	m.setStatus("done", false)
	if delay != 3*time.Second {
		t.Errorf("success toast = %v, want 3s", delay)
	}
	m.setStatus("failed", true)
	if delay != 8*time.Second {
		t.Errorf("failure toast = %v, want 8s", delay)
	}
}

func TestFooterHintsEnterOnlyAndNoEmptyWords(t *testing.T) {
	f := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	line := rFooterLine(f)
	if strings.Contains(line, "enter/o open") || !strings.Contains(line, "enter open") {
		t.Errorf("footer enter hint = %q", line)
	}
	for _, b := range f.m.hints() {
		if strings.TrimSpace(b.Help().Short) == "" {
			t.Errorf("hint %q has an empty word", b.Help().Key)
		}
	}
	f.keys("/")
	line = rFooterLine(f)
	if !strings.Contains(line, "esc clear") || !strings.Contains(line, "enter done") {
		t.Errorf("search footer = %q", line)
	}
}

func TestFilterButtonStaysPutAndBadges(t *testing.T) {
	f := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	lay := f.m.layout()
	btnX := lay.ListW - filterW
	if got := f.m.frame().Hit(btnX, 0); got != "cmd:filter" {
		t.Fatalf("filter button zone = %q", got)
	}
	rect := image.Rect(btnX, 0, btnX+filterW, 0)
	leftOf := func() string {
		line := strings.Split(stripFrame(f.view()), "\n")[2]
		return ansi.Truncate(line, lay.ListW, "")
	}
	header := leftOf()
	for range 5 {
		f.key("f")
		if got := f.m.frame().Hit(btnX, 0); got != "cmd:filter" {
			t.Fatalf("filter button zone missing after filter: %q", got)
		}
		if got := f.m.frame().Hit(1, 0); got != "cmd:search" {
			t.Fatalf("search field zone missing: %q", got)
		}
		if got := leftOf(); got != header {
			t.Fatalf("columns moved under filter: %q", got)
		}
		st := cells(f.view()).CellAt(rect.Min.X, rect.Min.Y).Style
		if f.m.filterMode == app.FilterAll {
			if !sameColor(st, f.m.theme.Control) {
				t.Errorf("All filter not secondary: bg=%v", st.Bg)
			}
		} else {
			want := f.m.theme.Badge(ui.None).GetBackground()
			if !sameColorValue(st.Bg, want) {
				t.Errorf("%s filter not badged: bg=%v want %v", f.m.filterMode.Label(), st.Bg, want)
			}
		}
	}
}

func TestSearchCursorBackspacePasteAndStale(t *testing.T) {
	f := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	f.keys("/ a l p h a")
	if f.m.input.Value() != "alpha" || len(f.m.filtered) != 1 {
		t.Fatalf("query=%q filtered=%d", f.m.input.Value(), len(f.m.filtered))
	}
	f.key("backspace")
	if f.m.input.Value() != "alph" || len(f.m.filtered) != rExpectedFiltered(f.m) {
		t.Fatalf("after backspace: query=%q filtered=%d", f.m.input.Value(), len(f.m.filtered))
	}
	f.key("a")
	if f.m.input.Value() != "alpha" || len(f.m.filtered) != 1 {
		t.Fatalf("stale query: %q filtered=%d", f.m.input.Value(), len(f.m.filtered))
	}
	f.key("left")
	f.key("x")
	if f.m.input.Value() != "alphxa" {
		t.Fatalf("left+type = %q", f.m.input.Value())
	}
	if len(f.m.filtered) != rExpectedFiltered(f.m) {
		t.Fatalf("filter not reapplied after cursor edit")
	}
	f.keys("esc")
	if f.m.searchActive() || f.m.input.Value() != "" {
		t.Fatal("esc should clear and leave search")
	}
	f.keys("/ b")
	f.send(tea.PasteMsg{Content: "eta"})
	if f.m.input.Value() != "beta" || len(f.m.filtered) != 1 {
		t.Fatalf("paste: query=%q filtered=%d", f.m.input.Value(), len(f.m.filtered))
	}
}

func TestNewSearchSelectsFirstAndClearingKeepsIt(t *testing.T) {
	f := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	f.keys("down down")
	if f.m.listCursor != 2 {
		t.Fatalf("cursor=%d", f.m.listCursor)
	}
	f.keys("/ a l p")
	if len(f.m.filtered) != 1 || f.m.listCursor != 0 || f.m.filtered[0].ID != 1 {
		t.Fatalf("new search did not select the first match")
	}
	f.key("esc")
	if f.m.input.Value() != "" || len(f.m.filtered) != 3 {
		t.Fatalf("esc did not clear search")
	}
	if r, _ := f.m.focusedRepo(); r.ID != 1 {
		t.Errorf("clearing kept %q selected, want alpha-cli", r.FullName)
	}
}

func TestDialogClickInsideDoesNotClose(t *testing.T) {
	f := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	f.key("p")
	if f.m.modal == nil {
		t.Fatal("p should open details")
	}
	r := f.zone("dialog")
	f.send(tea.MouseClickMsg{X: r.Min.X + r.Dx()/2, Y: r.Min.Y + r.Dy()/2, Button: tea.MouseLeft})
	if f.m.modal == nil {
		t.Fatal("click inside dialog closed it")
	}
	z := f.zone("dialog:close")
	f.send(tea.MouseClickMsg{X: z.Min.X + 1, Y: z.Min.Y, Button: tea.MouseLeft})
	if f.m.modal != nil {
		t.Fatal("close zone should close it")
	}
}

func TestEmptyTextFitsReason(t *testing.T) {
	f := newFixture(t, &fakeTUIService{}, 120, 30, lightColors)
	if got := stripFrame(
		f.view(),
	); !strings.Contains(got, "No repositories found") ||
		!strings.Contains(got, "ctrl+r") {
		t.Errorf("empty list text missing reason:\n%s", got)
	}
	f = newFixture(t, sampleRepoService(), 120, 30, lightColors)
	f.keys("/ z z z")
	if got := stripFrame(
		f.view(),
	); !strings.Contains(got, `No repository matches "zzz"`) ||
		!strings.Contains(got, "esc") {
		t.Errorf("no-match text missing reason:\n%s", got)
	}
	f.key("enter")
	if got := stripFrame(f.view()); !strings.Contains(got, `No repository matches "zzz"`) {
		t.Errorf("committed search lost empty text:\n%s", got)
	}
	allPublic := sampleRepoService()
	for i := range allPublic.repos {
		allPublic.repos[i].Private = false
		allPublic.repos[i].Visibility = "public"
	}
	f = newFixture(t, allPublic, 120, 30, lightColors)
	f.keys("f f")
	if got := stripFrame(
		f.view(),
	); !strings.Contains(got, "No Private repositories") ||
		!strings.Contains(got, "change the filter") {
		t.Errorf("filter empty text missing reason:\n%s", got)
	}
}

func TestRefusedAndDoubleOpenShowStatus(t *testing.T) {
	svc := &fakeTUIService{
		repos: []domain.RepoRow{{ID: 9, Owner: "a", Name: "no-url", FullName: "a/no-url", Visibility: "public"}},
	}
	f := newFixture(t, svc, 120, 30, lightColors)
	for _, k := range []string{"ctrl+y", "o"} {
		f.m.statusMsg, f.m.statusIsErr = "", false
		f.key(k)
		if f.m.statusMsg == "" || !f.m.statusIsErr {
			t.Errorf("%s refusal shows no error status", k)
		}
	}
	empty := &fakeTUIService{}
	f = newFixture(t, empty, 120, 30, lightColors)
	f.key("o")
	if f.m.statusMsg == "" || !f.m.statusIsErr {
		t.Error("open on empty list shows nothing")
	}

	opened := 0
	m := newLoadedModel(t, sampleRepoService(), 120, 30, func(o *Options) {
		o.OpenBrowser = func(string) error { opened++; return nil }
	})
	next, cmd := m.Update(keyMsg("o"))
	m = next.(model)
	if cmd == nil || !strings.Contains(m.statusMsg, "Opening") {
		t.Fatalf("first open: cmd=%v status=%q", cmd, m.statusMsg)
	}
	next, cmd2 := m.Update(keyMsg("o"))
	m = next.(model)
	if cmd2 != nil || !strings.Contains(m.statusMsg, "already opening") || opened != 0 {
		t.Fatalf("second open: cmd=%v status=%q opened=%d", cmd2, m.statusMsg, opened)
	}
	m = updateWithMsg(t, m, func() tea.Msg { return cmd() }())
	if opened != 1 || m.opening || m.statusMsg != "" {
		t.Fatalf("after open done: opened=%d opening=%v status=%q", opened, m.opening, m.statusMsg)
	}
}

func TestDetailsSpacingAndNarrowScrollMark(t *testing.T) {
	f := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	lines := strings.Split(strings.TrimSuffix(stripFrame(f.view()), "\n"), "\n")
	factsRow := -1
	for i, l := range lines {
		if strings.Contains(l, "Public  Go  MIT  50.0 KB") {
			factsRow = i
		}
	}
	btnRow := -1
	for i := factsRow + 1; i < len(lines); i++ {
		if strings.Contains(lines[i], "Open") && strings.Contains(lines[i], "Copy URL") {
			btnRow = i
			break
		}
	}
	if factsRow < 0 || btnRow != factsRow+2 {
		t.Fatalf("facts row %d, buttons row %d; want one blank between", factsRow, btnRow)
	}
	if strings.Contains(lines[btnRow-1], "Open") {
		t.Errorf("row above buttons is not blank: %q", lines[btnRow-1])
	}
	if !strings.Contains(lines[btnRow+2], "\u2500") {
		t.Errorf("rule not one row below buttons: %q", lines[btnRow+2])
	}
	for range 3 {
		f.key("down")
		got := strings.Split(strings.TrimSuffix(stripFrame(f.view()), "\n"), "\n")
		found := -1
		for i, l := range got {
			if strings.Contains(l, "Open") && strings.Contains(l, "Copy URL") {
				found = i
				break
			}
		}
		if found != btnRow {
			t.Fatalf("buttons moved from row %d to %d", btnRow, found)
		}
	}

	long := sampleRepoService()
	entries := make([]domain.RootEntry, 20)
	for i := range entries {
		entries[i] = domain.RootEntry{Name: "file.txt", Type: "file", Size: int64(i + 1)}
	}
	long.details["alice/alpha-cli"] = domain.RepoDetail{FullName: "alice/alpha-cli", RootEntries: entries}
	f = newFixture(t, long, 80, 24, lightColors)
	view := stripFrame(f.view())
	if regexp.MustCompile(`\d+-\d+/\d+`).MatchString(view) {
		t.Errorf("narrow details still has numeric scroll note:\n%s", view)
	}
	if !strings.Contains(view, string(rune(0x2503))) {
		t.Errorf("narrow details has no scroll mark:\n%s", view)
	}
}

func TestVisibilitySentenceCaseAndSortArrow(t *testing.T) {
	f := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	view := stripFrame(f.view())
	if !strings.Contains(view, "Private") || !strings.Contains(view, "Public") ||
		!strings.Contains(view, "Pushed \u25be") {
		t.Errorf("visibility/arrow wrong:\n%s", view)
	}
	if strings.Contains(view, "private") || strings.Contains(view, "public") {
		t.Errorf("lower-case visibility word in view:\n%s", view)
	}
	if got := exceptionVisibility(domain.RepoRow{Visibility: "internal"}); got != "Internal" {
		t.Errorf("internal visibility = %q", got)
	}
}

func TestGoldensShowTheirName(t *testing.T) {
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join("testdata", "golden", name+".golden"))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	checks := map[string][]string{
		"repos-wide":     {"Repository", "Visibility", "Stars", "Pushed \u25be", "Open", "Copy URL", "Private"},
		"repos-80":       {"Repository", "Visibility", "Stars", "Pushed \u25be"},
		"repos-40":       {"Search repositories", "All"},
		"search":         {"/ alp", "1 of 3"},
		"filter-private": {"Private", "beta-vault"},
		"help":           {"Shortcuts", "help"},
		"details":        {"Repository details", "Visibility", "esc"},
		"too-small":      {"Window too small (40x20 needed)"},
	}
	for name, wants := range checks {
		got := read(name)
		for _, w := range wants {
			if !strings.Contains(got, w) {
				t.Errorf("golden %s does not show %q", name, w)
			}
		}
	}
	if got := read("filter-private"); strings.Contains(got, "alpha-cli") {
		t.Errorf("filter-private golden still shows a public repo")
	}
}
