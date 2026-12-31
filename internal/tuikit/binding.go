// Package tuikit holds what the gh extensions share beyond the design kit in
// internal/ui: key bindings, paste sanitation, toast timing and the ANSI
// helpers the kit does not carry. It owns no colours or styles.
package tuikit

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/maoyeedy/gh-extensions/internal/ui"
)

// Binding associates keystrokes with a key name, a short footer word and a
// full description for help. Keys, buttons, footer and help all read this.
type Binding struct {
	keys    []string
	helpKey string
	footKey string
	id      string
	short   string
	help    string
}

// NewBinding builds a Binding.
func NewBinding(keys []string, helpKey, short, help string) Binding {
	return Binding{keys: keys, helpKey: helpKey, short: short, help: help}
}

// WithFootKey shows a shorter key in the footer while help keeps the full one.
func (b Binding) WithFootKey(k string) Binding {
	b.footKey = k
	return b
}

// WithWord shows another word in the footer, where the key does something else.
func (b Binding) WithWord(w string) Binding {
	b.short = w
	return b
}

// WithID sets the click zone id a footer hint answers to. Without one the
// zone keeps the key name it shows.
func (b Binding) WithID(id string) Binding {
	b.id = id
	return b
}

// ZoneID is the id a footer hint for b answers to.
func (b Binding) ZoneID() string {
	if b.id != "" {
		return b.id
	}
	return b.footerKey()
}

func (b Binding) footerKey() string {
	if b.footKey != "" {
		return b.footKey
	}
	return b.helpKey
}

// BindingHelp is the rendered help pair of a Binding.
type BindingHelp struct {
	Key   string
	Short string
	Desc  string
}

// HelpGroup is a titled group of bindings rendered in the help dialog.
type HelpGroup struct {
	Title    string
	Bindings []Binding
}

// Hints turns the group into the kit's help group, skipping disabled bindings
// and bindings without a description.
func (g HelpGroup) Hints() []ui.Hint {
	out := make([]ui.Hint, 0, len(g.Bindings))
	for _, b := range g.Bindings {
		if !b.Enabled() {
			continue
		}
		h := b.Help()
		if h.Desc == "" {
			continue
		}
		out = append(out, ui.Hint{Key: h.Key, Word: h.Desc})
	}
	return out
}

// HelpHints converts groups into the kit's help layout.
func HelpHints(groups []HelpGroup) [][]ui.Hint {
	out := make([][]ui.Hint, 0, len(groups))
	for _, g := range groups {
		out = append(out, g.Hints())
	}
	return out
}

// Help returns the binding's help pair.
func (b Binding) Help() BindingHelp {
	return BindingHelp{Key: b.helpKey, Short: b.short, Desc: b.help}
}

// Hint turns a footer binding into the kit's clickable footer hint.
func (b Binding) Hint() ui.Hint {
	return ui.Hint{ID: "cmd:" + b.ZoneID(), Key: b.footerKey(), Word: b.short}
}

// Enabled reports whether the binding matches any keystrokes.
func (b Binding) Enabled() bool { return b.keys != nil }

// Matches reports whether msg activates b.
func Matches(msg tea.KeyPressMsg, b Binding) bool {
	if !b.Enabled() {
		return false
	}
	return slices.Contains(b.keys, msg.String())
}

// TruncateCodeLine clips an ANSI-coloured line to width cells without wrapping.
func TruncateCodeLine(line string, width int) string {
	if width <= 0 {
		return ""
	}
	if ui.Width(line) <= width {
		return line
	}
	return ansi.Truncate(line, width, "")
}

// ToastDuration returns how long a status message stays: errors 8 s, success
// 3 s.
func ToastDuration(isErr bool) time.Duration {
	if isErr {
		return 8 * time.Second
	}
	return 3 * time.Second
}

// PasteLine reduces pasted text to a single sanitized line.
func PasteLine(s string) string {
	s = strings.TrimLeft(ansi.Strip(s), "\r\n")
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, s)
}

// StripANSI removes SGR escape sequences.
func StripANSI(s string) string {
	if !strings.ContainsRune(s, '\x1b') {
		return s
	}
	return ansi.Strip(s)
}

// HiddenNote says in a confirmation that n selected rows are not on screen.
func HiddenNote(n int, by string) string {
	if n == 1 {
		return "1 of them is hidden by the " + by + "."
	}
	return strconv.Itoa(n) + " of them are hidden by the " + by + "."
}
