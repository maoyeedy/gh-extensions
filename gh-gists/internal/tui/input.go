package tui

import (
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/app"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/wheel"
)

func (m model) searchActive() bool { return m.focus == paneList && m.input.Focused() && m.modal == nil }

func (m *model) setSearchFocus(on bool) {
	if on {
		m.input.Focus()
	} else {
		m.input.Blur()
	}
}

func pasteLine(s string) string {
	s = ansi.Strip(s)
	s = strings.TrimLeft(s, "\r\n")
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

func (m model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	switch {
	case k == "ctrl+c", k == "ctrl+q":
		return m, tea.Quit
	case m.layout().tooSmall:
		return m, nil
	case m.modal != nil:
		return m.handleModalKey(msg)
	case m.searchActive():
		return m.handleSearchKey(msg)
	}
	if d, ok := m.navigation(k); ok {
		if m.focus == paneDetail {
			m.movePreview(d)
		} else {
			m.moveList(d)
		}
		return m, m.ensureFocusedDetailCmd()
	}
	if k == "esc" {
		if m.focus == paneDetail {
			m.focus = paneList
			return m, nil
		}
		if m.input.Value() != "" {
			m.input.SetValue("")
			m.applyFilter()
			return m, m.ensureFocusedDetailCmd()
		}
		if m.filterMode != app.FilterAll {
			m.filterMode = app.FilterAll
			m.applyFilter()
			return m, m.ensureFocusedDetailCmd()
		}
		if len(m.selected) > 0 {
			clear(m.selected)
			return m, nil
		}
		return m, nil
	}
	if tuikit.Matches(msg, keys.Right) {
		m.focus = paneDetail
		return m, m.ensureFocusedDetailCmd()
	}
	if tuikit.Matches(msg, keys.Left) {
		m.focus = paneList
		return m, nil
	}
	for _, c := range commands {
		if c.keys.Enabled() && tuikit.Matches(msg, c.keys) {
			return m.run(c.id)
		}
	}
	return m, nil
}

func (m model) navigation(k string) (int, bool) {
	rows := m.listBodyHeight()
	n := len(m.filtered)
	if m.focus == paneDetail {
		rows = m.previewBodyHeight()
		n = len(m.previewCodeLines(m.detailWidth()))
	}
	switch k {
	case "up", "k":
		return -1, true
	case "down", "j":
		return 1, true
	case "pgup":
		return -max(1, rows-1), true
	case "pgdown":
		return max(1, rows-1), true
	case "home":
		return -n, true
	case "end":
		return n, true
	}
	return 0, false
}

func (m *model) moveList(d int) {
	if len(m.filtered) == 0 {
		return
	}
	m.listCursor = clampInt(m.listCursor+d, 0, len(m.filtered)-1)
	m.previewOffset = 0
	m.fit()
}

func (m *model) movePreview(d int) {
	lines := m.previewCodeLines(m.detailWidth())
	vis := m.previewBodyHeight()
	maxOff := max(0, len(lines)-vis)
	m.previewOffset = clampInt(m.previewOffset+d, 0, maxOff)
}

func (m model) handleModalKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch m.modal.kind {
	case modalHelp:
		if k := msg.String(); k == "esc" || k == "?" || k == "q" {
			m.modal = nil
		}
	case modalConfirmDelete:
		switch m.modal.panel.ConfirmKey(msg) {
		case "confirm":
			ids, bulk := m.modal.deleteIDs, m.modal.bulk
			m.modal = nil
			return m.executeDelete(ids, bulk)
		case "cancel":
			m.modal = nil
		}
	}
	return m, nil
}

func (m model) handleSearchKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch k := msg.String(); k {
	case "esc":
		m.input.SetValue("")
		m.setSearchFocus(false)
		m.applyFilter()
		return m, m.ensureFocusedDetailCmd()
	case "enter":
		m.setSearchFocus(false)
		return m, m.ensureFocusedDetailCmd()
	case "tab":
		m.setSearchFocus(false)
		return m, nil
	case "up", "down", "pgup", "pgdown", "home", "end":
		if d, ok := m.navigation(k); ok {
			m.moveList(d)
			return m, m.ensureFocusedDetailCmd()
		}
		return m, nil
	default:
		return m.typeSearch(msg)
	}
}

func (m model) typeSearch(msg tea.Msg) (tea.Model, tea.Cmd) {
	before := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != before {
		m.listCursor, m.listOffset, m.previewOffset = 0, 0, 0
		m.applyFilter()
		return m, tea.Batch(cmd, m.ensureFocusedDetailCmd())
	}
	return m, cmd
}

func (m model) handlePaste(msg tea.PasteMsg) (tea.Model, tea.Cmd) {
	if m.modal != nil || !m.searchActive() {
		return m, nil
	}
	return m.typeSearch(tea.PasteMsg{Content: pasteLine(msg.Content)})
}

