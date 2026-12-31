package tui

import (
	"context"
	"flag"
	"image"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

var updateGolden = flag.Bool("update", false, "update golden files")

func stripANSI(s string) string { return ansi.Strip(s) }

var lightColors = ui.Colors{
	Profile: colorprofile.TrueColor,
	FG:      lipgloss.Color("#4c4f69"),
	BG:      lipgloss.Color("#eff1f5"),
}

type fakeTUIService struct {
	mu          sync.Mutex
	gists       []domain.GistRow
	details     map[string]domain.GistRow
	listErr     error
	getErr      error
	deleteErrs  map[string]error
	deleted     []string
	listCalls   int
	getCalls    []string
	invalidated int
}

func (f *fakeTUIService) ListGists(_ context.Context) ([]domain.GistRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listCalls++
	if f.listErr != nil {
		return nil, f.listErr
	}
	out := make([]domain.GistRow, len(f.gists))
	copy(out, f.gists)
	return out, nil
}

func (f *fakeTUIService) GetGist(_ context.Context, id string) (domain.GistRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.getCalls = append(f.getCalls, id)
	if f.getErr != nil {
		return domain.GistRow{}, f.getErr
	}
	if d, ok := f.details[id]; ok {
		return d, nil
	}
	for _, g := range f.gists {
		if g.ID == id {
			return g, nil
		}
	}
	return domain.GistRow{}, &domain.NotFoundError{Resource: "gist", ID: id}
}

func (f *fakeTUIService) DeleteGist(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err, ok := f.deleteErrs[id]; ok {
		return err
	}
	f.deleted = append(f.deleted, id)
	var next []domain.GistRow
	for _, g := range f.gists {
		if g.ID != id {
			next = append(next, g)
		}
	}
	f.gists = next
	return nil
}

func (f *fakeTUIService) Invalidate() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.invalidated++
}

func sampleGistService() *fakeTUIService {
	now := time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)
	return &fakeTUIService{
		gists: []domain.GistRow{
			{
				ID: "g1", Description: "First multi-file gist", Public: true, FileCount: 2,
				PrimaryFilename: "alpha.go",
				Files: []domain.GistFile{
					{Filename: "alpha.go", Language: "Go", Size: 120},
					{Filename: "beta.md", Language: "Markdown", Size: 64},
				},
				UpdatedAt: now.Add(-2 * time.Hour), HTMLURL: "https://gist.github.com/g1",
			},
			{
				ID:              "g2",
				Description:     "Large secret gist",
				Public:          false,
				FileCount:       1,
				PrimaryFilename: "huge.txt",
				Files: []domain.GistFile{
					{Filename: "huge.txt", Language: "Text", Size: 2000000, Truncated: true},
				},
				UpdatedAt: now.Add(-48 * time.Hour),
				HTMLURL:   "https://gist.github.com/g2",
			},
			{
				ID: "g3", Description: "Third helper script", Public: true, FileCount: 1,
				PrimaryFilename: "run.sh",
				Files:           []domain.GistFile{{Filename: "run.sh", Language: "Shell", Size: 30}},
				UpdatedAt:       now.Add(-72 * time.Hour), HTMLURL: "https://gist.github.com/g3",
			},
		},
		details: map[string]domain.GistRow{
			"g1": {
				ID: "g1", Description: "First multi-file gist", Public: true, FileCount: 2,
				PrimaryFilename: "alpha.go",
				Files: []domain.GistFile{
					{
						Filename: "alpha.go",
						Language: "Go",
						Size:     120,
						Content:  "package main\n\nfunc main() {\n\tprintln(\"hi\")\n}\n",
					},
					{
						Filename: "beta.md",
						Language: "Markdown",
						Size:     64,
						Content:  "# Beta Notes\n\nSecond file content.\n",
					},
				},
				UpdatedAt: now.Add(-2 * time.Hour), HTMLURL: "https://gist.github.com/g1",
			},
			"g2": {
				ID:              "g2",
				Description:     "Large secret gist",
				Public:          false,
				FileCount:       1,
				PrimaryFilename: "huge.txt",
				Files: []domain.GistFile{
					{
						Filename:  "huge.txt",
						Language:  "Text",
						Size:      2000000,
						Truncated: true,
						Content:   "truncated head line 1\ntruncated head line 2\n",
					},
				},
				UpdatedAt: now.Add(-48 * time.Hour),
				HTMLURL:   "https://gist.github.com/g2",
			},
			"g3": {
				ID:              "g3",
				Description:     "Third helper script",
				Public:          true,
				FileCount:       1,
				PrimaryFilename: "run.sh",
				Files: []domain.GistFile{
					{Filename: "run.sh", Language: "Shell", Size: 30, Content: "#!/usr/bin/env bash\necho ok\n"},
				},
				UpdatedAt: now.Add(-72 * time.Hour),
				HTMLURL:   "https://gist.github.com/g3",
			},
		},
	}
}

func fixedTestNow() time.Time { return time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC) }

