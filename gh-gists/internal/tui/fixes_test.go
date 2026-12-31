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

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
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

func gFooterLine(f *fixture) string {
	lines := strings.Split(strings.TrimSuffix(stripFrame(f.view()), "\n"), "\n")
	return lines[len(lines)-1]
}

func gExpectedFiltered(m model) int {
	return len(app.FilterGistsByMode(m.gists, m.filterMode, m.input.Value()))
}

func TestFooterRowHasSurfaceBackground(t *testing.T) {
	f := newFixture(t, sampleGistService(), 120, 30, lightColors)
	c := cells(f.view())
	for x := range 120 {
		st := c.CellAt(x, 29).Style
		if st.Bg == nil || !sameColor(st, f.m.theme.Surface) {
			t.Fatalf("footer cell %d missing Surface background: %v", x, st.Bg)
		}
	}
}

func TestFooterMessagesRightAndDurations(t *testing.T) {
	f := newFixture(t, sampleGistService(), 120, 30, lightColors)
	f.m.setStatus("Copied gist URL.", false)
	line := gFooterLine(f)
	if !strings.HasSuffix(strings.TrimRight(line, " "), "Copied gist URL.") ||
		!strings.Contains(line, "/ search") || !strings.Contains(line, "? help") {
		t.Fatalf("footer = %q", line)
	}
	if strings.Index(line, "? help") > strings.Index(line, "Copied gist URL.") {
		t.Errorf("message should sit after the hints: %q", line)
	}
	f.m.setStatus("Could not open browser: no browser.", true)
	line = gFooterLine(f)
	if !strings.HasSuffix(strings.TrimRight(line, " "), "Could not open browser: no browser.") {
		t.Fatalf("failure footer = %q", line)
	}
	start := strings.Index(line, "Could not")
	x := len([]rune(line[:start]))
	st := cells(f.view()).CellAt(x, 29).Style
	if !sameColorValue(st.Fg, f.m.theme.Danger) {
		t.Errorf("failure message fg = %v, want Danger", st.Fg)
	}
	var delay time.Duration
	m := newModel(t.Context(), sampleGistService(), Options{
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
	f := newFixture(t, sampleGistService(), 120, 30, lightColors)
	line := gFooterLine(f)
	if strings.Contains(line, "enter/o open") || !strings.Contains(line, "enter open") {
		t.Errorf("footer enter hint = %q", line)
	}
	for _, b := range f.m.hints() {
		if strings.TrimSpace(b.Help().Short) == "" {
			t.Errorf("hint %q has an empty word", b.Help().Key)
		}
	}
	f.keys("/")
	for _, b := range []string{"esc", "enter"} {
		_ = b
	}
	line = gFooterLine(f)
	if !strings.Contains(line, "esc clear") || !strings.Contains(line, "enter done") {
		t.Errorf("search footer = %q", line)
	}
}

func TestFilterButtonStaysPutAndBadges(t *testing.T) {
	f := newFixture(t, sampleGistService(), 120, 30, lightColors)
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
	for range 3 {
		f.key("f")
		if got := f.m.frame().Hit(btnX, 0); got != "cmd:filter" {
			t.Fatalf("filter button zone missing after filter: %q", got)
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
	f := newFixture(t, sampleGistService(), 120, 30, lightColors)
	f.keys("/ r u n")
	if f.m.input.Value() != "run" || len(f.m.filtered) != 1 {
		t.Fatalf("query=%q filtered=%d", f.m.input.Value(), len(f.m.filtered))
	}
	// Backspace then the same character again filters again.
	f.key("backspace")
	if got := f.m.input.Value(); got != "ru" || len(f.m.filtered) != gExpectedFiltered(f.m) {
		t.Fatalf("after backspace: query=%q filtered=%d want %d", got, len(f.m.filtered), gExpectedFiltered(f.m))
	}
	f.key("n")
	if f.m.input.Value() != "run" || len(f.m.filtered) != 1 {
		t.Fatalf("stale query: %q filtered=%d", f.m.input.Value(), len(f.m.filtered))
	}
	// Left moves the cursor; typing inserts there and filters the new query.
	f.key("left")
	f.key("x")
	if f.m.input.Value() != "rxn" && f.m.input.Value() != "ruxn" && f.m.input.Value() != "rxun" {
		// "run" with cursor before n inserts x -> "ruxn"
		if f.m.input.Value() != "ruxn" {
			t.Fatalf("left+type = %q", f.m.input.Value())
		}
	}
	if len(f.m.filtered) != gExpectedFiltered(f.m) {
		t.Fatalf("filter not reapplied after cursor edit")
	}
	// Paste goes through the text input at the cursor.
	f.keys("esc / r")
	f.send(tea.PasteMsg{Content: "un"})
	if f.m.input.Value() != "run" || len(f.m.filtered) != 1 {
		t.Fatalf("paste: query=%q filtered=%d", f.m.input.Value(), len(f.m.filtered))
	}
}

func TestNewSearchSelectsFirstAndClearingKeepsIt(t *testing.T) {
	f := newFixture(t, sampleGistService(), 120, 30, lightColors)
	f.keys("down down")
	if f.m.listCursor != 2 {
		t.Fatalf("cursor=%d", f.m.listCursor)
	}
	f.keys("/ r u n")
	if len(f.m.filtered) != 1 || f.m.listCursor != 0 || f.m.filtered[0].ID != "g3" {
		t.Fatalf("new search did not select the first match")
	}
	f.key("esc")
	if f.m.input.Value() != "" || len(f.m.filtered) != 3 {
		t.Fatalf("esc did not clear the search")
	}
	if g, _ := f.m.focusedGist(); g.ID != "g3" {
		t.Errorf("clearing kept %q selected, want g3", g.ID)
	}
}

func TestDialogClickInsideDoesNotClose(t *testing.T) {
	f := newFixture(t, sampleGistService(), 120, 30, lightColors)
	f.key("ctrl+d")
	r := f.zone("dialog")
	f.send(tea.MouseClickMsg{X: r.Min.X + r.Dx()/2, Y: r.Min.Y + r.Dy()/2, Button: tea.MouseLeft})
	if f.m.modal == nil {
		t.Fatal("click inside the dialog closed it")
	}
	z := f.zone("dialog:no")
	f.send(tea.MouseClickMsg{X: z.Min.X + 1, Y: z.Min.Y, Button: tea.MouseLeft})
	if f.m.modal != nil {
		t.Fatal("clicking Cancel should close it")
	}
}

func TestEmptyTextFitsReason(t *testing.T) {
	empty := &fakeTUIService{}
	f := newFixture(t, empty, 120, 30, lightColors)
	if got := f.view(); !strings.Contains(got, "No gists yet") || !strings.Contains(got, "ctrl+r") {
		t.Errorf("empty list text missing reason:\n%s", stripFrame(got))
	}
	f = newFixture(t, sampleGistService(), 120, 30, lightColors)
	f.keys("/ z z z")
	if got := stripFrame(f.view()); !strings.Contains(got, `No gist matches "zzz"`) || !strings.Contains(got, "esc") {
		t.Errorf("no-match text missing reason:\n%s", got)
	}
	f.key("enter")
	if got := stripFrame(f.view()); !strings.Contains(got, `No gist matches "zzz"`) {
		t.Errorf("committed search lost its empty text:\n%s", got)
	}
	allPublic := sampleGistService()
	for i := range allPublic.gists {
		allPublic.gists[i].Public = true
	}
	f = newFixture(t, allPublic, 120, 30, lightColors)
	f.keys("f f")
	if got := stripFrame(
		f.view(),
	); !strings.Contains(got, "No Secret gists") ||
		!strings.Contains(got, "change the filter") {
		t.Errorf("filter empty text missing reason:\n%s", got)
	}
}

func TestRefusedActionsShowStatus(t *testing.T) {
	svc := &fakeTUIService{gists: []domain.GistRow{{ID: "x1", PrimaryFilename: "note.txt", Public: true}}}
	f := newFixture(t, svc, 120, 30, lightColors)
	for _, k := range []string{"ctrl+y", "o", "e"} {
		f.m.statusMsg = ""
		f.m.statusIsErr = false
		f.key(k)
		if f.m.statusMsg == "" || !f.m.statusIsErr {
			t.Errorf("%s refusal shows no error status", k)
		}
	}
	empty := &fakeTUIService{}
	f = newFixture(t, empty, 120, 30, lightColors)
	f.key("ctrl+d")
	if f.m.statusMsg == "" || !f.m.statusIsErr {
		t.Error("ctrl+d on an empty list shows nothing")
	}

	opened := 0
	m := newLoadedModel(t, sampleGistService(), 120, 30, func(o *Options) {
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
		t.Fatalf("done: opened=%d opening=%v status=%q", opened, m.opening, m.statusMsg)
	}
}

func TestDetailsSpacingAndNarrowScrollMark(t *testing.T) {
	f := newFixture(t, sampleGistService(), 120, 30, lightColors)
	lines := strings.Split(strings.TrimSuffix(stripFrame(f.view()), "\n"), "\n")
	factsRow := -1
	for i, l := range lines {
		if strings.Contains(l, "Public  2 files  184 B") {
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
	lay := f.m.layout()
	above := ansi.Truncate(
		ansi.TruncateLeft(lines[btnRow-1], lay.Detail.Min.X, ""),
		lay.Detail.Dx(), "",
	)
	if strings.TrimSpace(above) != "" {
		t.Errorf("row above buttons is not blank: %q", above)
	}
	if !strings.Contains(lines[btnRow+2], "\u2500") {
		t.Errorf("rule not one row below buttons: %q", lines[btnRow+2])
	}
	for range 2 {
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

	// Narrow: no numeric scroll note on the description; same mark as lists.
	long := sampleGistService()
	g := long.details["g1"]
	g.Files[0].Content = strings.Repeat("line\n", 60)
	long.details["g1"] = g
	f = newFixture(t, long, 80, 24, lightColors)
	view := stripFrame(f.view())
	if regexp.MustCompile(`\d+-\d+/\d+`).MatchString(view) {
		t.Errorf("narrow details still shows a numeric scroll note:\n%s", view)
	}
	if !strings.Contains(view, string(rune(0x2503))) {
		t.Errorf("narrow details has no scroll mark:\n%s", view)
	}
}

func TestVisibilitySentenceCaseAndGistArrow(t *testing.T) {
	f := newFixture(t, sampleGistService(), 120, 30, lightColors)
	view := stripFrame(f.view())
	if !strings.Contains(view, "Secret") || !strings.Contains(view, "Public") {
		t.Errorf("visibility not sentence case:\n%s", view)
	}
	if strings.Contains(view, "secret") || strings.Contains(view, "public") {
		t.Errorf("lower-case visibility word in view:\n%s", view)
	}
	if !strings.Contains(view, "Updated \u25be") {
		t.Errorf("gists list has no sort arrow:\n%s", view)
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
		"gists-wide":    {"Gist", "Visibility", "Updated \u25be", "Open", "Copy URL", "Edit"},
		"gists-80":      {"Gist", "Visibility", "Updated \u25be"},
		"gists-40":      {"Search gists", "Updated \u25be"},
		"search":        {"/ beta", "1 of 3"},
		"filter-secret": {"Secret", "huge.txt"},
		"selection":     {"[x]"},
		"help":          {"Shortcuts", "help"},
		"delete":        {"Delete gist?", "This cannot be undone.", "Delete", "Cancel"},
		"too-small":     {"Window too small (40x20 needed)"},
	}
	for name, wants := range checks {
		got := read(name)
		for _, w := range wants {
			if !strings.Contains(got, w) {
				t.Errorf("golden %s does not show %q", name, w)
			}
		}
	}
}
