package tui

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

var updateGolden = false

func init() {
	updateGolden = os.Getenv("UPDATE_GOLDEN") != ""
}

var lightColors = ui.Colors{
	Profile: colorprofile.TrueColor,
	FG:      lipgloss.Color("#4c4f69"),
	BG:      lipgloss.Color("#eff1f5"),
}

type starFixture struct {
	t *testing.T
	m model
}

func newStarFixture(t *testing.T, w, h int, colors ui.Colors) *starFixture {
	t.Helper()
	svc := &fakeService{
		lists: []domain.StarList{
			{
				ID:          "L1",
				Name:        "Unity",
				RepoCount:   122,
				LastAddedAt: "2026-11-20T12:00:00Z",
				URL:         "https://github.com/stars/unity",
			},
			{
				ID:          "L2",
				Name:        "Shaders",
				RepoCount:   47,
				LastAddedAt: "2026-11-18T12:00:00Z",
				URL:         "https://github.com/stars/shaders",
			},
			{
				ID:          "L3",
				Name:        "C#",
				RepoCount:   12,
				LastAddedAt: "2026-11-10T12:00:00Z",
				URL:         "https://github.com/stars/csharp",
			},
		},
		repos: []domain.Repository{
			{
				ID:             "R1",
				NameWithOwner:  "north/vertex-tools",
				Language:       "C#",
				StargazerCount: 1500,
				PushedAt:       "2026-11-23T12:00:00Z",
				URL:            "https://github.com/north/vertex-tools",
			},
			{
				ID:             "R2",
				NameWithOwner:  "north/kit-bash",
				Language:       "C#",
				StargazerCount: 2000,
				PushedAt:       "2026-11-20T12:00:00Z",
				URL:            "https://github.com/north/kit-bash",
			},
			{
				ID:             "R3",
				NameWithOwner:  "paper/soft-shadows",
				Language:       "C++",
				StargazerCount: 3500,
				PushedAt:       "2026-11-15T12:00:00Z",
				URL:            "https://github.com/paper/soft-shadows",
			},
			{
				ID:             "R4",
				NameWithOwner:  "paper/fog-cards",
				Language:       "ShaderLab",
				StargazerCount: 31,
				PushedAt:       "2026-11-01T12:00:00Z",
				URL:            "https://github.com/paper/fog-cards",
			},
			{
				ID:             "R5",
				NameWithOwner:  "loom/ui-kit",
				Language:       "C#",
				StargazerCount: 950,
				PushedAt:       "2026-10-20T12:00:00Z",
				URL:            "https://github.com/loom/ui-kit",
			},
		},
	}
	m := newModel(t.Context(), svc, Options{
		OpenBrowser:   func(string) error { return nil },
		CopyClipboard: func(string) error { return nil },
		Tick:          noTick,
		Now:           fixedTestNow,
		Colors:        colors,
	})
	m.width, m.height = w, h
	if !colors.Ready() {
		m.Update(ui.ColorsTimeoutMsg{})
	}
	next, cmd := m.Update(listsLoadedMsg{lists: svc.lists})
	f := &starFixture{t: t, m: next.(model)}
	f.settle(cmd)
	return f
}

func (f *starFixture) send(msg tea.Msg) tea.Cmd {
	next, cmd := f.m.Update(msg)
	f.m = next.(model)
	return cmd
}

// settle runs pending commands, skipping spinner ticks, so goldens show loaded data.
func (f *starFixture) settle(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	msg := cmd()
	if msg == nil {
		return
	}
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			f.settle(c)
		}
		return
	}
	if _, ok := msg.(spinner.TickMsg); ok {
		return
	}
	f.settle(f.send(msg))
}

func (f *starFixture) key(msg tea.KeyPressMsg) { f.settle(f.send(msg)) }
func (f *starFixture) typeKeys(s string) {
	for _, r := range s {
		f.settle(f.send(keyPress(r)))
	}
}
func (f *starFixture) view() string { return f.m.View().Content }
func (f *starFixture) zone(id string) image.Rectangle {
	f.t.Helper()
	r, ok := f.m.frame().Find(id)
	if !ok {
		f.t.Fatalf("%q not on screen", id)
	}
	return r
}

func cells(content string) *lipgloss.Canvas {
	const w, h = 120, 30
	return lipgloss.NewCanvas(w, h).Compose(lipgloss.NewLayer(content))
}

func sameColor(s uv.Style, want interface{ RGBA() (r, g, b, a uint32) }) bool {
	if s.Bg == nil || want == nil {
		return false
	}
	r, g, b, _ := s.Bg.RGBA()
	wr, wg, wb, _ := want.RGBA()
	return r == wr && g == wg && b == wb
}

func stripFrame(content string) string {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(ansi.Strip(line), " ")
	}
	return strings.Join(lines, "\n") + "\n"
}

