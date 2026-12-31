package tui

import (
	"context"
	"flag"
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

	"github.com/maoyeedy/gh-extensions/internal/ui"
)

var updateGolden = flag.Bool("update", false, "update golden files")

var lightColors = ui.Colors{
	Profile: colorprofile.TrueColor,
	FG:      lipgloss.Color("#4c4f69"),
	BG:      lipgloss.Color("#eff1f5"),
}

type fixture struct {
	t   *testing.T
	m   model
	svc *fakeTUIService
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
	cmd := m.loadReposCmd()
	f := &fixture{t: t, m: m, svc: svc}
	f.process(cmd)
	f.process(f.m.ensureFocusedDetailCmd())
	return f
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

func (f *fixture) click(id string) {
	f.t.Helper()
	r := f.zone(id)
	f.send(tea.MouseClickMsg{X: r.Min.X + r.Dx()/2, Y: r.Min.Y, Button: tea.MouseLeft})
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
		t.Fatalf("read golden %s (run go test ./gh-repos/internal/tui -update): %v", name, err)
	}
	if got != string(want) {
		t.Fatalf("golden %s mismatch\\n got:\\n%s\\nwant:\\n%s", name, got, want)
	}
}