func (m model) run(id string) (tea.Model, tea.Cmd) {
	switch id {
	case cmdOpen:
		return m.triggerOpenBrowser()
	case cmdCopyURL:
		return m.triggerCopyURL()
	case cmdEdit:
		return m.triggerEdit()
	case cmdDelete:
		return m.triggerDeletePrompt()
	case cmdSelect:
		m.toggleSelect()
	case cmdSearch:
		m.focus = paneList
		m.setSearchFocus(true)
	case cmdFilter:
		m.filterMode = m.filterMode.Next()
		m.applyFilter()
		return m, m.ensureFocusedDetailCmd()
	case cmdRefresh:
		return m.triggerRefresh()
	case cmdHelp:
		m.modal = newHelpModal()
	case cmdBack:
		return m.handleKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	case cmdClear:
		m.input.SetValue("")
		m.setSearchFocus(false)
		m.applyFilter()
		return m, m.ensureFocusedDetailCmd()
	case cmdDone:
		m.setSearchFocus(false)
		return m, m.ensureFocusedDetailCmd()
	case cmdQuit:
		return m, tea.Quit
	}
	return m, nil
}

func (m *model) toggleSelect() {
	g, ok := m.focusedGist()
	if !ok {
		return
	}
	if _, exists := m.selected[g.ID]; exists {
		delete(m.selected, g.ID)
	} else {
		m.selected[g.ID] = struct{}{}
	}
}

func (m model) selectedIDsInOrder() []string {
	var ids []string
	for _, g := range m.gists {
		if _, ok := m.selected[g.ID]; ok {
			ids = append(ids, g.ID)
		}
	}
	for id := range m.selected {
		if !strings.Contains(strings.Join(ids, ","), id) && len(ids) < len(m.selected) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (m model) hiddenSelectedCount() int {
	hidden := len(m.selected)
	for _, g := range m.filtered {
		if _, ok := m.selected[g.ID]; ok {
			hidden--
		}
	}
	return hidden
}

const doubleClick = 400 * time.Millisecond

func (m *model) isDoubleClick(zone string) bool {
	now := m.now()
	double := zone == m.lastClick.zone && now.Sub(m.lastClick.at) <= doubleClick
	m.lastClick.zone, m.lastClick.at = zone, now
	if double {
		m.lastClick.zone = ""
	}
	return double
}

func (m model) handleClick(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	if m.layout().tooSmall {
		return m, nil
	}
	zone := m.frame().Hit(msg.X, msg.Y)
	kind, arg, _ := strings.Cut(zone, ":")
	if m.modal != nil {
		if msg.Button != tea.MouseLeft {
			return m, nil
		}
		switch arg {
		case "confirm":
			ids, bulk := m.modal.deleteIDs, m.modal.bulk
			m.modal = nil
			return m.executeDelete(ids, bulk)
		case "cancel", "close":
			m.modal = nil
		}
		return m, nil
	}
	if msg.Button != tea.MouseLeft {
		return m, nil
	}
	switch kind {
	case "cmd":
		if arg == "filter" {
			m.filterMode = m.filterMode.Next()
			m.applyFilter()
			return m, m.ensureFocusedDetailCmd()
		}
		return m.run(arg)
	case "gist":
		i := atoi(arg)
		m.listCursor = i
		m.fit()
		m.focus = paneList
		m.setSearchFocus(false)
		if m.isDoubleClick("gist:" + arg) {
			return m.run(cmdOpen)
		}
		return m, m.ensureFocusedDetailCmd()
	}
	if msg.Y >= m.h-1 {
		return m, nil
	}
	lay := m.layout()
	if lay.side && msg.X > lay.listW || !lay.side && msg.Y >= lay.detailY {
		m.focus = paneDetail
		m.setSearchFocus(false)
		return m, m.ensureFocusedDetailCmd()
	}
	m.focus = paneList
	m.setSearchFocus(false)
	return m, nil
}

func (m model) handleWheel(msg tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
	if m.layout().tooSmall || m.modal != nil {
		return m, nil
	}
	sign := 0
	switch msg.Button {
	case tea.MouseWheelUp:
		sign = -1
	case tea.MouseWheelDown:
		sign = 1
	default:
		return m, nil
	}
	lay := m.layout()
	if lay.side && msg.X > lay.listW || !lay.side && msg.Y >= lay.detailY {
		m.movePreview(sign * wheel.Step(m.opts.WheelLines, m.previewBodyHeight()))
		return m, nil
	}
	d := sign * wheel.Step(m.opts.WheelLines, lay.rows)
	before := m.listCursor
	m.listOffset = max(0, min(m.listOffset+d, max(0, len(m.filtered)-lay.rows)))
	m.listCursor = max(m.listOffset, min(m.listCursor, m.listOffset+lay.rows-1))
	m.fit()
	if m.listCursor != before {
		return m, m.ensureFocusedDetailCmd()
	}
	return m, nil
}

func (m *model) handleHover(x, y int) {
	if m.layout().tooSmall {
		return
	}
	m.hover = m.frame().Hit(x, y)
}
func clampInt(v, lo, hi int) int { return max(lo, min(v, hi)) }

func atoi(s string) int {
	n := 0
	for i := range s {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		n = n*10 + int(s[i]-'0')
	}
	return n
}
