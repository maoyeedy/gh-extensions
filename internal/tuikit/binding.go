// Package tuikit provides stateless TUI chrome, key-binding primitives,
// width/ANSI helpers, and shared semantic styles across gh-extensions.
package tuikit

import (
	"slices"

	tea "charm.land/bubbletea/v2"
)

// Binding associates a set of keystrokes with footer and help text.
type Binding struct {
	keys    []string
	helpKey string
	short   string
	help    string
}

// NewBinding builds a Binding that matches keys and carries helpKey plus a
// short action for the footer and a full description for the help overlay.
func NewBinding(keys []string, helpKey, short, help string) Binding {
	return Binding{keys: keys, helpKey: helpKey, short: short, help: help}
}

// BindingHelp is the rendered help pair of a Binding.
type BindingHelp struct {
	Key   string
	Short string
	Desc  string
}

// HelpGroup is a titled group of bindings rendered in the help overlay.
type HelpGroup struct {
	Title    string
	Bindings []Binding
}

// Help returns the binding's help pair.
func (b Binding) Help() BindingHelp {
	return BindingHelp{Key: b.helpKey, Short: b.short, Desc: b.help}
}

// Enabled reports whether the binding matches any keystrokes.
func (b Binding) Enabled() bool {
	return b.keys != nil
}

// Matches reports whether msg activates b.
func Matches(msg tea.KeyPressMsg, b Binding) bool {
	if !b.Enabled() {
		return false
	}
	return slices.Contains(b.keys, msg.String())
}

// AnyEnabled reports whether at least one binding in bindings is enabled.
func AnyEnabled(bindings []Binding) bool {
	for _, b := range bindings {
		if b.Enabled() {
			return true
		}
	}
	return false
}
