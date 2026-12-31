package ui

import (
	"image/color"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

var palettes = map[string][2]string{
	"latte":           {"#4c4f69", "#eff1f5"},
	"mocha":           {"#cdd6f4", "#1e1e2e"},
	"campbell":        {"#cccccc", "#0c0c0c"},
	"solarized light": {"#657b83", "#fdf6e3"},
	"solarized dark":  {"#839496", "#002b36"},
	"white":           {"#000000", "#ffffff"},
	"black":           {"#ffffff", "#000000"},
}

func themeOf(name string) Theme {
	p := palettes[name]
	return NewTheme(lipgloss.Color(p[0]), lipgloss.Color(p[1]), colorprofile.TrueColor, false)
}

func TestSecondaryTextStaysReadable(t *testing.T) {
	for name := range palettes {
		th := themeOf(name)
		for surface, bg := range map[string]color.Color{"page": None, "surface": th.Surface, "control": th.Control} {
			on := bg
			if on == None {
				on = th.bg
			}
			muted := th.Muted(bg).GetForeground()
			got, text := contrast(muted, on), contrast(th.fg, on)
			// A palette whose own text is below 4.5 keeps that text colour.
			if got < min(4.5, text)-0.05 {
				t.Errorf("%s on %s: contrast %.2f, text has %.2f", name, surface, got, text)
			}
			if got > text+0.01 {
				t.Errorf("%s on %s: secondary text is stronger than body text", name, surface)
			}
		}
	}
}

func TestSurfacesStepAwayFromTheBackground(t *testing.T) {
	for name := range palettes {
		th := themeOf(name)
		surface, control := contrast(th.Surface, th.bg), contrast(th.Control, th.bg)
		if surface <= 1.03 || control <= surface {
			t.Errorf("%s: surface %.2f, control %.2f", name, surface, control)
		}
	}
}

func TestNoFaint(t *testing.T) {
	th := themeOf("latte")
	for _, s := range []string{
		th.Muted(None).Render("a"), th.Button("a", Disabled, false, None), th.Tab("a", "1", false, false), th.Field(20, "/", "1", false),
	} {
		if strings.Contains(s, "\x1b[2m") || strings.Contains(s, "\x1b[2;") {
			t.Errorf("faint in %q", s)
		}
	}
}

func TestPartsWithoutColours(t *testing.T) {
	th := NewTheme(nil, nil, colorprofile.ASCII, true)
	for want, got := range map[string]string{
		"[Open]":     th.Button("Open", Secondary, false, None),
		" Open ":     th.Button("Open", Disabled, false, None),
		"[/       ]": th.Field(10, "/", "", false),
	} {
		if ansi.Strip(got) != want {
			t.Errorf("got %q, want %q", ansi.Strip(got), want)
		}
	}
	if s := th.Button("Open", Primary, false, None); !strings.Contains(s, "7") {
		t.Errorf("the default button needs reverse video, got %q", s)
	}
}

func TestLineCutsAtTheNextSegment(t *testing.T) {
	st := lipgloss.NewStyle()
	got := Line(12, st, Seg{X: 1, Text: "abcdefgh", Style: st}, Seg{X: 6, Text: "\u9879\u76ee", Style: st})
	if want := " ab... \u9879\u76ee  "; ansi.StringWidth(got) != 12 || !strings.HasPrefix(got, " ab...\u9879") {
		t.Errorf("got %q (%d cells), like %q", got, ansi.StringWidth(got), want)
	}
}

func TestMenuStaysOnScreen(t *testing.T) {
	items := []MenuItem{{ID: "a", Label: "Alpha", Key: "a"}, {}, {ID: "b", Label: "Beta", Disabled: true}, {ID: "c", Label: "Gamma"}}
	for _, at := range [][2]int{{0, 0}, {39, 19}, {200, 5}, {10, 14}} {
		m := NewMenu(items, at[0], at[1], 40, 20)
		if m.rect.Min.X < 0 || m.rect.Min.Y < 0 || m.rect.Max.X > 40 || m.rect.Max.Y > 20 {
			t.Errorf("at %v: %v", at, m.rect)
		}
		if at[1] < 20 && at[1] >= m.rect.Min.Y && at[1] < m.rect.Max.Y {
			t.Errorf("at %v: the menu covers its own row: %v", at, m.rect)
		}
	}
	m := NewMenu(items, 0, 0, 40, 20)
	m.Move(1)
	if m.Selected() != "c" {
		t.Errorf("moving skips separators and disabled items, got %q", m.Selected())
	}
	m.Move(1)
	if m.Selected() != "c" || m.Select("b") {
		t.Error("the selection must stop at the end and never land on a disabled item")
	}
}

func TestRecedeClearsZones(t *testing.T) {
	f := NewFrame(10, 2)
	f.Zone("x", 0, 0, "hello")
	if f.Hit(1, 0) != "x" {
		t.Fatal("zone not found")
	}
	f.Recede(themeOf("mocha"))
	if f.Hit(1, 0) != "" || !strings.HasPrefix(ansi.Strip(f.String()), "hello") {
		t.Errorf("receded frame: hit %q, text %q", f.Hit(1, 0), ansi.Strip(f.String()))
	}
}

func TestColorsAreReadyWhenKnownOrWaitedFor(t *testing.T) {
	var c Colors
	if c.Ready() || c.Ask() == nil {
		t.Fatal("unknown colours must be asked for")
	}
	c.Handle(tea.ForegroundColorMsg{Color: lipgloss.Color("#4c4f69")})
	if c.Ready() {
		t.Fatal("ready with only one of the two colours")
	}
	c.Handle(tea.BackgroundColorMsg{Color: lipgloss.Color("#eff1f5")})
	if !c.Ready() || !(Colors{NoColor: true}).Ready() {
		t.Fatal("not ready with both colours known or none wanted")
	}
	var silent Colors
	if silent.Handle(tea.KeyPressMsg{}) || !silent.Handle(ColorsTimeoutMsg{}) || !silent.Ready() {
		t.Fatal("a silent terminal must end the wait")
	}
}

func TestTruncateStartKeepsTheEnd(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		w        int
	}{{"~/a/long/path", "~/a/long/path", 13}, {"~/a/long/path", "...ng/path", 10}, {"abcdef", "ab", 2}} {
		if got := TruncateStart(tc.in, tc.w); got != tc.want {
			t.Errorf("%q in %d cells: %q, want %q", tc.in, tc.w, got, tc.want)
		}
	}
}