func noTick(time.Duration, func(time.Time) tea.Msg) tea.Cmd { return nil }

func newLoadedModel(tb testing.TB, svc *fakeTUIService, w, h int, opts ...func(*Options)) model {
	tb.Helper()
	o := Options{Now: fixedTestNow, Tick: noTick, Colors: ui.Colors{NoColor: true, Profile: colorprofile.ASCII}}
	for _, fn := range opts {
		fn(&o)
	}
	m := newModel(context.Background(), svc, o)
	m.w, m.h = w, h
	m.Update(ui.ColorsTimeoutMsg{})
	cmd := m.loadGistsCmd()
	m = drainLoadCmds(tb, m, cmd)
	return m
}

func newFixture(t *testing.T, svc *fakeTUIService, w, h int, colors ui.Colors) *fixture {
	t.Helper()
	cfg := colors
	if cfg.Profile == 0 && !cfg.NoColor {
		cfg = lightColors
	}
	m := newModel(context.Background(), svc, Options{Now: fixedTestNow, Tick: noTick, Colors: cfg})
	m.w, m.h = w, h
	if !cfg.Ready() {
		m.Update(ui.ColorsTimeoutMsg{})
	}
	cmd := m.loadGistsCmd()
	f := &fixture{t: t, m: m, svc: svc}
	f.process(cmd)
	f.process(f.m.ensureFocusedDetailCmd())
	return f
}

type fixture struct {
	t   *testing.T
	m   model
	svc *fakeTUIService
}

func (f *fixture) send(msg tea.Msg) tea.Cmd {
	nm, cmd := f.m.Update(msg)
	f.m = nm.(model)
	return cmd
}

func (f *fixture) process(cmd tea.Cmd) {
	for _, msg := range executeBatch(cmd) {
		if _, ok := msg.(spinner.TickMsg); ok {
			continue
		}
		next := f.send(msg)
		if next != nil {
			f.process(next)
		}
	}
}

func (f *fixture) resize(w, h int)         { f.send(tea.WindowSizeMsg{Width: w, Height: h}) }
func (f *fixture) key(name string) tea.Cmd { return f.send(keyMsg(name)) }
func (f *fixture) keys(names string) {
	for k := range strings.FieldsSeq(names) {
		f.process(f.key(k))
	}
}
func (f *fixture) view() string { return f.m.View().Content }

func (f *fixture) zone(id string) image.Rectangle {
	f.t.Helper()
	r, ok := f.m.frame().Find(id)
	if !ok {
		f.t.Fatalf("%q is not on screen", id)
	}
	return r
}

func cells(content string) *lipgloss.Canvas {
	return lipgloss.NewCanvas(120, 30).Compose(lipgloss.NewLayer(content))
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

func assertFrameSize(t *testing.T, content string, w, h int) {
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
}

func checkGolden(t *testing.T, name, content string, w, h int) {
	t.Helper()
	assertFrameSize(t, content, w, h)
	got := stripFrame(content)
	path := filepath.Join("testdata", "golden", name+".golden")
	if *updateGolden {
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
		t.Fatalf("read golden %s (run go test ./gh-gists/internal/tui -update): %v", name, err)
	}
	if got != string(want) {
		t.Fatalf("golden %s mismatch\n got:\n%s\nwant:\n%s", name, got, want)
	}
}

func updateWithMsg(tb testing.TB, m model, msg tea.Msg) model {
	tb.Helper()
	next, cmd := m.Update(msg)
	nm := next.(model)
	return drainLoadCmds(tb, nm, cmd)
}

func drainLoadCmds(tb testing.TB, m model, cmd tea.Cmd) model {
	tb.Helper()
	for _, msg := range executeBatch(cmd) {
		switch msg.(type) {
		case statusExpiredMsg, spinner.TickMsg:
			continue
		}
		next, nextCmd := m.Update(msg)
		m = next.(model)
		if nextCmd != nil {
			m = drainLoadCmds(tb, m, nextCmd)
		}
	}
	return m
}

func executeBatch(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if msg == nil {
		return nil
	}
	if batch, ok := msg.(tea.BatchMsg); ok {
		var results []tea.Msg
		for _, c := range batch {
			results = append(results, executeBatch(c)...)
		}
		return results
	}
	return []tea.Msg{msg}
}

func keyMsg(s string) tea.KeyPressMsg {
	switch s {
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "pgup":
		return tea.KeyPressMsg{Code: tea.KeyPgUp}
	case "pgdown":
		return tea.KeyPressMsg{Code: tea.KeyPgDown}
	case "home":
		return tea.KeyPressMsg{Code: tea.KeyHome}
	case "end":
		return tea.KeyPressMsg{Code: tea.KeyEnd}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "ctrl+y":
		return tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl}
	case "ctrl+d":
		return tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl}
	case "ctrl+r":
		return tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl}
	case "ctrl+q":
		return tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	default:
		runes := []rune(s)
		return tea.KeyPressMsg{Code: runes[0], Text: s}
	}
}

var _ = tuikit.Truncate