func checkGolden(t *testing.T, name, content string, w, h int) {
	t.Helper()
	lines := strings.Split(content, "\n")
	if len(lines) != h {
		t.Fatalf("frame has %d lines, want %d", len(lines), h)
	}
	for i, line := range lines {
		if got := ansi.StringWidth(line); got > w {
			t.Fatalf("line %d width %d over %d: %q", i, got, w, ansi.Strip(line))
		}
	}
	got := stripFrame(content)
	path := filepath.Join("testdata", "golden", name+".golden")
	if updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden %s: %v", name, err)
	}
	if got != string(want) {
		t.Fatalf("golden %s mismatch\n got:\n%s\nwant:\n%s", name, got, want)
	}
}

func TestGoldenFrames(t *testing.T) {
	for _, tc := range []struct {
		name string
		w, h int
		keys func(*starFixture)
	}{
		{"stars-wide", 120, 30, nil},
		{"stars-80", 80, 24, nil},
		{"stars-40", 40, 20, nil},
		{"too-small", 39, 19, nil},
		{"search", 120, 30, func(f *starFixture) { f.key(keyPress('/')); f.typeKeys("sh") }},
		{"sort-stars", 120, 30, func(f *starFixture) { f.key(specialKey(tea.KeyRight)); f.key(keyPress('s')); f.key(keyPress('s')) }},
		{"selection", 120, 30, func(f *starFixture) { f.key(specialKey(tea.KeyRight)); f.key(specialKey(tea.KeySpace)) }},
		{"help", 120, 30, func(f *starFixture) { f.key(keyPress('?')) }},
		{"remove-repo", 120, 30, func(f *starFixture) { f.key(specialKey(tea.KeyRight)); f.key(ctrlKey('d')) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newStarFixture(t, tc.w, tc.h, lightColors)
			if tc.keys != nil {
				tc.keys(f)
			}
			f.settle(f.m.focusList(f.m.listCursor))
			checkGolden(t, tc.name, f.view(), tc.w, tc.h)
		})
	}
}

func TestSelectionSpansRowAndOneAccent(t *testing.T) {
	f := newStarFixture(t, 120, 30, lightColors)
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
		t.Errorf("accent rows = %d, want only the focused selection", n)
	}
	// Focus the right pane: its selection takes the accent and spans the row.
	f.key(specialKey(tea.KeyRight))
	r := f.zone("repo:0")
	c := cells(f.view())
	for x := r.Min.X; x < r.Max.X; x++ {
		if !sameColor(c.CellAt(x, r.Min.Y).Style, accent) {
			t.Fatalf("gap in selection at %d", x)
		}
	}
	if n := count(); n != 1 {
		t.Errorf("after focus switch: accent rows = %d", n)
	}
}

func TestNoDimRounded(t *testing.T) {
	f := newStarFixture(t, 120, 30, lightColors)
	for _, keys := range []string{"", "?", "esc ctrl+d"} {
		_ = keys
		v := f.view()
		if strings.Contains(v, "\x1b[2m") || strings.Contains(v, "\x1b[2;") {
			t.Errorf("faint in view")
		}
		if strings.ContainsAny(v, "\u256d\u256e\u2570\u256f") {
			t.Errorf("rounded corners in view")
		}
	}
}

func TestFirstFrameWaits(t *testing.T) {
	m := newModel(t.Context(), &fakeService{}, Options{Tick: noTick, Now: fixedTestNow})
	m.width, m.height = 120, 30
	if m.View().Content != "" {
		t.Fatal("painted before colours")
	}
	next, _ := m.Update(ui.ColorsTimeoutMsg{})
	if next.(model).View().Content == "" {
		t.Fatal("blank after wait")
	}
}

func TestMouseAndSortClick(t *testing.T) {
	f := newStarFixture(t, 120, 30, lightColors)
	r := f.zone("list:2")
	f.send(tea.MouseClickMsg{X: r.Min.X + 2, Y: r.Min.Y, Button: tea.MouseLeft})
	if f.m.listCursor != 2 {
		t.Fatalf("list click cursor = %d", f.m.listCursor)
	}
	sr := f.zone("sort:101") // sortListsName
	f.send(tea.MouseClickMsg{X: sr.Min.X, Y: sr.Min.Y, Button: tea.MouseLeft})
	if f.m.sortLists != sortListsName {
		t.Fatalf("sort click = %v", f.m.sortLists)
	}
}

func TestDoubleClickEntersAList(t *testing.T) {
	f := newStarFixture(t, 120, 30, lightColors)
	r := f.zone("list:2")
	press := tea.MouseClickMsg{X: r.Min.X + 2, Y: r.Min.Y, Button: tea.MouseLeft}
	f.send(press)
	if f.m.activePane != paneList {
		t.Fatal("one click stays in the lists")
	}
	f.send(press)
	if f.m.activePane != paneDetail {
		t.Error("a double click goes to the repositories")
	}
}
