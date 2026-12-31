package tuikit

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/maoyeedy/gh-extensions/internal/ui"
)

func testTheme() ui.Theme {
	return ui.NewTheme(lipgloss.Color("#4c4f69"), lipgloss.Color("#eff1f5"), colorprofile.TrueColor, false)
}

func sameColor(s uv.Style, want interface{ RGBA() (r, g, b, a uint32) }) bool {
	if s.Bg == nil || want == nil {
		return false
	}
	r, g, b, _ := s.Bg.RGBA()
	wr, wg, wb, _ := want.RGBA()
	return r == wr && g == wg && b == wb
}

func TestTruncate(t *testing.T) {
	for _, tc := range []struct {
		s    string
		w    int
		want string
	}{
		{"hello", 5, "hello"},
		{"hello world", 8, "hello..."},
		{"hello", 2, "he"},
		{"hello", 0, ""},
	} {
		if got := Truncate(tc.s, tc.w); got != tc.want {
			t.Errorf("Truncate(%q,%d)=%q, want %q", tc.s, tc.w, got, tc.want)
		}
	}
	if got := TruncateStart("/long/path/file.go", 12); got != "...h/file.go" {
		t.Errorf("TruncateStart = %q", got)
	}
}

func TestDrawFooterHintsAndHelp(t *testing.T) {
	th := testTheme()
	f := ui.NewFrame(80, 10)
	b := NewBinding([]string{"?"}, "?", "help", "toggle help")
	q := NewBinding([]string{"ctrl+q"}, "ctrl+q", "quit", "quit")
	s := NewBinding([]string{"/"}, "/", "search", "search")
	DrawFooter(f, th, []Binding{s}, "", false, b)
	view := ansi.Strip(f.String())
	if !strings.Contains(view, "/ search") || !strings.Contains(view, "? help") {
		t.Errorf("footer = %q", view)
	}
	if strings.Index(view, "/ search") > strings.Index(view, "? help") {
		t.Errorf("help should be the last hint: %q", view)
	}
	// every cell of the footer row carries the surface background
	c := lipgloss.NewCanvas(80, 10).Compose(lipgloss.NewLayer(f.String()))
	for x := range 80 {
		st := c.CellAt(x, 9).Style
		if st.Bg == nil || !sameColor(st, th.Surface) {
			t.Fatalf("footer cell %d missing Surface background: %v", x, st.Bg)
		}
	}
	// a message sits at the right end and does not cover hints
	f2 := ui.NewFrame(80, 10)
	DrawFooter(f2, th, []Binding{s}, "Copied URL.", false, b)
	msg := ansi.Strip(f2.String())
	if !strings.Contains(msg, "/ search") ||
		!strings.HasSuffix(strings.TrimRight(strings.Split(msg, "\n")[9], " "), "Copied URL.") {
		t.Errorf("message footer = %q", msg)
	}
	// a hint with an empty word is not drawn
	empty := NewBinding([]string{"x"}, "x", "", "does nothing")
	f3 := ui.NewFrame(80, 10)
	DrawFooter(f3, th, []Binding{empty}, "", false, b)
	if got := ansi.Strip(
		f3.String(),
	); strings.Contains(got, "does nothing") ||
		strings.Contains(got, "x ") && !strings.Contains(got, "? help") {
		t.Errorf("empty word hint drawn: %q", got)
	}
	_ = q
}

func TestDrawHeaderSortZones(t *testing.T) {
	th := testTheme()
	f := ui.NewFrame(40, 4)
	cols := []Column{
		{ID: 1, Title: "Gist", X: 2, W: 20},
		{ID: 2, Title: "Updated", X: 29, W: 10, Right: true},
	}
	DrawHeader(f, th, 0, 0, 40, cols, 2, true)
	if h := f.Hit(33, 0); h != "sort:2" {
		t.Errorf("sort zone = %q", h)
	}
	if got := ansi.Strip(f.String()); !strings.Contains(got, "Updated \u25be") {
		t.Errorf("header = %q", got)
	}
}

func TestPanelConfirmKey(t *testing.T) {
	p := Panel{Primary: "Delete", Second: "Cancel"}
	if got := p.ConfirmKey(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter})); got != "cancel" {
		t.Errorf("enter with Cancel default = %q", got)
	}
	if got := p.ConfirmKey(tea.KeyPressMsg(tea.Key{Code: 'y', Text: "y"})); got != "confirm" {
		t.Errorf("y = %q", got)
	}
	if got := p.ConfirmKey(tea.KeyPressMsg(tea.Key{Code: tea.KeyTab})); got != "" || !p.Focus {
		t.Errorf("tab should switch focus, got %q focus=%v", got, p.Focus)
	}
	if got := p.ConfirmKey(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter})); got != "confirm" {
		t.Errorf("enter with Delete default = %q", got)
	}
}

func TestHeaderIsBoldAndSortedColumnHasArrow(t *testing.T) {
	th := testTheme()
	f := ui.NewFrame(40, 4)
	cols := []Column{
		{ID: 1, Title: "Name", X: 2, W: 20},
		{ID: 2, Title: "Stars", X: 29, W: 9, Right: true},
	}
	DrawHeader(f, th, 0, 0, 40, cols, 2, true)
	if got := ansi.Strip(f.String()); !strings.Contains(got, "Stars \u25be") {
		t.Fatalf("sorted column arrow missing: %q", got)
	}
	c := lipgloss.NewCanvas(40, 4).Compose(lipgloss.NewLayer(f.String()))
	if c.CellAt(2, 0).Style.Attrs&uv.AttrBold == 0 {
		t.Error("header is not bold")
	}
	if c.CellAt(29, 0).Style.Attrs&uv.AttrBold == 0 {
		t.Error("sorted header is not bold")
	}
}