func TestFooterNeverDropsTheMessage(t *testing.T) {
	th := themeOf("latte")
	for _, w := range []int{40, 60, 120} {
		f := NewFrame(w, 3)
		f.Footer(th, []Hint{{"a", "enter", "open"}, {"", "x", ""}, {"b", "/", "search"}, {"c", "?", "help"}}, "Could not open: no browser", true)
		row := ansi.Strip(strings.Split(f.String(), "\n")[2])
		if !strings.Contains(row, "no browser") || strings.Contains(row, "x ") {
			t.Errorf("%d cells: %q", w, row)
		}
	}
}

func TestConfirmWrapsALongNameAndSaysWhyItFailed(t *testing.T) {
	th := themeOf("latte")
	f := NewFrame(60, 24)
	c := Confirm{Title: "Delete \"" + strings.Repeat("long-", 24) + "end.md\" (0123456789abcdef)?", Lines: []string{"It cannot be restored."}, Action: "Delete", Failed: "Could not delete: offline"}
	c.Draw(f, th)
	got := ansi.Strip(f.String())
	for _, want := range []string{"0123456789abcdef)?", "It cannot be restored.", "Could not delete: offline", "Cancel"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if c.Working = "Deleting..."; c.Key("y") != Undecided || c.Click("dialog:yes") != Undecided {
		t.Error("answered while it was working")
	}
}

func TestHelpFitsASmallWindow(t *testing.T) {
	th := themeOf("latte")
	group := make([]Hint, 9)
	for i := range group {
		group[i] = Hint{Key: string(rune('a' + i)), Word: "Some action " + string(rune('a'+i))}
	}
	f := NewFrame(80, 24)
	f.Help(th, [][]Hint{group, group, group[:2]}, "A note.")
	got := ansi.Strip(f.String())
	if strings.Count(got, "Some action b") != 3 {
		t.Errorf("lines are missing:\n%s", got)
	}
}

func TestLayoutLinesUp(t *testing.T) {
	if FieldX+FieldText != TextX {
		t.Error("the search text and the names start on different columns")
	}
	for w := MinWidth; w < 200; w++ {
		l := LayoutSpec{W: w, H: 24, HeaderY: 2, ListShare: PreviewFirst, BelowRows: 7}.Layout()
		if l.TooSmall || l.Rows < 3 || l.Detail.Dx() < 30 || l.Detail.Max.X > w {
			t.Fatalf("%d: %+v", w, l)
		}
	}
}
