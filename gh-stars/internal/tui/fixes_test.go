package tui

import (
	"errors"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

func sameColorValue(a, b color.Color) bool {
	if a == nil || b == nil {
		return false
	}
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	return ar == br && ag == bg && ab == bb
}

func sFooterLine(m model) string {
	lines := strings.Split(strings.TrimSuffix(stripFrame(m.View().Content), "\n"), "\n")
	return lines[len(lines)-1]
}

func starLit(t *testing.T, svc *fakeService, w, h int) model {
	t.Helper()
	m := newModel(t.Context(), svc, Options{
		OpenBrowser:   func(string) error { return nil },
		CopyClipboard: func(string) error { return nil },
		Tick:          noTick,
		Now:           fixedTestNow,
		Colors:        lightColors,
	})
	m.width, m.height = w, h
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	if len(svc.lists) > 0 {
		m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: svc.lists[0].ID})
	}
	return m
}

func checkFooterWords(t *testing.T, line string) {
	t.Helper()
	for chunk := range strings.SplitSeq(strings.TrimSpace(line), "   ") {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		fields := strings.Fields(chunk)
		if len(fields) < 2 {
			t.Errorf("footer hint %q has no word", chunk)
		}
	}
}

func TestFooterRowHasSurfaceBackground(t *testing.T) {
	m := starLit(t, threeListsSvc(), 120, 30)
	c := cells(m.View().Content)
	for x := range 120 {
		st := c.CellAt(x, 29).Style
		if st.Bg == nil || !sameColor(st, m.theme.Surface) {
			t.Fatalf("footer cell %d missing Surface background: %v", x, st.Bg)
		}
	}
}

func TestFooterMessagesRightAndDurations(t *testing.T) {
	m := starLit(t, threeListsSvc(), 120, 30)
	m.setStatus("Copied list URL.", false)
	line := sFooterLine(m)
	if !strings.HasSuffix(strings.TrimRight(line, " "), "Copied list URL.") ||
		!strings.Contains(line, "/ search") || !strings.Contains(line, "? help") {
		t.Fatalf("footer = %q", line)
	}
	if strings.Index(line, "? help") > strings.Index(line, "Copied list URL.") {
		t.Errorf("message should sit after hints: %q", line)
	}
	m.setStatus("Could not load lists: offline", true)
	line = sFooterLine(m)
	if !strings.HasSuffix(strings.TrimRight(line, " "), "Could not load lists: offline") {
		t.Fatalf("failure footer = %q", line)
	}
	start := strings.Index(line, "Could not")
	x := len([]rune(line[:start]))
	st := cells(m.View().Content).CellAt(x, 29).Style
	if !sameColorValue(st.Fg, m.theme.Danger) {
		t.Errorf("failure fg=%v want Danger", st.Fg)
	}
	var delay time.Duration
	tm := newModel(t.Context(), threeListsSvc(), Options{
		Now: fixedTestNow, Colors: lightColors,
		Tick: func(d time.Duration, _ func(time.Time) tea.Msg) tea.Cmd { delay = d; return nil },
	})
	tm.setStatus("done", false)
	if delay != 3*time.Second {
		t.Errorf("success toast = %v, want 3s", delay)
	}
	tm.setStatus("failed", true)
	if delay != 8*time.Second {
		t.Errorf("failure toast = %v, want 8s", delay)
	}
}

func TestFooterHintsHaveWordsAndSearchHints(t *testing.T) {
	m := starLit(t, threeListsSvc(), 120, 30)
	checkFooterWords(t, sFooterLine(m))
	m = updateWithMsg(m, specialKey(tea.KeyRight))
	checkFooterWords(t, sFooterLine(m))
	m = updateWithMsg(m, specialKey(tea.KeySpace))
	checkFooterWords(t, sFooterLine(m))
	m = updateWithMsg(m, specialKey(tea.KeyLeft))
	next, _ := m.Update(keyPress('/'))
	m = next.(model)
	line := sFooterLine(m)
	if !strings.Contains(line, "esc clear") || !strings.Contains(line, "enter done") {
		t.Errorf("search footer = %q", line)
	}
	checkFooterWords(t, line)
}

