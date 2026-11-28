package tui

import tea "charm.land/bubbletea/v2"

type binding struct {
	keys    []string
	helpKey string
	short   string
	help    string
}

func newBinding(keys []string, helpKey, short, help string) binding {
	return binding{keys: keys, helpKey: helpKey, short: short, help: help}
}

type bindingHelp struct {
	Key   string
	Short string
	Desc  string
}

func (b binding) Help() bindingHelp {
	return bindingHelp{Key: b.helpKey, Short: b.short, Desc: b.help}
}

func (b binding) Enabled() bool {
	return b.keys != nil
}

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
