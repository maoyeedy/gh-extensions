package tui

import (
	tea "charm.land/bubbletea/v2"
)

func (mo *modal) update(msg tea.KeyPressMsg) (*modal, tea.Cmd) {
	// While a mutation is in flight, discard all key input.
	if mo.submitting {
		return mo, nil
	}
	if mo.bulkFailure != nil {
		return mo.updateBulkFailure(msg)
	}
	switch mo.kind {
	case modalConfirmDelete:
		return mo.updateConfirmYesNo(msg)
	case modalHelp:
		return mo.updateHelp(msg)
	case modalRepoDetail:
		return mo.updateRepoDetail(msg)
	case modalListDetail:
		return mo.updateListDetail(msg)
	default:
		if msg.String() == "esc" {
			return nil, nil
		}
		return mo, nil
	}
}

func (mo *modal) updateHelp(msg tea.KeyPressMsg) (*modal, tea.Cmd) {
	switch msg.String() {
	case "esc", "?":
		return nil, nil
	case "up", "k":
		if mo.scrollOffset > 0 {
			mo.scrollOffset--
		}
		return mo, nil
	case "down", "j":
		mo.scrollOffset++
		return mo, nil
	case "pgup":
		mo.scrollOffset -= 20
		if mo.scrollOffset < 0 {
			mo.scrollOffset = 0
		}
		return mo, nil
	case "pgdown":
		mo.scrollOffset += 20
		return mo, nil
	}
	return mo, nil
}

func (mo *modal) updateRepoDetail(msg tea.KeyPressMsg) (*modal, tea.Cmd) {
	switch msg.String() {
	case "esc", "p":
		return nil, nil
	case "enter":
		if mo.opening {
			return mo, nil
		}
		cmd := mo.onConfirm(mo)
		if cmd != nil {
			mo.opening = true
		}
		return mo, cmd
	}
	return mo, nil
}

func (mo *modal) updateListDetail(msg tea.KeyPressMsg) (*modal, tea.Cmd) {
	switch msg.String() {
	case "esc", "p":
		return nil, nil
	}
	return mo, nil
}

func (mo *modal) updateConfirmYesNo(msg tea.KeyPressMsg) (*modal, tea.Cmd) {
	switch msg.String() {
	case "esc", "n", "N":
		return nil, nil
	case "y", "Y":
		cmd := mo.onConfirm(mo)
		return nil, cmd
	case "enter":
		if mo.confirmFocus {
			cmd := mo.onConfirm(mo)
			return nil, cmd
		}
		return nil, nil
	case "left", "right", "tab", "shift+tab", "h", "l":
		mo.confirmFocus = !mo.confirmFocus
	}
	return mo, nil
}