func TestSearchInputCursorBackspacePasteAndClear(t *testing.T) {
	m := starLit(t, threeListsSvc(), 120, 30)
	next, _ := m.Update(keyPress('/'))
	m = next.(model)
	for _, k := range []string{"s", "h"} {
		next, _ = m.Update(keyPress(rune(k[0])))
		m = next.(model)
	}
	if m.input.Value() != "sh" || m.listSearchQuery != "sh" {
		t.Fatalf("input=%q query=%q", m.input.Value(), m.listSearchQuery)
	}
	next, _ = m.Update(specialKey(tea.KeyBackspace))
	m = next.(model)
	if m.input.Value() != "s" || m.listSearchQuery != "s" {
		t.Fatalf("after backspace input=%q query=%q", m.input.Value(), m.listSearchQuery)
	}
	next, _ = m.Update(keyPress('h'))
	m = next.(model)
	if m.input.Value() != "sh" || m.listSearchQuery != "sh" {
		t.Fatalf("stale query: input=%q query=%q", m.input.Value(), m.listSearchQuery)
	}
	// left/right and paste go through the textinput at the cursor
	next, _ = m.Update(specialKey(tea.KeyLeft))
	m = next.(model)
	next, _ = m.Update(keyPress('x'))
	m = next.(model)
	if m.input.Value() != "sxh" || m.listSearchQuery != "sxh" {
		t.Fatalf("cursor insert: input=%q query=%q", m.input.Value(), m.listSearchQuery)
	}
	next, _ = m.Update(specialKey(tea.KeyLeft))
	m = next.(model)
	next, _ = m.Update(tea.PasteMsg{Content: "y"})
	m = next.(model)
	if m.input.Value() != "syxh" || m.listSearchQuery != "syxh" {
		t.Fatalf("cursor paste: input=%q query=%q", m.input.Value(), m.listSearchQuery)
	}
	// repo pane uses the same field and query
	m = starLit(t, threeListsSvc(), 120, 30)
	next, _ = m.Update(specialKey(tea.KeyRight))
	m = next.(model)
	next, _ = m.Update(keyPress('/'))
	m = next.(model)
	next, _ = m.Update(keyPress('r'))
	m = next.(model)
	next, _ = m.Update(specialKey(tea.KeyLeft))
	m = next.(model)
	next, _ = m.Update(tea.PasteMsg{Content: "b"})
	m = next.(model)
	if m.input.Value() != "br" || m.repoSearchQuery != "br" {
		t.Fatalf("repo paste: input=%q query=%q", m.input.Value(), m.repoSearchQuery)
	}
}

func TestRepoSearchClearsKeepingSelection(t *testing.T) {
	svc := threeListsSvc()
	svc.repos[0].NameWithOwner = "owner/zz-repo"
	m := starLit(t, svc, 120, 30)
	next, _ := m.Update(specialKey(tea.KeyRight))
	m = next.(model)
	next, _ = m.Update(keyPress('/'))
	m = next.(model)
	next, _ = m.Update(keyPress('a'))
	m = next.(model)
	if len(m.displayedRepos) != 1 || m.displayedRepos[0].NameWithOwner != "owner/a-repo" {
		t.Fatalf("filtered repos = %+v", m.displayedRepos)
	}
	next, _ = m.Update(specialKey(tea.KeyEscape))
	m = next.(model)
	if len(m.displayedRepos) != 2 {
		t.Fatalf("clear did not restore repos: %d", len(m.displayedRepos))
	}
	if got := m.displayedRepos[m.repoCursor].NameWithOwner; got != "owner/a-repo" {
		t.Errorf("clearing search selected %q, want owner/a-repo", got)
	}
}

func TestListSearchClearsKeepingSelected(t *testing.T) {
	m := starLit(t, threeListsSvc(), 120, 30)
	next, _ := m.Update(keyPress('/'))
	m = next.(model)
	for _, r := range "alph" {
		next, _ = m.Update(keyPress(r))
		m = next.(model)
	}
	if len(m.displayedLists) != 1 || m.displayedLists[0].Name != "Alpha" {
		t.Fatalf("filtered lists = %+v", m.displayedLists)
	}
	next, _ = m.Update(specialKey(tea.KeyEscape))
	m = next.(model)
	if len(m.displayedLists) != 4 {
		t.Fatalf("clear did not restore lists: %d", len(m.displayedLists))
	}
	if got := m.displayedLists[m.listCursor].Name; got != "Alpha" {
		t.Errorf("clearing search selected %q, want Alpha", got)
	}
}

func TestDialogClickInsideDoesNotClose(t *testing.T) {
	m := starLit(t, threeListsSvc(), 120, 30)
	next, _ := m.Update(ctrlKey('d'))
	m = next.(model)
	if m.modal == nil {
		t.Fatal("ctrl+d should open confirm")
	}
	zone, ok := m.frame().Find("dialog")
	if !ok {
		t.Fatal("no dialog zone")
	}
	next, _ = m.Update(
		tea.MouseClickMsg{X: zone.Min.X + zone.Dx()/2, Y: zone.Min.Y + zone.Dy()/2, Button: tea.MouseLeft},
	)
	m = next.(model)
	if m.modal == nil {
		t.Fatal("click inside dialog closed it")
	}
	next, _ = m.Update(specialKey(tea.KeyEscape))
	m = next.(model)
	if m.modal != nil {
		t.Fatal("esc should close")
	}
}

