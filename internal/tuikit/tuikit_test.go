package tuikit

import (
	"fmt"
	"strings"
	"testing"

	lipgloss "charm.land/lipgloss/v2"
)

func TestTruncateToWidth(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    string
		maxW int
		want string
	}{
		{"zero width", "hello", 0, ""},
		{"fits", "hello", 5, "hello"},
		{"tiny dots", "hello", 2, ".."},
		{"ellipsis", "hello world", 8, "hello..."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := TruncateToWidth(tc.s, tc.maxW); got != tc.want {
				t.Fatalf("TruncateToWidth(%q, %d) = %q, want %q", tc.s, tc.maxW, got, tc.want)
			}
		})
	}
}

func TestTruncateToWidthGraphemeSafe(t *testing.T) {
	t.Parallel()

	// Cuts must land on grapheme cluster boundaries (docs/tui/layout.md):
	// CJK, combining marks, and emoji are never severed.
	tests := []struct {
		name string
		s    string
		maxW int
		want string
	}{
		{"cjk keeps whole characters", "\u4f60\u597d\u4e16\u754c", 5, "\u4f60..."},
		{"cjk wide char over budget", "\u4f60\u597dxy", 3, "..."},
		{"combining mark stays attached", "e\u0301abcdef", 5, "e\u0301a..."},
		{"emoji modifier stays attached", "\U0001F44D\U0001F3FDwxyz", 5, "\U0001F44D\U0001F3FD..."},
		{"emoji modifier over budget", "\U0001F44D\U0001F3FDxy", 3, "..."},
		{
			"zwj sequence stays whole",
			"\U0001F468\u200D\U0001F469\u200D\U0001F467abcd",
			5,
			"\U0001F468\u200D\U0001F469\u200D\U0001F467...",
		},
		{"keycap never severed", "1\uFE0F\u20E3abc", 4, "..."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := TruncateToWidth(tc.s, tc.maxW)
			if got != tc.want {
				t.Fatalf("TruncateToWidth(%q, %d) = %q, want %q", tc.s, tc.maxW, got, tc.want)
			}
			if w := lipgloss.Width(got); w > tc.maxW {
				t.Fatalf("TruncateToWidth(%q, %d) = %q is %d cells, over budget", tc.s, tc.maxW, got, w)
			}
		})
	}
}

func TestStripANSI(t *testing.T) {
	t.Parallel()

	styled := StyleError.Render("boom") + " ok"
	if got := StripANSI(styled); got != "boom ok" {
		t.Fatalf("StripANSI() = %q, want %q", got, "boom ok")
	}
}

func TestFitSplitFooter(t *testing.T) {
	t.Parallel()

	left := []string{RenderHint("a", "first"), RenderHint("b", "second"), RenderHint("c", "third")}
	right := []string{RenderHint("?", "help"), RenderHint("ctrl+q", "quit")}

	wide := StripANSI(FitSplitFooter(left, right, 80))
	if !strings.HasPrefix(wide, "a first  b second  c third") ||
		!strings.HasSuffix(wide, "? help  ctrl+q quit") {
		t.Fatalf("wide footer mismatch: %q", wide)
	}

	tight := StripANSI(FitSplitFooter(left, right, 10))
	if len(tight) > 10 || !strings.HasSuffix(tight, "...") {
		t.Fatalf("tight footer should truncate right hints to width 10, got %q", tight)
	}
}

func TestRenderModalBoxCapsWidth(t *testing.T) {
	t.Parallel()

	var seenWidths []int
	box := StripANSI(RenderModalBox(40, func(innerW int) string {
		seenWidths = append(seenWidths, innerW)
		return fmt.Sprintf("w=%d:%s", innerW, strings.Repeat("x", 50))
	}))
	if len(seenWidths) != 2 || seenWidths[0] != 0 || seenWidths[1] != 26 {
		t.Fatalf("seenWidths = %v, want [0 26]", seenWidths)
	}
	if !strings.Contains(box, "w=26:") {
		t.Fatalf("expected second-pass render at clamped inner width, got:\n%s", box)
	}
}

func TestJoinPanesAndTooSmallView(t *testing.T) {
	t.Parallel()

	joined := StripANSI(JoinPanes("L1\nL2", "R1", 4, 2))
	want := "L1   " + PaneSeparatorGlyph + " R1\nL2   " + PaneSeparatorGlyph + " "
	if joined != want {
		t.Fatalf("JoinPanes() = %q, want %q", joined, want)
	}

	if _, small := TooSmallView(0, 0); small {
		t.Fatal("zero dimensions should not trigger TooSmallView")
	}
	notice, small := TooSmallView(MinTermWidth-1, MinTermHeight)
	if !small || !strings.Contains(StripANSI(notice), "terminal too small") {
		t.Fatalf("expected small notice, got small=%v %q", small, notice)
	}
}

func TestTruncateToWidthTail(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    string
		maxW int
		want string
	}{
		{"zero width", "hello", 0, ""},
		{"fits", "hello", 5, "hello"},
		{"tiny dots", "hello", 2, ".."},
		{"ellipsis only", "hello world", 3, "..."},
		{"keeps tail", "hello world", 8, "...world"},
		{"keeps exact tail", "abcdefghij", 6, "...hij"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := TruncateToWidthTail(tc.s, tc.maxW); got != tc.want {
				t.Fatalf("TruncateToWidthTail(%q, %d) = %q, want %q", tc.s, tc.maxW, got, tc.want)
			}
		})
	}
}

func TestTruncateToWidthTailGraphemeSafe(t *testing.T) {
	t.Parallel()

	// The cut lands on a grapheme cluster boundary at the LEFT edge of the
	// kept tail (docs/tui/layout.md): CJK, combining marks, and emoji are
	// never severed.
	tests := []struct {
		name string
		s    string
		maxW int
		want string
	}{
		{"cjk keeps whole characters", "\u4f60\u597d\u4e16\u754c", 5, "...\u754c"},
		{"cjk wide char over budget", "\u4f60\u597dxy", 3, "..."},
		{"combining mark stays attached", "xyzabe\u0301cd", 6, "...e\u0301cd"},
		{"emoji modifier stays attached", "xyzab\U0001F44D\U0001F3FDcd", 7, "...\U0001F44D\U0001F3FDcd"},
		{"keycap never severed", "xyzab1\uFE0F\u20E3", 5, "...1\uFE0F\u20E3"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := TruncateToWidthTail(tc.s, tc.maxW)
			if got != tc.want {
				t.Fatalf("TruncateToWidthTail(%q, %d) = %q, want %q", tc.s, tc.maxW, got, tc.want)
			}
			if w := lipgloss.Width(got); w > tc.maxW {
				t.Fatalf("TruncateToWidthTail(%q, %d) = %q is %d cells, over budget", tc.s, tc.maxW, got, w)
			}
		})
	}
}

func TestPasteLine(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, in, want string }{
		{"single line", "abc", "abc"},
		{"first line only", "one\r\ntwo", "one"},
		{"leading newline", "\n\none\n", "one"},
		{"escape sequence", "\x1b[31mred\x1b[0m", "red"},
		{"control characters", "a\tb\x00c", "a bc"},
		{"CJK", "\u4e2d\u6587", "\u4e2d\u6587"},
		{"only newlines", "\r\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := PasteLine(tt.in); got != tt.want {
				t.Fatalf("PasteLine(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
