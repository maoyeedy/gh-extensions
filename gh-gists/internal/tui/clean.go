package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func cleanSingleLine(s string) string {
	return strings.TrimSpace(ansi.Strip(strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(s)))
}