func TestEmptyTextFitsReason(t *testing.T) {
	svc := &fakeService{lists: []domain.StarList{{ID: "L1", Name: "Empty", RepoCount: 0}}}
	m := starLit(t, svc, 120, 30)
	next, _ := m.Update(specialKey(tea.KeyRight))
	m = next.(model)
	if got := stripFrame(
		m.View().Content,
	); !strings.Contains(got, "No repositories in this list") ||
		!strings.Contains(got, "ctrl+r") {
		t.Errorf("empty list text missing reason:\n%s", got)
	}
	m = starLit(t, threeListsSvc(), 120, 30)
	next, _ = m.Update(keyPress('/'))
	m = next.(model)
	for _, r := range "zzz" {
		next, _ = m.Update(keyPress(r))
		m = next.(model)
	}
	if got := stripFrame(
		m.View().Content,
	); !strings.Contains(got, `No list matches "zzz"`) ||
		!strings.Contains(got, "esc") {
		t.Errorf("no-match text missing reason:\n%s", got)
	}
	errM := newModel(t.Context(), &fakeService{}, Options{Tick: noTick, Now: fixedTestNow, Colors: lightColors})
	errM.width, errM.height = 120, 30
	errM = updateWithMsg(errM, errMsg{err: errors.New("offline")})
	if got := stripFrame(
		errM.View().Content,
	); !strings.Contains(got, "Could not load lists") ||
		!strings.Contains(got, "offline") {
		t.Errorf("list error text missing reason:\n%s", got)
	}
}

func TestOpenRefusedAndNotStartedTwice(t *testing.T) {
	svc := threeListsSvc()
	svc.repos = []domain.Repository{{ID: "R1", NameWithOwner: "a/empty", URL: ""}}
	m := starLit(t, svc, 120, 30)
	next, _ := m.Update(specialKey(tea.KeyRight))
	m = next.(model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(model)
	if m.statusMsg == "" || !m.statusIsErr {
		t.Error("open with no URL shows nothing")
	}

	opened := 0
	valid := threeListsSvc()
	om := newModel(t.Context(), valid, Options{
		OpenBrowser: func(string) error { opened++; return nil },
		Tick:        noTick, Now: fixedTestNow, Colors: lightColors,
	})
	om.width, om.height = 120, 30
	om = updateWithMsg(om, listsLoadedMsg{lists: valid.lists})
	om = updateWithMsg(om, reposLoadedMsg{repos: valid.repos, listID: valid.lists[0].ID})
	om = updateWithMsg(om, specialKey(tea.KeyRight))
	next, cmd := om.Update(specialKey(tea.KeyEnter))
	om = next.(model)
	if cmd == nil || !strings.Contains(om.statusMsg, "Opening") {
		t.Fatalf("first open: cmd=%v status=%q", cmd, om.statusMsg)
	}
	next, cmd2 := om.Update(specialKey(tea.KeyEnter))
	om = next.(model)
	if cmd2 != nil || !strings.Contains(om.statusMsg, "already opening") || opened != 0 {
		t.Fatalf("second open: cmd=%v status=%q opened=%d", cmd2, om.statusMsg, opened)
	}
	om = updateWithMsg(om, cmd())
	if opened != 1 || om.opening || om.statusMsg != "" {
		t.Fatalf("done: opened=%d opening=%v status=%q", opened, om.opening, om.statusMsg)
	}
}

func TestLanguageLeftAlignedAndVisibilityCase(t *testing.T) {
	svc := &fakeService{
		lists: []domain.StarList{{ID: "L1", Name: "List", RepoCount: 1}},
		repos: []domain.Repository{
			{ID: "R1", NameWithOwner: "owner/repo", Language: "C#", StargazerCount: 5, URL: "https://example.com"},
		},
	}
	m := starLit(t, svc, 120, 30)
	lines := strings.Split(strings.TrimSuffix(stripFrame(m.View().Content), "\n"), "\n")
	header, row := lines[2], lines[4]
	if hi, ri := strings.Index(header, "Language"), strings.Index(row, "C#"); hi < 0 || hi != ri {
		t.Errorf("language header at %d, value at %d: %q / %q", hi, ri, header, row)
	}
	priv := renderListDetail(domain.StarList{Name: "L", IsPrivate: true, RepoCount: 1})
	pub := renderListDetail(domain.StarList{Name: "L", RepoCount: 1})
	if !strings.Contains(priv, "Private") || strings.Contains(priv, "private") {
		t.Errorf("private list detail case: %q", priv)
	}
	if !strings.Contains(pub, "Public") || strings.Contains(pub, "public") {
		t.Errorf("public list detail case: %q", pub)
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
		"stars-wide":  {"Search lists", "Unity", "Repositories", "Language", "Stars"},
		"stars-80":    {"Search lists", "Repositories"},
		"stars-40":    {"Search lists"},
		"search":      {"/ sh", "Shaders"},
		"sort-stars":  {"Stars \u25be"},
		"selection":   {"[x]"},
		"help":        {"Shortcuts", "help"},
		"remove-repo": {"Remove from List", "It stays starred"},
		"too-small":   {"Window too small (40x20 needed)"},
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
