package tuikit

import (
	"strings"
	"testing"

	lipgloss "charm.land/lipgloss/v2"
)

// Bench inputs keep this file ASCII: CJK and emoji arrive via escapes.
var (
	benchLongASCII = strings.Repeat("abcdefghij", 20)               // 200 cells
	benchLongCJK   = strings.Repeat("\u4f60\u597d\u4e16\u754c", 25) // 200 cells
	benchLongEmoji = strings.Repeat("\U0001F44D\U0001F3FD", 50)     // 100 cells
	benchStyled    = StyleError.Render("boom") + " " +
		StylePaneSubtitle.Render("ok") + " " + strings.Repeat("x", 180)
)

func BenchmarkTruncateToWidthASCII(b *testing.B) {
	for b.Loop() {
		TruncateToWidth(benchLongASCII, 80)
	}
}

func BenchmarkTruncateToWidthCJK(b *testing.B) {
	for b.Loop() {
		TruncateToWidth(benchLongCJK, 80)
	}
}

func BenchmarkTruncateToWidthEmoji(b *testing.B) {
	for b.Loop() {
		TruncateToWidth(benchLongEmoji, 80)
	}
}

func BenchmarkTruncateToWidthFits(b *testing.B) {
	for b.Loop() {
		TruncateToWidth(benchLongASCII, 500)
	}
}

func BenchmarkStripANSIPlain(b *testing.B) {
	for b.Loop() {
		StripANSI(benchLongASCII)
	}
}

func BenchmarkStripANSIStyled(b *testing.B) {
	for b.Loop() {
		StripANSI(benchStyled)
	}
}

func BenchmarkWidthStripANSI(b *testing.B) {
	for b.Loop() {
		lipgloss.Width(StripANSI(benchStyled))
	}
}

func BenchmarkWidthDirect(b *testing.B) {
	for b.Loop() {
		lipgloss.Width(benchStyled)
	}
}
