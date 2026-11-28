package tui

import (
	tea "charm.land/bubbletea/v2"
)

// binding associates a set of keystrokes with help text. It mirrors the
// charm.land/bubbles/v2 key.Binding surface the TUI uses: construction,
// Matches, Help, and Enabled. A keystroke matches when the keypress's
// String() form ("up", "ctrl+c", "a") equals one of the bound keys and
// the binding is enabled -- the same comparison bubbles key.Matches performs.
type binding struct {
	keys    []string
	helpKey string
	short   string // footer hint action; keeps the one-line footer within width
	help    string // full description for the help overlay
}

// newBinding builds a binding that matches keys and carries helpKey plus a
// short action for the footer and a full description for the help overlay.
func newBinding(keys []string, helpKey, short, help string) binding {
	return binding{keys: keys, helpKey: helpKey, short: short, help: help}
}

// bindingHelp is the rendered help pair of a binding.
type bindingHelp struct {
	Key   string
	Short string
	Desc  string
}

// Help returns the binding's help pair.
func (b binding) Help() bindingHelp {
	return bindingHelp{Key: b.helpKey, Short: b.short, Desc: b.help}
}

// Enabled reports whether the binding matches keystrokes at all. A binding
// without keys never matches and is skipped by the help views.
func (b binding) Enabled() bool {
	return b.keys != nil
}

// matches reports whether msg activates b.
func matches(msg tea.KeyPressMsg, b binding) bool {
	if !b.Enabled() {
		return false
	}
	s := msg.String()
	for _, k := range b.keys {
		if s == k {
			return true
		}
	}
	return false
}