func TestNarrowFooterKeepsMessageAndDropsHintsWhole(t *testing.T) {
	th := testTheme()
	f := ui.NewFrame(24, 4)
	b := NewBinding([]string{"?"}, "?", "help", "toggle help")
	s := NewBinding([]string{"/"}, "/", "search", "search")
	DrawFooter(f, th, []Binding{s}, "Could not open browser", true, b)
	line := ansi.Strip(strings.Split(f.String(), "\n")[3])
	if !strings.Contains(line, "Could not open br") {
		t.Errorf("message dropped: %q", line)
	}
	if strings.Contains(line, "search") {
		t.Errorf("hint cut or kept next to message: %q", line)
	}
}

func TestTruncateGraphemeAndPadding(t *testing.T) {
	cases := []struct {
		s    string
		w    int
		want string
	}{
		{"\u4f60\u597d\u4e16\u754c", 5, "\u4f60..."},
		{"e\u0301abcdef", 5, "e\u0301a..."},
	}
	for _, tc := range cases {
		if got := Truncate(tc.s, tc.w); got != tc.want || ui.Width(got) > tc.w {
			t.Errorf("Truncate(%q,%d)=%q want %q", tc.s, tc.w, got, tc.want)
		}
	}
	starts := []struct {
		s    string
		w    int
		want string
	}{
		{"/long/path/file.go", 12, "...h/file.go"},
		{"\u4f60\u597d\u4e16\u754c", 5, "...\u754c"},
		{"xyzabe\u0301cd", 6, "...e\u0301cd"},
		{"a\u4f60b\u597dc", 6, "...\u597dc"},
	}
	for _, tc := range starts {
		got := TruncateStart(tc.s, tc.w)
		if got != tc.want || ui.Width(got) > tc.w {
			t.Errorf("TruncateStart(%q,%d)=%q want %q", tc.s, tc.w, got, tc.want)
		}
	}
	if got := PadRight("abc", 5); got != "abc  " {
		t.Errorf("PadRight = %q", got)
	}
	if got := PadLeft("abc", 5); got != "  abc" {
		t.Errorf("PadLeft = %q", got)
	}
	if got := TruncateCodeLine("\x1b[31mabcdef\x1b[0m", 4); ui.Width(got) != 4 {
		t.Errorf("TruncateCodeLine width = %d (%q)", ui.Width(got), got)
	}
}

func TestPasteLineStripANSIAndToastDuration(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"single line", "abc", "abc"},
		{"first line only", "one\r\ntwo", "one"},
		{"leading newline", "\n\none\n", "one"},
		{"escape sequence", "\x1b[31mred\x1b[0m", "red"},
		{"control characters", "a\tb\x00c", "a bc"},
		{"CJK", "\u4e2d\u6587", "\u4e2d\u6587"},
		{"only newlines", "\r\n", ""},
	}
	for _, tt := range cases {
		if got := PasteLine(tt.in); got != tt.want {
			t.Errorf("PasteLine(%q)=%q want %q", tt.in, got, tt.want)
		}
	}
	if got := StripANSI("\x1b[31mred\x1b[0m ok"); got != "red ok" {
		t.Errorf("StripANSI = %q", got)
	}
	if ToastDuration(false) != 3*time.Second || ToastDuration(true) != 8*time.Second {
		t.Errorf("ToastDuration = %v/%v", ToastDuration(false), ToastDuration(true))
	}
}

func TestFooterZonesWithAndWithoutID(t *testing.T) {
	th := testTheme()
	f := ui.NewFrame(80, 10)
	plain := NewBinding([]string{"/"}, "/", "search", "search")
	withID := NewBinding([]string{"enter"}, "enter", "open", "open").WithID("open")
	help := NewBinding([]string{"?"}, "?", "help", "help")
	DrawFooter(f, th, []Binding{plain, withID}, "", false, help)
	got := map[string]bool{}
	for x := range 80 {
		if z := f.Hit(x, 9); z != "" {
			got[z] = true
		}
	}
	for _, want := range []string{"cmd:/", "cmd:open", "cmd:?"} {
		if !got[want] {
			t.Errorf("missing footer zone %q in %v", want, got)
		}
	}
}

func TestDrawHelpListsAllGroupsAndCloseRow(t *testing.T) {
	th := testTheme()
	f := ui.NewFrame(80, 30)
	groups := []HelpGroup{
		{Title: "Global", Bindings: []Binding{
			NewBinding([]string{"/"}, "/", "search", "search gists"),
			NewBinding([]string{"?"}, "?", "help", "show shortcuts"),
		}},
		{Title: "Gist", Bindings: []Binding{
			NewBinding([]string{"enter"}, "enter", "open", "open in browser"),
		}},
	}
	DrawHelp(f, th, groups, "?/esc")
	view := ansi.Strip(f.String())
	for _, want := range []string{"Shortcuts", "Global", "search gists", "Gist", "open in browser", "close"} {
		if !strings.Contains(view, want) {
			t.Errorf("help missing %q:\n%s", want, view)
		}
	}
	for line := range strings.SplitSeq(view, "\n") {
		if strings.Contains(line, "close") && strings.Contains(line, "open in browser") {
			t.Errorf("close row overlaps a help line: %q", line)
		}
	}
}
